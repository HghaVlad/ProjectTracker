package app

import (
	"database/sql"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"github.com/HghaVlad/ProjectTracker/backend/api"
	"github.com/HghaVlad/ProjectTracker/backend/internal/httpapi"
	"github.com/HghaVlad/ProjectTracker/backend/internal/projects"
	projecthandler "github.com/HghaVlad/ProjectTracker/backend/internal/projects/handler"
	projectpostgres "github.com/HghaVlad/ProjectTracker/backend/internal/projects/postgres"
)

func routes(db *sql.DB) http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.Recoverer, middleware.GetHead)
	httpapi.RegisterHealth(r, db.PingContext)
	api.RegisterDocs(r)

	projectService := projects.NewService(projectpostgres.New(db))
	r.Route("/api/v1", func(r chi.Router) {
		projecthandler.Register(r, projectService)
	})
	return r
}
