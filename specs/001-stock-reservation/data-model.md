# Data Model: Stock Reservation System

**Feature**: 001-stock-reservation
**Database**: PostgreSQL 17
**Date**: 2026-05-19

---

## Entity Relationship Overview

```
sessions ──< reservations >── items
                  │
          idempotency_records
```

- One **Session** may have many **Reservations** (at most one active per item).
- One **Item** may have many **Reservations** (across sessions).
- One **IdempotencyRecord** is linked to at most one **Reservation**.

---

## Schema Definition

### Table: `sessions`

Stores server-issued anonymous sessions. A session is created once per client and
persisted indefinitely (v1; cleanup is out of scope).

```sql
CREATE TABLE sessions (
    id         UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    created_at TIMESTAMPTZ NOT NULL    DEFAULT NOW()
);
```

| Column      | Type        | Constraints         | Notes                       |
|-------------|-------------|---------------------|-----------------------------|
| id          | UUID        | PK, NOT NULL        | Server-generated, returned to client |
| created_at  | TIMESTAMPTZ | NOT NULL, DEFAULT NOW | Session creation time      |

**Indexes**:
- PRIMARY KEY on `id` (implicit B-tree)

---

### Table: `items`

Inventory items. Pre-loaded via seed data; creation/management is out of scope.

```sql
CREATE TABLE items (
    id             UUID    PRIMARY KEY DEFAULT gen_random_uuid(),
    name           TEXT    NOT NULL,
    total_stock    INTEGER NOT NULL CHECK (total_stock >= 0),
    reserved_count INTEGER NOT NULL DEFAULT 0
                           CHECK (reserved_count >= 0),
    CONSTRAINT reserved_within_total CHECK (reserved_count <= total_stock)
);
```

| Column         | Type    | Constraints                      | Notes                              |
|----------------|---------|----------------------------------|------------------------------------|
| id             | UUID    | PK, NOT NULL                     | Server-generated                   |
| name           | TEXT    | NOT NULL                         | Display name (e.g. "Vintage Camera") |
| total_stock    | INTEGER | NOT NULL, ≥ 0                    | Immutable after seeding in v1      |
| reserved_count | INTEGER | NOT NULL, ≥ 0, ≤ total_stock     | Atomically incremented/decremented |

**Derived field** (not stored): `available = total_stock − reserved_count`

**Indexes**:
- PRIMARY KEY on `id` (implicit B-tree)
- No additional indexes needed; table is small and fully scanned on list queries

---

### Table: `reservations`

Holds one unit of an item for a session for up to 60 seconds.

```sql
CREATE TABLE reservations (
    id         UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    item_id    UUID        NOT NULL REFERENCES items(id),
    session_id UUID        NOT NULL REFERENCES sessions(id),
    quantity   INTEGER     NOT NULL DEFAULT 1
                           CHECK (quantity = 1),
    status     TEXT        NOT NULL DEFAULT 'active'
                           CHECK (status IN ('active', 'released', 'expired')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    expires_at TIMESTAMPTZ NOT NULL DEFAULT NOW() + INTERVAL '60 seconds'
);

-- Enforce at most one active reservation per (session, item) pair at the DB level
CREATE UNIQUE INDEX idx_reservations_one_active_per_session_item
    ON reservations (item_id, session_id)
    WHERE status = 'active';
```

| Column     | Type        | Constraints                          | Notes                                 |
|------------|-------------|--------------------------------------|---------------------------------------|
| id         | UUID        | PK, NOT NULL                         | Displayed as `#RES-<first8chars>`     |
| item_id    | UUID        | NOT NULL, FK → items(id)             |                                       |
| session_id | UUID        | NOT NULL, FK → sessions(id)          | Owner session                         |
| quantity   | INTEGER     | NOT NULL, = 1                        | Always 1 in v1                        |
| status     | TEXT        | NOT NULL, IN (active/released/expired) | State machine (see below)           |
| created_at | TIMESTAMPTZ | NOT NULL, DEFAULT NOW                |                                       |
| expires_at | TIMESTAMPTZ | NOT NULL, DEFAULT NOW + 60 s         | Returned in responses for client TTL |

**State Machine**:
```
created → active
active  → released  (manual DELETE /reservations/:id)
active  → expired   (background TTL job, expires_at < NOW())
```
`released` and `expired` are terminal states — no transitions out.

**Indexes**:
- PRIMARY KEY on `id`
- `idx_reservations_one_active_per_session_item` — partial unique (enforces business rule)
- `CREATE INDEX idx_reservations_status_expires ON reservations (status, expires_at)
    WHERE status = 'active';` — speeds up the TTL expiry job's scan

