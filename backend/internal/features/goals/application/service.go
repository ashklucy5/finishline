package application

import (
	"context"
	"errors"
	"fmt"

	"github.com/ashklucy5/finishline/backend/internal/features/goals/domain"
	"github.com/ashklucy5/finishline/backend/internal/features/goals/ports"
	sharedclock "github.com/ashklucy5/finishline/backend/internal/shared/clock"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

const (
	defaultPageSize = 50
	maximumPageSize = 200
)

// Service contains the Goals application use cases.
type Service struct {
	repository ports.Repository
	lifeAreas  ports.LifeAreaReader
	clock      sharedclock.Clock
}

func NewService(
	repository ports.Repository,
	lifeAreas ports.LifeAreaReader,
	clock sharedclock.Clock,
) (*Service, error) {
	if repository == nil {
		return nil, errors.New(
			"goal repository is required",
		)
	}

	if lifeAreas == nil {
		return nil, errors.New(
			"life area reader is required",
		)
	}

	if clock == nil {
		return nil, errors.New(
			"application clock is required",
		)
	}

	return &Service{
		repository: repository,
		lifeAreas:  lifeAreas,
		clock:      clock,
	}, nil
}

// CreateGoal creates a goal within an active life area.
func (s *Service) CreateGoal(
	ctx context.Context,
	command CreateGoalCommand,
) (*domain.Goal, error) {
	if err := validateContext(ctx); err != nil {
		return nil, err
	}

	if err := s.validateActiveLifeArea(
		ctx,
		command.AreaID,
	); err != nil {
		return nil, err
	}

	now := s.clock.Now()

	goalID, err := id.NewUUIDv7At(now)
	if err != nil {
		return nil, fmt.Errorf(
			"generate goal identifier: %w",
			err,
		)
	}

	goal, err := domain.NewGoal(
		goalID,
		domain.CreateParams{
			AreaID:          command.AreaID,
			Title:           command.Title,
			Outcome:         command.Outcome,
			SuccessCriteria: command.SuccessCriteria,
			TargetDate:      command.TargetDate,
			Priority:        command.Priority,
		},
		now,
	)
	if err != nil {
		return nil, fmt.Errorf(
			"create goal: %w",
			err,
		)
	}

	if err := s.repository.Create(ctx, goal); err != nil {
		return nil, fmt.Errorf(
			"persist goal: %w",
			err,
		)
	}

	return goal, nil
}

// GetGoal retrieves a goal by identifier.
func (s *Service) GetGoal(
	ctx context.Context,
	goalID id.UUID,
) (*domain.Goal, error) {
	if err := validateContext(ctx); err != nil {
		return nil, err
	}

	if goalID.IsZero() {
		return nil, domain.ErrInvalidGoalID
	}

	goal, err := s.repository.FindByID(
		ctx,
		goalID,
	)
	if err != nil {
		return nil, fmt.Errorf(
			"retrieve goal: %w",
			err,
		)
	}

	return goal, nil
}

// ListGoals returns goals matching the requested filters.
func (s *Service) ListGoals(
	ctx context.Context,
	query ListGoalsQuery,
) ([]*domain.Goal, error) {
	if err := validateContext(ctx); err != nil {
		return nil, err
	}

	if query.Limit == 0 {
		query.Limit = defaultPageSize
	}

	if query.Limit < 1 ||
		query.Limit > maximumPageSize {
		return nil, errors.New(
			"goal page size must be between 1 and 200",
		)
	}

	if query.Offset < 0 {
		return nil, errors.New(
			"goal offset cannot be negative",
		)
	}

	if query.AreaID != nil && query.AreaID.IsZero() {
		return nil, domain.ErrInvalidGoalAreaID
	}

	if query.Status != nil && !query.Status.IsValid() {
		return nil, domain.ErrInvalidGoalStatus
	}

	if query.Priority != nil && !query.Priority.IsValid() {
		return nil, domain.ErrInvalidGoalPriority
	}

	goals, err := s.repository.List(
		ctx,
		ports.ListOptions{
			AreaID:          query.AreaID,
			Status:          query.Status,
			Priority:        query.Priority,
			IncludeArchived: query.IncludeArchived,
			Limit:           query.Limit,
			Offset:          query.Offset,
		},
	)
	if err != nil {
		return nil, fmt.Errorf(
			"list goals: %w",
			err,
		)
	}

	return goals, nil
}

// UpdateGoal updates goal details.
//
// Changing the owning life area requires an active destination.
// Updating other details does not require the current area to be active.
func (s *Service) UpdateGoal(
	ctx context.Context,
	command UpdateGoalCommand,
) (*domain.Goal, error) {
	goal, err := s.loadForUpdate(
		ctx,
		command.GoalID,
		command.ExpectedRevision,
	)
	if err != nil {
		return nil, err
	}

	if command.AreaID != goal.AreaID() {
		if err := s.validateActiveLifeArea(
			ctx,
			command.AreaID,
		); err != nil {
			return nil, err
		}
	}

	previousRevision := goal.Revision()

	err = goal.UpdateDetails(
		domain.UpdateParams{
			AreaID:          command.AreaID,
			Title:           command.Title,
			Outcome:         command.Outcome,
			SuccessCriteria: command.SuccessCriteria,
			TargetDate:      command.TargetDate,
			Priority:        command.Priority,
		},
		s.clock.Now(),
	)
	if err != nil {
		return nil, fmt.Errorf(
			"update goal details: %w",
			err,
		)
	}

	if goal.Revision() == previousRevision {
		return goal, nil
	}

	if err := s.repository.Save(
		ctx,
		goal,
		previousRevision,
	); err != nil {
		return nil, fmt.Errorf(
			"persist goal update: %w",
			err,
		)
	}

	return goal, nil
}

// ChangeGoalStatus performs an approved lifecycle transition.
func (s *Service) ChangeGoalStatus(
	ctx context.Context,
	command ChangeGoalStatusCommand,
) (*domain.Goal, error) {
	goal, err := s.loadForUpdate(
		ctx,
		command.GoalID,
		command.ExpectedRevision,
	)
	if err != nil {
		return nil, err
	}

	previousRevision := goal.Revision()

	if err := goal.ChangeStatus(
		command.Status,
		s.clock.Now(),
	); err != nil {
		return nil, fmt.Errorf(
			"change goal status: %w",
			err,
		)
	}

	if goal.Revision() == previousRevision {
		return goal, nil
	}

	if err := s.repository.Save(
		ctx,
		goal,
		previousRevision,
	); err != nil {
		return nil, fmt.Errorf(
			"persist goal status: %w",
			err,
		)
	}

	return goal, nil
}

// ArchiveGoal performs a soft deletion.
func (s *Service) ArchiveGoal(
	ctx context.Context,
	command ArchiveGoalCommand,
) (*domain.Goal, error) {
	goal, err := s.loadForUpdate(
		ctx,
		command.GoalID,
		command.ExpectedRevision,
	)
	if err != nil {
		return nil, err
	}

	previousRevision := goal.Revision()

	if err := goal.Archive(s.clock.Now()); err != nil {
		return nil, fmt.Errorf(
			"archive goal: %w",
			err,
		)
	}

	if goal.Revision() == previousRevision {
		return goal, nil
	}

	if err := s.repository.Save(
		ctx,
		goal,
		previousRevision,
	); err != nil {
		return nil, fmt.Errorf(
			"persist archived goal: %w",
			err,
		)
	}

	return goal, nil
}

// RestoreGoal restores an archived goal.
func (s *Service) RestoreGoal(
	ctx context.Context,
	command RestoreGoalCommand,
) (*domain.Goal, error) {
	goal, err := s.loadForUpdate(
		ctx,
		command.GoalID,
		command.ExpectedRevision,
	)
	if err != nil {
		return nil, err
	}

	previousRevision := goal.Revision()

	if err := goal.Restore(s.clock.Now()); err != nil {
		return nil, fmt.Errorf(
			"restore goal: %w",
			err,
		)
	}

	if goal.Revision() == previousRevision {
		return goal, nil
	}

	if err := s.repository.Save(
		ctx,
		goal,
		previousRevision,
	); err != nil {
		return nil, fmt.Errorf(
			"persist restored goal: %w",
			err,
		)
	}

	return goal, nil
}

func (s *Service) validateActiveLifeArea(
	ctx context.Context,
	areaID id.UUID,
) error {
	if areaID.IsZero() {
		return domain.ErrInvalidGoalAreaID
	}

	area, err := s.lifeAreas.FindLifeArea(
		ctx,
		areaID,
	)

	if errors.Is(err, ports.ErrLifeAreaNotFound) {
		return fmt.Errorf(
			"%w: %s",
			ErrGoalLifeAreaNotFound,
			areaID.String(),
		)
	}

	if err != nil {
		return fmt.Errorf(
			"validate goal life area: %w",
			err,
		)
	}

	if area.ID.IsZero() || area.ID != areaID {
		return ErrInvalidLifeAreaServiceResult
	}

	if area.Archived {
		return fmt.Errorf(
			"%w: %s",
			ErrGoalLifeAreaArchived,
			areaID.String(),
		)
	}

	return nil
}

func (s *Service) loadForUpdate(
	ctx context.Context,
	goalID id.UUID,
	expectedRevision int64,
) (*domain.Goal, error) {
	if err := validateContext(ctx); err != nil {
		return nil, err
	}

	if goalID.IsZero() {
		return nil, domain.ErrInvalidGoalID
	}

	if expectedRevision < 1 {
		return nil, errors.New(
			"expected goal revision must be positive",
		)
	}

	goal, err := s.repository.FindByID(
		ctx,
		goalID,
	)
	if err != nil {
		return nil, fmt.Errorf(
			"retrieve goal for update: %w",
			err,
		)
	}

	if goal.Revision() != expectedRevision {
		return nil, fmt.Errorf(
			"%w: expected %d, actual %d",
			ports.ErrGoalRevisionConflict,
			expectedRevision,
			goal.Revision(),
		)
	}

	return goal, nil
}

func validateContext(ctx context.Context) error {
	if ctx == nil {
		return errors.New(
			"application context cannot be nil",
		)
	}

	return ctx.Err()
}
