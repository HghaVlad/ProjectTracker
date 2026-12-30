package postgres

import (
	"context"
	"database/sql"

	"github.com/HghaVlad/ProjectTracker/backend/internal/projects"
)

type Repository struct {
	db *sql.DB
}

func New(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) ListStages(ctx context.Context) ([]projects.Stage, error) {
	rows, err := r.db.QueryContext(ctx, "SELECT code, name FROM project_stages ORDER BY position")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var stages []projects.Stage
	for rows.Next() {
		var stage projects.Stage
		if err := rows.Scan(&stage.Code, &stage.Name); err != nil {
			return nil, err
		}
		stages = append(stages, stage)
	}
	return stages, rows.Err()
}
