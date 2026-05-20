# Research: Stock Reservation System

**Feature**: 001-stock-reservation
**Date**: 2026-05-19
**Status**: Complete — all NEEDS CLARIFICATION resolved

---

## 1. Technology Stack Decisions

### Decision: Go + HUMA v2 + Chi v5
- **Rationale**: HUMA v2 is a type-safe Go API framework built on top of standard adapters
  (Chi, Gin, Fiber). It auto-generates OpenAPI 3.1 spec from Go types, eliminating manual
  spec maintenance and ensuring the contract always matches the implementation. Chi v5 is
  a lightweight, idiomatic Go router with excellent middleware support.
- **Versions**: `github.com/danielgtaylor/huma/v2` (latest v2.x),
  `github.com/go-chi/chi/v5` (latest v5.x)
- **Alternatives considered**: Gin (good but HUMA adapter is better integrated with Chi),
  Echo (similar quality; Chi chosen for lower magic)

### Decision: pgx/v5 for PostgreSQL driver
- **Rationale**: `jackc/pgx/v5` is the gold-standard Go PostgreSQL driver. It supports
  named parameters, context-based query timeouts, connection pooling via pgxpool, and
  native PostgreSQL types. The 5-second query timeout (per spec) is trivially enforced
  using `context.WithTimeout`.
- **Versions**: `github.com/jackc/pgx/v5` (latest v5.x)
- **Alternatives considered**: `database/sql` + `lib/pq` (slower, no native pgx features)

### Decision: React 19 + Vite 6 + TypeScript 5 + Tailwind v4 + shadcn/ui
- **Rationale**: React 19 is the current stable release with Server Components and improved
  concurrent features. Vite 6 provides near-instant HMR. shadcn/ui provides accessible,
  unstyled Radix UI primitives styled with Tailwind — perfect for the card-based design.
- **Testing**: Vitest (native Vite integration) + React Testing Library for component tests.

---

## 2. Race Condition Strategy: Atomic Stock Decrement

### Decision: PostgreSQL Row-Level Lock + Conditional UPDATE
- **Rationale**: The most reliable way to prevent over-reservation in PostgreSQL is a
  single atomic `UPDATE ... WHERE reserved_count < total_stock RETURNING id`. If 0 rows
  are affected, the stock was insufficient. This avoids application-level race conditions
  entirely because PostgreSQL serializes row-level updates.
- **Implementation**:
  ```sql
  -- Within a transaction:
  UPDATE items
  SET reserved_count = reserved_count + 1
  WHERE id = $1 AND (reserved_count + 1) <= total_stock
  RETURNING id, name, total_stock, reserved_count;
  ```
  If `RowsAffected == 0` → return 409 Conflict (stock exhausted).
  The `SELECT FOR UPDATE` is implicit in the `UPDATE` statement — PostgreSQL acquires
  a row-level lock before modifying.
- **Alternatives considered**:
  - Optimistic locking with `version` column: adds retry complexity
  - Redis atomic counters: additional infrastructure not justified at this scale
  - Application-level mutex: does not protect against multi-instance deployments

### Decision: Partial Unique Index for One-Active-Reservation-Per-Session
- **Implementation**:
  ```sql
  CREATE UNIQUE INDEX idx_reservations_one_active_per_session_item
    ON reservations (item_id, session_id)
    WHERE status = 'active';
  ```
  PostgreSQL enforces this at the database level, making it impossible for two concurrent
  requests from the same session to create two active reservations for the same item.

---

## 3. Idempotency Implementation

### Decision: idempotency_records table with payload hash + INSERT ON CONFLICT
- **Pattern**: On `POST /reservations`:
  1. Hash the request payload (item_id + quantity) using SHA-256.
  2. Attempt `INSERT INTO idempotency_records (key, payload_hash, ...) ON CONFLICT (key) DO NOTHING`.
  3. If conflict: fetch existing record.
     - If `payload_hash` matches → return existing reservation (idempotent replay).
     - If `payload_hash` differs → return 409 Conflict (key collision).
  4. If no conflict: proceed with reservation creation.
- **Retention**: Records have `expires_at = created_at + 7 days`; a cleanup job purges
  expired records in the same TTL expiry goroutine.
- **Atomicity**: The idempotency check and reservation creation MUST occur in the same
  database transaction to prevent TOCTOU races.

---

## 4. TTL Expiry Background Job

### Decision: Ticker-based goroutine with exponential backoff retry
- **Pattern**: A `time.NewTicker(5 * time.Second)` goroutine runs `expireReservations()`.
- **Atomic expiry query**:
  ```sql
  WITH expired AS (
      UPDATE reservations
      SET status = 'expired'
      WHERE status = 'active' AND expires_at < NOW()
      RETURNING id, item_id, session_id
  )
  UPDATE items
  SET reserved_count = GREATEST(0, reserved_count - sub.cnt)
  FROM (
      SELECT item_id, COUNT(*) AS cnt FROM expired GROUP BY item_id
  ) sub
  WHERE items.id = sub.item_id
  RETURNING items.id;
  ```
  After expiry, the job broadcasts an `inventory-updated` SSE event for each affected item,
  and `reservation-expired` events to the owning sessions.
