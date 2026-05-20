---
description: "Task list for Stock Reservation System (001-stock-reservation)"
---

# Tasks: Stock Reservation System

**Input**: Design documents from `specs/001-stock-reservation/`

**Prerequisites**: plan.md ✅ · spec.md ✅ · research.md ✅ · data-model.md ✅ · contracts/ ✅

**Format**: `- [ ] [ID] [P?] [Story?] Description — file path`
- **[P]**: parallelizable (no incomplete dependencies, different files)
- **[US#]**: maps to user story from spec.md
- Each task has a mandatory **Verify** step

---

## Phase 1: Setup

**Purpose**: Scaffolding, dependency initialization, and infrastructure config.
No business logic — all tasks are prerequisite-free.

- [ ] T001 Create full project directory structure per plan.md (backend/, frontend/, all subdirs)
  - **Verify**: `ls backend/cmd/server backend/internal/domain backend/internal/application backend/internal/infrastructure/postgres backend/internal/infrastructure/sse backend/internal/api/handlers backend/internal/api/middleware backend/db frontend/src/components frontend/src/hooks frontend/src/services frontend/src/types "frontend/src/__tests__"` → all directories exist without error

- [ ] T002 [P] Initialize Go module in backend/ with all required dependencies (huma/v2, chi/v5, pgx/v5)
  - **Verify**: `grep -E "danielgtaylor/huma|go-chi/chi|jackc/pgx" backend/go.mod | wc -l` → 3

- [ ] T003 [P] Initialize React+Vite+TypeScript project in frontend/ and install shadcn/ui, Tailwind v4, Vitest, React Testing Library
  - **Verify**: `grep -E '"react"|"vite"|"tailwind|"vitest"|"@testing-library"' frontend/package.json | wc -l` → ≥ 5

- [ ] T004 Create backend/db/init.sql with full schema DDL (4 tables, partial unique index) and 6 seed items from data-model.md
  - **Verify**: `grep -c "CREATE TABLE" backend/db/init.sql` → 4; `grep "INSERT INTO items" backend/db/init.sql | wc -l` → 6

- [ ] T005 [P] Create .env.example at repo root listing all required env vars (DB_HOST, DB_PORT, DB_NAME, DB_USER, DB_PASSWORD, DB_POOL_MIN, DB_POOL_MAX, LOG_LEVEL, FRONTEND_ORIGIN, PORT)
  - **Verify**: `grep -c "=" .env.example` → ≥ 10; `grep "PASSWORD" .env.example | grep -v "changeme\|example\|your_"` → 0 (no real secrets)

- [ ] T006 [P] Create backend/Dockerfile — multi-stage: `golang:1.24-alpine` build → `scratch` runtime; copy binary and run
  - **Verify**: `docker build --no-cache -t flash-backend-test backend/` → exits 0 (or `hadolint backend/Dockerfile` → 0 errors)

- [ ] T007 [P] Create frontend/Dockerfile — multi-stage: `node:22-alpine` build (`npm run build`) → `nginx:alpine` serve; include nginx.conf for SPA routing (fallback to index.html)
  - **Verify**: `docker build --no-cache -t flash-frontend-test frontend/` → exits 0

- [ ] T008 Create docker-compose.yml with 3 services: `db` (postgres:17, init.sql mounted, health check), `backend` (builds from backend/, depends_on db healthy), `frontend` (builds from frontend/, depends_on backend)
  - **Verify**: `docker compose config --quiet` → exits 0 (no YAML errors); `grep -c "healthcheck" docker-compose.yml` → ≥ 2

---

## Phase 2: Foundational

**Purpose**: Core infrastructure that ALL user stories depend on. No user story work begins until this phase is complete.

**⚠️ CRITICAL**: US1, US2, US3, US4 all block on this phase.

- [ ] T009 Implement backend/internal/config/config.go — env-var config struct with all settings, required-field validation, sensible defaults; loaded once at startup
  - **Verify**: `cd backend && go vet ./internal/config/...` → 0 errors; `go build ./internal/config/...` → 0 errors

- [ ] T010 [P] Implement backend/internal/domain/errors.go — typed sentinel errors: ErrInsufficientStock, ErrDuplicateActiveReservation, ErrSessionNotFound, ErrReservationNotFound, ErrForbidden, ErrIdempotencyKeyConflict, ErrQuantityInvalid
  - **Verify**: `cd backend && go vet ./internal/domain/...` → 0 errors

- [ ] T011 [P] Implement backend/internal/domain/item.go — Item struct (ID, Name, TotalStock, ReservedCount, Available computed method), ItemRepository interface (ListAll, GetByID, IncrementReserved, DecrementReserved)
  - **Verify**: `cd backend && go vet ./internal/domain/...` → 0 errors

- [ ] T012 [P] Implement backend/internal/domain/session.go — Session struct (ID, CreatedAt), SessionRepository interface (Create, GetByID)
  - **Verify**: `cd backend && go vet ./internal/domain/...` → 0 errors

- [ ] T013 [P] Implement backend/internal/domain/reservation.go — Reservation struct (ID, DisplayID, ItemID, ItemName, SessionID, Quantity=1, Status, CreatedAt, ExpiresAt), Status type (active/released/expired), ReservationRepository interface (AtomicReserve, Release, ListActiveBySession, ExpireStale)
  - **Verify**: `cd backend && go vet ./internal/domain/...` → 0 errors

- [ ] T014 Implement backend/internal/infrastructure/postgres/db.go — pgxpool initialization from config (min/max connections), WithTimeout(ctx, 5s) helper, Ping() for health check, graceful pool close
  - **Verify**: `cd backend && go vet ./internal/infrastructure/...` → 0 errors

- [ ] T015 [P] Implement backend/internal/infrastructure/postgres/session_repo.go — SessionRepository: Create (INSERT INTO sessions RETURNING id, created_at), GetByID (SELECT by UUID)
  - **Verify**: `cd backend && go vet ./internal/infrastructure/postgres/...` → 0 errors

- [ ] T016 [P] Implement backend/internal/infrastructure/postgres/idempotency_repo.go — IdempotencyRepository: TryInsert (INSERT ... ON CONFLICT DO NOTHING, returns inserted bool), GetByKey, LinkReservation (UPDATE reservation_id), CleanExpired
  - **Verify**: `cd backend && go vet ./internal/infrastructure/postgres/...` → 0 errors

- [ ] T017 Implement backend/internal/infrastructure/sse/broadcaster.go — SSE event types (InventoryUpdatedEvent, ReservationExpiredEvent, ReservationReleasedEvent), Broadcaster struct with sync.RWMutex, Register/Unregister client channels, BroadcastGlobal (fan-out to all), SendToSession (targeted delivery), graceful close on context cancel
  - **Verify**: `cd backend && go vet ./internal/infrastructure/sse/...` → 0 errors; `go test ./internal/infrastructure/sse/...` → 0 errors (no tests required but vet must pass)

- [ ] T018 [P] Implement backend/internal/api/middleware/logging.go — slog JSON handler middleware: log timestamp, level, method, path, status, latency_ms, session_id on every request; ERROR level on any 5xx; log level controlled by LOG_LEVEL env var
  - **Verify**: `cd backend && go vet ./internal/api/...` → 0 errors

- [ ] T019 [P] Implement backend/internal/api/middleware/session_auth.go — extract X-Session-ID header, validate UUID format (reject malformed with 401), verify session exists in SessionRepository (reject unknown with 401), inject validated session_id into request context
  - **Verify**: `cd backend && go vet ./internal/api/...` → 0 errors

- [ ] T020 [P] Implement backend/internal/api/middleware/rate_limit.go — sliding-window in-memory rate limiter: 10 reservation requests/minute per session_id; sync.Map storage; cleanup goroutine every 2 min; 429 response with Retry-After header on excess
  - **Verify**: `cd backend && go vet ./internal/api/...` → 0 errors

- [ ] T021 [P] Implement backend/internal/api/handlers/health.go — GET /health: call db.Ping() with 2 s timeout, return 200 {"status":"ok","database":"connected"} or 503 {"status":"degraded","database":"unreachable"}
  - **Verify**: `cd backend && go vet ./internal/api/...` → 0 errors

- [ ] T022 [P] Implement backend/internal/application/session_service.go — SessionService.CreateSession (call repo.Create, return Session), SessionService.ValidateSession (call repo.GetByID, return ErrSessionNotFound if absent)
  - **Verify**: `cd backend && go vet ./internal/application/...` → 0 errors

- [ ] T023 [P] Implement backend/internal/api/handlers/sessions.go — POST /api/v1/sessions: call SessionService.CreateSession, return 201 with session JSON; no auth required on this endpoint
  - **Verify**: `cd backend && go vet ./internal/api/...` → 0 errors

- [ ] T024 Implement backend/internal/api/middleware/cors.go — whitelist FRONTEND_ORIGIN env var + http://localhost:3000; reject all other origins with 403; allow headers: Content-Type, X-Session-ID, Idempotency-Key; allow methods: GET, POST, DELETE, OPTIONS
  - **Verify**: `cd backend && go vet ./internal/api/...` → 0 errors

- [ ] T025 Wire backend/internal/api/router.go and backend/cmd/server/main.go — Chi router, HUMA API registration, middleware chain (CORS → logger → session_auth on protected routes → rate_limit on reservation routes), register /health + /api/v1/sessions; main.go: load config, connect pool, wire all repos/services/handlers, start HTTP server, start rate-limit cleanup goroutine, graceful shutdown on SIGINT/SIGTERM
  - **Verify**: `cd backend && go build ./cmd/server/...` → exits 0; `./backend-binary --help` or run briefly → no panic on startup

- [ ] T026 [P] Define TypeScript domain types in frontend/src/types/index.ts — Session, Item (with available field), Reservation (with display_id, expires_at), CreateReservationRequest, ReleaseResponse, ErrorResponse, SSEInventoryUpdatedEvent, SSEReservationEvent
  - **Verify**: `cd frontend && npx tsc --noEmit` → 0 type errors

- [ ] T027 [P] Implement frontend/src/services/api.ts — typed fetch wrapper: createSession(), listItems(), listReservations(), createReservation(itemId, idempotencyKey), releaseReservation(id); sets X-Session-ID header from arg; parses ErrorResponse envelope; throws typed errors on non-2xx
  - **Verify**: `cd frontend && npx tsc --noEmit` → 0 type errors

- [ ] T028 Implement frontend/src/hooks/useSession.ts — on mount: read session_id from localStorage; if absent → call api.createSession(), store UUID in localStorage; return {sessionId, loading, error}; expose clear() for testing
  - **Verify**: `cd frontend && npx tsc --noEmit` → 0 type errors

**Checkpoint**: Foundation ready. `go build` passes. `npx tsc --noEmit` passes. `docker compose up --build` starts all 3 services.

---

## Phase 3: User Story 1 — Browse Inventory Dashboard (Priority: P1) 🎯 MVP entry

**Goal**: Items display as a card grid with live stock counts. Sessions assigned automatically.

**Independent Test**: Load http://localhost:3000 with no prior state. Verify: 6 item cards, session UUID in localStorage, "Status: ● Live" indicator, "Out of Stock" on Running Shoes, progress bars reflect initial stock.

### Tests for US1 (component tests — write before implementation)

- [ ] T029 [P] [US1] Write frontend/src/__tests__/ItemCard.reserve.test.tsx — mock api.ts; render ItemCard with available=5; assert "Reserve Item" button visible; simulate click; assert api.createReservation called once with correct itemId; assert loading state shown during request
  - **Verify**: `cd frontend && npm run test -- --reporter=verbose ItemCard.reserve` → test FILE exists; test FAILS with "Cannot find module" or similar (RED — implementation not yet done)

- [ ] T030 [P] [US1] Write frontend/src/__tests__/ItemCard.error.test.tsx — mock api.ts to reject with {code:"insufficient_stock"}; render ItemCard; simulate click; assert error message or toast displayed; assert button re-enabled after failure
  - **Verify**: `cd frontend && npm run test -- ItemCard.error` → test FILE exists and FAILS (RED)

### Implementation for US1

- [ ] T031 [P] [US1] Implement backend/internal/infrastructure/postgres/item_repo.go — ItemRepository: ListAll (SELECT id, name, total_stock, reserved_count FROM items ORDER BY name), GetByID, IncrementReserved (UPDATE ... SET reserved_count = reserved_count + 1 WHERE (reserved_count + 1) <= total_stock RETURNING *), DecrementReserved (UPDATE ... SET reserved_count = GREATEST(0, reserved_count - 1) RETURNING *)
  - **Verify**: `cd backend && go vet ./internal/infrastructure/postgres/...` → 0 errors

- [ ] T032 [P] [US1] Implement backend/internal/application/item_service.go — ItemService.ListItems: call repo.ListAll, map to domain.Item with Available = TotalStock - ReservedCount
  - **Verify**: `cd backend && go vet ./internal/application/...` → 0 errors

- [ ] T033 [US1] Implement backend/internal/api/handlers/items.go and register GET /api/v1/items in router.go — protected by session_auth; call ItemService.ListItems; return 200 {"items": [...]}; each item includes available field
  - **Verify**: `cd backend && go build ./... && docker compose up -d db backend && curl -s -X POST http://localhost:8080/api/v1/sessions | jq -r '.id' | xargs -I{} curl -s -H "X-Session-ID: {}" http://localhost:8080/api/v1/items | jq '.items | length'` → 6

- [ ] T034 [P] [US1] Implement frontend/src/hooks/useInventory.ts — call api.listItems() on mount (using sessionId); expose {items, loading, error}; provide updateItem(id, patch) to handle SSE-driven stock changes (to be wired in US3); handle network errors gracefully
  - **Verify**: `cd frontend && npx tsc --noEmit` → 0 type errors

- [ ] T035 [P] [US1] Implement frontend/src/components/StatusIndicator.tsx — renders "Status: ● Live" (green dot) when connected=true or "Status: ● Offline" (red dot) when false; uses Tailwind classes for color
  - **Verify**: `cd frontend && npx tsc --noEmit` → 0 type errors

- [ ] T036 [US1] Implement frontend/src/components/ItemCard.tsx — circular first-letter avatar (dark navy bg); item name bold; "Total Stock Meter" label; shadcn Progress bar at (available/total*100)%; "X / Y Available" + percentage; "Reserve Item" button (loading state on click) or disabled "Out of Stock" button when available=0; calls onReserve prop callback on click; displays inline error message on failure
  - **Verify**: `cd frontend && npm run test -- ItemCard.reserve ItemCard.error` → BOTH tests PASS (GREEN)

- [ ] T037 [P] [US1] Implement frontend/src/components/InventoryGrid.tsx — responsive 3-column grid of ItemCard; loading skeleton state (6 placeholder cards); empty state; error banner if fetch fails; accepts items[], onReserve(itemId) prop
  - **Verify**: `cd frontend && npx tsc --noEmit` → 0 type errors

- [ ] T038 [US1] Implement frontend/src/App.tsx — two-panel layout: header (h1 "Atomic Inventory" + StatusIndicator + Refresh button) left panel (InventoryGrid) right panel (ReservationSidebar placeholder); wire useSession + useInventory; pass sessionId to hooks; Refresh button calls refetch
  - **Verify**: `cd frontend && npm run build` → exits 0; `docker compose up --build` → http://localhost:3000 shows 6 items in card grid with session UUID in localStorage; "Status: ● Live" visible in header

**Checkpoint**: US1 complete — inventory grid fully functional, session auto-assigned, page loads correctly.

---

## Phase 4: User Story 2 — Reserve Items (Priority: P1)

**Goal**: Clicking "Reserve Item" atomically holds 1 unit, shows reservation in sidebar, handles conflicts gracefully.

**Independent Test**: Click "Reserve Item" on an item with stock > 0. Verify: available count decreases by 1; reservation card appears in sidebar with `#RES-NNN` ID; 60 s countdown starts; clicking Reserve again on same item is rejected.

### Tests for US2 (Go concurrency tests — write BEFORE service implementation)

- [ ] T039 [P] [US2] Write backend/internal/application/reservation_service_test.go — TestConcurrentReservationLastUnit: seed item with 1 unit; launch 50+ goroutines each calling ReservationService.Reserve; assert exactly 1 succeeds (returns reservation), 49+ fail with ErrInsufficientStock, item.reserved_count = 1 (never < 0)
  - **Verify**: `cd backend && go test -run TestConcurrentReservationLastUnit -v -race ./internal/application/...` → test FILE exists; test FAILS (RED — service not yet implemented)

- [ ] T040 [P] [US2] Add TestConcurrentReservation100vs10 to reservation_service_test.go — seed item with 10 units; launch 100 goroutines; assert exactly 10 succeed, 90 fail with ErrInsufficientStock, item.reserved_count = 10 after all goroutines complete
  - **Verify**: `cd backend && go test -run TestConcurrentReservation100vs10 -v -race ./internal/application/...` → FAILS (RED)

- [ ] T041 [P] [US2] Add TestIdempotentReserveParallel to reservation_service_test.go — generate one Idempotency-Key; launch 2 goroutines simultaneously calling Reserve with identical key+payload; assert exactly 1 reservation created, same reservation ID returned in both responses, stock decremented exactly once
  - **Verify**: `cd backend && go test -run TestIdempotentReserveParallel -v -race ./internal/application/...` → FAILS (RED)

- [ ] T042 [P] [US2] Add TestIdempotentReleaseParallel to reservation_service_test.go — create one reservation; launch 2 goroutines simultaneously calling Release with same reservation ID; assert stock returned exactly once (available +1), both calls succeed (idempotent)
  - **Verify**: `cd backend && go test -run TestIdempotentReleaseParallel -v -race ./internal/application/...` → FAILS (RED)

### Implementation for US2

- [ ] T043 [US2] Implement backend/internal/infrastructure/postgres/reservation_repo.go — AtomicReserve (transaction: idempotency TryInsert + item IncrementReserved + INSERT reservation + link idempotency record; return existing on replay); Release (idempotent UPDATE reservations SET status='released' WHERE id AND session_id AND status='active' RETURNING item_id; if rows > 0 → DecrementReserved); ListActiveBySession (SELECT active reservations JOIN items for item_name)
  - **Verify**: `cd backend && go vet ./internal/infrastructure/postgres/...` → 0 errors

- [ ] T044 [US2] Implement backend/internal/application/reservation_service.go — Reserve use case: validate quantity=1 (else ErrQuantityInvalid), call repo.AtomicReserve, on success broadcast BroadcastGlobal(InventoryUpdatedEvent), return Reservation with display_id="#RES-{first8}"; map repo errors to domain errors; Release use case: verify session ownership (ErrForbidden if mismatch), call repo.Release, if released → BroadcastGlobal + SendToSession(ReservationReleasedEvent); ListBySession: call repo.ListActiveBySession
  - **Verify**: `cd backend && go test -run "TestConcurrentReservationLastUnit|TestConcurrentReservation100vs10|TestIdempotentReserveParallel|TestIdempotentReleaseParallel" -v -race ./internal/application/...` → ALL 4 tests PASS (GREEN); 0 race conditions detected

- [ ] T045 [US2] Implement backend/internal/api/handlers/reservations.go and register all reservation routes in router.go — POST /api/v1/reservations (require Idempotency-Key header else 422; validate item_id UUID; call ReservationService.Reserve; map domain errors to HTTP codes); GET /api/v1/reservations (call ListBySession); register routes; rate_limit middleware applied to POST only
  - **Verify**: `cd backend && go build ./... && docker compose up --build -d && curl -s -X POST http://localhost:8080/api/v1/sessions | jq -r '.id' | xargs -I{} sh -c 'curl -s -X POST http://localhost:8080/api/v1/reservations -H "X-Session-ID: {}" -H "Idempotency-Key: $(uuidgen)" -H "Content-Type: application/json" -d "{\"item_id\":\"$(curl -s -H 'X-Session-ID: {}' http://localhost:8080/api/v1/items | jq -r '.items[0].id')\"}"' | jq .status` → "active"

- [ ] T046 [P] [US2] Implement frontend/src/components/ConflictToast.tsx — red top-center toast; title "Item Taken"; body "Sorry, the [item name] was just reserved by another user."; auto-dismiss after 5 s; uses shadcn/ui Toaster or sonner
  - **Verify**: `cd frontend && npx tsc --noEmit` → 0 type errors

- [ ] T047 [US2] Implement frontend/src/hooks/useReservations.ts — GET /api/v1/reservations on mount (restore after refresh); reserve(itemId): generate uuidv4 Idempotency-Key, call api.createReservation, add to state, handle 409 → trigger conflict toast; release(id): call api.releaseReservation, remove from state; expose {reservations, reserve, release, conflictItem, clearConflict}
  - **Verify**: `cd frontend && npx tsc --noEmit` → 0 type errors; manually clicking "Reserve Item" on http://localhost:3000 creates a reservation visible in sidebar (placeholder countdown shows expires_at)

**Checkpoint**: US2 complete — reserve works atomically, idempotency tests green, conflict toast shown.

---

## Phase 5: User Story 3 — Live Countdown & Automatic Expiry (Priority: P1)

**Goal**: Each reservation shows a live MM:SS countdown (amber > 10 s, red ≤ 10 s). At 0 the UI self-updates. All clients see stock changes in ≤ 2 s via SSE.

**Independent Test**: Reserve an item; wait 60 s; verify reservation disappears and available count increments in BOTH the active tab and a second tab — no page refresh needed.

### Tests for US3 (timer unit tests — write BEFORE hook implementation)

- [ ] T048 [US3] Write frontend/src/__tests__/useCountdown.test.ts — use Vitest fake timers; test: (a) remaining starts at 60 s from a future expires_at; (b) decrements by 1 each second; (c) colorState = 'amber' when remaining > 10; (d) colorState = 'red' when remaining ≤ 10; (e) colorState = 'expired' at remaining = 0; (f) cleanup interval on unmount (no memory leak)
  - **Verify**: `cd frontend && npm run test -- useCountdown` → test FILE exists; tests FAIL (RED — hook not yet implemented)

### Implementation for US3

- [ ] T049 [US3] Implement frontend/src/hooks/useCountdown.ts — accept expires_at: string; compute initial remaining from (new Date(expires_at) - Date.now()) / 1000; setInterval(1000) tick; return {remaining: number, colorState: 'amber'|'red'|'expired'}; clearInterval on unmount; clamp remaining to 0
  - **Verify**: `cd frontend && npm run test -- useCountdown` → ALL 6 tests PASS (GREEN)

- [ ] T050 [P] [US3] Implement frontend/src/components/CountdownTimer.tsx — display remaining as MM:SS (e.g. "00:41"); apply text-amber-500 when colorState='amber', text-red-500 when 'red'; renders nothing (or 'Expired') when colorState='expired'; props: expires_at
  - **Verify**: `cd frontend && npx tsc --noEmit` → 0 type errors

- [ ] T051 [P] [US3] Implement frontend/src/components/ReservationCard.tsx — item name (bold) + display_id (#RES-NNN, right-aligned) + "Countdown" label + CountdownTimer + "1 Unit Held" + "Release" button (loading state, disabled during in-flight); calls onRelease prop on click; hides self when colorState='expired'
  - **Verify**: `cd frontend && npx tsc --noEmit` → 0 type errors

- [ ] T052 [P] [US3] Implement frontend/src/components/ReservationSidebar.tsx — "Your Reservations" heading + list of ReservationCard for active reservations; empty state message when list is empty; accepts {reservations, onRelease} props
  - **Verify**: `cd frontend && npx tsc --noEmit` → 0 type errors

- [ ] T053 [US3] Implement frontend/src/hooks/useSSE.ts — open EventSource to /api/v1/events?session_id=<uuid>; on open → set connected=true; on error → set connected=false (browser auto-reconnects); on 'inventory-updated' → call onInventoryUpdate(event.data); on 'reservation-expired' → call onReservationEvent('expired', event.data); on 'reservation-released' → call onReservationEvent('released', event.data); cleanup on unmount
  - **Verify**: `cd frontend && npx tsc --noEmit` → 0 type errors

- [ ] T054 [US3] Wire SSE into App.tsx — pass useSSE's onInventoryUpdate to useInventory.updateItem (patches item in state); pass onReservationEvent to useReservations (removes reservation from state on expired/released); pass useSSE's connected to StatusIndicator
  - **Verify**: `cd frontend && npm run build` → exits 0; `docker compose up --build` → "Status: ● Live" green; reserving an item in Tab 1 updates Tab 2's available count within 2 s without refresh

- [ ] T055 [US3] Implement backend/internal/application/reservation_service.go — ExpireStale method: run atomic expiry SQL from data-model.md (UPDATE reservations SET status='expired' WHERE active AND expires_at < NOW(), update items reserved_count atomically via CTE); for each expired reservation → BroadcastGlobal(InventoryUpdatedEvent) + SendToSession(ReservationExpiredEvent); retry up to 3× with 1 s → 2 s → 4 s backoff on DB failure; log ERROR with structured fields after 3rd failure
  - **Verify**: `cd backend && go test -v -race ./internal/application/...` → all 4 tests still pass; manually: `docker compose up --build`, reserve an item, wait 61 s → reservation card disappears and available count increments in both browser tabs without refresh

- [ ] T056 [US3] Start expiry job goroutine in backend/cmd/server/main.go — `ticker := time.NewTicker(5 * time.Second)` launched as goroutine after service wiring; honour context cancellation for graceful shutdown; implement backend/internal/api/handlers/events.go for GET /api/v1/events SSE endpoint: set headers (Content-Type: text/event-stream, Cache-Control: no-cache, X-Accel-Buffering: no), register client with broadcaster, stream events, deregister on disconnect; register route in router.go
  - **Verify**: `curl -N -H "X-Session-ID: <uuid>" http://localhost:8080/api/v1/events` → SSE stream opens and stays open; after any reservation/expiry → `data:` lines arrive within 2 s

**Checkpoint**: US3 complete — countdown timers accurate, expiry auto-updates all clients via SSE, no page refresh needed.

---

## Phase 6: User Story 4 — Manual Release (Priority: P2)

**Goal**: Clicking "Release" cancels a reservation immediately and returns stock. Idempotent — double-click safe.

**Independent Test**: Reserve an item, click Release, verify available +1 and card removed. Click Release again (or replay DELETE) — available does NOT change again.

- [ ] T057 [US4] Implement backend/internal/api/handlers/reservations.go — DELETE /api/v1/reservations/:id route: extract UUID path param (422 on malformed), call ReservationService.Release, return 200 with ReleaseResponse {reservation_id, released, already_terminal}; 403 if ErrForbidden; 404 if ErrReservationNotFound (only if reservation belongs to a different session and server cannot confirm — see spec); register route in router.go
  - **Verify**: `cd backend && go build ./... && curl -s -X DELETE http://localhost:8080/api/v1/reservations/<RESERVATION_ID> -H "X-Session-ID: <SESSION_ID>" | jq .` → 200 with {released: true, already_terminal: false}; second call → {released: false, already_terminal: true}; item available count increases by 1 only once

- [ ] T058 [US4] Update frontend/src/hooks/useReservations.ts release action — on api.releaseReservation success: remove reservation from state; show brief "Released" confirmation; on error: surface error message; release button disabled during in-flight request (prevent double-submit)
  - **Verify**: `cd frontend && npm run build` → exits 0; click Release in UI → card disappears immediately; available count increases; clicking Release a second time (if possible) produces no additional stock change

**Checkpoint**: US4 complete — all 4 user stories independently functional and tested.

---

## Phase 7: Polish & Cross-Cutting Concerns

**Purpose**: End-to-end validation, full test suite run, and final integration checks.

- [ ] T059 [P] Run full Go test suite with race detector in backend/
  - **Verify**: `cd backend && go test -race -count=1 -v ./...` → ALL tests pass; `-race` reports 0 data races; `go vet ./...` → 0 issues; output shows TestConcurrentReservationLastUnit, TestConcurrentReservation100vs10, TestIdempotentReserveParallel, TestIdempotentReleaseParallel all PASS

- [ ] T060 [P] Run full React test suite in frontend/
  - **Verify**: `cd frontend && npm run test -- --reporter=verbose` → useCountdown.test.ts ALL 6 assertions PASS; ItemCard.reserve.test.tsx PASSES; ItemCard.error.test.tsx PASSES; 0 failing tests; 0 skipped

- [ ] T061 [P] Validate OpenAPI contract against openapi.yaml
  - **Verify**: `npx @stoplight/spectral-cli@latest lint specs/001-stock-reservation/contracts/openapi.yaml` → 0 errors; all 7 paths (POST /sessions, GET /items, GET+POST /reservations, DELETE /reservations/:id, GET /events, GET /health) documented

- [ ] T062 [P] Add build and runtime artifacts to .gitignore
  - Add entries: `backend/tmp/`, `frontend/dist/`, `frontend/node_modules/`, `.env` (but NOT `.env.example`), `__debug_bin`, `*.test` (Go test binaries)
  - **Verify**: `git status` after `docker compose up --build` → no untracked build artifacts listed; `.env.example` still tracked (`git ls-files .env.example` → shows file)

- [ ] T063 Run docker compose full-stack smoke test following quickstart.md
  - **Verify**: Execute all 12 verification steps from `specs/001-stock-reservation/quickstart.md`; every step produces the expected output described in that document; `docker compose ps` shows all 3 services "healthy"; `curl http://localhost:8080/health` → `{"status":"ok","database":"connected"}`

---

## Dependencies & Execution Order

### Phase Dependencies

```
Phase 1: Setup         → no dependencies
Phase 2: Foundational  → Phase 1 complete (T001–T008)
Phase 3: US1           → Phase 2 complete (T009–T028)
Phase 4: US2           → Phase 3 complete (T029–T038)
Phase 5: US3           → Phase 4 complete (T039–T047)
Phase 6: US4           → Phase 5 complete (T048–T056)
Phase 7: Polish        → Phase 6 complete (T057–T058)
```

### User Story Dependencies

- **US1** (P1): Depends on Phase 2 only. No dependency on other user stories.
- **US2** (P1): Depends on US1 (items list + item_repo needed for stock operations; session established).
- **US3** (P1): Depends on US2 (reservations exist before countdown/expiry needed).
- **US4** (P2): Depends on US3 (Release service reuses SSE broadcaster wired in US3; idempotency test uses Release).

### Within Each Phase (task-level)

```
T009–T013 [P]  → T014 → T015, T016 [P] → T017 → T018–T024 [P] → T025 → T026–T028 [P]
T029–T030 [P]  → T031–T033 → T034–T037 [P] → T038  (US1)
T039–T042 [P]  → T043 → T044 → T045–T047 [P]        (US2)
T048 → T049 → T050–T053 [P] → T054 → T055 → T056    (US3)
T057 → T058                                           (US4)
T059–T063 [P]                                         (Polish)
```

### Parallel Opportunities (key examples)

**Phase 2 — Foundational**:
```
# Can run simultaneously (different files, no cross-deps):
T010: domain/errors.go
T011: domain/item.go
T012: domain/session.go
T013: domain/reservation.go

T015: session_repo.go
T016: idempotency_repo.go

T018: middleware/logging.go
T019: middleware/session_auth.go
T020: middleware/rate_limit.go
T021: handlers/health.go
T022: application/session_service.go
T023: handlers/sessions.go
T024: middleware/cors.go
T026: frontend types
T027: frontend api.ts
```

**Phase 4 — US2 tests** (write all 4 RED tests in parallel before T043):
```
T039: TestConcurrentReservationLastUnit
T040: TestConcurrentReservation100vs10
T041: TestIdempotentReserveParallel
T042: TestIdempotentReleaseParallel
```

---

## Implementation Strategy

### MVP First (US1 Only)

1. Complete Phase 1: Setup
2. Complete Phase 2: Foundational
3. Complete Phase 3: US1 (T029–T038)
4. **STOP and VALIDATE**: http://localhost:3000 shows 6 items, session assigned
5. Optional deploy/demo

### Full Incremental Delivery

1. Setup + Foundational → foundation ready (`go build` + `tsc --noEmit` pass)
2. US1 → inventory dashboard live → **demo: items + session**
3. US2 → reserve works → **demo: reserve + conflict toast**
4. US3 → countdown + SSE → **demo: live updates, 60-second expiry**
5. US4 → release → **demo: full reserve/release flow**
6. Polish → all tests green, docker smoke test complete

---

## Notes

- `[P]` = different files, no incomplete task dependencies — safe to run in parallel
- `[US#]` = task belongs to a specific user story (traceability)
- Tests marked (RED) MUST fail before their implementation task — this is TDD enforcement
- Every `Verify` step MUST be executed and pass before marking the task `[x]`
- Commit after each task using the task ID as the commit title (per milestone rule #5)
- `go test -race` is mandatory on all Go tests — never skip the `-race` flag
