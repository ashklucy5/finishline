package application

import (
	"context"
	"errors"
	"fmt"

	"github.com/ashklucy5/finishline/backend/internal/features/history/domain"
	"github.com/ashklucy5/finishline/backend/internal/features/history/ports"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

const (
	defaultHistoryPageSize = 50
	maximumHistoryPageSize = 200
)

type Service struct {
	repository ports.Repository
	projects   ports.ProjectReader
	tasks      ports.TaskReader
}

func NewService(
	repository ports.Repository,
	projects ports.ProjectReader,
	tasks ports.TaskReader,
) (*Service, error) {
	if repository == nil {
		return nil, errors.New("history repository is required")
	}
	if projects == nil {
		return nil, errors.New("history Project reader is required")
	}
	if tasks == nil {
		return nil, errors.New("history Task reader is required")
	}

	return &Service{
		repository: repository,
		projects:   projects,
		tasks:      tasks,
	}, nil
}

func (s *Service) ListTaskHistory(
	ctx context.Context,
	taskID id.UUID,
	limit int,
	offset int,
) ([]*domain.Event, error) {
	if err := validateContext(ctx); err != nil {
		return nil, err
	}

	if taskID.IsZero() {
		return nil, errors.New("Task ID is required")
	}

	if err := s.tasks.ValidateTask(ctx, taskID); err != nil {
		return nil, fmt.Errorf("validate Task: %w", err)
	}

	limit, offset, err := normalizePagination(limit, offset)
	if err != nil {
		return nil, err
	}

	return s.repository.ListTaskEvents(ctx, taskID, limit, offset)
}

func (s *Service) ListProjectHistory(
	ctx context.Context,
	projectID id.UUID,
	limit int,
	offset int,
) ([]*domain.Event, error) {
	if err := validateContext(ctx); err != nil {
		return nil, err
	}

	if projectID.IsZero() {
		return nil, errors.New("Project ID is required")
	}

	if err := s.projects.ValidateProject(ctx, projectID); err != nil {
		return nil, fmt.Errorf("validate Project: %w", err)
	}

	limit, offset, err := normalizePagination(limit, offset)
	if err != nil {
		return nil, err
	}

	return s.repository.ListProjectEvents(ctx, projectID, limit, offset)
}

func normalizePagination(limit, offset int) (int, int, error) {
	if limit == 0 {
		limit = defaultHistoryPageSize
	}

	if limit < 1 || limit > maximumHistoryPageSize {
		return 0, 0, errors.New(
			"history page size must be between 1 and 200",
		)
	}

	if offset < 0 {
		return 0, 0, errors.New(
			"history page offset cannot be negative",
		)
	}

	return limit, offset, nil
}

func validateContext(ctx context.Context) error {
	if ctx == nil {
		return errors.New("history context cannot be nil")
	}
	return ctx.Err()
}
