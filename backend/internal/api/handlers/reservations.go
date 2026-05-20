package handlers

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/flash-sale/backend/internal/api/middleware"
	"github.com/flash-sale/backend/internal/domain"
)

type ReservationServiceIface interface {
	Reserve(ctx context.Context, sessionID, itemID, idempotencyKey string) (*domain.Reservation, error)
	Release(ctx context.Context, id, sessionID string) (released bool, alreadyTerminal bool, err error)
	ListBySession(ctx context.Context, sessionID string) ([]*domain.Reservation, error)
}

type createReservationRequest struct {
	ItemID string `json:"item_id"`
}

type releaseResponse struct {
	ReservationID  string `json:"reservation_id"`
	Released       bool   `json:"released"`
	AlreadyTerminal bool  `json:"already_terminal"`
}

func CreateReservation(svc ReservationServiceIface) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		idempotencyKey := r.Header.Get("Idempotency-Key")
		if idempotencyKey == "" {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusUnprocessableEntity)
			_ = json.NewEncoder(w).Encode(domain.ErrorResponse{Code: "validation_error", Message: "Idempotency-Key header is required"})
			return
		}

		var req createReservationRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.ItemID == "" {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusUnprocessableEntity)
			_ = json.NewEncoder(w).Encode(domain.ErrorResponse{Code: "validation_error", Message: "item_id must be a valid UUID"})
			return
		}

		sessionID := middleware.SessionIDFromContext(r.Context())
		res, err := svc.Reserve(r.Context(), sessionID, req.ItemID, idempotencyKey)
		if err != nil {
			writeReservationError(w, err)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(toDTO(res))
	}
}

func ListReservations(svc ReservationServiceIface) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		sessionID := middleware.SessionIDFromContext(r.Context())
		reservations, err := svc.ListBySession(r.Context(), sessionID)
		if err != nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusServiceUnavailable)
			_ = json.NewEncoder(w).Encode(domain.ErrorResponse{Code: "service_unavailable", Message: "Unable to fetch reservations"})
			return
		}

		dtos := make([]reservationDTO, len(reservations))
		for i, res := range reservations {
			dtos[i] = toDTO(res)
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"reservations": dtos})
	}
}

func ReleaseReservation(svc ReservationServiceIface) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := chi.URLParam(r, "id")
		if !isValidUUIDStr(id) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusUnprocessableEntity)
			_ = json.NewEncoder(w).Encode(domain.ErrorResponse{Code: "validation_error", Message: "id must be a valid UUID"})
			return
		}

		sessionID := middleware.SessionIDFromContext(r.Context())
		released, alreadyTerminal, err := svc.Release(r.Context(), id, sessionID)
		if err != nil {
			writeReservationError(w, err)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(releaseResponse{
			ReservationID:  id,
			Released:       released,
			AlreadyTerminal: alreadyTerminal,
		})
	}
}

func writeReservationError(w http.ResponseWriter, err error) {
	w.Header().Set("Content-Type", "application/json")
	switch err {
	case domain.ErrInsufficientStock:
		w.WriteHeader(http.StatusConflict)
		_ = json.NewEncoder(w).Encode(domain.ErrorResponse{Code: "insufficient_stock", Message: "No available units for this item"})
	case domain.ErrDuplicateActiveReservation:
		w.WriteHeader(http.StatusConflict)
		_ = json.NewEncoder(w).Encode(domain.ErrorResponse{Code: "duplicate_active_reservation", Message: "You already have an active reservation for this item"})
	case domain.ErrIdempotencyKeyConflict:
		w.WriteHeader(http.StatusConflict)
		_ = json.NewEncoder(w).Encode(domain.ErrorResponse{Code: "idempotency_key_conflict", Message: "Idempotency-Key used with different payload"})
	case domain.ErrForbidden:
		w.WriteHeader(http.StatusForbidden)
		_ = json.NewEncoder(w).Encode(domain.ErrorResponse{Code: "forbidden", Message: "You do not own this reservation"})
	case domain.ErrReservationNotFound:
		w.WriteHeader(http.StatusNotFound)
		_ = json.NewEncoder(w).Encode(domain.ErrorResponse{Code: "not_found", Message: "Reservation not found"})
	case domain.ErrQuantityInvalid:
		w.WriteHeader(http.StatusUnprocessableEntity)
		_ = json.NewEncoder(w).Encode(domain.ErrorResponse{Code: "validation_error", Message: "Quantity must be 1"})
	default:
		w.WriteHeader(http.StatusServiceUnavailable)
		_ = json.NewEncoder(w).Encode(domain.ErrorResponse{Code: "service_unavailable", Message: "Service temporarily unavailable"})
	}
}

func isValidUUIDStr(s string) bool {
	if len(s) != 36 {
		return false
	}
	for i, c := range s {
		switch i {
		case 8, 13, 18, 23:
			if c != '-' {
				return false
			}
		default:
			if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')) {
				return false
			}
		}
	}
	return true
}
