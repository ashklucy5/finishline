package dispatcher

import (
	"context"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/features/tasks"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type taskEstimate struct {
	MinimumMinutes *int `json:"minimum_minutes"`
	LikelyMinutes  *int `json:"likely_minutes"`
	MaximumMinutes *int `json:"maximum_minutes"`
}

func (e *taskEstimate) domain() *tasks.DurationEstimate {
	if e == nil {
		return nil
	}

	return &tasks.DurationEstimate{
		MinimumMinutes: e.MinimumMinutes,
		LikelyMinutes:  e.LikelyMinutes,
		MaximumMinutes: e.MaximumMinutes,
	}
}

func estimateOutput(e *tasks.DurationEstimate) *taskEstimate {
	if e == nil {
		return nil
	}

	return &taskEstimate{
		MinimumMinutes: e.MinimumMinutes,
		LikelyMinutes:  e.LikelyMinutes,
		MaximumMinutes: e.MaximumMinutes,
	}
}

type taskDeadline struct {
	Kind          tasks.DeadlineKind `json:"kind"`
	DueAt         *time.Time         `json:"due_at"`
	DueDate       *string            `json:"due_date"`
	FlexibleUntil *time.Time         `json:"flexible_until"`
}

func (d *taskDeadline) domain() *tasks.Deadline {
	if d == nil {
		return nil
	}

	return &tasks.Deadline{
		Kind:          d.Kind,
		DueAt:         d.DueAt,
		DueDate:       d.DueDate,
		FlexibleUntil: d.FlexibleUntil,
	}
}

func deadlineOutput(d *tasks.Deadline) *taskDeadline {
	if d == nil {
		return nil
	}

	return &taskDeadline{
		Kind:          d.Kind,
		DueAt:         d.DueAt,
		DueDate:       d.DueDate,
		FlexibleUntil: d.FlexibleUntil,
	}
}

type taskRelations struct {
	ProjectID    *string `json:"project_id"`
	LifeAreaID   *string `json:"life_area_id"`
	MilestoneID  *string `json:"milestone_id"`
	ParentTaskID *string `json:"parent_task_id"`
}

type resolvedTaskRelations struct {
	ProjectID    *id.UUID
	LifeAreaID   *id.UUID
	MilestoneID  *id.UUID
	ParentTaskID *id.UUID
}

func (r taskRelations) resolve() (resolvedTaskRelations, error) {
	var result resolvedTaskRelations
	var err error

	result.ProjectID, err = optionalID(r.ProjectID)
	if err != nil {
		return result, err
	}

	result.LifeAreaID, err = optionalID(r.LifeAreaID)
	if err != nil {
		return result, err
	}

	result.MilestoneID, err = optionalID(r.MilestoneID)
	if err != nil {
		return result, err
	}

	result.ParentTaskID, err = optionalID(r.ParentTaskID)
	if err != nil {
		return result, err
	}

	return result, nil
}

type taskCreateInput struct {
	taskRelations

	Title       string             `json:"title"`
	Description string             `json:"description"`
	Type        tasks.TaskType     `json:"type"`
	Priority    tasks.TaskPriority `json:"priority"`
	Estimate    *taskEstimate      `json:"estimate"`
	Deadline    *taskDeadline      `json:"deadline"`
}

type taskUpdateInput struct {
	revisionInput
	taskRelations

	Title       *string             `json:"title"`
	Description *string             `json:"description"`
	Type        *tasks.TaskType     `json:"type"`
	Priority    *tasks.TaskPriority `json:"priority"`
	Estimate    *taskEstimate       `json:"estimate"`
	Deadline    *taskDeadline       `json:"deadline"`

	ClearProject    bool `json:"clear_project"`
	ClearLifeArea   bool `json:"clear_life_area"`
	ClearMilestone  bool `json:"clear_milestone"`
	ClearParentTask bool `json:"clear_parent_task"`
	ClearEstimate   bool `json:"clear_estimate"`
	ClearDeadline   bool `json:"clear_deadline"`
}

type taskStatusInput struct {
	revisionInput
	Status tasks.TaskStatus `json:"status"`
}

type taskListInput struct {
	pageInput

	ProjectID    *string           `json:"project_id"`
	LifeAreaID   *string           `json:"life_area_id"`
	ParentTaskID *string           `json:"parent_task_id"`
	Status       *tasks.TaskStatus `json:"status"`
	Type         *tasks.TaskType   `json:"type"`
}

type taskResult struct {
	ID           string             `json:"id"`
	ProjectID    *string            `json:"project_id"`
	LifeAreaID   *string            `json:"life_area_id"`
	MilestoneID  *string            `json:"milestone_id"`
	ParentTaskID *string            `json:"parent_task_id"`
	Title        string             `json:"title"`
	Description  string             `json:"description"`
	Type         tasks.TaskType     `json:"type"`
	Status       tasks.TaskStatus   `json:"status"`
	Priority     tasks.TaskPriority `json:"priority"`
	Estimate     *taskEstimate      `json:"estimate"`
	Deadline     *taskDeadline      `json:"deadline"`
	CreatedAt    time.Time          `json:"created_at"`
	UpdatedAt    time.Time          `json:"updated_at"`
	Revision     int64              `json:"revision"`
	DeletedAt    *time.Time         `json:"deleted_at"`
}

