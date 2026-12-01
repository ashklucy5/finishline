package goals

import (
	"context"

	goalsapplication "github.com/ashklucy5/finishline/backend/internal/features/goals/application"
	"github.com/ashklucy5/finishline/backend/internal/features/goals/domain"
	"github.com/ashklucy5/finishline/backend/internal/features/goals/ports"
	sharedclock "github.com/ashklucy5/finishline/backend/internal/shared/clock"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

// Public domain contract.
type Goal = domain.Goal
type GoalStatus = domain.Status
type GoalPriority = domain.Priority

// Public application commands and queries.
type CreateGoalCommand = goalsapplication.CreateGoalCommand
type UpdateGoalCommand = goalsapplication.UpdateGoalCommand
type ChangeGoalStatusCommand = goalsapplication.ChangeGoalStatusCommand
type ArchiveGoalCommand = goalsapplication.ArchiveGoalCommand
type RestoreGoalCommand = goalsapplication.RestoreGoalCommand
type ListGoalsQuery = goalsapplication.ListGoalsQuery

// Service defines the public application contract of Goals.
type Service interface {
	CreateGoal(
		ctx context.Context,
		command CreateGoalCommand,
	) (*Goal, error)

	GetGoal(
		ctx context.Context,
		goalID id.UUID,
	) (*Goal, error)

	ListGoals(
		ctx context.Context,
		query ListGoalsQuery,
	) ([]*Goal, error)

	UpdateGoal(
		ctx context.Context,
		command UpdateGoalCommand,
	) (*Goal, error)

	ChangeGoalStatus(
		ctx context.Context,
		command ChangeGoalStatusCommand,
	) (*Goal, error)

	ArchiveGoal(
		ctx context.Context,
		command ArchiveGoalCommand,
	) (*Goal, error)

	RestoreGoal(
		ctx context.Context,
		command RestoreGoalCommand,
	) (*Goal, error)
}

type Module struct {
	service Service
}

var _ Service = (*goalsapplication.Service)(nil)

// NewModule constructs Goals using injected ports.
func NewModule(
	repository ports.Repository,
	lifeAreas ports.LifeAreaReader,
	clock sharedclock.Clock,
) (*Module, error) {
	service, err := goalsapplication.NewService(
		repository,
		lifeAreas,
		clock,
	)
	if err != nil {
		return nil, err
	}

	return &Module{
		service: service,
	}, nil
}

// Service exposes the public application contract.
func (m *Module) Service() Service {
	if m == nil {
		return nil
	}

	return m.service
}
