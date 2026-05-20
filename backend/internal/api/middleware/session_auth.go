package middleware

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/flash-sale/backend/internal/domain"
)

type contextKey string

const sessionIDKey contextKey = "session_id"

type SessionLookup interface {
	ValidateSession(ctx context.Context, id string) error
}

func SessionAuth(svc SessionLookup) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			id := r.Header.Get("X-Session-ID")
			if id == "" {
				// EventSource connections cannot send headers; accept query param for SSE
				id = r.URL.Query().Get("session_id")
			}
			if id == "" {
				writeError(w, http.StatusUnauthorized, "unauthorized", "A valid X-Session-ID header is required")
				return
			}

			if !isValidUUID(id) {
				writeError(w, http.StatusUnauthorized, "unauthorized", "X-Session-ID must be a valid UUID")
				return
			}

			if err := svc.ValidateSession(r.Context(), id); err != nil {
				writeError(w, http.StatusUnauthorized, "unauthorized", "Session not found or expired")
				return
			}

			ctx := context.WithValue(r.Context(), sessionIDKey, id)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func SessionIDFromContext(ctx context.Context) string {
	id, _ := ctx.Value(sessionIDKey).(string)
	return id
}

func isValidUUID(s string) bool {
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

func writeError(w http.ResponseWriter, status int, code, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(domain.ErrorResponse{Code: code, Message: message})
}
