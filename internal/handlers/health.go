package handlers

import (
	"context"
	"net/http"
	"time"

	"gorm.io/gorm"
)

type HealthHandler struct {
	DB *gorm.DB
}

func NewHealthHandler(db *gorm.DB) *HealthHandler {
	return &HealthHandler{DB: db}
}

// Root handles GET /
func (h *HealthHandler) Root(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"service": "go-crm-be",
		"status":  "running",
		"version": "v1",
	})
}

// Health handles GET /health
func (h *HealthHandler) Health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"status":    "ok",
		"timestamp": time.Now().UTC().Format(time.RFC3339),
	})
}

// DatabaseHealth handles GET /health/database
func (h *HealthHandler) DatabaseHealth(w http.ResponseWriter, r *http.Request) {
	if h.DB == nil {
		writeError(w, http.StatusInternalServerError, "DB_UNAVAILABLE", "Database instance is not initialized", nil)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	sqlDB, err := h.DB.WithContext(ctx).DB()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "DB_CONNECTION_ERROR", "Failed to retrieve underlying database connection", nil)
		return
	}

	start := time.Now()
	if err := sqlDB.PingContext(ctx); err != nil {
		writeError(w, http.StatusServiceUnavailable, "DB_PING_FAILED", "Database ping failed", nil)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"status":     "ok",
		"database":   "connected",
		"latency_ms": time.Since(start).Milliseconds(),
		"timestamp":  time.Now().UTC().Format(time.RFC3339),
	})
}
