package domain

import "errors"

var (
	ErrInsufficientStock          = errors.New("insufficient_stock")
	ErrDuplicateActiveReservation = errors.New("duplicate_active_reservation")
	ErrSessionNotFound            = errors.New("session_not_found")
	ErrReservationNotFound        = errors.New("reservation_not_found")
	ErrForbidden                  = errors.New("forbidden")
	ErrIdempotencyKeyConflict     = errors.New("idempotency_key_conflict")
	ErrQuantityInvalid            = errors.New("quantity_invalid")
)
