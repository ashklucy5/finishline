package application

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/features/availability/domain"
	"github.com/ashklucy5/finishline/backend/internal/features/availability/ports"
	sharedclock "github.com/ashklucy5/finishline/backend/internal/shared/clock"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type fixedClock struct {
	now time.Time
}

func (c fixedClock) Now() time.Time {
	return c.now
}

type memoryRepository struct {
	rules map[id.UUID]*domain.AvailabilityRule
}

func newMemoryRepository() *memoryRepository {
	return &memoryRepository{
		rules: make(map[id.UUID]*domain.AvailabilityRule),
	}
}

func (r *memoryRepository) Create(
	_ context.Context,
	rule *domain.AvailabilityRule,
) error {
	if _, exists := r.rules[rule.ID()]; exists {
		return errors.New("duplicate availability rule")
	}
	r.rules[rule.ID()] = rule.Clone()
	return nil
}

func (r *memoryRepository) FindByID(
	_ context.Context,
	ruleID id.UUID,
) (*domain.AvailabilityRule, error) {
	rule, exists := r.rules[ruleID]
	if !exists {
		return nil, ports.ErrAvailabilityRuleNotFound
	}
	return rule.Clone(), nil
}

func (r *memoryRepository) List(
	_ context.Context,
	options ports.ListOptions,
) ([]*domain.AvailabilityRule, error) {
	result := make([]*domain.AvailabilityRule, 0)

	for _, rule := range r.rules {
		if !options.IncludeArchived && rule.IsArchived() {
			continue
		}
		if options.Weekday != nil &&
			rule.Weekday() != *options.Weekday {
			continue
		}
		result = append(result, rule.Clone())
	}

	if options.Offset >= len(result) {
		return []*domain.AvailabilityRule{}, nil
	}

	result = result[options.Offset:]

	if len(result) > options.Limit {
		result = result[:options.Limit]
	}

	return result, nil
}

func (r *memoryRepository) Save(
	_ context.Context,
	rule *domain.AvailabilityRule,
	expectedRevision int64,
) error {
	current, exists := r.rules[rule.ID()]
	if !exists {
		return ports.ErrAvailabilityRuleNotFound
	}
	if current.Revision() != expectedRevision {
		return ports.ErrAvailabilityRuleRevisionConflict
	}

	r.rules[rule.ID()] = rule.Clone()
	return nil
}

var _ ports.Repository = (*memoryRepository)(nil)
var _ sharedclock.Clock = fixedClock{}

func newServiceForTest(
	t *testing.T,
) (*Service, *memoryRepository, *fixedClock) {
	t.Helper()

	clock := &fixedClock{
		now: time.Date(
			2026,
			time.December,
			8,
			10,
			0,
			0,
			0,
			time.UTC,
		),
	}

	repository := newMemoryRepository()

	service, err := NewService(repository, clock)
	if err != nil {
		t.Fatalf("NewService: %v", err)
	}

	return service, repository, clock
}

func TestCreateAvailabilityRule(t *testing.T) {
	service, _, _ := newServiceForTest(t)

	rule, err := service.CreateAvailabilityRule(
		context.Background(),
		CreateAvailabilityRuleCommand{
			Weekday:       time.Monday,
			StartTime:     " 09:00 ",
			EndTime:       "17:00",
			TimeZone:      "UTC",
			EffectiveFrom: "2026-12-01",
		},
	)
	if err != nil {
		t.Fatalf("CreateAvailabilityRule: %v", err)
	}

	if rule.ID().IsZero() {
		t.Fatal("created rule has zero ID")
	}
	if rule.Revision() != 1 {
		t.Fatalf("revision = %d, want 1", rule.Revision())
	}
	if rule.StartTime() != "09:00" {
		t.Fatalf("start time = %q, want normalized 09:00", rule.StartTime())
	}
}

