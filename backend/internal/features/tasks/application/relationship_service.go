package application

import (
	"context"
	"errors"
	"fmt"
	"sort"

	"github.com/ashklucy5/finishline/backend/internal/features/tasks/domain"
	"github.com/ashklucy5/finishline/backend/internal/features/tasks/ports"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type RelationshipService struct {
	tasks ports.TaskRepository

	goals        ports.GoalReader
	deliverables ports.DeliverableReader

	goalLinks        ports.TaskGoalLinkRepository
	deliverableLinks ports.TaskDeliverableLinkRepository
	dependencies     ports.TaskDependencyRepository
}

func NewRelationshipService(
	tasks ports.TaskRepository,
	goals ports.GoalReader,
	deliverables ports.DeliverableReader,
	goalLinks ports.TaskGoalLinkRepository,
	deliverableLinks ports.TaskDeliverableLinkRepository,
	dependencies ports.TaskDependencyRepository,
) (*RelationshipService, error) {
	if tasks == nil {
		return nil, errors.New("task repository is required")
	}
	if goals == nil {
		return nil, errors.New("task goal reader is required")
	}
	if deliverables == nil {
		return nil, errors.New("task deliverable reader is required")
	}
	if goalLinks == nil {
		return nil, errors.New("task goal link repository is required")
	}
	if deliverableLinks == nil {
		return nil, errors.New("task deliverable link repository is required")
	}
	if dependencies == nil {
		return nil, errors.New("task dependency repository is required")
	}

	return &RelationshipService{
		tasks:            tasks,
		goals:            goals,
		deliverables:     deliverables,
		goalLinks:        goalLinks,
		deliverableLinks: deliverableLinks,
		dependencies:     dependencies,
	}, nil
}

// ------------------------------------------------------------
// TASK-GOAL RELATIONSHIPS
// ------------------------------------------------------------

func (s *RelationshipService) LinkTaskGoal(
	ctx context.Context,
	command LinkTaskGoalCommand,
) (*domain.TaskGoalLink, error) {
	if err := validateTaskContext(ctx); err != nil {
		return nil, err
	}

	task, err := s.getActiveTask(ctx, command.TaskID)
	if err != nil {
		return nil, err
	}

	_ = task

	if command.GoalID.IsZero() {
		return nil, domain.ErrInvalidTaskGoalLink
	}

	goal, err := s.goals.FindGoal(ctx, command.GoalID)
	if err != nil {
		return nil, err
	}
	if goal.ID != command.GoalID {
		return nil, domain.ErrTaskGoalNotFound
	}
	if goal.Archived {
		return nil, domain.ErrTaskGoalArchived
	}

	existing, err := s.goalLinks.ListByTaskID(ctx, command.TaskID)
	if err != nil {
		return nil, fmt.Errorf("list Task-Goal links: %w", err)
	}

	for _, link := range existing {
		if link == nil {
			return nil, errors.New("goal repository returned nil relationship")
		}
		if link.GoalID() == command.GoalID {
			return nil, ports.ErrTaskGoalLinkConflict
		}
	}

	link, err := domain.NewTaskGoalLink(command.TaskID, command.GoalID)
	if err != nil {
		return nil, err
	}

	if err := s.goalLinks.Create(ctx, link); err != nil {
		return nil, fmt.Errorf("create Task-Goal link: %w", err)
	}

	return link, nil
}

func (s *RelationshipService) UnlinkTaskGoal(
	ctx context.Context,
	command UnlinkTaskGoalCommand,
) error {
	if err := validateTaskContext(ctx); err != nil {
		return err
	}

	if _, err := s.getActiveTask(ctx, command.TaskID); err != nil {
		return err
	}

	if command.GoalID.IsZero() {
		return domain.ErrInvalidTaskGoalLink
	}

	return s.goalLinks.Delete(ctx, command.TaskID, command.GoalID)
}

func (s *RelationshipService) ListTaskGoals(
	ctx context.Context,
	taskID id.UUID,
) ([]*domain.TaskGoalLink, error) {
	if err := validateTaskContext(ctx); err != nil {
		return nil, err
	}

	if _, err := s.getActiveTask(ctx, taskID); err != nil {
		return nil, err
	}

	return s.goalLinks.ListByTaskID(ctx, taskID)
}

func (s *RelationshipService) ListTasksByGoal(
	ctx context.Context,
	goalID id.UUID,
) ([]*domain.TaskGoalLink, error) {
	if err := validateTaskContext(ctx); err != nil {
		return nil, err
	}

	if goalID.IsZero() {
		return nil, domain.ErrInvalidTaskGoalLink
	}

	goal, err := s.goals.FindGoal(ctx, goalID)
	if err != nil {
		return nil, err
	}
	if goal.ID != goalID {
		return nil, domain.ErrTaskGoalNotFound
	}

	return s.goalLinks.ListByGoalID(ctx, goalID)
}

// ------------------------------------------------------------
// TASK-DELIVERABLE RELATIONSHIPS
// ------------------------------------------------------------

func (s *RelationshipService) LinkTaskDeliverable(
	ctx context.Context,
	command LinkTaskDeliverableCommand,
) (*domain.TaskDeliverableLink, error) {
	if err := validateTaskContext(ctx); err != nil {
		return nil, err
	}

	task, err := s.getActiveTask(ctx, command.TaskID)
	if err != nil {
		return nil, err
	}

	if err := s.validateDeliverable(ctx, task, command.DeliverableID); err != nil {
		return nil, err
	}

	existing, err := s.deliverableLinks.ListByTaskID(ctx, command.TaskID)
	if err != nil {
		return nil, fmt.Errorf("list Task-Deliverable links: %w", err)
	}

	for _, link := range existing {
		if link == nil {
			return nil, errors.New("deliverable repository returned nil relationship")
		}
		if link.DeliverableID() == command.DeliverableID {
			return nil, ports.ErrTaskDeliverableLinkConflict
		}
	}

	link, err := domain.NewTaskDeliverableLink(
		command.TaskID,
		command.DeliverableID,
		command.Role,
	)
	if err != nil {
		return nil, err
	}

	if err := s.deliverableLinks.Create(ctx, link); err != nil {
		return nil, fmt.Errorf("create Task-Deliverable link: %w", err)
	}

	return link, nil
}

func (s *RelationshipService) UpdateTaskDeliverableRole(
	ctx context.Context,
	command UpdateTaskDeliverableRoleCommand,
) error {
	if err := validateTaskContext(ctx); err != nil {
		return err
	}

	task, err := s.getActiveTask(ctx, command.TaskID)
	if err != nil {
		return err
	}

	if err := s.validateDeliverable(ctx, task, command.DeliverableID); err != nil {
		return err
	}

	validatedLink, err := domain.NewTaskDeliverableLink(
		command.TaskID,
		command.DeliverableID,
		command.Role,
	)
	if err != nil {
		return err
	}

	return s.deliverableLinks.UpdateRole(
		ctx,
		command.TaskID,
		command.DeliverableID,
		validatedLink.Role(),
	)
}

func (s *RelationshipService) UnlinkTaskDeliverable(
	ctx context.Context,
	command UnlinkTaskDeliverableCommand,
) error {
	if err := validateTaskContext(ctx); err != nil {
		return err
	}

	if _, err := s.getActiveTask(ctx, command.TaskID); err != nil {
		return err
	}

	if command.DeliverableID.IsZero() {
		return domain.ErrInvalidTaskDeliverableLink
	}

	return s.deliverableLinks.Delete(
		ctx,
		command.TaskID,
		command.DeliverableID,
	)
}

func (s *RelationshipService) ListTaskDeliverables(
	ctx context.Context,
	taskID id.UUID,
) ([]*domain.TaskDeliverableLink, error) {
	if err := validateTaskContext(ctx); err != nil {
		return nil, err
	}

	if _, err := s.getActiveTask(ctx, taskID); err != nil {
		return nil, err
	}

	return s.deliverableLinks.ListByTaskID(ctx, taskID)
}

func (s *RelationshipService) ListTasksByDeliverable(
	ctx context.Context,
	deliverableID id.UUID,
) ([]*domain.TaskDeliverableLink, error) {
	if err := validateTaskContext(ctx); err != nil {
		return nil, err
	}

	if deliverableID.IsZero() {
		return nil, domain.ErrInvalidTaskDeliverableLink
	}

	reference, err := s.deliverables.FindDeliverable(ctx, deliverableID)
	if err != nil {
		return nil, err
	}
	if reference.ID != deliverableID {
		return nil, domain.ErrTaskDeliverableNotFound
	}

	return s.deliverableLinks.ListByDeliverableID(ctx, deliverableID)
}

func (s *RelationshipService) validateDeliverable(
	ctx context.Context,
	task *domain.Task,
	deliverableID id.UUID,
) error {
	if deliverableID.IsZero() {
		return domain.ErrInvalidTaskDeliverableLink
	}

	reference, err := s.deliverables.FindDeliverable(ctx, deliverableID)
	if err != nil {
		return err
	}

	if reference.ID != deliverableID {
		return domain.ErrTaskDeliverableNotFound
	}
	if reference.Archived {
		return domain.ErrTaskDeliverableArchived
	}
	if reference.ProjectID.IsZero() {
		return domain.ErrTaskDeliverableNotFound
	}

	taskProjectID := task.ProjectID()

	if taskProjectID != nil && *taskProjectID != reference.ProjectID {
		return domain.ErrTaskDeliverableProjectMismatch
	}

	return nil
}

// ------------------------------------------------------------
// TASK DEPENDENCIES
// ------------------------------------------------------------

func (s *RelationshipService) AddTaskDependency(
	ctx context.Context,
	command AddTaskDependencyCommand,
) (*domain.TaskDependency, error) {
	if err := validateTaskContext(ctx); err != nil {
		return nil, err
	}

	if _, err := s.getActiveTask(ctx, command.PredecessorTaskID); err != nil {
		return nil, err
	}

	if _, err := s.getActiveTask(ctx, command.SuccessorTaskID); err != nil {
		return nil, err
	}

	dependency, err := domain.NewTaskDependency(
		command.PredecessorTaskID,
		command.SuccessorTaskID,
		command.Type,
		command.LagMinutes,
	)
	if err != nil {
		return nil, err
	}

	existing, err := s.dependencies.ListByTaskID(ctx, command.PredecessorTaskID)
	if err != nil {
		return nil, fmt.Errorf("check existing dependencies: %w", err)
	}

	for _, current := range existing {
		if current == nil {
			return nil, errors.New("dependency repository returned nil relationship")
		}

		if current.PredecessorTaskID() == command.PredecessorTaskID &&
			current.SuccessorTaskID() == command.SuccessorTaskID {
			return nil, ports.ErrTaskDependencyConflict
		}
	}

	cycle, err := s.dependencyPathExists(
		ctx,
		command.SuccessorTaskID,
		command.PredecessorTaskID,
	)
	if err != nil {
		return nil, err
	}
	if cycle {
		return nil, domain.ErrTaskDependencyCycle
	}

	// SQLite uses the atomic graph-checking capability. Other repository
	// implementations retain the original Create contract.
	var createErr error

	if creator, ok := s.dependencies.(ports.TaskDependencyAcyclicCreator); ok {
		createErr = creator.CreateAcyclic(ctx, dependency)
	} else {
		createErr = s.dependencies.Create(ctx, dependency)
	}

	if createErr != nil {
		return nil, fmt.Errorf("create task dependency: %w", createErr)
	}

	return dependency, nil
}

func (s *RelationshipService) RemoveTaskDependency(
	ctx context.Context,
	command RemoveTaskDependencyCommand,
) error {
	if err := validateTaskContext(ctx); err != nil {
		return err
	}

	if command.PredecessorTaskID.IsZero() ||
		command.SuccessorTaskID.IsZero() {
		return domain.ErrInvalidTaskDependencyID
	}

	if _, err := s.getActiveTask(ctx, command.PredecessorTaskID); err != nil {
		return err
	}
	if _, err := s.getActiveTask(ctx, command.SuccessorTaskID); err != nil {
		return err
	}

	return s.dependencies.Delete(
		ctx,
		command.PredecessorTaskID,
		command.SuccessorTaskID,
	)
}

func (s *RelationshipService) ListTaskDependencies(
	ctx context.Context,
	taskID id.UUID,
) ([]*domain.TaskDependency, error) {
	if err := validateTaskContext(ctx); err != nil {
		return nil, err
	}

	if _, err := s.getActiveTask(ctx, taskID); err != nil {
		return nil, err
	}

	dependencies, err := s.dependencies.ListByTaskID(ctx, taskID)
	if err != nil {
		return nil, err
	}

	for _, dependency := range dependencies {
		if dependency == nil {
			return nil, errors.New("dependency repository returned nil relationship")
		}
	}

	sort.Slice(dependencies, func(i, j int) bool {
		if dependencies[i].PredecessorTaskID() != dependencies[j].PredecessorTaskID() {
			return dependencies[i].PredecessorTaskID().String() <
				dependencies[j].PredecessorTaskID().String()
		}
		return dependencies[i].SuccessorTaskID().String() <
			dependencies[j].SuccessorTaskID().String()
	})

	return dependencies, nil
}

// dependencyPathExists determines whether a directed path exists from
// startTaskID to targetTaskID. When found, it returns the complete candidate
// cycle as a typed error whose Unwrap method preserves errors.Is behavior.
func (s *RelationshipService) dependencyPathExists(
	ctx context.Context,
	startTaskID id.UUID,
	targetTaskID id.UUID,
) (bool, error) {
	queue := []id.UUID{startTaskID}
	visited := map[id.UUID]struct{}{startTaskID: {}}
	parents := make(map[id.UUID]id.UUID)

	for len(queue) > 0 {
		if err := ctx.Err(); err != nil {
			return false, err
		}

		current := queue[0]
		queue = queue[1:]

		if current == targetTaskID {
			path := []id.UUID{targetTaskID}

			for node := targetTaskID; node != startTaskID; {
				parent, exists := parents[node]
				if !exists {
					return false, errors.New("dependency path reconstruction failed")
				}
				path = append(path, parent)
				node = parent
			}

			for left, right := 0, len(path)-1; left < right; left, right = left+1, right-1 {
				path[left], path[right] = path[right], path[left]
			}

			cyclePath := make([]id.UUID, 0, len(path)+1)
			cyclePath = append(cyclePath, targetTaskID)
			cyclePath = append(cyclePath, path...)

			return true, domain.NewTaskDependencyCycleError(cyclePath)
		}

		edges, err := s.dependencies.ListByTaskID(ctx, current)
		if err != nil {
			return false, fmt.Errorf(
				"inspect dependency graph at task %s: %w",
				current.String(),
				err,
			)
		}

		nextIDs := make([]id.UUID, 0, len(edges))

		for _, edge := range edges {
			if edge == nil {
				return false, errors.New("dependency repository returned nil relationship")
			}

			if edge.PredecessorTaskID() == current {
				nextIDs = append(nextIDs, edge.SuccessorTaskID())
			}
		}

		sort.Slice(nextIDs, func(i, j int) bool {
			return nextIDs[i].String() < nextIDs[j].String()
		})

		for _, next := range nextIDs {
			if _, exists := visited[next]; exists {
				continue
			}

			visited[next] = struct{}{}
			parents[next] = current
			queue = append(queue, next)
		}
	}

	return false, nil
}

// ------------------------------------------------------------
// SHARED VALIDATION
// ------------------------------------------------------------

func (s *RelationshipService) getActiveTask(
	ctx context.Context,
	taskID id.UUID,
) (*domain.Task, error) {
	if taskID.IsZero() {
		return nil, domain.ErrInvalidTaskID
	}

	task, err := s.tasks.FindByID(ctx, taskID)
	if err != nil {
		return nil, err
	}

	if task == nil {
		return nil, ports.ErrTaskNotFound
	}

	if task.IsArchived() {
		return nil, domain.ErrTaskArchived
	}

	return task, nil
}
