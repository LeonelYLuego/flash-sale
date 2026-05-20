# Atomic Inventory

A stock reservation system that lets users hold items for a limited window. Reservations are atomic, idempotent, and session-scoped. Expired reservations return stock automatically without any user interaction.

## Stack

| Layer | Technology |
|---|---|
| Backend | Go 1.26 · Chi v5 · pgx v5 |
| Database | PostgreSQL 17 |
| Frontend | React 19 · Vite 6 · TypeScript 5 · Tailwind v4 |
| Testing (Go) | `testing` + `sync` stdlib |
| Testing (React) | Vitest 3 · React Testing Library 16 |
| Containers | Docker Compose (multi-stage builds) |

---

## Concurrency Strategy

Every reservation flows through a **single PostgreSQL transaction** that performs four steps atomically:

```sql
-- 1. Idempotency gate: claim the key or detect a replay
INSERT INTO idempotency_records (idempotency_key, payload_hash)
VALUES ($1, $2) ON CONFLICT (idempotency_key) DO NOTHING

-- 2. Conditional stock decrement — zero rows = out of stock
UPDATE items
SET reserved_count = reserved_count + 1
WHERE id = $1
  AND (reserved_count + 1) <= total_stock
RETURNING ...

-- 3. Insert the reservation
INSERT INTO reservations (item_id, session_id, quantity) VALUES (...)

-- 4. Link the idempotency record to the new reservation
UPDATE idempotency_records SET reservation_id = $1 WHERE idempotency_key = $2
```

**Why this is safe under high concurrency**

- Step 2 uses a `WHERE reserved_count + 1 <= total_stock` predicate, so the decrement only succeeds if stock is actually available. PostgreSQL's row-level locking on the `UPDATE` serialises concurrent attempts against the same item — no application-level locking, no `SELECT FOR UPDATE`, no race window.
- A partial unique index `(item_id, session_id) WHERE status = 'active'` prevents the same session from holding more than one active reservation per item. The database enforces this; the application maps the resulting `23505` constraint error to a `409 Duplicate` response.
- The idempotency gate uses `INSERT … ON CONFLICT DO NOTHING` followed by a payload-hash check. Two requests with the same `Idempotency-Key` and the same payload return the same reservation; two requests with the same key but a different payload are rejected with `409 Idempotency-Key Conflict`.
- All four steps share one transaction. A failure at any step rolls back the stock decrement atomically — there is no compensating logic anywhere in the application.

**TTL expiry**

A goroutine runs every 5 seconds and calls a single CTE query that atomically updates expired reservations to `status = 'expired'` and decrements `reserved_count` in the same statement. Failed batches retry up to 3 times with exponential backoff. Expired reservations are broadcast to all connected clients via SSE so every tab reflects accurate stock without a page refresh.

**Rate limiting**

Each `session_id` is limited to 10 reservation requests per minute using an in-memory sliding-window counter (`sync.Map`). Exceeding the limit returns `429 Too Many Requests`.

---

## Running the Full Stack

**Prerequisites:** Docker and Docker Compose.

```bash
# copy environment defaults (no changes needed for local dev)
cp .env.example .env

# build images and start all services
# first run seeds the database automatically
docker compose up --build
```

| Service | URL |
|---|---|
| Frontend | http://localhost:3000 |
| Backend API | http://localhost:8080 |
| Health check | http://localhost:8080/health |
| OpenAPI spec | http://localhost:8080/openapi.json |

To stop and clean up volumes:

```bash
docker compose down -v
```

---

## Running the Test Suite

### Go (backend)

```bash
cd backend
go test ./...
```

The test file `internal/application/reservation_service_test.go` uses an in-memory fake repository and runs four concurrency / idempotency scenarios:

| Test | What it proves |
|---|---|
| `TestConcurrentReservationLastUnit` | 50+ goroutines race for 1 unit — exactly 1 succeeds |
| `TestConcurrentReservation100vs10` | 100 goroutines race for 10 units — exactly 10 succeed, 90 are rejected, stock never goes negative |
| `TestIdempotentReserveParallel` | Same `Idempotency-Key` sent twice in parallel — 1 reservation created, stock decremented once |
| `TestIdempotentReleaseParallel` | `DELETE /reservations/:id` called twice concurrently — stock returned exactly once |

Run with the race detector to verify absence of data races:

```bash
go test -race ./...
```

### React (frontend)

```bash
cd frontend
npm install
npm test
```

Or in watch mode during development:

```bash
npm run test:watch
```

Test files in `src/__tests__/`:

| File | Coverage |
|---|---|
| `useCountdown.test.ts` | Timer logic: tick rate, amber/red/expired color states, cleanup on unmount |
| `ItemCard.reserve.test.tsx` | Happy path: renders button, calls `onReserve`, shows loading state |
| `ItemCard.error.test.tsx` | Error states: insufficient stock message, button re-enable after failure, Out of Stock rendering |

---

## LLM Used

This project was built with **Claude Sonnet 4.6** (claude-sonnet-4-6), Anthropic's mid-tier model from the Claude 4 family.

**Why Claude Sonnet 4.6?**

The task was a spec-driven, full-stack implementation spanning Go concurrency, PostgreSQL transaction design, React state management, SSE streaming, Docker multi-stage builds, and a test suite covering race conditions and idempotency. Sonnet 4.6 was the right fit for several reasons:

- **Extended context and multi-file coherence.** The model held the entire implementation plan, data model, API contracts, and test requirements in context simultaneously without losing consistency across layers — the idempotency key written in the OpenAPI spec matched the handler, matched the SQL, matched the frontend hook.
- **Concurrency reasoning.** Designing the four-step atomic transaction, choosing `INSERT … ON CONFLICT DO NOTHING` for the idempotency gate, and mapping PostgreSQL error code `23505` to a domain error required understanding subtle correctness properties. The model produced these patterns without prompting and caught regressions during browser testing.
- **End-to-end debugging.** When SSE streams returned HTTP 500, the model traced the failure to the logger middleware's `responseRecorder` not forwarding `http.Flusher` — a non-obvious interaction between middleware composition and the streaming protocol.
- **Speed.** Sonnet 4.6 is significantly faster than Opus at a fraction of the cost, which matters when iterating through 63 implementation tasks, rebuilding Docker images, and running test cycles in a single session.

Claude Opus 4.7 would be warranted for tasks requiring deeper architectural reasoning or novel algorithm design. For disciplined spec-to-code execution with debugging, Sonnet 4.6 hits the right balance of capability and throughput.