func TestUpdateAvailabilityRuleUsesOptimisticRevision(t *testing.T) {
	service, _, clock := newServiceForTest(t)
	ctx := context.Background()

	rule, err := service.CreateAvailabilityRule(
		ctx,
		CreateAvailabilityRuleCommand{
			Weekday:       time.Monday,
			StartTime:     "09:00",
			EndTime:       "17:00",
			TimeZone:      "UTC",
			EffectiveFrom: "2026-12-01",
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	clock.now = clock.now.Add(time.Minute)

	updated, err := service.UpdateAvailabilityRule(
		ctx,
		UpdateAvailabilityRuleCommand{
			RuleID:           rule.ID(),
			ExpectedRevision: 1,
			Weekday:          time.Monday,
			StartTime:        "10:00",
			EndTime:          "18:00",
			TimeZone:         "UTC",
			EffectiveFrom:    "2026-12-01",
		},
	)
	if err != nil {
		t.Fatalf("UpdateAvailabilityRule: %v", err)
	}

	if updated.Revision() != 2 {
		t.Fatalf("revision = %d, want 2", updated.Revision())
	}

	_, err = service.UpdateAvailabilityRule(
		ctx,
		UpdateAvailabilityRuleCommand{
			RuleID:           rule.ID(),
			ExpectedRevision: 1,
			Weekday:          time.Monday,
			StartTime:        "11:00",
			EndTime:          "19:00",
			TimeZone:         "UTC",
			EffectiveFrom:    "2026-12-01",
		},
	)

	if !errors.Is(
		err,
		ports.ErrAvailabilityRuleRevisionConflict,
	) {
		t.Fatalf("stale update error = %v, want revision conflict", err)
	}
}

func TestArchiveAndRestoreAvailabilityRule(t *testing.T) {
	service, repository, clock := newServiceForTest(t)
	ctx := context.Background()

	rule, err := service.CreateAvailabilityRule(
		ctx,
		CreateAvailabilityRuleCommand{
			Weekday:       time.Tuesday,
			StartTime:     "09:00",
			EndTime:       "17:00",
			TimeZone:      "UTC",
			EffectiveFrom: "2026-12-01",
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	clock.now = clock.now.Add(time.Minute)

	archived, err := service.ArchiveAvailabilityRule(
		ctx,
		ArchiveAvailabilityRuleCommand{
			RuleID:           rule.ID(),
			ExpectedRevision: 1,
		},
	)
	if err != nil {
		t.Fatalf("ArchiveAvailabilityRule: %v", err)
	}

	if !archived.IsArchived() || archived.Revision() != 2 {
		t.Fatalf(
			"archive state = %t, revision = %d",
			archived.IsArchived(),
			archived.Revision(),
		)
	}

	active, err := service.ListAvailabilityRules(
		ctx,
		ListAvailabilityRulesQuery{},
	)
	if err != nil {
		t.Fatal(err)
	}
	if len(active) != 0 {
		t.Fatalf("active list length = %d, want 0", len(active))
	}

	all, err := service.ListAvailabilityRules(
		ctx,
		ListAvailabilityRulesQuery{
			IncludeArchived: true,
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 1 {
		t.Fatalf("include-archived list length = %d, want 1", len(all))
	}

	clock.now = clock.now.Add(time.Minute)

	restored, err := service.RestoreAvailabilityRule(
		ctx,
		RestoreAvailabilityRuleCommand{
			RuleID:           rule.ID(),
			ExpectedRevision: 2,
		},
	)
	if err != nil {
		t.Fatalf("RestoreAvailabilityRule: %v", err)
	}

	if restored.IsArchived() || restored.Revision() != 3 {
		t.Fatalf(
			"restore state = %t, revision = %d",
			restored.IsArchived(),
			restored.Revision(),
		)
	}

	persisted, err := repository.FindByID(ctx, rule.ID())
	if err != nil {
		t.Fatal(err)
	}
	if persisted.Revision() != 3 || persisted.IsArchived() {
		t.Fatal("restored rule was not persisted")
	}
}

func TestListAvailabilityRulesValidatesPaginationAndWeekday(t *testing.T) {
	service, _, _ := newServiceForTest(t)
	ctx := context.Background()

	if _, err := service.ListAvailabilityRules(
		ctx,
		ListAvailabilityRulesQuery{Limit: 201},
	); !errors.Is(err, ErrAvailabilityRulePageSize) {
		t.Fatalf("page size error = %v", err)
	}

	if _, err := service.ListAvailabilityRules(
		ctx,
		ListAvailabilityRulesQuery{Offset: -1},
	); !errors.Is(err, ErrAvailabilityRuleOffset) {
		t.Fatalf("offset error = %v", err)
	}

	invalidWeekday := time.Weekday(7)

	if _, err := service.ListAvailabilityRules(
		ctx,
		ListAvailabilityRulesQuery{
			Weekday: &invalidWeekday,
		},
	); !errors.Is(err, domain.ErrInvalidAvailabilityWeekday) {
		t.Fatalf("weekday error = %v", err)
	}
}

func TestCreateAvailabilityRuleRejectsInvalidDefinition(t *testing.T) {
	service, _, _ := newServiceForTest(t)

	_, err := service.CreateAvailabilityRule(
		context.Background(),
		CreateAvailabilityRuleCommand{
			Weekday:       time.Monday,
			StartTime:     "18:00",
			EndTime:       "09:00",
			TimeZone:      "UTC",
			EffectiveFrom: "2026-12-01",
		},
	)

	if !errors.Is(err, domain.ErrInvalidAvailabilityWindow) {
		t.Fatalf("error = %v, want invalid window", err)
	}
}
