package httpapi

import (
	"context"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
)

func RegisterHealth(router chi.Router, ping func(context.Context) error) {
	router.Get("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		JSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	router.Get("/readyz", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if err := ping(ctx); err != nil {
			Error(w, http.StatusServiceUnavailable, "database_unavailable")
			return
		}
		JSON(w, http.StatusOK, map[string]string{"status": "ready"})
	})
}
