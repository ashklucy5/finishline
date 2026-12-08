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

type DefinitionOfDoneService struct {
	tasks ports.TaskRepository
	items ports.DefinitionOfDoneRepository
	clock sharedclock.Clock
}

func NewDefinitionOfDoneService(
	tasks ports.TaskRepository,
	items ports.DefinitionOfDoneRepository,
	clock sharedclock.Clock,
) (*DefinitionOfDoneService, error) {
	if tasks == nil {
		return nil, errors.New("task repository is required")
	}

	if items == nil {
		return nil, errors.New("definition of done repository is required")
	}

	if clock == nil {
		return nil, errors.New("task clock is required")
	}

	return &DefinitionOfDoneService{
		tasks: tasks,
		items: items,
		clock: clock,
	}, nil
}

// CreateItem adds a completion criterion to an active Task.
func (s *DefinitionOfDoneService) CreateItem(
	ctx context.Context,
	command CreateDefinitionItemCommand,
) (*domain.DefinitionOfDoneItem, error) {
	if err := validateTaskContext(ctx); err != nil {
		return nil, err
	}

	if _, err := s.getEditableTask(ctx, command.TaskID); err != nil {
		return nil, err
	}

	itemID, err := id.NewUUIDv7()
	if err != nil {
		return nil, fmt.Errorf("generate definition item ID: %w", err)
	}

	item, err := domain.NewDefinitionOfDoneItem(
		itemID,
		domain.DefinitionItemCreateParams{
			TaskID:      command.TaskID,
			Title:       command.Title,
			Description: command.Description,
			Required:    command.Required,
			Position:    command.Position,
		},
		s.clock.Now(),
	)
	if err != nil {
		return nil, err
	}

	if err := s.items.Create(ctx, item); err != nil {
		return nil, fmt.Errorf("create definition item: %w", err)
	}

	return item, nil
}

// ListItems returns all completion criteria for a Task.
func (s *DefinitionOfDoneService) ListItems(
	ctx context.Context,
	taskID id.UUID,
) ([]*domain.DefinitionOfDoneItem, error) {
	if err := validateTaskContext(ctx); err != nil {
		return nil, err
	}

	if _, err := s.getTask(ctx, taskID); err != nil {
		return nil, err
	}

	items, err := s.items.ListByTaskID(ctx, taskID)
	if err != nil {
		return nil, fmt.Errorf("list definition items: %w", err)
	}

	for _, item := range items {
		if item == nil || item.TaskID() != taskID {
			return nil, domain.ErrTaskCompletionReviewMismatch
		}
	}

	sort.Slice(items, func(i, j int) bool {
		if items[i].Position() != items[j].Position() {
			return items[i].Position() < items[j].Position()
		}

		if !items[i].CreatedAt().Equal(items[j].CreatedAt()) {
			return items[i].CreatedAt().Before(items[j].CreatedAt())
		}

		return items[i].ID().String() < items[j].ID().String()
	})

	return items, nil
}

// UpdateItem updates an open completion criterion.
func (s *DefinitionOfDoneService) UpdateItem(
	ctx context.Context,
	command UpdateDefinitionItemCommand,
) (*domain.DefinitionOfDoneItem, error) {
	return s.mutateItem(
		ctx,
		command.TaskID,
		command.ItemID,
		command.ExpectedRevision,
		func(item *domain.DefinitionOfDoneItem) error {
			snapshot := item.Snapshot()

			params := domain.DefinitionItemUpdateParams{
				Title:       snapshot.Title,
				Description: snapshot.Description,
				Required:    snapshot.Required,
				Position:    snapshot.Position,
			}

			if command.Title != nil {
				params.Title = *command.Title
			}

			if command.Description != nil {
				params.Description = *command.Description
			}

			if command.Required != nil {
				params.Required = *command.Required
			}

			if command.Position != nil {
				params.Position = *command.Position
			}

			return item.UpdateDetails(params, s.clock.Now())
		},
	)
}