---

### Table: `idempotency_records`

Prevents duplicate reservation creation from repeated requests with the same key.

```sql
CREATE TABLE idempotency_records (
    idempotency_key TEXT        PRIMARY KEY,
    payload_hash    TEXT        NOT NULL,
    reservation_id  UUID        REFERENCES reservations(id),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    expires_at      TIMESTAMPTZ NOT NULL DEFAULT NOW() + INTERVAL '7 days'
);

CREATE INDEX idx_idempotency_expires ON idempotency_records (expires_at);
```

| Column          | Type        | Constraints            | Notes                                  |
|-----------------|-------------|------------------------|----------------------------------------|
| idempotency_key | TEXT        | PK, NOT NULL           | From `Idempotency-Key` request header  |
| payload_hash    | TEXT        | NOT NULL               | SHA-256 of `{item_id}:{quantity}`      |
| reservation_id  | UUID        | FK → reservations(id)  | Null if reservation failed             |
| created_at      | TIMESTAMPTZ | NOT NULL, DEFAULT NOW  |                                        |
| expires_at      | TIMESTAMPTZ | NOT NULL, DEFAULT NOW + 7d | Garbage collected after 7 days     |

**Lookup logic**:
1. `SELECT` by `idempotency_key`
2. If found AND `payload_hash` matches → return linked reservation (idempotent replay)
3. If found AND `payload_hash` differs → 409 Conflict (key collision)
4. If not found → proceed with new reservation, insert record

---

## Atomic Operations

### Reserve (POST /reservations)

Executed in a single database transaction:

```sql
BEGIN;

-- Step 1: Idempotency check (INSERT ... ON CONFLICT)
INSERT INTO idempotency_records (idempotency_key, payload_hash)
VALUES ($key, $hash)
ON CONFLICT (idempotency_key) DO NOTHING;
-- If 0 rows inserted → key exists → check payload_hash (application logic)

-- Step 2: Atomic stock decrement (fails silently if stock exhausted)
UPDATE items
SET reserved_count = reserved_count + 1
WHERE id = $item_id
  AND (reserved_count + 1) <= total_stock
RETURNING id, total_stock, reserved_count;
-- If 0 rows returned → 409 Conflict (insufficient stock)

-- Step 3: Create reservation
INSERT INTO reservations (item_id, session_id, quantity, expires_at)
VALUES ($item_id, $session_id, 1, NOW() + INTERVAL '60 seconds')
RETURNING *;

-- Step 4: Link idempotency record to reservation
UPDATE idempotency_records
SET reservation_id = $reservation_id
WHERE idempotency_key = $key;

COMMIT;
```

### Release (DELETE /reservations/:id)

Executed in a single database transaction:

```sql
BEGIN;

-- Idempotent: only act if still active; no-op if already released/expired
UPDATE reservations
SET status = 'released'
WHERE id = $id
  AND session_id = $session_id  -- cross-session protection
  AND status = 'active'
RETURNING item_id;

-- If rows returned: decrement stock
UPDATE items
SET reserved_count = GREATEST(0, reserved_count - 1)
WHERE id = $item_id;

COMMIT;
-- If 0 rows from UPDATE reservations: return 200/204 (idempotent no-op)
-- If session_id mismatch: return 403 (checked at application layer before query)
```

### TTL Expiry (background job)

```sql
BEGIN;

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
RETURNING items.id, items.reserved_count, sub.cnt;

COMMIT;
-- Application: broadcast SSE events for each expired reservation
```

---

## Seed Data (`db/init.sql`)

Six items matching the visual reference:

```sql
INSERT INTO items (name, total_stock, reserved_count) VALUES
    ('Vintage Camera',   20, 0),
    ('Mechanical Watch', 10, 0),
    ('Acoustic Guitar',  16, 0),
    ('Smart Flask',      20, 0),
    ('Running Shoes',    12, 0),
    ('Gaming Mouse',     15, 0);
```

---

## Configuration

All connection parameters via environment variables:

| Variable     | Default               | Notes                       |
|--------------|-----------------------|-----------------------------|
| DB_HOST      | localhost             |                             |
| DB_PORT      | 5432                  |                             |
| DB_NAME      | atomic_inventory      |                             |
| DB_USER      | atomic_user           |                             |
| DB_PASSWORD  | (required)            | Never hardcoded             |
| DB_POOL_MIN  | 5                     | pgxpool minimum connections |
| DB_POOL_MAX  | 25                    | pgxpool maximum connections |

Query timeout: 5 seconds, enforced via `context.WithTimeout` on every DB call.
