package handlers

import (
	"context"
	"fmt"
	"net/http"
	"os"
)

type HealthCheck func(context.Context) error

type HealthHandler struct {
	env    string
	checks map[string]HealthCheck
}

func NewHealthHandler(env string, checks map[string]HealthCheck) *HealthHandler {
	return &HealthHandler{
		env:    env,
		checks: checks,
	}
}

func (h *HealthHandler) Check(w http.ResponseWriter, r *http.Request) {
	for name, check := range h.checks {
		if err := check(r.Context()); err != nil {
			writeJSON(w, http.StatusServiceUnavailable, map[string]string{
				"status": "unhealthy",
				"env":    h.env,
				"error":  name,
			})
			return
		}
	}

	response := map[string]string{
		"status": "ok",
		"env":    h.env,
	}

	writeJSON(w, http.StatusOK, response)
}

func CheckFileExists(path string) HealthCheck {
	return func(ctx context.Context) error {
		if err := ctx.Err(); err != nil {
			return err
		}

		if path == "" {
			return fmt.Errorf("file path is empty")
		}

		fileInfo, err := os.Stat(path)
		if err != nil {
			return fmt.Errorf("stat file: %w", err)
		}
		if fileInfo.IsDir() {
			return fmt.Errorf("file path is a directory")
		}

		return nil
	}
}
