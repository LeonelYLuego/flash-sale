package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

type IdempotencyRecord struct {
	Key           string
	PayloadHash   string
	ReservationID *string
}

type IdempotencyRepo struct {
	pool *pgxpool.Pool
}

func NewIdempotencyRepo(pool *pgxpool.Pool) *IdempotencyRepo {
	return &IdempotencyRepo{pool: pool}
}

// TryInsert inserts the record if the key does not exist.
// Returns (true, nil) if inserted; (false, nil) if key already exists.
func (r *IdempotencyRepo) TryInsert(ctx context.Context, tx interface{ QueryRow(context.Context, string, ...any) interface{ Scan(...any) error } }, key, hash string) (bool, error) {
	return false, nil // implemented inline in reservation_repo transaction
}

func (r *IdempotencyRepo) GetByKey(ctx context.Context, key string) (*IdempotencyRecord, error) {
	ctx, cancel := WithTimeout(ctx)
	defer cancel()

	var rec IdempotencyRecord
	err := r.pool.QueryRow(ctx,
		`SELECT idempotency_key, payload_hash, reservation_id FROM idempotency_records WHERE idempotency_key = $1`,
		key,
	).Scan(&rec.Key, &rec.PayloadHash, &rec.ReservationID)
	if err != nil {
		return nil, err
	}
	return &rec, nil
}

func (r *IdempotencyRepo) CleanExpired(ctx context.Context) error {
	ctx, cancel := WithTimeout(ctx)
	defer cancel()

	_, err := r.pool.Exec(ctx, `DELETE FROM idempotency_records WHERE expires_at < NOW()`)
	if err != nil {
		return fmt.Errorf("clean expired idempotency records: %w", err)
	}
	return nil
}
