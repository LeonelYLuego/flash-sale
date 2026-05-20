package postgres

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/flash-sale/backend/internal/domain"
	"github.com/flash-sale/backend/internal/infrastructure/sse"
)

type ReservationRepo struct {
	pool        *pgxpool.Pool
	broadcaster *sse.Broadcaster
}

func NewReservationRepo(pool *pgxpool.Pool, broadcaster *sse.Broadcaster) *ReservationRepo {
	return &ReservationRepo{pool: pool, broadcaster: broadcaster}
}

func (r *ReservationRepo) AtomicReserve(ctx context.Context, sessionID, itemID, idempotencyKey, payloadHash string) (*domain.Reservation, error) {
	ctx, cancel := WithTimeout(ctx)
	defer cancel()

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	// Step 1: idempotency check
	var existingHash string
	var existingReservationID *string
	err = tx.QueryRow(ctx,
		`INSERT INTO idempotency_records (idempotency_key, payload_hash)
		 VALUES ($1, $2)
		 ON CONFLICT (idempotency_key) DO NOTHING
		 RETURNING NULL`,
		idempotencyKey, payloadHash,
	).Scan(new(any))

	if errors.Is(err, pgx.ErrNoRows) {
		// Key already existed — check hash
		err2 := tx.QueryRow(ctx,
			`SELECT payload_hash, reservation_id FROM idempotency_records WHERE idempotency_key = $1`,
			idempotencyKey,
		).Scan(&existingHash, &existingReservationID)
		if err2 != nil {
			return nil, fmt.Errorf("fetch idempotency record: %w", err2)
		}

		expectedHash := fmt.Sprintf("%x", sha256.Sum256([]byte(itemID+":1")))
		if existingHash != expectedHash {
			return nil, domain.ErrIdempotencyKeyConflict
		}

		if existingReservationID != nil {
			res, err3 := r.getReservationByID(ctx, tx, *existingReservationID)
			if err3 == nil {
				_ = tx.Commit(ctx)
				return res, nil
			}
		}
		return nil, domain.ErrIdempotencyKeyConflict
	}
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		// Inserted successfully (no error is success for INSERT ON CONFLICT DO NOTHING)
	}

	// Step 2: atomic stock decrement
	var updatedItem struct{ id, name string; total, reserved int }
	err = tx.QueryRow(ctx,
		`UPDATE items SET reserved_count = reserved_count + 1
		 WHERE id = $1 AND (reserved_count + 1) <= total_stock
		 RETURNING id, name, total_stock, reserved_count`,
		itemID,
	).Scan(&updatedItem.id, &updatedItem.name, &updatedItem.total, &updatedItem.reserved)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrInsufficientStock
	}
	if err != nil {
		return nil, fmt.Errorf("increment stock: %w", err)
	}

	// Step 3: create reservation
	var res domain.Reservation
	err = tx.QueryRow(ctx,
		`INSERT INTO reservations (item_id, session_id, quantity)
		 VALUES ($1, $2, 1)
		 RETURNING id, item_id, session_id, quantity, status, created_at, expires_at`,
		itemID, sessionID,
	).Scan(&res.ID, &res.ItemID, &res.SessionID, &res.Quantity, &res.Status, &res.CreatedAt, &res.ExpiresAt)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, domain.ErrDuplicateActiveReservation
		}
		return nil, fmt.Errorf("insert reservation: %w", err)
	}
	res.ItemName = updatedItem.name
	res.DisplayID = "#RES-" + res.ID[:8]

	// Step 4: link idempotency record
	_, err = tx.Exec(ctx,
		`UPDATE idempotency_records SET reservation_id = $1 WHERE idempotency_key = $2`,
		res.ID, idempotencyKey,
	)
	if err != nil {
		return nil, fmt.Errorf("link idempotency: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit: %w", err)
	}

	return &res, nil
}

