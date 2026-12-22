package dispatcher

import (
	"context"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/features/projects"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type projectFields struct {
	Title       string            `json:"title"`
	Description string            `json:"description"`
	Priority    projects.Priority `json:"priority"`
	StartDate   *time.Time        `json:"start_date"`
	TargetDate  *time.Time        `json:"target_date"`
	Timezone    string            `json:"timezone"`
}

type projectUpdateInput struct {
	revisionInput
	projectFields
}

type projectStatusInput struct {
	revisionInput
	Status projects.Status `json:"status"`
}

type projectListInput struct {
	pageInput
	Status   *projects.Status   `json:"status"`
	Priority *projects.Priority `json:"priority"`
}

type projectResult struct {
	ID          string            `json:"id"`
	Title       string            `json:"title"`
	Description string            `json:"description"`
	Status      projects.Status   `json:"status"`
	Priority    projects.Priority `json:"priority"`
	StartDate   *time.Time        `json:"start_date"`
	TargetDate  *time.Time        `json:"target_date"`
	Timezone    string            `json:"timezone"`
	CreatedAt   time.Time         `json:"created_at"`
	UpdatedAt   time.Time         `json:"updated_at"`
	Revision    int64             `json:"revision"`
	DeletedAt   *time.Time        `json:"deleted_at"`
}

func projectOutput(project *projects.Project) projectResult {
	snapshot := project.Snapshot()

	return projectResult{
		ID:          snapshot.ID.String(),
		Title:       snapshot.Title,
		Description: snapshot.Description,
		Status:      snapshot.Status,
		Priority:    snapshot.Priority,
		StartDate:   snapshot.StartDate,
		TargetDate:  snapshot.TargetDate,
		Timezone:    snapshot.Timezone,
		CreatedAt:   snapshot.CreatedAt,
		UpdatedAt:   snapshot.UpdatedAt,
		Revision:    snapshot.Revision,
		DeletedAt:   snapshot.DeletedAt,
	}
}

func registerProjects(
	handlers map[string]Handler,
	service projects.Service,
) {
	handlers["project.create"] = typed(
		func(ctx context.Context, input projectFields) (projectResult, error) {
			project, err := service.CreateProject(
				ctx,
				projects.CreateProjectCommand{
					Title:       input.Title,
					Description: input.Description,
					Priority:    input.Priority,
					StartDate:   input.StartDate,
					TargetDate:  input.TargetDate,
					Timezone:    input.Timezone,
				},
			)

			if err != nil {
				return projectResult{}, err
			}

			return projectOutput(project), nil
		},
	)

	handlers["project.get"] = entityHandler(
		service.GetProject,
		projectOutput,
	)

	handlers["project.list"] = typed(
		func(ctx context.Context, input projectListInput) ([]projectResult, error) {
			limit, offset, err := input.bounds()
			if err != nil {
				return nil, err
			}

			items, err := service.ListProjects(
				ctx,
				projects.ListProjectsQuery{
					Status:          input.Status,
					Priority:        input.Priority,
					IncludeArchived: input.IncludeArchived,
					Limit:           limit,
					Offset:          offset,
				},
			)

			if err != nil {
				return nil, err
			}

			return convertList(items, projectOutput), nil
		},
	)

	handlers["project.update"] = typed(
		func(ctx context.Context, input projectUpdateInput) (projectResult, error) {
			key, err := validateRevision(input.revisionInput)
			if err != nil {
				return projectResult{}, err
			}

			project, err := service.UpdateProject(
				ctx,
				projects.UpdateProjectCommand{
					ProjectID:        key,
					ExpectedRevision: input.Revision,
					Title:            input.Title,
					Description:      input.Description,
					Priority:         input.Priority,
					StartDate:        input.StartDate,
					TargetDate:       input.TargetDate,
					Timezone:         input.Timezone,
				},
			)

			if err != nil {
				return projectResult{}, err
			}

			return projectOutput(project), nil
		},
	)

	handlers["project.change_status"] = typed(
		func(ctx context.Context, input projectStatusInput) (projectResult, error) {
			key, err := validateRevision(input.revisionInput)
			if err != nil {
				return projectResult{}, err
			}

			project, err := service.ChangeProjectStatus(
				ctx,
				projects.ChangeProjectStatusCommand{
					ProjectID:        key,
					ExpectedRevision: input.Revision,
					Status:           input.Status,
				},
			)

			if err != nil {
				return projectResult{}, err
			}

			return projectOutput(project), nil
		},
	)

	handlers["project.archive"] = revisionHandler(
		func(ctx context.Context, key id.UUID, revision int64) (*projects.Project, error) {
			return service.ArchiveProject(
				ctx,
				projects.ArchiveProjectCommand{
					ProjectID:        key,
					ExpectedRevision: revision,
				},
			)
		},
		projectOutput,
	)

	handlers["project.restore"] = revisionHandler(
		func(ctx context.Context, key id.UUID, revision int64) (*projects.Project, error) {
			return service.RestoreProject(
				ctx,
				projects.RestoreProjectCommand{
					ProjectID:        key,
					ExpectedRevision: revision,
				},
			)
		},
		projectOutput,
	)
}
