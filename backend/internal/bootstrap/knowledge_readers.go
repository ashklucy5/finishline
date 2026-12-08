package bootstrap

import (
	"context"
	"errors"
	"fmt"

	projectmodule "github.com/ashklucy5/finishline/backend/internal/features/projects"
	taskmodule "github.com/ashklucy5/finishline/backend/internal/features/tasks"
	"github.com/ashklucy5/finishline/backend/internal/platform/security"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type knowledgeProjectReaderAdapter struct {
	service projectmodule.Service
}

func (a knowledgeProjectReaderAdapter) ValidateProject(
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

	if project.IsArchived() {
		return fmt.Errorf("Project %s is archived", projectID.String())
	}

	return nil
}

type knowledgeTaskReaderAdapter struct {
	service taskmodule.Service
}

func (a knowledgeTaskReaderAdapter) ValidateTask(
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

	if task.IsArchived() {
		return fmt.Errorf("Task %s is archived", taskID.String())
	}

	return nil
}

func attachmentStoreStatus(store *security.AttachmentStore) string {
	if store == nil {
		return "unavailable_without_platform_vault"
	}
	return "initialized"
}
