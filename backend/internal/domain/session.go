package domain

import (
	"context"
	"time"
)

type Session struct {
	ID        string
	CreatedAt time.Time
}

type SessionRepository interface {
	Create(ctx context.Context) (*Session, error)
	GetByID(ctx context.Context, id string) (*Session, error)
}