- **Retry**: Up to 3 attempts with backoff: 1 s → 2 s → 4 s. On final failure, log at
  ERROR level with structured JSON. Reservations that fail to expire remain in the expiry
  queue and will be picked up on the next tick.

---

## 5. Server-Sent Events (SSE) Architecture

### Decision: In-process broadcaster with two event scopes
- **Global channel** (`inventory-updated`): A single broadcast fan-out. When any item's
  available stock changes, all SSE connections receive the updated item payload.
- **Session channel** (`reservation-expired`, `reservation-released`): A
  `map[sessionID][]chan Event` protected by `sync.RWMutex`. Events are sent only to
  connections presenting the matching session_id.
- **SSE endpoint**: `GET /api/v1/events` accepts `?session_id=<uuid>` query param
  (validated against sessions table). The handler registers the client, streams events,
  and deregisters on disconnect.
- **Reconnect**: Browser `EventSource` reconnects automatically on disconnect; the server
  sends a `Last-Event-ID`-compatible `id:` field with each event so the client can detect
  missed events on reconnect. On reconnect, the client fetches current item stock via REST.

---

## 6. Rate Limiting

### Decision: In-memory sliding-window counter per session_id
- **Implementation**: `sync.Map` of `sessionID → {count int, resetAt time.Time}`.
  Middleware checks before every reservation request: if `count >= 10` and within the
  1-minute window, return 429. Otherwise increment.
- **Tradeoff**: In-memory rate limiting does not survive process restarts and is not
  shared across multiple instances. Acceptable for v1 (single-region, single-instance
  deployment per spec). A Redis-backed solution is the upgrade path.
- **Cleanup**: A separate goroutine purges expired buckets every 2 minutes.

---

## 7. Session Generation

### Decision: Server-issued UUID stored in sessions table
- `POST /api/v1/sessions` creates a row in the `sessions` table and returns the UUID.
- All subsequent requests include `X-Session-ID: <uuid>` header.
- A middleware validates the session_id against the database on every protected endpoint
  (with a short TTL cache to avoid per-request DB hits).
- The client stores the UUID in `localStorage`; on first load, if no UUID exists, it calls
  `POST /api/v1/sessions` to obtain one.

---

## 8. CORS Configuration

### Decision: Explicit whitelist of frontend origin
- Middleware allows `Origin: http://localhost:3000` (development) and the configured
  `FRONTEND_ORIGIN` env var (production). All other origins receive 403 on preflight.
- `Access-Control-Allow-Headers` includes: `Content-Type`, `X-Session-ID`,
  `Idempotency-Key`.
- `Access-Control-Allow-Methods`: `GET, POST, DELETE, OPTIONS`.

---

## 9. Structured Logging

### Decision: `log/slog` (Go standard library, v1.21+) with JSON handler
- Go's built-in `slog` package provides structured JSON logging with zero dependencies.
- A Chi middleware wraps each request and logs: `timestamp`, `level`, `method`, `path`,
  `status`, `latency_ms`, `session_id`.
- Log level is controlled by `LOG_LEVEL` env var: `DEBUG` (development), `INFO` (production).
- All 5xx responses trigger an `ERROR` level log with the error detail.

---

## 10. Container Strategy

### Decision: Multi-stage Docker builds + docker-compose.yml orchestration
- **Backend Dockerfile**: Stage 1 — `golang:1.24-alpine` build; Stage 2 — `scratch`
  runtime (minimal attack surface, smallest image).
- **Frontend Dockerfile**: Stage 1 — `node:22-alpine` build (`npm run build`); Stage 2
  — `nginx:alpine` serving the Vite output.
- **docker-compose.yml**: Three services: `db` (postgres:17), `backend`, `frontend`.
  `backend` depends on `db` healthcheck. `frontend` depends on `backend`.
- **Seed data**: `db/init.sql` is mounted as a Docker init script and runs automatically
  on the first `docker-compose up`. It creates the schema and inserts 6 seed items
  (matching the visual reference: Vintage Camera, Mechanical Watch, Acoustic Guitar,
  Smart Flask, Running Shoes, Gaming Mouse).
- **Health check**: `GET /health` used as the Docker healthcheck command for `backend`.

---

## 11. Performance Targets

### Decision: p99 < 200 ms for reservation endpoints
- PostgreSQL row-level locking is sub-millisecond for single-row operations under normal
  load. Connection pooling via `pgxpool` (min 5, max 25 connections) prevents connection
  establishment overhead.
- The 5-second query timeout ensures no request hangs beyond the spec limit.
- SSE connections are long-lived but lightweight (no polling overhead).
- The in-memory rate limiter adds microseconds of overhead.
