package bootstrap

import (
	"context"
	"errors"
	"fmt"

	tagsports "github.com/ashklucy5/finishline/backend/internal/features/tags/ports"
	taskmodule "github.com/ashklucy5/finishline/backend/internal/features/tasks"
	taskports "github.com/ashklucy5/finishline/backend/internal/features/tasks/ports"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

// taskTagReaderAdapter validates Tasks through the public Task service.
// Classification does not own or modify Task records.
type taskTagReaderAdapter struct {
	service taskmodule.Service
}

func (a taskTagReaderAdapter) FindTask(
	ctx context.Context,
	taskID id.UUID,
) (tagsports.TaskReference, error) {
	if a.service == nil {
		return tagsports.TaskReference{}, errors.New(
			"task service is required for Classification",
		)
	}

	task, err := a.service.GetTask(ctx, taskID)

	if errors.Is(err, taskports.ErrTaskNotFound) {
		return tagsports.TaskReference{}, tagsports.ErrTaskNotFound
	}

	if err != nil {
		return tagsports.TaskReference{}, fmt.Errorf(
			"read Task for Tag relationship: %w",
			err,
		)
	}

	if task == nil {
		return tagsports.TaskReference{}, tagsports.ErrTaskNotFound
	}

	if task.ID().IsZero() || task.ID() != taskID {
		return tagsports.TaskReference{}, tagsports.ErrTaskNotFound
	}

	return tagsports.TaskReference{
		ID:       task.ID(),
		Archived: task.IsArchived(),
	}, nil
}

var _ tagsports.TaskReader = taskTagReaderAdapter{}
