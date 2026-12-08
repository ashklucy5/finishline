package application

import (
	"context"
	"errors"
	"fmt"

	"github.com/ashklucy5/finishline/backend/internal/features/tasks/domain"
	"github.com/ashklucy5/finishline/backend/internal/features/tasks/ports"
)

var ErrTaskDependencyUpdateUnsupported = errors.New(
	"task dependency repository does not support updates",
)

// UpdateTaskDependency changes dependency type and/or lag without changing
// the directed edge.
func (s *RelationshipService) UpdateTaskDependency(
	ctx context.Context,
	command UpdateTaskDependencyCommand,
) (*domain.TaskDependency, error) {
	if err := validateTaskContext(ctx); err != nil {
		return nil, err
	}

	if command.Type == nil && command.LagMinutes == nil {
		return nil, errors.New("task dependency update contains no changes")
	}

	if _, err := s.getActiveTask(ctx, command.PredecessorTaskID); err != nil {
		return nil, err
	}

	if _, err := s.getActiveTask(ctx, command.SuccessorTaskID); err != nil {
		return nil, err
	}

	existing, err := s.dependencies.ListByTaskID(
		ctx,
		command.PredecessorTaskID,
	)
	if err != nil {
		return nil, fmt.Errorf("find dependency to update: %w", err)
	}

	var current *domain.TaskDependency

	for _, item := range existing {
		if item == nil {
			return nil, errors.New(
				"dependency repository returned nil relationship",
			)
		}

		if item.PredecessorTaskID() == command.PredecessorTaskID &&
			item.SuccessorTaskID() == command.SuccessorTaskID {
			current = item
			break
		}
	}

	if current == nil {
		return nil, ports.ErrTaskDependencyNotFound
	}

	dependencyType := current.Type()
	lagMinutes := current.LagMinutes()

	if command.Type != nil {
		dependencyType = *command.Type
	}

	if command.LagMinutes != nil {
		lagMinutes = *command.LagMinutes
	}

	updated, err := domain.NewTaskDependency(
		command.PredecessorTaskID,
		command.SuccessorTaskID,
		dependencyType,
		lagMinutes,
	)
	if err != nil {
		return nil, err
	}

	updater, ok := s.dependencies.(ports.TaskDependencyUpdater)
	if !ok {
		return nil, ErrTaskDependencyUpdateUnsupported
	}

	if err := updater.Update(ctx, updated); err != nil {
		return nil, fmt.Errorf("update task dependency: %w", err)
	}

	return updated, nil
}
