# Implementation Plan: Stock Reservation System

**Branch**: `001-stock-reservation` | **Date**: 2026-05-19
**Spec**: [spec.md](spec.md)

**Input**: Feature specification from `specs/001-stock-reservation/spec.md`

---

## Summary

Build "Atomic Inventory" — a full-stack stock reservation system. The backend is a Go API
(HUMA v2 + Chi v5 + PostgreSQL 17) that atomically prevents over-reservation using
row-level locking and a conditional UPDATE. The frontend is React 19 + Vite 6 + TypeScript
5 + Tailwind v4 + shadcn/ui, with an SSE-powered live inventory dashboard and 60-second
countdown timers. Anonymous sessions are server-issued UUIDs. Both reservation and release
are fully idempotent. The system ships as three Docker containers via docker-compose.

---

## Technical Context

**Language/Version**: Go 1.24 (backend) · TypeScript 5 / React 19 / Vite 6 (frontend)

**Primary Dependencies**:
- Backend: `github.com/danielgtaylor/huma/v2`, `github.com/go-chi/chi/v5`,
  `github.com/jackc/pgx/v5`, `log/slog` (stdlib)
- Frontend: React 19, Vite 6, TypeScript 5, Tailwind CSS v4, shadcn/ui,
  Vitest + React Testing Library

**Storage**: PostgreSQL 17 (via Docker). Tables: `sessions`, `items`, `reservations`,
`idempotency_records`. Race-condition-safe via row-level locking + conditional UPDATE.

**Testing**: `go test -race` · Vitest · React Testing Library

**Target Platform**: Docker Compose (3 containers: db, backend, frontend)

**Performance Goals**:
- `POST /reservations` and `DELETE /reservations/:id` < 200 ms p99
- Up to 100 concurrent users without stock inconsistency
- SSE event propagation ≤ 2 s

**Constraints**:
- 5-second DB query timeout enforced via `context.WithTimeout`
- Rate limit: 10 reservation requests/minute per session (429 on excess)
- TTL expiry job retries up to 3× with exponential backoff (1 s → 2 s → 4 s)
- CORS: only frontend origin whitelisted
- No hardcoded credentials — all config via environment variables

**Scale/Scope**: Single-region, single-instance. 100 concurrent users. 6 seed items.

---

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-checked after Phase 1 design.*

| Principle | Status | Notes |
|-----------|--------|-------|
| I. Clean Code | ✅ | Domain types are self-documenting; no abbreviations in exported symbols |
| II. Clean Architecture | ✅ | Layers: domain → application → infrastructure → api. Chi/HUMA only in outermost layer |
| III. Spec-Driven Development | ✅ | Implementation follows spec.md; this plan amends nothing |
| IV. Domain-Driven Design | ✅ | `Item`, `Reservation`, `Session` live in `internal/domain`; business logic in `internal/application` |
| V. Security First | ✅ | Server-generated sessions, validated inputs, CORS whitelist, no secrets committed |
| VI. No Boilerplate | ✅ | Generic repository interface; HUMA auto-generates OpenAPI; one handler type for all errors |
| VII. Performance | ✅ | pgxpool, row-level locking, 200 ms p99 target, 5 s timeout |
| VIII. Testing (NON-NEGOTIABLE) | ✅ | 4 Go concurrency/idempotency tests; 2 React component tests; 1 timer unit test |
| IX. REST & SSE Best Practices | ✅ | RFC 7231 verbs, /api/v1/ prefix, SSE for server push, rate limiting |
| X. SOLID | ✅ | Repository interfaces injected into services; handlers depend on service abstractions |
| XI. Error Handling | ✅ | Typed error codes, consistent ErrorResponse envelope, no stack traces to clients |

**Gate result: PASS** — all 11 principles satisfied. No complexity exceptions required.

---

## Project Structure

### Documentation (this feature)

```text
specs/001-stock-reservation/
├── spec.md              ← feature specification
├── plan.md              ← this file
├── research.md          ← technology decisions
├── data-model.md        ← PostgreSQL schema + atomic operations
├── quickstart.md        ← end-to-end verification guide
├── checklists/
│   └── requirements.md
└── contracts/
    └── openapi.yaml     ← OpenAPI 3.1 contract
```

### Source Code (repository root)

