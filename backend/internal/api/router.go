package api

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/flash-sale/backend/internal/api/handlers"
	"github.com/flash-sale/backend/internal/api/middleware"
)

type Services struct {
	Session     middleware.SessionLookup
	SessionSvc  handlers.SessionServiceIface
	ItemSvc     handlers.ItemServiceIface
	ResSvc      handlers.ReservationServiceIface
	Pool        *pgxpool.Pool
	Broadcaster handlers.BroadcasterIface
}

func NewRouter(svc Services, frontendOrigin string, logger *slog.Logger) http.Handler {
	r := chi.NewRouter()

	rl := middleware.NewRateLimiter(10, time.Minute)

	r.Use(middleware.CORS(frontendOrigin))
	r.Use(chimiddleware.Recoverer)
	r.Use(middleware.Logger(logger))

	r.Get("/health", handlers.Health(svc.Pool))

	r.Post("/api/v1/sessions", handlers.CreateSession(svc.SessionSvc))

	r.Group(func(r chi.Router) {
		r.Use(middleware.SessionAuth(svc.Session))

		r.Get("/api/v1/items", handlers.ListItems(svc.ItemSvc))
		r.Get("/api/v1/reservations", handlers.ListReservations(svc.ResSvc))
		r.Get("/api/v1/events", handlers.SSEEvents(svc.Broadcaster))

		r.Group(func(r chi.Router) {
			r.Use(middleware.RateLimit(rl))
			r.Post("/api/v1/reservations", handlers.CreateReservation(svc.ResSvc))
		})

		r.Delete("/api/v1/reservations/{id}", handlers.ReleaseReservation(svc.ResSvc))
	})

	return r
}
