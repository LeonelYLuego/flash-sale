package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/flash-sale/backend/internal/domain"
)

type ItemRepo struct {
	pool *pgxpool.Pool
}

func NewItemRepo(pool *pgxpool.Pool) *ItemRepo {
	return &ItemRepo{pool: pool}
}

func (r *ItemRepo) ListAll(ctx context.Context) ([]*domain.Item, error) {
	ctx, cancel := WithTimeout(ctx)
	defer cancel()

	rows, err := r.pool.Query(ctx,
		`SELECT id, name, total_stock, reserved_count FROM items ORDER BY name`,
	)
	if err != nil {
		return nil, fmt.Errorf("list items: %w", err)
	}
	defer rows.Close()

	var items []*domain.Item
	for rows.Next() {
		var item domain.Item
		if err := rows.Scan(&item.ID, &item.Name, &item.TotalStock, &item.ReservedCount); err != nil {
			return nil, fmt.Errorf("scan item: %w", err)
		}
		items = append(items, &item)
	}
	return items, rows.Err()
}

func (r *ItemRepo) GetByID(ctx context.Context, id string) (*domain.Item, error) {
	ctx, cancel := WithTimeout(ctx)
	defer cancel()

	var item domain.Item
	err := r.pool.QueryRow(ctx,
		`SELECT id, name, total_stock, reserved_count FROM items WHERE id = $1`,
		id,
	).Scan(&item.ID, &item.Name, &item.TotalStock, &item.ReservedCount)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, fmt.Errorf("item not found")
	}
	if err != nil {
		return nil, fmt.Errorf("get item: %w", err)
	}
	return &item, nil
}

func (r *ItemRepo) IncrementReserved(ctx context.Context, id string) (*domain.Item, error) {
	ctx, cancel := WithTimeout(ctx)
	defer cancel()

	var item domain.Item
	err := r.pool.QueryRow(ctx,
		`UPDATE items SET reserved_count = reserved_count + 1
		 WHERE id = $1 AND (reserved_count + 1) <= total_stock
		 RETURNING id, name, total_stock, reserved_count`,
		id,
	).Scan(&item.ID, &item.Name, &item.TotalStock, &item.ReservedCount)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrInsufficientStock
	}
	if err != nil {
		return nil, fmt.Errorf("increment reserved: %w", err)
	}
	return &item, nil
}

func (r *ItemRepo) DecrementReserved(ctx context.Context, id string) (*domain.Item, error) {
	ctx, cancel := WithTimeout(ctx)
	defer cancel()

	var item domain.Item
	err := r.pool.QueryRow(ctx,
		`UPDATE items SET reserved_count = GREATEST(0, reserved_count - 1)
		 WHERE id = $1
		 RETURNING id, name, total_stock, reserved_count`,
		id,
	).Scan(&item.ID, &item.Name, &item.TotalStock, &item.ReservedCount)
	if err != nil {
		return nil, fmt.Errorf("decrement reserved: %w", err)
	}
	return &item, nil
}
