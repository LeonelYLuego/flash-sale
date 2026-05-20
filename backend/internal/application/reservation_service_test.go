package application_test

import (
	"context"
	"fmt"
	"sync"
	"testing"

	"github.com/flash-sale/backend/internal/application"
	"github.com/flash-sale/backend/internal/domain"
	"github.com/flash-sale/backend/internal/infrastructure/sse"
)

// --- In-memory fake repository for tests ---

type fakeItem struct {
	id            string
	name          string
	totalStock    int
	reservedCount int
}

type fakeReservationRepo struct {
	mu           sync.Mutex
	item         *fakeItem
	reservations map[string]*domain.Reservation
	idempotency  map[string]struct{ hash string; resID string }
	nextID       int
}

func newFakeRepo(totalStock int) *fakeReservationRepo {
	return &fakeReservationRepo{
		item: &fakeItem{
			id:         "item-id",
			name:       "Test Item",
			totalStock: totalStock,
		},
		reservations: make(map[string]*domain.Reservation),
		idempotency:  make(map[string]struct{ hash string; resID string }),
	}
}

func (r *fakeReservationRepo) AtomicReserve(ctx context.Context, sessionID, itemID, idempotencyKey, payloadHash string) (*domain.Reservation, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	// Idempotency check
	if existing, ok := r.idempotency[idempotencyKey]; ok {
		if existing.hash != payloadHash {
			return nil, domain.ErrIdempotencyKeyConflict
		}
		if res, ok := r.reservations[existing.resID]; ok {
			return res, nil
		}
	}

	// Stock check
	if r.item.reservedCount >= r.item.totalStock {
		return nil, domain.ErrInsufficientStock
	}
	r.item.reservedCount++
	if r.item.reservedCount < 0 {
		r.item.reservedCount = 0
	}

	r.nextID++
	id := fmt.Sprintf("res-%04d", r.nextID)
	res := &domain.Reservation{
		ID:        id,
		DisplayID: "#RES-" + id[:8],
		ItemID:    itemID,
		ItemName:  r.item.name,
		SessionID: sessionID,
		Quantity:  1,
		Status:    domain.StatusActive,
	}
	r.reservations[id] = res
	r.idempotency[idempotencyKey] = struct{ hash string; resID string }{payloadHash, id}
	return res, nil
}

func (r *fakeReservationRepo) Release(ctx context.Context, id, sessionID string) (bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	res, ok := r.reservations[id]
	if !ok {
		return false, domain.ErrReservationNotFound
	}
	if res.SessionID != sessionID {
		return false, domain.ErrForbidden
	}
	if res.Status != domain.StatusActive {
		return false, nil // idempotent no-op
	}
	res.Status = domain.StatusReleased
	r.item.reservedCount--
	if r.item.reservedCount < 0 {
		r.item.reservedCount = 0
	}
	return true, nil
}

func (r *fakeReservationRepo) ListActiveBySession(ctx context.Context, sessionID string) ([]*domain.Reservation, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var result []*domain.Reservation
	for _, res := range r.reservations {
		if res.SessionID == sessionID && res.Status == domain.StatusActive {
			result = append(result, res)
		}
	}
	return result, nil
}

func (r *fakeReservationRepo) ExpireStale(ctx context.Context) ([]*domain.ExpiredReservation, error) {
	return nil, nil
}

func (r *fakeReservationRepo) stockCount() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.item.reservedCount
}

// --- Tests ---

func TestConcurrentReservationLastUnit(t *testing.T) {
	repo := newFakeRepo(1)
	broadcaster := sse.NewBroadcaster()
	svc := application.NewReservationService(repo, broadcaster)

	const goroutines = 50
	var wg sync.WaitGroup
	successes := make(chan *domain.Reservation, goroutines)
	failures := make(chan error, goroutines)

	for i := range goroutines {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			res, err := svc.Reserve(context.Background(),
				fmt.Sprintf("session-%d", n),
				"item-id",
				fmt.Sprintf("idem-key-%d", n),
			)
			if err != nil {
				failures <- err
			} else {
				successes <- res
			}
		}(i)
	}

	wg.Wait()
	close(successes)
	close(failures)

	successCount := len(successes)
	failureCount := len(failures)

	if successCount != 1 {
		t.Errorf("expected exactly 1 success, got %d", successCount)
	}
	if failureCount != goroutines-1 {
		t.Errorf("expected %d failures, got %d", goroutines-1, failureCount)
	}
	if stock := repo.stockCount(); stock != 1 {
		t.Errorf("expected reserved_count = 1, got %d", stock)
	}
}

