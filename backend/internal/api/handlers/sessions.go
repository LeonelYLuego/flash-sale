package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/flash-sale/backend/internal/domain"
)

type sessionCreator interface {
	CreateSession(ctx context.Context) (*domain.Session, error)
}

type sessionResponse struct {
	ID        string `json:"id"`
	CreatedAt string `json:"created_at"`
}

func CreateSession(svc sessionCreator) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		session, err := svc.CreateSession(r.Context())
		if err != nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusInternalServerError)
			_ = json.NewEncoder(w).Encode(domain.ErrorResponse{
				Code:    "internal_error",
				Message: "Failed to create session",
			})
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(sessionResponse{
			ID:        session.ID,
			CreatedAt: session.CreatedAt.UTC().Format(time.RFC3339),
		})
	}
}
