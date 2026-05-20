package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/flash-sale/backend/internal/domain"
)

type SessionServiceIface interface {
	CreateSession(ctx context.Context) (*domain.Session, error)
	ValidateSession(ctx context.Context, id string) error
}

type ItemServiceIface interface {
	ListItems(ctx context.Context) ([]*domain.Item, error)
}

type itemDTO struct {
	ID            string `json:"id"`
	Name          string `json:"name"`
	TotalStock    int    `json:"total_stock"`
	ReservedCount int    `json:"reserved_count"`
	Available     int    `json:"available"`
}

func ListItems(svc ItemServiceIface) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		items, err := svc.ListItems(r.Context())
		if err != nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusServiceUnavailable)
			_ = json.NewEncoder(w).Encode(domain.ErrorResponse{Code: "service_unavailable", Message: "Unable to fetch items"})
			return
		}

		dtos := make([]itemDTO, len(items))
		for i, item := range items {
			dtos[i] = itemDTO{
				ID:            item.ID,
				Name:          item.Name,
				TotalStock:    item.TotalStock,
				ReservedCount: item.ReservedCount,
				Available:     item.Available(),
			}
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"items": dtos})
	}
}

type reservationDTO struct {
	ID        string `json:"id"`
	DisplayID string `json:"display_id"`
	ItemID    string `json:"item_id"`
	ItemName  string `json:"item_name"`
	SessionID string `json:"session_id"`
	Quantity  int    `json:"quantity"`
	Status    string `json:"status"`
	CreatedAt string `json:"created_at"`
	ExpiresAt string `json:"expires_at"`
}

func toDTO(r *domain.Reservation) reservationDTO {
	return reservationDTO{
		ID:        r.ID,
		DisplayID: r.DisplayID,
		ItemID:    r.ItemID,
		ItemName:  r.ItemName,
		SessionID: r.SessionID,
		Quantity:  r.Quantity,
		Status:    string(r.Status),
		CreatedAt: r.CreatedAt.UTC().Format(time.RFC3339),
		ExpiresAt: r.ExpiresAt.UTC().Format(time.RFC3339),
	}
}
