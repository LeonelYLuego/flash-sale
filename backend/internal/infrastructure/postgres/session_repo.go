package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/flash-sale/backend/internal/domain"
)

type SessionRepo struct {
	pool *pgxpool.Pool
}

func NewSessionRepo(pool *pgxpool.Pool) *SessionRepo {
	return &SessionRepo{pool: pool}
}

func (r *SessionRepo) Create(ctx context.Context) (*domain.Session, error) {
	ctx, cancel := WithTimeout(ctx)
	defer cancel()

	var s domain.Session
	err := r.pool.QueryRow(ctx,
		`INSERT INTO sessions DEFAULT VALUES RETURNING id, created_at`,
	).Scan(&s.ID, &s.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("create session: %w", err)
	}
	return &s, nil
}

func (r *SessionRepo) GetByID(ctx context.Context, id string) (*domain.Session, error) {
	ctx, cancel := WithTimeout(ctx)
	defer cancel()

	var s domain.Session
	err := r.pool.QueryRow(ctx,
		`SELECT id, created_at FROM sessions WHERE id = $1`,
		id,
	).Scan(&s.ID, &s.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrSessionNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get session: %w", err)
	}
	return &s, nil
}
