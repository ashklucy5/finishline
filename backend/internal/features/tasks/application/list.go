package application

import (
	"context"
	"errors"
	"fmt"

	"github.com/ashklucy5/finishline/backend/internal/features/tasks/domain"
	"github.com/ashklucy5/finishline/backend/internal/features/tasks/ports"
)

const (
	taskDefaultPageSize = 50
	taskMaximumPageSize = 200
)

func (s *TaskService) ListTasks(
	ctx context.Context,
	query ListTasksQuery,
) ([]*domain.Task, error) {
	if err := validateTaskContext(ctx); err != nil {
		return nil, err
	}

	if query.Limit == 0 {
		query.Limit = taskDefaultPageSize
	}
	if query.Limit < 1 || query.Limit > taskMaximumPageSize {
		return nil, errors.New("task page size must be between 1 and 200")
	}
	if query.Offset < 0 {
		return nil, errors.New("task offset cannot be negative")
	}
	if query.ProjectID != nil && query.ProjectID.IsZero() {
		return nil, domain.ErrInvalidTaskProjectID
	}
	if query.LifeAreaID != nil && query.LifeAreaID.IsZero() {
		return nil, domain.ErrInvalidTaskLifeAreaID
	}
	if query.ParentTaskID != nil && query.ParentTaskID.IsZero() {
		return nil, domain.ErrInvalidTaskParentID
	}
	if query.Status != nil && !query.Status.IsValid() {
		return nil, domain.ErrInvalidTaskStatus
	}
	if query.Type != nil && !query.Type.IsValid() {
		return nil, domain.ErrInvalidTaskType
	}

	repository, ok := s.repository.(ports.TaskListRepository)
	if !ok {
		return nil, errors.New("task repository does not support listing")
	}

	items, err := repository.List(ctx, ports.TaskListOptions{
		ProjectID:       query.ProjectID,
		LifeAreaID:      query.LifeAreaID,
		ParentTaskID:    query.ParentTaskID,
		Status:          query.Status,
		Type:            query.Type,
		IncludeArchived: query.IncludeArchived,
		Limit:           query.Limit,
		Offset:          query.Offset,
	})
	if err != nil {
		return nil, fmt.Errorf("list tasks: %w", err)
	}

	for _, item := range items {
		if item == nil {
			return nil, errors.New("task repository returned nil task")
		}
	}

	return items, nil
}
