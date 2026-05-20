package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	api "github.com/flash-sale/backend/internal/api"
	"github.com/flash-sale/backend/internal/application"
	"github.com/flash-sale/backend/internal/config"
	"github.com/flash-sale/backend/internal/infrastructure/postgres"
	"github.com/flash-sale/backend/internal/infrastructure/sse"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		slog.Error("config load failed", "error", err)
		os.Exit(1)
	}

	level := slog.LevelInfo
	if cfg.LogLevel == "debug" {
		level = slog.LevelDebug
	}
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: level}))

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	pool, err := postgres.NewPool(ctx, cfg)
	if err != nil {
		logger.Error("db pool failed", "error", err)
		os.Exit(1)
	}
	defer pool.Close()

	if err := postgres.Ping(ctx, pool); err != nil {
		logger.Error("db ping failed", "error", err)
		os.Exit(1)
	}

	broadcaster := sse.NewBroadcaster()

	sessionRepo := postgres.NewSessionRepo(pool)
	reservationRepo := postgres.NewReservationRepo(pool, broadcaster)

	sessionSvc := application.NewSessionService(sessionRepo)
	itemSvc := application.NewItemService(postgres.NewItemRepo(pool))
	reservationSvc := application.NewReservationService(reservationRepo, broadcaster)

	// Start TTL expiry goroutine
	go func() {
		ticker := time.NewTicker(5 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				if err := reservationSvc.ExpireStale(context.Background()); err != nil {
					logger.Error("expire stale failed", "error", err)
				}
			case <-ctx.Done():
				return
			}
		}
	}()

	handler := api.NewRouter(api.Services{
		Session:     sessionSvc,
		SessionSvc:  sessionSvc,
		ItemSvc:     itemSvc,
		ResSvc:      reservationSvc,
		Pool:        pool,
		Broadcaster: broadcaster,
	}, cfg.FrontendOrigin, logger)

	srv := &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.Port),
		Handler:      handler,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 0, // SSE connections must not timeout
		IdleTimeout:  120 * time.Second,
	}

	go func() {
		logger.Info("server starting", "port", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("server error", "error", err)
			os.Exit(1)
		}
	}()

	<-ctx.Done()
	logger.Info("shutting down")

	shutCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutCtx); err != nil {
		logger.Error("shutdown error", "error", err)
	}
}
