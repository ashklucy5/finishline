package application

import (
	"context"
	"errors"
	"fmt"

	"github.com/ashklucy5/finishline/backend/internal/features/availability/domain"
	"github.com/ashklucy5/finishline/backend/internal/features/availability/ports"
	sharedclock "github.com/ashklucy5/finishline/backend/internal/shared/clock"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

const (
	defaultPageSize = 50
	maximumPageSize = 200
)

var (
	ErrAvailabilityRulePageSize = errors.New(
		"availability rule page size must be between 1 and 200",
	)
	ErrAvailabilityRuleOffset = errors.New(
		"availability rule offset cannot be negative",
	)
	ErrExpectedAvailabilityRuleRevision = errors.New(
		"expected availability rule revision must be positive",
	)
)

type Service struct {
	repository ports.Repository
	clock      sharedclock.Clock
}

func NewService(
	repository ports.Repository,
	clock sharedclock.Clock,
) (*Service, error) {
	if repository == nil {
		return nil, errors.New("availability rule repository is required")
	}
	if clock == nil {
		return nil, errors.New("application clock is required")
	}

	return &Service{
		repository: repository,
		clock:      clock,
	}, nil
}

func (s *Service) CreateAvailabilityRule(
	ctx context.Context,
	command CreateAvailabilityRuleCommand,
) (*domain.AvailabilityRule, error) {
	if err := validateContext(ctx); err != nil {
		return nil, err
	}

	now := s.clock.Now()
	if now.IsZero() {
		return nil, domain.ErrInvalidAvailabilityTimestamp
	}

	ruleID, err := id.NewUUIDv7At(now)
	if err != nil {
		return nil, fmt.Errorf(
			"generate availability rule identifier: %w",
			err,
		)
	}

	rule, err := domain.NewPersistedAvailabilityRule(
		ruleID,
		command.Params(),
		now,
	)
	if err != nil {
		return nil, fmt.Errorf("create availability rule: %w", err)
	}

	if err := s.repository.Create(ctx, rule); err != nil {
		return nil, fmt.Errorf("persist availability rule: %w", err)
	}

	return rule, nil
}

func (s *Service) GetAvailabilityRule(
	ctx context.Context,
	ruleID id.UUID,
) (*domain.AvailabilityRule, error) {
	if err := validateContext(ctx); err != nil {
		return nil, err
	}
	if ruleID.IsZero() {
		return nil, domain.ErrInvalidAvailabilityRuleID
	}

	rule, err := s.repository.FindByID(ctx, ruleID)
	if err != nil {
		return nil, fmt.Errorf("retrieve availability rule: %w", err)
	}

	return rule, nil
}

func (s *Service) ListAvailabilityRules(
	ctx context.Context,
	query ListAvailabilityRulesQuery,
) ([]*domain.AvailabilityRule, error) {
	if err := validateContext(ctx); err != nil {
		return nil, err
	}

	if query.Limit == 0 {
		query.Limit = defaultPageSize
	}
	if query.Limit < 1 || query.Limit > maximumPageSize {
		return nil, ErrAvailabilityRulePageSize
	}
	if query.Offset < 0 {
		return nil, ErrAvailabilityRuleOffset
	}
	if query.Weekday != nil &&
		(*query.Weekday < 0 || *query.Weekday > 6) {
		return nil, domain.ErrInvalidAvailabilityWeekday
	}

	rules, err := s.repository.List(ctx, ports.ListOptions{
		Weekday:         query.Weekday,
		IncludeArchived: query.IncludeArchived,
		Limit:           query.Limit,
		Offset:          query.Offset,
	})
	if err != nil {
		return nil, fmt.Errorf("list availability rules: %w", err)
	}

	return rules, nil
}

func (s *Service) UpdateAvailabilityRule(
	ctx context.Context,
	command UpdateAvailabilityRuleCommand,
) (*domain.AvailabilityRule, error) {
	rule, err := s.loadForUpdate(
		ctx,
		command.RuleID,
		command.ExpectedRevision,
	)
	if err != nil {
		return nil, err
	}

	previousRevision := rule.Revision()

	if err := rule.UpdateDetails(
		command.Params(),
		s.clock.Now(),
	); err != nil {
		return nil, fmt.Errorf("update availability rule: %w", err)
	}

	if rule.Revision() == previousRevision {
		return rule, nil
	}

	if err := s.repository.Save(
		ctx,
		rule,
		previousRevision,
	); err != nil {
		return nil, fmt.Errorf("persist availability rule update: %w", err)
	}

	return rule, nil
}

func (s *Service) ArchiveAvailabilityRule(
	ctx context.Context,
	command ArchiveAvailabilityRuleCommand,
) (*domain.AvailabilityRule, error) {
	rule, err := s.loadForUpdate(
		ctx,
		command.RuleID,
		command.ExpectedRevision,
	)
	if err != nil {
		return nil, err
	}

	previousRevision := rule.Revision()

	if err := rule.Archive(s.clock.Now()); err != nil {
		return nil, fmt.Errorf("archive availability rule: %w", err)
	}

	if rule.Revision() == previousRevision {
		return rule, nil
	}

	if err := s.repository.Save(
		ctx,
		rule,
		previousRevision,
	); err != nil {
		return nil, fmt.Errorf("persist archived availability rule: %w", err)
	}

	return rule, nil
}

func (s *Service) RestoreAvailabilityRule(
	ctx context.Context,
	command RestoreAvailabilityRuleCommand,
) (*domain.AvailabilityRule, error) {
	rule, err := s.loadForUpdate(
		ctx,
		command.RuleID,
		command.ExpectedRevision,
	)
	if err != nil {
		return nil, err
	}

	previousRevision := rule.Revision()

	if err := rule.Restore(s.clock.Now()); err != nil {
		return nil, fmt.Errorf("restore availability rule: %w", err)
	}

	if rule.Revision() == previousRevision {
		return rule, nil
	}

	if err := s.repository.Save(
		ctx,
		rule,
		previousRevision,
	); err != nil {
		return nil, fmt.Errorf("persist restored availability rule: %w", err)
	}

	return rule, nil
}

func (s *Service) loadForUpdate(
	ctx context.Context,
	ruleID id.UUID,
	expectedRevision int64,
) (*domain.AvailabilityRule, error) {
	if err := validateContext(ctx); err != nil {
		return nil, err
	}
	if ruleID.IsZero() {
		return nil, domain.ErrInvalidAvailabilityRuleID
	}
	if expectedRevision < 1 {
		return nil, ErrExpectedAvailabilityRuleRevision
	}

	rule, err := s.repository.FindByID(ctx, ruleID)
	if err != nil {
		return nil, fmt.Errorf(
			"retrieve availability rule for update: %w",
			err,
		)
	}

	if rule.Revision() != expectedRevision {
		return nil, fmt.Errorf(
			"%w: expected %d, actual %d",
			ports.ErrAvailabilityRuleRevisionConflict,
			expectedRevision,
			rule.Revision(),
		)
	}

	return rule, nil
}

func validateContext(ctx context.Context) error {
	if ctx == nil {
		return errors.New("application context cannot be nil")
	}
	return ctx.Err()
}
