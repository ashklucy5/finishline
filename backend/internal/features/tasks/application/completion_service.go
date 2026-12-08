package application

import (
	"context"
	"errors"
	"fmt"
	"sort"

	"github.com/ashklucy5/finishline/backend/internal/features/tasks/domain"
	"github.com/ashklucy5/finishline/backend/internal/features/tasks/ports"
	sharedclock "github.com/ashklucy5/finishline/backend/internal/shared/clock"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type TaskCompletionService struct {
	tasks       ports.TaskRepository
	items       ports.DefinitionOfDoneRepository
	completions ports.TaskCompletionRepository
	clock       sharedclock.Clock
}

func NewTaskCompletionService(
	tasks ports.TaskRepository,
	items ports.DefinitionOfDoneRepository,
	completions ports.TaskCompletionRepository,
	clock sharedclock.Clock,
) (*TaskCompletionService, error) {
	if tasks == nil {
		return nil, errors.New("task repository is required")
	}

	if items == nil {
		return nil, errors.New("definition of done repository is required")
	}

	if completions == nil {
		return nil, errors.New("task completion repository is required")
	}

	if clock == nil {
		return nil, errors.New("task clock is required")
	}

	return &TaskCompletionService{
		tasks:       tasks,
		items:       items,
		completions: completions,
		clock:       clock,
	}, nil
}

// ReviewTaskCompletion evaluates the current checklist without changing
// the Task or recording a completion decision.
func (s *TaskCompletionService) ReviewTaskCompletion(
	ctx context.Context,
	query ReviewTaskCompletionQuery,
) (domain.TaskCompletionReview, error) {
	if err := validateTaskContext(ctx); err != nil {
		return domain.TaskCompletionReview{}, err
	}

	if _, err := s.getTask(ctx, query.TaskID); err != nil {
		return domain.TaskCompletionReview{}, err
	}

	items, err := s.items.ListByTaskID(ctx, query.TaskID)
	if err != nil {
		return domain.TaskCompletionReview{}, fmt.Errorf(
			"load completion criteria: %w",
			err,
		)
	}

	return domain.ReviewTaskCompletion(
		query.TaskID,
		items,
	)
}

// CompleteTask creates a completion decision and delegates the atomic
// Task + decision persistence operation to TaskCompletionRepository.
func (s *TaskCompletionService) CompleteTask(
	ctx context.Context,
	command CompleteTaskCommand,
) (*TaskCompletionResult, error) {
	if err := validateTaskContext(ctx); err != nil {
		return nil, err
	}

	if command.TaskID.IsZero() {
		return nil, domain.ErrInvalidTaskID
	}

	if command.ExpectedRevision < 1 {
		return nil, errors.New("expected task revision must be positive")
	}

	task, err := s.getTask(ctx, command.TaskID)
	if err != nil {
		return nil, err
	}

	if task.Status() == domain.TaskStatusCompleted {
		return nil, domain.ErrTaskAlreadyCompleted
	}

	if task.Revision() != command.ExpectedRevision {
		return nil, ports.ErrTaskRevisionConflict
	}

	items, err := s.items.ListByTaskID(ctx, command.TaskID)
	if err != nil {
		return nil, fmt.Errorf(
			"load completion criteria: %w",
			err,
		)
	}

	review, err := domain.ReviewTaskCompletion(
		command.TaskID,
		items,
	)
	if err != nil {
		return nil, err
	}

	decisionID, err := id.NewUUIDv7()
	if err != nil {
		return nil, fmt.Errorf(
			"generate completion decision ID: %w",
			err,
		)
	}

	now := s.clock.Now()

	decision, err := domain.NewTaskCompletionDecision(
		decisionID,
		command.TaskID,
		items,
		command.Mode,
		command.Explanation,
		now,
	)
	if err != nil {
		return nil, err
	}

	// Capture the exact checklist versions used by the review.
	expectedItems := make(
		[]ports.DefinitionItemVersion,
		0,
		len(items),
	)

	for _, item := range items {
		if item == nil {
			return nil, domain.ErrTaskCompletionReviewMismatch
		}

		expectedItems = append(
			expectedItems,
			ports.DefinitionItemVersion{
				ItemID:   item.ID(),
				Revision: item.Revision(),
			},
		)
	}

	sort.Slice(expectedItems, func(i, j int) bool {
		return expectedItems[i].ItemID.String() <
			expectedItems[j].ItemID.String()
	})

	candidate, err := domain.ReconstituteTask(task.Snapshot())
	if err != nil {
		return nil, fmt.Errorf(
			"prepare Task completion: %w",
			err,
		)
	}

	if err := candidate.ChangeStatus(
		domain.TaskStatusCompleted,
		now,
	); err != nil {
		return nil, err
	}

	if err := s.completions.CompleteTask(
		ctx,
		candidate,
		decision,
		command.ExpectedRevision,
		expectedItems,
	); err != nil {
		return nil, fmt.Errorf(
			"persist Task completion: %w",
			err,
		)
	}

	return &TaskCompletionResult{
		Task:     candidate,
		Decision: decision,
		Review:   review,
	}, nil
}

// ListDecisions returns the immutable completion history.
func (s *TaskCompletionService) ListDecisions(
	ctx context.Context,
	taskID id.UUID,
) ([]*domain.TaskCompletionDecision, error) {
	if err := validateTaskContext(ctx); err != nil {
		return nil, err
	}

	if _, err := s.getTask(ctx, taskID); err != nil {
		return nil, err
	}

	return s.completions.ListByTaskID(ctx, taskID)
}

func (s *TaskCompletionService) getTask(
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