// CompleteItem records completion evidence.
func (s *DefinitionOfDoneService) CompleteItem(
	ctx context.Context,
	command CompleteDefinitionItemCommand,
) (*domain.DefinitionOfDoneItem, error) {
	return s.mutateItem(
		ctx,
		command.TaskID,
		command.ItemID,
		command.ExpectedRevision,
		func(item *domain.DefinitionOfDoneItem) error {
			return item.Complete(
				command.Evidence,
				s.clock.Now(),
			)
		},
	)
}

// WaiveItem records an explicit waiver with a reason.
func (s *DefinitionOfDoneService) WaiveItem(
	ctx context.Context,
	command WaiveDefinitionItemCommand,
) (*domain.DefinitionOfDoneItem, error) {
	return s.mutateItem(
		ctx,
		command.TaskID,
		command.ItemID,
		command.ExpectedRevision,
		func(item *domain.DefinitionOfDoneItem) error {
			return item.Waive(
				command.Reason,
				s.clock.Now(),
			)
		},
	)
}

// ReopenItem reopens a completed or waived criterion.
func (s *DefinitionOfDoneService) ReopenItem(
	ctx context.Context,
	command ReopenDefinitionItemCommand,
) (*domain.DefinitionOfDoneItem, error) {
	return s.mutateItem(
		ctx,
		command.TaskID,
		command.ItemID,
		command.ExpectedRevision,
		func(item *domain.DefinitionOfDoneItem) error {
			return item.Reopen(s.clock.Now())
		},
	)
}

// ReviewTask evaluates completion criteria without modifying them.
func (s *DefinitionOfDoneService) ReviewTask(
	ctx context.Context,
	query ReviewTaskCompletionQuery,
) (domain.TaskCompletionReview, error) {
	items, err := s.ListItems(ctx, query.TaskID)
	if err != nil {
		return domain.TaskCompletionReview{}, err
	}

	return domain.ReviewTaskCompletion(
		query.TaskID,
		items,
	)
}

func (s *DefinitionOfDoneService) mutateItem(
	ctx context.Context,
	taskID id.UUID,
	itemID id.UUID,
	expectedRevision int64,
	mutate func(*domain.DefinitionOfDoneItem) error,
) (*domain.DefinitionOfDoneItem, error) {
	if err := validateTaskContext(ctx); err != nil {
		return nil, err
	}

	if expectedRevision < 1 {
		return nil, errors.New("expected definition item revision must be positive")
	}

	if _, err := s.getEditableTask(ctx, taskID); err != nil {
		return nil, err
	}

	if itemID.IsZero() {
		return nil, domain.ErrInvalidDefinitionItemID
	}

	item, err := s.items.FindByID(ctx, itemID)
	if err != nil {
		return nil, err
	}

	if item == nil {
		return nil, ports.ErrDefinitionItemNotFound
	}

	if item.TaskID() != taskID {
		return nil, domain.ErrTaskCompletionReviewMismatch
	}

	if item.Revision() != expectedRevision {
		return nil, ports.ErrDefinitionItemRevisionConflict
	}

	currentRevision := item.Revision()

	if err := mutate(item); err != nil {
		return nil, err
	}

	// Repeated identical operations do not create new revisions.
	if item.Revision() == currentRevision {
		return item, nil
	}

	if err := s.items.Save(
		ctx,
		item,
		currentRevision,
	); err != nil {
		return nil, fmt.Errorf("save definition item: %w", err)
	}

	return item, nil
}

func (s *DefinitionOfDoneService) getEditableTask(
	ctx context.Context,
	taskID id.UUID,
) (*domain.Task, error) {
	task, err := s.getTask(ctx, taskID)
	if err != nil {
		return nil, err
	}

	if task.Status() == domain.TaskStatusCompleted {
		return nil, domain.ErrTaskCompletionLocked
	}

	return task, nil
}

func (s *DefinitionOfDoneService) getTask(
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
