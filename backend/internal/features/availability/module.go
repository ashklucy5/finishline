package availability

import (
	"context"

	availabilityapp "github.com/ashklucy5/finishline/backend/internal/features/availability/application"
	"github.com/ashklucy5/finishline/backend/internal/features/availability/domain"
	"github.com/ashklucy5/finishline/backend/internal/features/availability/ports"
	sharedclock "github.com/ashklucy5/finishline/backend/internal/shared/clock"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type AvailabilityRule = domain.AvailabilityRule
type AvailabilityRuleParams = domain.AvailabilityRuleParams

type CreateAvailabilityRuleCommand = availabilityapp.CreateAvailabilityRuleCommand
type UpdateAvailabilityRuleCommand = availabilityapp.UpdateAvailabilityRuleCommand
type ArchiveAvailabilityRuleCommand = availabilityapp.ArchiveAvailabilityRuleCommand
type RestoreAvailabilityRuleCommand = availabilityapp.RestoreAvailabilityRuleCommand
type ListAvailabilityRulesQuery = availabilityapp.ListAvailabilityRulesQuery

type Service interface {
	CreateAvailabilityRule(
		context.Context,
		CreateAvailabilityRuleCommand,
	) (*AvailabilityRule, error)

	GetAvailabilityRule(
		context.Context,
		id.UUID,
	) (*AvailabilityRule, error)

	ListAvailabilityRules(
		context.Context,
		ListAvailabilityRulesQuery,
	) ([]*AvailabilityRule, error)

	UpdateAvailabilityRule(
		context.Context,
		UpdateAvailabilityRuleCommand,
	) (*AvailabilityRule, error)

	ArchiveAvailabilityRule(
		context.Context,
		ArchiveAvailabilityRuleCommand,
	) (*AvailabilityRule, error)

	RestoreAvailabilityRule(
		context.Context,
		RestoreAvailabilityRuleCommand,
	) (*AvailabilityRule, error)
}

type Module struct {
	service Service
}

var _ Service = (*availabilityapp.Service)(nil)

func NewModule(
	repository ports.Repository,
	clock sharedclock.Clock,
) (*Module, error) {
	service, err := availabilityapp.NewService(
		repository,
		clock,
	)
	if err != nil {
		return nil, err
	}

	return &Module{
		service: service,
	}, nil
}

func (m *Module) Service() Service {
	if m == nil {
		return nil
	}

	return m.service
}