```text
flash-sale/
├── backend/
│   ├── cmd/server/main.go                   # entry point: wire deps, start HTTP + expiry goroutine
│   ├── internal/
│   │   ├── config/config.go                 # env-var config struct (all settings)
│   │   ├── domain/
│   │   │   ├── item.go                      # Item entity + ItemRepository interface
│   │   │   ├── reservation.go               # Reservation entity, Status enum, ReservationRepository
│   │   │   ├── session.go                   # Session entity + SessionRepository interface
│   │   │   └── errors.go                    # typed errors: ErrInsufficientStock, ErrDuplicateReservation, etc.
│   │   ├── application/
│   │   │   ├── item_service.go              # ListItems
│   │   │   ├── reservation_service.go       # Reserve, Release, ListBySession, ExpireStale
│   │   │   └── session_service.go           # CreateSession, ValidateSession
│   │   ├── infrastructure/
│   │   │   ├── postgres/
│   │   │   │   ├── db.go                    # pgxpool setup, ping, 5 s context timeout helper
│   │   │   │   ├── item_repo.go             # ItemRepository (pgx)
│   │   │   │   ├── reservation_repo.go      # ReservationRepository (pgx) + atomic expiry query
│   │   │   │   ├── session_repo.go          # SessionRepository (pgx)
│   │   │   │   └── idempotency_repo.go      # IdempotencyRepository (pgx)
│   │   │   └── sse/broadcaster.go           # in-process fan-out: global + session-scoped channels
│   │   └── api/
│   │       ├── router.go                    # Chi router, HUMA registration, middleware chain
│   │       ├── handlers/
│   │       │   ├── sessions.go              # POST /api/v1/sessions
│   │       │   ├── items.go                 # GET /api/v1/items
│   │       │   ├── reservations.go          # POST + GET /api/v1/reservations, DELETE /:id
│   │       │   ├── events.go                # GET /api/v1/events (SSE stream)
│   │       │   └── health.go                # GET /health
│   │       └── middleware/
│   │           ├── session_auth.go          # X-Session-ID validation
│   │           ├── rate_limit.go            # sliding-window 10 req/min per session
│   │           └── logging.go              # structured JSON slog request logger
│   ├── db/init.sql                          # schema DDL + 6 seed items
│   ├── go.mod
│   ├── Dockerfile                           # golang:1.24-alpine → scratch (multi-stage)
│   └── .env.example
│
├── frontend/
│   ├── src/
│   │   ├── components/
│   │   │   ├── ui/                          # shadcn/ui auto-generated primitives
│   │   │   ├── InventoryGrid.tsx            # 3-col card grid + loading/error states
│   │   │   ├── ItemCard.tsx                 # item card (avatar, meter, Reserve/Out-of-Stock)
│   │   │   ├── ReservationSidebar.tsx       # right panel container
│   │   │   ├── ReservationCard.tsx          # reservation card with countdown + Release
│   │   │   ├── CountdownTimer.tsx           # MM:SS, amber > 10 s, red ≤ 10 s
│   │   │   ├── StatusIndicator.tsx          # "Status: ● Live" SSE health chip
│   │   │   └── ConflictToast.tsx            # "Item Taken" red toast
│   │   ├── hooks/
│   │   │   ├── useSession.ts                # localStorage init + POST /sessions
│   │   │   ├── useInventory.ts              # GET /items + SSE inventory-updated handler
│   │   │   ├── useReservations.ts           # GET /reservations + reserve + release
│   │   │   ├── useSSE.ts                    # EventSource lifecycle (open, reconnect, close)
│   │   │   └── useCountdown.ts              # tick-per-second from expires_at; color state
│   │   ├── services/api.ts                  # typed fetch wrapper for all endpoints
│   │   ├── types/index.ts                   # Session, Item, Reservation, ErrorResponse
│   │   ├── App.tsx                          # header + two-panel layout
│   │   └── main.tsx
│   ├── src/__tests__/
│   │   ├── useCountdown.test.ts             # unit: tick accuracy, amber/red threshold
│   │   ├── ItemCard.reserve.test.tsx        # component: happy path reserve
│   │   └── ItemCard.error.test.tsx          # component: 409 insufficient stock error state
│   ├── Dockerfile                           # node:22-alpine build → nginx:alpine serve
│   ├── vite.config.ts
│   ├── tsconfig.json
│   └── package.json
│
├── docker-compose.yml                       # services: db, backend, frontend
└── .env.example                             # all env vars with safe defaults
```

**Structure Decision**: Web application monorepo — `backend/` and `frontend/` as top-level
siblings. Each has its own Dockerfile. `docker-compose.yml` at root orchestrates all three
services. Database schema and seed data live in `backend/db/init.sql`, auto-executed on
first container start via PostgreSQL init directory mount.

---

## Complexity Tracking

No constitution violations. No complexity exceptions required.

| Justified pattern | Reason |
|---|---|
| In-memory rate limiter | Single-instance v1; Redis not justified; upgrade path documented in research.md |
| SSE broadcaster as in-process singleton | No message queue needed at this scale; one process, one broadcaster |
