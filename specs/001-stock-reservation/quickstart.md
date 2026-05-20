# Quickstart: Stock Reservation System

**Target**: Verify the system runs end-to-end and all acceptance scenarios pass.

---

## Prerequisites

- Docker Desktop (or Docker Engine + Docker Compose v2)
- `curl` or any HTTP client (optional — UI covers all flows)

---

## Start the System

```bash
# Clone and enter the repo
cd flash-sale

# Copy environment config
cp .env.example .env

# Build and start all services (first run also seeds the database)
docker compose up --build
```

Services start in order: `db` → `backend` → `frontend`.

| Service  | URL                          |
|----------|------------------------------|
| Frontend | http://localhost:3000        |
| Backend  | http://localhost:8080        |
| Health   | http://localhost:8080/health |

---

## Verification Checklist

### 1. Inventory Dashboard Loads

- Open http://localhost:3000 in a browser.
- **Expected**: 6 item cards appear in a 3-column grid (Vintage Camera, Mechanical Watch,
  Acoustic Guitar, Smart Flask, Running Shoes, Gaming Mouse).
- **Expected**: Header shows "Status: ● Live" with a green dot.
- **Expected**: Each card shows "Total Stock Meter" progress bar and "Reserve Item" button.
- **Expected**: Running Shoes shows "Out of Stock" (disabled button).

### 2. Session Assignment

- Open browser DevTools → Application → Local Storage → http://localhost:3000.
- **Expected**: Key `session_id` is present with a UUID value.
- Refresh the page.
- **Expected**: Same UUID persists; no new session is created.

### 3. Reserve an Item

- Click "Reserve Item" on Vintage Camera.
- **Expected**: Available count decreases by 1.
- **Expected**: "Your Reservations" sidebar shows a "Watch" card (or "Vintage Camera")
  with `#RES-NNN`, a countdown starting at `00:60`, and "1 Unit Held".
- **Expected**: Countdown immediately begins ticking down.

### 4. Countdown Color

- Reserve any item and watch the countdown.
- **Expected**: Timer displays in amber/orange while > 10 seconds remain.
- **Expected**: Timer turns red when ≤ 10 seconds remain.

### 5. Automatic Expiry

- Reserve an item and wait 60 seconds without releasing.
- **Expected**: Reservation card disappears from the sidebar automatically.
- **Expected**: Available count for that item increases by 1 — no page refresh needed.

### 6. Manual Release

- Reserve an item, then click "Release."
- **Expected**: Reservation card disappears immediately.
- **Expected**: Available count increases by 1.

### 7. Idempotency — Reserve

```bash
# Get your session_id from localStorage
SESSION_ID=<your-session-id>
KEY=$(uuidgen)  # same key used twice
ITEM_ID=<any item UUID from GET /api/v1/items>

curl -s -X POST http://localhost:8080/api/v1/reservations \
  -H "Content-Type: application/json" \
  -H "X-Session-ID: $SESSION_ID" \
  -H "Idempotency-Key: $KEY" \
  -d "{\"item_id\": \"$ITEM_ID\"}"

# Second call — same key, same payload
curl -s -X POST http://localhost:8080/api/v1/reservations \
  -H "Content-Type: application/json" \
  -H "X-Session-ID: $SESSION_ID" \
  -H "Idempotency-Key: $KEY" \
  -d "{\"item_id\": \"$ITEM_ID\"}"
```

**Expected**: Both calls return the same `reservation.id`. Stock decremented exactly once.

### 8. Idempotency — Release

```bash
RESERVATION_ID=<id from above>

# Release twice
curl -s -X DELETE http://localhost:8080/api/v1/reservations/$RESERVATION_ID \
  -H "X-Session-ID: $SESSION_ID"

curl -s -X DELETE http://localhost:8080/api/v1/reservations/$RESERVATION_ID \
  -H "X-Session-ID: $SESSION_ID"
```

**Expected**: Both calls return 200. Stock incremented exactly once (check item available
count before and after).

### 9. Conflict Handling

- Open http://localhost:3000 in two separate private/incognito windows (different sessions).
- Both windows should show the same item with 1 unit available.
- Reserve it from both windows simultaneously.
- **Expected**: One succeeds; the other shows the red "Item Taken" toast.

### 10. Real-Time Sync

- Open http://localhost:3000 in two browser tabs (same session via localStorage).
- Reserve an item in Tab 1.
- **Expected**: Tab 2's available count updates within 2 seconds without refreshing.

### 11. Rate Limiting

```bash
# Send 11 requests rapidly for the same session
for i in $(seq 1 11); do
  curl -s -o /dev/null -w "%{http_code}\n" \
    -X POST http://localhost:8080/api/v1/reservations \
    -H "X-Session-ID: $SESSION_ID" \
    -H "Idempotency-Key: $(uuidgen)" \
    -H "Content-Type: application/json" \
    -d "{\"item_id\": \"$ITEM_ID\"}"
done
```

**Expected**: First 10 return 201 or 409 (business rule). 11th returns 429.

### 12. Health Check

```bash
curl http://localhost:8080/health
```

**Expected**:
```json
{ "status": "ok", "database": "connected" }
```

---

## Run Tests

### Backend (Go)

```bash
cd backend
go test ./... -v -race
```

Key tests to verify:
- `TestConcurrentReservationLastUnit` — 50 goroutines, 1 remaining unit
- `TestConcurrentReservation100vs10` — 100 goroutines, 10 units available
- `TestIdempotentReserveParallel` — same key sent twice in parallel
- `TestIdempotentReleaseParallel` — release called twice in parallel

### Frontend (React)

```bash
cd frontend
npm run test
```

Key tests:
- `useCountdown` unit tests — timer accuracy, color threshold transitions
- `ItemCard` component test — happy path reserve flow
- `ItemCard` component test — error state (insufficient stock)

---

## Tear Down

```bash
docker compose down -v   # -v removes the database volume (resets seed data on next start)
```
