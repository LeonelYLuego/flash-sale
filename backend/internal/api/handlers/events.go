package handlers

import (
	"fmt"
	"net/http"

	"github.com/flash-sale/backend/internal/api/middleware"
	"github.com/flash-sale/backend/internal/infrastructure/sse"
)

type BroadcasterIface interface {
	Register(sessionID string) *sse.Client
	Unregister(c *sse.Client)
}

func SSEEvents(b BroadcasterIface) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		flusher, ok := w.(http.Flusher)
		if !ok {
			http.Error(w, "streaming unsupported", http.StatusInternalServerError)
			return
		}

		sessionID := middleware.SessionIDFromContext(r.Context())
		client := b.Register(sessionID)
		defer b.Unregister(client)

		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-cache")
		w.Header().Set("Connection", "keep-alive")
		w.Header().Set("X-Accel-Buffering", "no")
		w.WriteHeader(http.StatusOK)
		flusher.Flush()

		for {
			select {
			case event, ok := <-client.Ch:
				if !ok {
					return
				}
				_, _ = fmt.Fprintf(w, "event: %s\ndata: %s\n\n", event.Type, event.Payload)
				flusher.Flush()
			case <-r.Context().Done():
				return
			}
		}
	}
}