func (r *ReservationRepo) getReservationByID(ctx context.Context, tx pgx.Tx, id string) (*domain.Reservation, error) {
	var res domain.Reservation
	err := tx.QueryRow(ctx,
		`SELECT r.id, r.item_id, i.name, r.session_id, r.quantity, r.status, r.created_at, r.expires_at
		 FROM reservations r JOIN items i ON i.id = r.item_id WHERE r.id = $1`,
		id,
	).Scan(&res.ID, &res.ItemID, &res.ItemName, &res.SessionID, &res.Quantity, &res.Status, &res.CreatedAt, &res.ExpiresAt)
	if err != nil {
		return nil, err
	}
	res.DisplayID = "#RES-" + res.ID[:8]
	return &res, nil
}

func (r *ReservationRepo) Release(ctx context.Context, id, sessionID string) (bool, error) {
	ctx, cancel := WithTimeout(ctx)
	defer cancel()

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return false, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	// Check if reservation exists and belongs to session
	var ownerSessionID string
	var currentStatus domain.Status
	err = tx.QueryRow(ctx,
		`SELECT session_id, status FROM reservations WHERE id = $1`,
		id,
	).Scan(&ownerSessionID, &currentStatus)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, domain.ErrReservationNotFound
	}
	if err != nil {
		return false, fmt.Errorf("get reservation: %w", err)
	}
	if ownerSessionID != sessionID {
		return false, domain.ErrForbidden
	}
	if currentStatus != domain.StatusActive {
		_ = tx.Commit(ctx)
		return false, nil
	}

	// Idempotent release
	var itemID string
	err = tx.QueryRow(ctx,
		`UPDATE reservations SET status = 'released'
		 WHERE id = $1 AND session_id = $2 AND status = 'active'
		 RETURNING item_id`,
		id, sessionID,
	).Scan(&itemID)
	if errors.Is(err, pgx.ErrNoRows) {
		_ = tx.Commit(ctx)
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("release reservation: %w", err)
	}

	_, err = tx.Exec(ctx,
		`UPDATE items SET reserved_count = GREATEST(0, reserved_count - 1) WHERE id = $1`,
		itemID,
	)
	if err != nil {
		return false, fmt.Errorf("decrement stock: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return false, fmt.Errorf("commit: %w", err)
	}

	return true, nil
}

func (r *ReservationRepo) ListActiveBySession(ctx context.Context, sessionID string) ([]*domain.Reservation, error) {
	ctx, cancel := WithTimeout(ctx)
	defer cancel()

	rows, err := r.pool.Query(ctx,
		`SELECT r.id, r.item_id, i.name, r.session_id, r.quantity, r.status, r.created_at, r.expires_at
		 FROM reservations r
		 JOIN items i ON i.id = r.item_id
		 WHERE r.session_id = $1 AND r.status = 'active'
		 ORDER BY r.created_at`,
		sessionID,
	)
	if err != nil {
		return nil, fmt.Errorf("list reservations: %w", err)
	}
	defer rows.Close()

	var result []*domain.Reservation
	for rows.Next() {
		var res domain.Reservation
		if err := rows.Scan(&res.ID, &res.ItemID, &res.ItemName, &res.SessionID, &res.Quantity, &res.Status, &res.CreatedAt, &res.ExpiresAt); err != nil {
			return nil, fmt.Errorf("scan reservation: %w", err)
		}
		res.DisplayID = "#RES-" + res.ID[:8]
		result = append(result, &res)
	}
	return result, rows.Err()
}

func (r *ReservationRepo) ExpireStale(ctx context.Context) ([]*domain.ExpiredReservation, error) {
	ctx, cancel := WithTimeout(ctx)
	defer cancel()

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	rows, err := tx.Query(ctx, `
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
		RETURNING (SELECT id FROM expired WHERE expired.item_id = items.id LIMIT 1),
		          items.id,
		          (SELECT session_id FROM expired WHERE expired.item_id = items.id LIMIT 1)
	`)
	if err != nil {
		return nil, fmt.Errorf("expire stale: %w", err)
	}
	defer rows.Close()

	var expired []*domain.ExpiredReservation
	for rows.Next() {
		var e domain.ExpiredReservation
		if err := rows.Scan(&e.ID, &e.ItemID, &e.SessionID); err != nil {
			continue
		}
		expired = append(expired, &e)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit: %w", err)
	}

	return expired, nil
}