func taskOutput(task *tasks.Task) taskResult {
	snapshot := task.Snapshot()

	return taskResult{
		ID:           snapshot.ID.String(),
		ProjectID:    stringID(snapshot.ProjectID),
		LifeAreaID:   stringID(snapshot.LifeAreaID),
		MilestoneID:  stringID(snapshot.MilestoneID),
		ParentTaskID: stringID(snapshot.ParentTaskID),
		Title:        snapshot.Title,
		Description:  snapshot.Description,
		Type:         snapshot.Type,
		Status:       snapshot.Status,
		Priority:     snapshot.Priority,
		Estimate:     estimateOutput(snapshot.Estimate),
		Deadline:     deadlineOutput(snapshot.Deadline),
		CreatedAt:    snapshot.CreatedAt,
		UpdatedAt:    snapshot.UpdatedAt,
		Revision:     snapshot.Revision,
		DeletedAt:    snapshot.DeletedAt,
	}
}

func registerTasks(
	handlers map[string]Handler,
	service tasks.Service,
) {
	handlers["task.create"] = typed(
		func(ctx context.Context, input taskCreateInput) (taskResult, error) {
			relations, err := input.resolve()
			if err != nil {
				return taskResult{}, err
			}

			task, err := service.CreateTask(
				ctx,
				tasks.CreateTaskCommand{
					ProjectID:    relations.ProjectID,
					LifeAreaID:   relations.LifeAreaID,
					MilestoneID:  relations.MilestoneID,
					ParentTaskID: relations.ParentTaskID,
					Title:        input.Title,
					Description:  input.Description,
					Type:         input.Type,
					Priority:     input.Priority,
					Estimate:     input.Estimate.domain(),
					Deadline:     input.Deadline.domain(),
				},
			)

			if err != nil {
				return taskResult{}, err
			}

			return taskOutput(task), nil
		},
	)

	handlers["task.get"] = entityHandler(
		service.GetTask,
		taskOutput,
	)

	handlers["task.list"] = typed(
		func(ctx context.Context, input taskListInput) ([]taskResult, error) {
			limit, offset, err := input.bounds()
			if err != nil {
				return nil, err
			}

			relations, err := (taskRelations{
				ProjectID:    input.ProjectID,
				LifeAreaID:   input.LifeAreaID,
				ParentTaskID: input.ParentTaskID,
			}).resolve()

			if err != nil {
				return nil, err
			}

			items, err := service.ListTasks(
				ctx,
				tasks.ListTasksQuery{
					ProjectID:       relations.ProjectID,
					LifeAreaID:      relations.LifeAreaID,
					ParentTaskID:    relations.ParentTaskID,
					Status:          input.Status,
					Type:            input.Type,
					IncludeArchived: input.IncludeArchived,
					Limit:           limit,
					Offset:          offset,
				},
			)

			if err != nil {
				return nil, err
			}

			return convertList(items, taskOutput), nil
		},
	)

	handlers["task.update"] = typed(
		func(ctx context.Context, input taskUpdateInput) (taskResult, error) {
			key, err := validateRevision(input.revisionInput)
			if err != nil {
				return taskResult{}, err
			}

			if (input.ClearProject && input.ProjectID != nil) ||
				(input.ClearLifeArea && input.LifeAreaID != nil) ||
				(input.ClearMilestone && input.MilestoneID != nil) ||
				(input.ClearParentTask && input.ParentTaskID != nil) ||
				(input.ClearEstimate && input.Estimate != nil) ||
				(input.ClearDeadline && input.Deadline != nil) {
				return taskResult{}, errInvalidArgument
			}

			relations, err := input.resolve()
			if err != nil {
				return taskResult{}, err
			}

			task, err := service.UpdateTask(
				ctx,
				tasks.UpdateTaskCommand{
					TaskID:           key,
					ExpectedRevision: input.Revision,

					Title:       input.Title,
					Description: input.Description,
					Type:        input.Type,
					Priority:    input.Priority,

					ProjectID:    relations.ProjectID,
					ClearProject: input.ClearProject,

					LifeAreaID:    relations.LifeAreaID,
					ClearLifeArea: input.ClearLifeArea,

					MilestoneID:    relations.MilestoneID,
					ClearMilestone: input.ClearMilestone,

					ParentTaskID:    relations.ParentTaskID,
					ClearParentTask: input.ClearParentTask,

					Estimate:      input.Estimate.domain(),
					ClearEstimate: input.ClearEstimate,

					Deadline:      input.Deadline.domain(),
					ClearDeadline: input.ClearDeadline,
				},
			)

			if err != nil {
				return taskResult{}, err
			}

			return taskOutput(task), nil
		},
	)

	handlers["task.change_status"] = typed(
		func(ctx context.Context, input taskStatusInput) (taskResult, error) {
			key, err := validateRevision(input.revisionInput)
			if err != nil {
				return taskResult{}, err
			}

			task, err := service.ChangeTaskStatus(
				ctx,
				tasks.ChangeTaskStatusCommand{
					TaskID:           key,
					ExpectedRevision: input.Revision,
					Status:           input.Status,
				},
			)

			if err != nil {
				return taskResult{}, err
			}

			return taskOutput(task), nil
		},
	)

	handlers["task.archive"] = revisionHandler(
		func(ctx context.Context, key id.UUID, revision int64) (*tasks.Task, error) {
			return service.ArchiveTask(
				ctx,
				tasks.ArchiveTaskCommand{
					TaskID:           key,
					ExpectedRevision: revision,
				},
			)
		},
		taskOutput,
	)

	handlers["task.restore"] = revisionHandler(
		func(ctx context.Context, key id.UUID, revision int64) (*tasks.Task, error) {
			return service.RestoreTask(
				ctx,
				tasks.RestoreTaskCommand{
					TaskID:           key,
					ExpectedRevision: revision,
				},
			)
		},
		taskOutput,
	)
}
