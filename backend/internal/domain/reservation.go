package domain

import (
	"context"
	"time"
)

type Status string

const (
	StatusActive   Status = "active"
	StatusReleased Status = "released"
	StatusExpired  Status = "expired"
)

type Reservation struct {
	ID        string
	DisplayID string
	ItemID    string
	ItemName  string
	SessionID string
	Quantity  int
	Status    Status
	CreatedAt time.Time
	ExpiresAt time.Time
}

type ExpiredReservation struct {
	ID        string
	ItemID    string
	SessionID string
}

type ReservationRepository interface {
	AtomicReserve(ctx context.Context, sessionID, itemID, idempotencyKey, payloadHash string) (*Reservation, error)
	Release(ctx context.Context, id, sessionID string) (released bool, err error)
	ListActiveBySession(ctx context.Context, sessionID string) ([]*Reservation, error)
	ExpireStale(ctx context.Context) ([]*ExpiredReservation, error)
}
