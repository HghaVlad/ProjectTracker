package handler

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/HghaVlad/ProjectTracker/backend/internal/httpapi"
	"github.com/HghaVlad/ProjectTracker/backend/internal/projects"
)

type stageResponse struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

func Register(router chi.Router, service *projects.Service) {
	router.Get("/projects/stages", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
		defer cancel()

		stages, err := service.ListStages(ctx)
		if err != nil {
			slog.Error("list project stages", "error", err)
			httpapi.Error(w, http.StatusInternalServerError, "internal_error")
			return
		}

		result := make([]stageResponse, 0, len(stages))
		for _, stage := range stages {
			result = append(result, stageResponse{Code: stage.Code, Name: stage.Name})
		}
		httpapi.JSON(w, http.StatusOK, result)
	})
}
