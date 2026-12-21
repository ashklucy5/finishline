package application

import (
	"context"
	"errors"
	"fmt"

	"github.com/ashklucy5/finishline/backend/internal/features/tasks/domain"
	"github.com/ashklucy5/finishline/backend/internal/features/tasks/ports"
	sharedclock "github.com/ashklucy5/finishline/backend/internal/shared/clock"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type TaskService struct {
	repository ports.TaskRepository

	projects   ports.ProjectReader
	lifeAreas  ports.LifeAreaReader
	milestones ports.MilestoneReader

	clock sharedclock.Clock
}

func NewTaskService(
	repository ports.TaskRepository,
	projects ports.ProjectReader,
	lifeAreas ports.LifeAreaReader,
	milestones ports.MilestoneReader,
	clock sharedclock.Clock,
) (*TaskService, error) {
	if repository == nil {
		return nil, errors.New("task repository is required")
	}
	if clock == nil {
		return nil, errors.New("task clock is required")
	}

	return &TaskService{
		repository: repository,
		projects:   projects,
		lifeAreas:  lifeAreas,
		milestones: milestones,
		clock:      clock,
	}, nil
}

func (s *TaskService) CreateTask(
	ctx context.Context,
	command CreateTaskCommand,
) (*domain.Task, error) {
	if err := validateTaskContext(ctx); err != nil {
		return nil, err
	}

	taskID, err := id.NewUUIDv7()
	if err != nil {
		return nil, fmt.Errorf("generate task ID: %w", err)
	}

	task, err := domain.NewTask(
		taskID,
		domain.TaskCreateParams{
			ProjectID:    command.ProjectID,
			LifeAreaID:   command.LifeAreaID,
			MilestoneID:  command.MilestoneID,
			ParentTaskID: command.ParentTaskID,
			Title:        command.Title,
			Description:  command.Description,
			Type:         command.Type,
			Priority:     command.Priority,
			Estimate:     command.Estimate,
			Deadline:     command.Deadline,
		},
		s.clock.Now(),
	)
	if err != nil {
		return nil, err
	}

	if err := s.validateReferences(ctx, task); err != nil {
		return nil, err
	}

	create := s.repository.Create
	if manual, ok := s.repository.(interface {
		CreateManual(context.Context, *domain.Task) error
	}); ok {
		create = manual.CreateManual
	}
	if err := create(ctx, task); err != nil {
		return nil, fmt.Errorf("create task: %w", err)
	}

	return task, nil
}

func (s *TaskService) GetTask(
	ctx context.Context,
	taskID id.UUID,
) (*domain.Task, error) {
	if err := validateTaskContext(ctx); err != nil {
		return nil, err
	}
	if taskID.IsZero() {
		return nil, domain.ErrInvalidTaskID
	}

	task, err := s.repository.FindByID(ctx, taskID)
	if err != nil {
		return nil, err
	}
	if task == nil {
		return nil, ports.ErrTaskNotFound
	}

	return task, nil
}

func (s *TaskService) UpdateTask(
	ctx context.Context,
	command UpdateTaskCommand,
) (*domain.Task, error) {
	if err := validateTaskContext(ctx); err != nil {
		return nil, err
	}
	if command.TaskID.IsZero() {
		return nil, domain.ErrInvalidTaskID
	}
	if command.ExpectedRevision < 1 {
		return nil, errors.New("expected task revision must be positive")
	}

	if err := validateTaskUpdateFlags(command); err != nil {
		return nil, err
	}

	current, err := s.GetTask(ctx, command.TaskID)
	if err != nil {
		return nil, err
	}

	if current.IsArchived() {
		return nil, domain.ErrTaskArchived
	}

	if current.Revision() != command.ExpectedRevision {
		return nil, ports.ErrTaskRevisionConflict
	}

	snapshot := current.Snapshot()

	params := domain.TaskUpdateParams{
		ProjectID:    snapshot.ProjectID,
		LifeAreaID:   snapshot.LifeAreaID,
		MilestoneID:  snapshot.MilestoneID,
		ParentTaskID: snapshot.ParentTaskID,
		Title:        snapshot.Title,
		Description:  snapshot.Description,
		Type:         snapshot.Type,
		Priority:     snapshot.Priority,
		Estimate:     snapshot.Estimate,
		Deadline:     snapshot.Deadline,
	}

	applyTaskUpdate(&params, command)

	candidate, err := domain.ReconstituteTask(snapshot)
	if err != nil {
		return nil, fmt.Errorf("copy task for update: %w", err)
	}

	if err := candidate.UpdateDetails(params, s.clock.Now()); err != nil {
		return nil, err
	}

	if err := s.validateUpdatedReferences(ctx, current, candidate); err != nil {
		return nil, err
	}

	if candidate.Revision() == current.Revision() {
		return current, nil
	}

	save := s.repository.Save
	if manual, ok := s.repository.(interface {
		SaveManual(context.Context, *domain.Task, int64) error
	}); ok {
		save = manual.SaveManual
	}
	if err := save(ctx, candidate, command.ExpectedRevision); err != nil {
		return nil, fmt.Errorf("save task update: %w", err)
	}

	return candidate, nil
}

func validateTaskUpdateFlags(command UpdateTaskCommand) error {
	if command.ProjectID != nil && command.ClearProject {
		return errors.New("Project cannot be set and cleared together")
	}
	if command.LifeAreaID != nil && command.ClearLifeArea {
		return errors.New("Life Area cannot be set and cleared together")
	}
	if command.MilestoneID != nil && command.ClearMilestone {
		return errors.New("Milestone cannot be set and cleared together")
	}
	if command.ParentTaskID != nil && command.ClearParentTask {
		return errors.New("parent Task cannot be set and cleared together")
	}
	if command.Estimate != nil && command.ClearEstimate {
		return errors.New("estimate cannot be set and cleared together")
	}
	if command.Deadline != nil && command.ClearDeadline {
		return errors.New("deadline cannot be set and cleared together")
	}

	// Explicitly supplied priority must be within 1–5.
	if command.Priority != nil && !command.Priority.IsValid() {
		return domain.ErrInvalidTaskPriority
	}

	return nil
}

func applyTaskUpdate(
	params *domain.TaskUpdateParams,
	command UpdateTaskCommand,
) {
	if command.Title != nil {
		params.Title = *command.Title
	}
	if command.Description != nil {
		params.Description = *command.Description
	}
	if command.Type != nil {
		params.Type = *command.Type
	}
	if command.Priority != nil {
		params.Priority = *command.Priority
	}

	if command.ProjectID != nil {
		params.ProjectID = copyTaskUUID(command.ProjectID)
	}
	if command.ClearProject {
		params.ProjectID = nil
	}

	if command.LifeAreaID != nil {
		params.LifeAreaID = copyTaskUUID(command.LifeAreaID)
	}
	if command.ClearLifeArea {
		params.LifeAreaID = nil
	}

	if command.MilestoneID != nil {
		params.MilestoneID = copyTaskUUID(command.MilestoneID)
	}
	if command.ClearMilestone {
		params.MilestoneID = nil
	}

	if command.ParentTaskID != nil {
		params.ParentTaskID = copyTaskUUID(command.ParentTaskID)
	}
	if command.ClearParentTask {
		params.ParentTaskID = nil
	}

	if command.Estimate != nil {
		params.Estimate = command.Estimate.Clone()
	}
	if command.ClearEstimate {
		params.Estimate = nil
	}

	if command.Deadline != nil {
		params.Deadline = command.Deadline.Clone()
	}
	if command.ClearDeadline {
		params.Deadline = nil
	}
}

func (s *TaskService) ChangeTaskStatus(
	ctx context.Context,
	command ChangeTaskStatusCommand,
) (*domain.Task, error) {
	return s.mutateTask(
		ctx,
		command.TaskID,
		command.ExpectedRevision,
		func(task *domain.Task) error {
			// Preserve archived Task behavior.
			if task.IsArchived() {
				return domain.ErrTaskArchived
			}

			// Completion must go through Definition of Done review.
			if command.Status == domain.TaskStatusCompleted {
				return domain.ErrTaskCompletionRequiresReview
			}

			return task.ChangeStatus(
				command.Status,
				s.clock.Now(),
			)
		},
	)
}

func (s *TaskService) ArchiveTask(
	ctx context.Context,
	command ArchiveTaskCommand,
) (*domain.Task, error) {
	return s.mutateTask(
		ctx,
		command.TaskID,
		command.ExpectedRevision,
		func(task *domain.Task) error {
			return task.Archive(s.clock.Now())
		},
	)
}

func (s *TaskService) RestoreTask(
	ctx context.Context,
	command RestoreTaskCommand,
) (*domain.Task, error) {
	return s.mutateTask(
		ctx,
		command.TaskID,
		command.ExpectedRevision,
		func(task *domain.Task) error {
			return task.Restore(s.clock.Now())
		},
	)
}

func (s *TaskService) mutateTask(
	ctx context.Context,
	taskID id.UUID,
	expectedRevision int64,
	mutate func(*domain.Task) error,
) (*domain.Task, error) {
	if err := validateTaskContext(ctx); err != nil {
		return nil, err
	}
	if taskID.IsZero() {
		return nil, domain.ErrInvalidTaskID
	}
	if expectedRevision < 1 {
		return nil, errors.New("expected task revision must be positive")
	}

	task, err := s.GetTask(ctx, taskID)
	if err != nil {
		return nil, err
	}

	if task.Revision() != expectedRevision {
		return nil, ports.ErrTaskRevisionConflict
	}

	if err := mutate(task); err != nil {
		return nil, err
	}

	if task.Revision() == expectedRevision {
		return task, nil
	}

	save := s.repository.Save
	if manual, ok := s.repository.(interface {
		SaveManual(context.Context, *domain.Task, int64) error
	}); ok {
		save = manual.SaveManual
	}
	if err := save(ctx, task, expectedRevision); err != nil {
		return nil, fmt.Errorf("save task: %w", err)
	}

	return task, nil
}

// validateReferences verifies all optional Task associations.
func (s *TaskService) validateReferences(
	ctx context.Context,
	task *domain.Task,
) error {
	projectID := task.ProjectID()

	if projectID != nil {
		if s.projects == nil {
			return domain.ErrTaskReaderUnavailable
		}

		reference, err := s.projects.FindProject(ctx, *projectID)
		if err != nil {
			return err
		}
		if reference.ID != *projectID {
			return domain.ErrTaskProjectNotFound
		}
		if reference.Archived {
			return domain.ErrTaskProjectArchived
		}
	}

	lifeAreaID := task.LifeAreaID()

	if lifeAreaID != nil {
		if s.lifeAreas == nil {
			return domain.ErrTaskReaderUnavailable
		}

		reference, err := s.lifeAreas.FindLifeArea(ctx, *lifeAreaID)
		if err != nil {
			return err
		}
		if reference.ID != *lifeAreaID {
			return domain.ErrTaskLifeAreaNotFound
		}
		if reference.Archived {
			return domain.ErrTaskLifeAreaArchived
		}
	}

	milestoneID := task.MilestoneID()

	if milestoneID != nil {
		if projectID == nil {
			return domain.ErrInvalidTaskMilestoneID
		}
		if s.milestones == nil {
			return domain.ErrTaskReaderUnavailable
		}

		reference, err := s.milestones.FindMilestone(ctx, *milestoneID)
		if err != nil {
			return err
		}
		if reference.ID != *milestoneID {
			return domain.ErrTaskMilestoneNotFound
		}
		if reference.Archived {
			return domain.ErrTaskMilestoneArchived
		}
		if reference.ProjectID != *projectID {
			return domain.ErrTaskMilestoneProjectMismatch
		}
	}

	parentTaskID := task.ParentTaskID()

	if parentTaskID != nil {
		if err := s.validateParent(ctx, task, *parentTaskID); err != nil {
			return err
		}
	}

	return nil
}

func (s *TaskService) validateParent(
	ctx context.Context,
	child *domain.Task,
	parentID id.UUID,
) error {
	if child.ID() == parentID {
		return domain.ErrTaskHierarchyCycle
	}

	parent, err := s.repository.FindByID(ctx, parentID)
	if err != nil {
		if errors.Is(err, ports.ErrTaskNotFound) {
			return domain.ErrTaskParentNotFound
		}
		return err
	}
	if parent == nil {
		return domain.ErrTaskParentNotFound
	}
	if parent.IsArchived() {
		return domain.ErrTaskParentArchived
	}

	ancestors := []id.UUID{parent.ID()}
	seen := map[id.UUID]struct{}{
		parent.ID(): {},
	}

	current := parent

	for {
		ancestorID := current.ParentTaskID()
		if ancestorID == nil {
			break
		}

		if *ancestorID == child.ID() {
			return domain.ErrTaskHierarchyCycle
		}

		if _, exists := seen[*ancestorID]; exists {
			return domain.ErrTaskHierarchyCycle
		}
		seen[*ancestorID] = struct{}{}

		ancestor, err := s.repository.FindByID(ctx, *ancestorID)
		if err != nil {
			if errors.Is(err, ports.ErrTaskNotFound) {
				return domain.ErrTaskParentNotFound
			}
			return err
		}
		if ancestor == nil {
			return domain.ErrTaskParentNotFound
		}
		if ancestor.IsArchived() {
			return domain.ErrTaskParentArchived
		}

		ancestors = append(ancestors, ancestor.ID())
		current = ancestor
	}

	return domain.ValidateTaskParent(
		child,
		parent,
		ancestors,
	)
}

func validateTaskContext(ctx context.Context) error {
	if ctx == nil {
		return errors.New("task context cannot be nil")
	}
	return ctx.Err()
}

func copyTaskUUID(value *id.UUID) *id.UUID {
	if value == nil {
		return nil
	}

	copied := *value
	return &copied
}

func (s *TaskService) validateUpdatedReferences(
	ctx context.Context,
	current *domain.Task,
	candidate *domain.Task,
) error {
	projectChanged := !sameTaskUUID(
		current.ProjectID(),
		candidate.ProjectID(),
	)
	lifeAreaChanged := !sameTaskUUID(
		current.LifeAreaID(),
		candidate.LifeAreaID(),
	)
	milestoneChanged := !sameTaskUUID(
		current.MilestoneID(),
		candidate.MilestoneID(),
	)
	parentChanged := !sameTaskUUID(
		current.ParentTaskID(),
		candidate.ParentTaskID(),
	)

	// A changed Project or a new dependent relationship
	// requires an active Project.
	if projectChanged || milestoneChanged || parentChanged {
		projectID := candidate.ProjectID()

		if projectID != nil {
			if s.projects == nil {
				return domain.ErrTaskReaderUnavailable
			}

			reference, err := s.projects.FindProject(ctx, *projectID)
			if err != nil {
				return err
			}
			if reference.ID != *projectID {
				return domain.ErrTaskProjectNotFound
			}
			if reference.Archived {
				return domain.ErrTaskProjectArchived
			}
		}
	}

	if lifeAreaChanged {
		lifeAreaID := candidate.LifeAreaID()

		if lifeAreaID != nil {
			if s.lifeAreas == nil {
				return domain.ErrTaskReaderUnavailable
			}

			reference, err := s.lifeAreas.FindLifeArea(ctx, *lifeAreaID)
			if err != nil {
				return err
			}
			if reference.ID != *lifeAreaID {
				return domain.ErrTaskLifeAreaNotFound
			}
			if reference.Archived {
				return domain.ErrTaskLifeAreaArchived
			}
		}
	}

	if milestoneChanged || projectChanged {
		milestoneID := candidate.MilestoneID()

		if milestoneID != nil {
			projectID := candidate.ProjectID()
			if projectID == nil {
				return domain.ErrInvalidTaskMilestoneID
			}
			if s.milestones == nil {
				return domain.ErrTaskReaderUnavailable
			}

			reference, err := s.milestones.FindMilestone(ctx, *milestoneID)
			if err != nil {
				return err
			}
			if reference.ID != *milestoneID {
				return domain.ErrTaskMilestoneNotFound
			}
			if reference.Archived {
				return domain.ErrTaskMilestoneArchived
			}
			if reference.ProjectID != *projectID {
				return domain.ErrTaskMilestoneProjectMismatch
			}
		}
	}

	if parentChanged || projectChanged {
		parentID := candidate.ParentTaskID()

		if parentID != nil {
			if err := s.validateParent(ctx, candidate, *parentID); err != nil {
				return err
			}
		}
	}

	return nil
}

func sameTaskUUID(a, b *id.UUID) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}

	return *a == *b
}
