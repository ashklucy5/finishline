package bootstrap

import (
	"context"
	"errors"

	projectmodule "github.com/ashklucy5/finishline/backend/internal/features/projects"
	taskmodule "github.com/ashklucy5/finishline/backend/internal/features/tasks"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type historyProjectReaderAdapter struct {
	service projectmodule.Service
}

func (a historyProjectReaderAdapter) ValidateProject(
	ctx context.Context,
	projectID id.UUID,
) error {
	if a.service == nil {
		return errors.New("Projects service is unavailable")
	}

	project, err := a.service.GetProject(ctx, projectID)
	if err != nil {
		return err
	}
	if project == nil {
		return errors.New("Project was not found")
	}

	return nil
}

type historyTaskReaderAdapter struct {
	service taskmodule.Service
}

func (a historyTaskReaderAdapter) ValidateTask(
	ctx context.Context,
	taskID id.UUID,
) error {
	if a.service == nil {
		return errors.New("Tasks service is unavailable")
	}

	task, err := a.service.GetTask(ctx, taskID)
	if err != nil {
		return err
	}
	if task == nil {
		return errors.New("Task was not found")
	}

	return nil
}
