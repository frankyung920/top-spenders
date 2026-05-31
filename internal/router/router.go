package router

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/frankyung/top-spenders/internal/config"
	"github.com/frankyung/top-spenders/internal/data"
	"github.com/frankyung/top-spenders/internal/handlers"
	"github.com/frankyung/top-spenders/internal/topspenders"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func New(cfg config.Config, logger *slog.Logger) http.Handler {
	router := chi.NewRouter()

	router.Use(middleware.RequestID)
	router.Use(requestLogger(logger))
	router.Use(middleware.Recoverer)
	router.Use(middleware.Timeout(60 * time.Second))

	registerRoutes(router, cfg)

	return router
}

func registerRoutes(router chi.Router, cfg config.Config) {
	healthHandler := handlers.NewHealthHandler(cfg.Env, map[string]handlers.HealthCheck{
		"transactions_csv": handlers.CheckFileExists(cfg.TransactionsCSVPath),
	})
	transactionSource := data.NewCSVTransactionSource(cfg.TransactionsCSVPath)
	topSpendersService := topspenders.NewService(transactionSource)
	topSpendersHandler := handlers.NewTopSpendersHandler(topSpendersService)

	router.Get("/health", healthHandler.Check)
	router.Route("/api/v1", func(router chi.Router) {
		router.Get("/top-spenders", topSpendersHandler.GetTopSpenders)
	})
}

func requestLogger(logger *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
			start := time.Now()

			next.ServeHTTP(ww, r)

			logger.InfoContext(r.Context(), "http request",
				"method", r.Method,
				"path", r.URL.Path,
				"status", ww.Status(),
				"duration_ms", time.Since(start).Milliseconds(),
				"bytes", ww.BytesWritten(),
				"remote_addr", r.RemoteAddr,
				"request_id", middleware.GetReqID(r.Context()),
			)
		})
	}
}
