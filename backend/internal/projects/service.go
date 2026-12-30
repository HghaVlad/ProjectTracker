package projects

import "context"

type Stage struct {
	Code string
	Name string
}

// StageRepository returns stages in the order of the project lifecycle.
type StageRepository interface {
	ListStages(ctx context.Context) ([]Stage, error)
}

type Service struct {
	repo StageRepository
}

func NewService(repo StageRepository) *Service {
	return &Service{repo: repo}
}

func (s *Service) ListStages(ctx context.Context) ([]Stage, error) {
	return s.repo.ListStages(ctx)
}
