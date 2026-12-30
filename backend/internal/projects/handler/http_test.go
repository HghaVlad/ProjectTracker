package handler

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"

	"github.com/HghaVlad/ProjectTracker/backend/internal/projects"
)

type stubRepository struct {
	stages []projects.Stage
	err    error
}

func (s stubRepository) ListStages(context.Context) ([]projects.Stage, error) {
	return s.stages, s.err
}

func TestListStages(t *testing.T) {
	for _, tt := range []struct {
		name       string
		repo       stubRepository
		wantStatus int
		wantBody   string
	}{
		{
			"list",
			stubRepository{stages: []projects.Stage{{Code: "idea", Name: "Идея"}}},
			200, `[{"code":"idea","name":"Идея"}]`,
		},
		{"empty array", stubRepository{}, 200, "[]"},
		{"hide database details", stubRepository{err: errors.New("SQL failed")}, 500, `{"error":"internal_error"}`},
	} {
		t.Run(tt.name, func(t *testing.T) {
			mux := chi.NewRouter()
			Register(mux, projects.NewService(tt.repo))
			w := httptest.NewRecorder()
			mux.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/projects/stages", nil))
			if w.Code != tt.wantStatus || strings.TrimSpace(w.Body.String()) != tt.wantBody {
				t.Fatalf("got %d %s", w.Code, w.Body)
			}
		})
	}
}
