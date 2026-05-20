package application

import (
	"context"
	"crypto/sha256"
	"fmt"
	"log/slog"
	"time"

	"github.com/flash-sale/backend/internal/domain"
	"github.com/flash-sale/backend/internal/infrastructure/sse"
)

type ReservationService struct {
	repo        domain.ReservationRepository
	broadcaster *sse.Broadcaster
}

func NewReservationService(repo domain.ReservationRepository, broadcaster *sse.Broadcaster) *ReservationService {
	return &ReservationService{repo: repo, broadcaster: broadcaster}
}

func (s *ReservationService) Reserve(ctx context.Context, sessionID, itemID, idempotencyKey string) (*domain.Reservation, error) {
	payloadHash := fmt.Sprintf("%x", sha256.Sum256([]byte(itemID+":1")))

	res, err := s.repo.AtomicReserve(ctx, sessionID, itemID, idempotencyKey, payloadHash)
	if err != nil {
		return nil, err
	}

	s.broadcaster.BroadcastGlobal(sse.Event{
		Type:    sse.EventInventoryUpdated,
		Payload: fmt.Sprintf(`{"item_id":%q,"available":%d}`, res.ItemID, -1),
	})

	return res, nil
}

func (s *ReservationService) Release(ctx context.Context, id, sessionID string) (released bool, alreadyTerminal bool, err error) {
	released, err = s.repo.Release(ctx, id, sessionID)
	if err != nil {
		return false, false, err
	}

	if released {
		s.broadcaster.BroadcastGlobal(sse.Event{
			Type:    sse.EventInventoryUpdated,
			Payload: fmt.Sprintf(`{"item_id":"","reservation_id":%q}`, id),
		})
		s.broadcaster.SendToSession(sessionID, sse.Event{
			Type:    sse.EventReservationReleased,
			Payload: fmt.Sprintf(`{"reservation_id":%q}`, id),
		})
	}

	return released, !released, nil
}

func (s *ReservationService) ListBySession(ctx context.Context, sessionID string) ([]*domain.Reservation, error) {
	return s.repo.ListActiveBySession(ctx, sessionID)
}

func (s *ReservationService) ValidateSession(ctx context.Context, id string) error {
	return nil // delegated to SessionService; here for interface compat
}

func (s *ReservationService) ExpireStale(ctx context.Context) error {
	var lastErr error
	for attempt := 0; attempt < 3; attempt++ {
		if attempt > 0 {
			time.Sleep(time.Duration(1<<attempt) * time.Second)
		}

		expired, err := s.repo.ExpireStale(ctx)
		if err != nil {
			lastErr = err
			slog.Error("expire stale attempt failed", "attempt", attempt+1, "error", err)
			continue
		}

		for _, e := range expired {
			s.broadcaster.BroadcastGlobal(sse.Event{
				Type:    sse.EventInventoryUpdated,
				Payload: fmt.Sprintf(`{"item_id":%q}`, e.ItemID),
			})
			s.broadcaster.SendToSession(e.SessionID, sse.Event{
				Type:    sse.EventReservationExpired,
				Payload: fmt.Sprintf(`{"reservation_id":%q,"item_id":%q}`, e.ID, e.ItemID),
			})
		}
		return nil
	}
	return lastErr
}
