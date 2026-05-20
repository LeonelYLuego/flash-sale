CREATE TABLE sessions (
    id         UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    created_at TIMESTAMPTZ NOT NULL    DEFAULT NOW()
);

CREATE TABLE items (
    id             UUID    PRIMARY KEY DEFAULT gen_random_uuid(),
    name           TEXT    NOT NULL,
    total_stock    INTEGER NOT NULL CHECK (total_stock >= 0),
    reserved_count INTEGER NOT NULL DEFAULT 0
                           CHECK (reserved_count >= 0),
    CONSTRAINT reserved_within_total CHECK (reserved_count <= total_stock)
);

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

CREATE UNIQUE INDEX idx_reservations_one_active_per_session_item
    ON reservations (item_id, session_id)
    WHERE status = 'active';

CREATE INDEX idx_reservations_status_expires
    ON reservations (status, expires_at)
    WHERE status = 'active';

CREATE TABLE idempotency_records (
    idempotency_key TEXT        PRIMARY KEY,
    payload_hash    TEXT        NOT NULL,
    reservation_id  UUID        REFERENCES reservations(id),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    expires_at      TIMESTAMPTZ NOT NULL DEFAULT NOW() + INTERVAL '7 days'
);

CREATE INDEX idx_idempotency_expires ON idempotency_records (expires_at);

INSERT INTO items (name, total_stock, reserved_count) VALUES ('Vintage Camera',   20, 0);
INSERT INTO items (name, total_stock, reserved_count) VALUES ('Mechanical Watch', 10, 0);
INSERT INTO items (name, total_stock, reserved_count) VALUES ('Acoustic Guitar',  16, 0);
INSERT INTO items (name, total_stock, reserved_count) VALUES ('Smart Flask',      20, 0);
INSERT INTO items (name, total_stock, reserved_count) VALUES ('Running Shoes',     0, 0);
INSERT INTO items (name, total_stock, reserved_count) VALUES ('Gaming Mouse',     15, 0);
