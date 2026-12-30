package httpapi

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
)

func TestHealth(t *testing.T) {
	for _, tt := range []struct {
		path       string
		dbErr      error
		wantStatus int
		wantBody   string
	}{
		{"/healthz", errors.New("offline"), 200, `{"status":"ok"}`},
		{"/readyz", nil, 200, `{"status":"ready"}`},
		{"/readyz", errors.New("offline"), 503, `{"error":"database_unavailable"}`},
	} {
		t.Run(tt.path+" "+http.StatusText(tt.wantStatus), func(t *testing.T) {
			mux := chi.NewRouter()
			RegisterHealth(mux, func(ctx context.Context) error {
				if tt.path == "/healthz" {
					t.Fatal("liveness must not call the database")
				}
				if _, ok := ctx.Deadline(); !ok {
					t.Fatal("missing database timeout")
				}
				return tt.dbErr
			})
			w := httptest.NewRecorder()
			mux.ServeHTTP(w, httptest.NewRequest(http.MethodGet, tt.path, nil))
			if w.Code != tt.wantStatus || strings.TrimSpace(w.Body.String()) != tt.wantBody {
				t.Fatalf("got %d %s", w.Code, w.Body)
			}
		})
	}
}