func TestConcurrentReservation100vs10(t *testing.T) {
	const units = 10
	const goroutines = 100

	repo := newFakeRepo(units)
	broadcaster := sse.NewBroadcaster()
	svc := application.NewReservationService(repo, broadcaster)

	var wg sync.WaitGroup
	successes := make(chan *domain.Reservation, goroutines)
	failures := make(chan error, goroutines)

	for i := range goroutines {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			res, err := svc.Reserve(context.Background(),
				fmt.Sprintf("session-%d", n),
				"item-id",
				fmt.Sprintf("idem-key-%d", n),
			)
			if err != nil {
				failures <- err
			} else {
				successes <- res
			}
		}(i)
	}

	wg.Wait()
	close(successes)
	close(failures)

	successCount := len(successes)
	failureCount := len(failures)

	if successCount != units {
		t.Errorf("expected exactly %d successes, got %d", units, successCount)
	}
	if failureCount != goroutines-units {
		t.Errorf("expected %d failures, got %d", goroutines-units, failureCount)
	}
	if stock := repo.stockCount(); stock != units {
		t.Errorf("expected reserved_count = %d, got %d (negative stock!)", units, stock)
	}
	if stock := repo.stockCount(); stock < 0 {
		t.Errorf("negative stock detected: %d", stock)
	}
}

func TestIdempotentReserveParallel(t *testing.T) {
	repo := newFakeRepo(10)
	broadcaster := sse.NewBroadcaster()
	svc := application.NewReservationService(repo, broadcaster)

	const idempotencyKey = "shared-key-abc123"
	sessionID := "session-A"
	itemID := "item-id"

	var wg sync.WaitGroup
	results := make(chan *domain.Reservation, 2)
	errs := make(chan error, 2)

	for range 2 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			res, err := svc.Reserve(context.Background(), sessionID, itemID, idempotencyKey)
			if err != nil {
				errs <- err
			} else {
				results <- res
			}
		}()
	}

	wg.Wait()
	close(results)
	close(errs)

	var ids []string
	for res := range results {
		ids = append(ids, res.ID)
	}

	if len(ids) != 2 {
		t.Fatalf("expected both goroutines to succeed (idempotent), got %d successes, %d errors", len(ids), len(errs))
	}
	if ids[0] != ids[1] {
		t.Errorf("expected same reservation ID from both calls, got %q and %q", ids[0], ids[1])
	}
	if stock := repo.stockCount(); stock != 1 {
		t.Errorf("expected stock decremented exactly once (reserved_count=1), got %d", stock)
	}
}

func TestIdempotentReleaseParallel(t *testing.T) {
	repo := newFakeRepo(10)
	broadcaster := sse.NewBroadcaster()
	svc := application.NewReservationService(repo, broadcaster)

	// Create one reservation first
	res, err := svc.Reserve(context.Background(), "session-A", "item-id", "idem-create")
	if err != nil {
		t.Fatalf("setup: reserve failed: %v", err)
	}
	initialStock := repo.stockCount()
	if initialStock != 1 {
		t.Fatalf("setup: expected reserved_count=1 after reserve, got %d", initialStock)
	}

	// Release twice in parallel
	var wg sync.WaitGroup
	errs := make(chan error, 2)

	for range 2 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, _, err := svc.Release(context.Background(), res.ID, "session-A")
			if err != nil {
				errs <- err
			}
		}()
	}

	wg.Wait()
	close(errs)

	for err := range errs {
		t.Errorf("release returned error: %v", err)
	}

	if stock := repo.stockCount(); stock != 0 {
		t.Errorf("expected stock returned exactly once (reserved_count=0), got %d", stock)
	}
}
