package main

import (
	"context"
	"errors"
	"flag"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/frankyung/top-spenders/internal/config"
	"github.com/frankyung/top-spenders/internal/router"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	cfg, err := config.Load()
	if err != nil {
		logger.Error("failed to load config", "error", err)
		os.Exit(1)
	}
	// Store go run arg to env var
	flag.StringVar(&cfg.TransactionsCSVPath, "transactions-csv-path", cfg.TransactionsCSVPath, "path to the transactions CSV file")
	flag.Parse()

	httpServer := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      router.New(cfg, logger),
		ReadTimeout:  cfg.ReadTimeout,
		WriteTimeout: cfg.WriteTimeout,
		IdleTimeout:  cfg.IdleTimeout,
	}

	serverErrors := make(chan error, 1)
	go func() {
		logger.Info("starting server", "addr", httpServer.Addr, "env", cfg.Env, "transactions_csv_path", cfg.TransactionsCSVPath)
		serverErrors <- httpServer.ListenAndServe()
	}()

	shutdown := make(chan os.Signal, 1)
	signal.Notify(shutdown, syscall.SIGINT, syscall.SIGTERM)

	select {
	case err := <-serverErrors:
		if !errors.Is(err, http.ErrServerClosed) {
			logger.Error("server error", "error", err)
			os.Exit(1)
		}
	case sig := <-shutdown:
		logger.Info("shutdown started", "signal", sig.String())

		ctx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
		defer cancel()

		if err := httpServer.Shutdown(ctx); err != nil {
			logger.Error("graceful shutdown failed", "error", err)
			if closeErr := httpServer.Close(); closeErr != nil {
				logger.Error("forced shutdown failed", "error", closeErr)
			}
			os.Exit(1)
		}

		logger.Info("shutdown completed")
	}

	time.Sleep(100 * time.Millisecond)
}
