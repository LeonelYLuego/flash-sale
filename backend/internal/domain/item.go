package domain

import (
	"context"
	"time"
)

type Item struct {
	ID            string
	Name          string
	TotalStock    int
	ReservedCount int
	CreatedAt     time.Time
}

func (i *Item) Available() int {
	return i.TotalStock - i.ReservedCount
}

type ItemRepository interface {
	ListAll(ctx context.Context) ([]*Item, error)
	GetByID(ctx context.Context, id string) (*Item, error)
	IncrementReserved(ctx context.Context, id string) (*Item, error)
	DecrementReserved(ctx context.Context, id string) (*Item, error)
}
