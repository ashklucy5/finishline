package application

import (
	"context"
	"errors"
	"sort"
	"testing"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/features/goals/domain"
	"github.com/ashklucy5/finishline/backend/internal/features/goals/ports"
	sharedclock "github.com/ashklucy5/finishline/backend/internal/shared/clock"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type goalFixedClock struct {
	now time.Time
}

func (c goalFixedClock) Now() time.Time {
	return c.now
}

type goalMemoryRepository struct {
	items map[id.UUID]*domain.Goal
}

func newGoalMemoryRepository() *goalMemoryRepository {
	return &goalMemoryRepository{
		items: make(map[id.UUID]*domain.Goal),
	}
}

func cloneGoal(goal *domain.Goal) (*domain.Goal, error) {
	return domain.ReconstituteGoal(goal.Snapshot())
}

func (r *goalMemoryRepository) Create(
	_ context.Context,
	goal *domain.Goal,
) error {
	copy, err := cloneGoal(goal)
	if err != nil {
		return err
	}

	r.items[goal.ID()] = copy
	return nil
}

func (r *goalMemoryRepository) FindByID(
	_ context.Context,
	goalID id.UUID,
) (*domain.Goal, error) {
	goal, exists := r.items[goalID]
	if !exists {
		return nil, ports.ErrGoalNotFound
	}

	return cloneGoal(goal)
}

func (r *goalMemoryRepository) List(
	_ context.Context,
	options ports.ListOptions,
) ([]*domain.Goal, error) {
	goals := make([]*domain.Goal, 0)

	for _, stored := range r.items {
		if !options.IncludeArchived && stored.IsArchived() {
			continue
		}

		if options.AreaID != nil &&
			stored.AreaID() != *options.AreaID {
			continue
		}

		if options.Status != nil &&
			stored.Status() != *options.Status {
			continue
		}

		if options.Priority != nil &&
			stored.Priority() != *options.Priority {
			continue
		}

		copy, err := cloneGoal(stored)
		if err != nil {
			return nil, err
		}

		goals = append(goals, copy)
	}

	sort.Slice(goals, func(i, j int) bool {
		if goals[i].UpdatedAt().Equal(goals[j].UpdatedAt()) {
			return goals[i].ID().String() <
				goals[j].ID().String()
		}

		return goals[i].UpdatedAt().After(
			goals[j].UpdatedAt(),
		)
	})

	if options.Offset >= len(goals) {
		return []*domain.Goal{}, nil
	}

	end := options.Offset + options.Limit
	if end > len(goals) {
		end = len(goals)
	}

	return goals[options.Offset:end], nil
}

func (r *goalMemoryRepository) Save(
	_ context.Context,
	goal *domain.Goal,
	expectedRevision int64,
) error {
	stored, exists := r.items[goal.ID()]
	if !exists {
		return ports.ErrGoalNotFound
	}

	if stored.Revision() != expectedRevision {
		return ports.ErrGoalRevisionConflict
	}

	copy, err := cloneGoal(goal)
	if err != nil {
		return err
	}

	r.items[goal.ID()] = copy
	return nil
}

// goalLifeAreaServiceStub implements the Goals-owned LifeAreaReader port.
type goalLifeAreaServiceStub struct {
	areas map[id.UUID]ports.LifeAreaReference
	err   error
	calls int
}

func newGoalLifeAreaServiceStub() *goalLifeAreaServiceStub {
	return &goalLifeAreaServiceStub{
		areas: make(map[id.UUID]ports.LifeAreaReference),
	}
}

func (s *goalLifeAreaServiceStub) FindLifeArea(
	_ context.Context,
	areaID id.UUID,
) (ports.LifeAreaReference, error) {
	s.calls++

	if s.err != nil {
		return ports.LifeAreaReference{}, s.err
	}

	area, exists := s.areas[areaID]
	if !exists {
		return ports.LifeAreaReference{},
			ports.ErrLifeAreaNotFound
	}

	return area, nil
}

var _ ports.Repository = (*goalMemoryRepository)(nil)
var _ ports.LifeAreaReader = (*goalLifeAreaServiceStub)(nil)
var _ sharedclock.Clock = goalFixedClock{}

func goalApplicationTestTime() time.Time {
	return time.Date(
		2026,
		time.December,
		2,
		10,
		0,
		0,
		0,
		time.UTC,
	)
}

func newGoalTestArea(
	t *testing.T,
	now time.Time,
	archived bool,
) ports.LifeAreaReference {
	t.Helper()

	areaID, err := id.NewUUIDv7At(
		now.Add(-time.Hour),
	)
	if err != nil {
		t.Fatal(err)
	}

	return ports.LifeAreaReference{
		ID:       areaID,
		Archived: archived,
	}
}

func newGoalTestService(
	t *testing.T,
) (
	*Service,
	*goalMemoryRepository,
	*goalLifeAreaServiceStub,
	ports.LifeAreaReference,
) {
	t.Helper()

	now := goalApplicationTestTime()

	repository := newGoalMemoryRepository()
	lifeAreas := newGoalLifeAreaServiceStub()
	area := newGoalTestArea(t, now, false)

	lifeAreas.areas[area.ID] = area

	service, err := NewService(
		repository,
		lifeAreas,
		goalFixedClock{now: now},
	)
	if err != nil {
		t.Fatalf("construct goal service: %v", err)
	}

	return service, repository, lifeAreas, area
}

func TestNewGoalServiceRequiresDependencies(t *testing.T) {
	now := goalApplicationTestTime()
	clock := goalFixedClock{now: now}

	if _, err := NewService(
		nil,
		newGoalLifeAreaServiceStub(),
		clock,
	); err == nil {
		t.Fatal("expected repository validation error")
	}

	if _, err := NewService(
		newGoalMemoryRepository(),
		nil,
		clock,
	); err == nil {
		t.Fatal("expected life areas reader validation error")
	}

	if _, err := NewService(
		newGoalMemoryRepository(),
		newGoalLifeAreaServiceStub(),
		nil,
	); err == nil {
		t.Fatal("expected clock validation error")
	}
}

func TestCreateAndRetrieveGoal(t *testing.T) {
	service, _, lifeAreas, area := newGoalTestService(t)

	goal, err := service.CreateGoal(
		context.Background(),
		CreateGoalCommand{
			AreaID:          area.ID,
			Title:           "Complete degree",
			Outcome:         "Graduate successfully",
			SuccessCriteria: "Complete all required credits",
			Priority:        domain.PriorityP2,
		},
	)
	if err != nil {
		t.Fatalf("create goal: %v", err)
	}

	if lifeAreas.calls != 1 {
		t.Fatalf("life area checks = %d, want 1", lifeAreas.calls)
	}

	if goal.Status() != domain.StatusDraft {
		t.Fatalf("status = %q, want draft", goal.Status())
	}

	loaded, err := service.GetGoal(
		context.Background(),
		goal.ID(),
	)
	if err != nil {
		t.Fatalf("retrieve goal: %v", err)
	}

	if loaded.Title() != goal.Title() ||
		loaded.AreaID() != area.ID {
		t.Fatal("retrieved goal does not match created goal")
	}
}

func TestCreateGoalRejectsMissingLifeArea(t *testing.T) {
	service, _, lifeAreas, area := newGoalTestService(t)
	lifeAreas.err = ports.ErrLifeAreaNotFound

	_, err := service.CreateGoal(
		context.Background(),
		CreateGoalCommand{
			AreaID: area.ID,
			Title:  "Complete degree",
		},
	)

	if !errors.Is(err, ErrGoalLifeAreaNotFound) {
		t.Fatalf("got %v, want ErrGoalLifeAreaNotFound", err)
	}
}

func TestCreateGoalRejectsArchivedLifeArea(t *testing.T) {
	service, _, lifeAreas, _ := newGoalTestService(t)

	archived := newGoalTestArea(
		t,
		goalApplicationTestTime(),
		true,
	)
	lifeAreas.areas[archived.ID] = archived

	_, err := service.CreateGoal(
		context.Background(),
		CreateGoalCommand{
			AreaID: archived.ID,
			Title:  "Complete degree",
		},
	)

	if !errors.Is(err, ErrGoalLifeAreaArchived) {
		t.Fatalf("got %v, want ErrGoalLifeAreaArchived", err)
	}
}

func TestCreateGoalPropagatesLifeAreaServiceError(t *testing.T) {
	service, _, lifeAreas, area := newGoalTestService(t)

	expected := errors.New("life area storage unavailable")
	lifeAreas.err = expected

	_, err := service.CreateGoal(
		context.Background(),
		CreateGoalCommand{
			AreaID: area.ID,
			Title:  "Complete degree",
		},
	)

	if !errors.Is(err, expected) {
		t.Fatalf("got %v, want underlying service error", err)
	}
}

func TestCreateGoalRejectsMismatchedLifeAreaReference(t *testing.T) {
	service, _, lifeAreas, area := newGoalTestService(t)

	other := newGoalTestArea(
		t,
		goalApplicationTestTime().Add(2*time.Hour),
		false,
	)
	lifeAreas.areas[area.ID] = other

	_, err := service.CreateGoal(
		context.Background(),
		CreateGoalCommand{
			AreaID: area.ID,
			Title:  "Complete degree",
		},
	)

	if !errors.Is(err, ErrInvalidLifeAreaServiceResult) {
		t.Fatalf("got %v, want ErrInvalidLifeAreaServiceResult", err)
	}
}

func TestUpdateGoal(t *testing.T) {
	service, _, _, area := newGoalTestService(t)

	created, err := service.CreateGoal(
		context.Background(),
		CreateGoalCommand{
			AreaID:   area.ID,
			Title:    "Complete degree",
			Priority: domain.PriorityP2,
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	updated, err := service.UpdateGoal(
		context.Background(),
		UpdateGoalCommand{
			GoalID:           created.ID(),
			ExpectedRevision: 1,
			AreaID:           area.ID,
			Title:            "Complete master's degree",
			Outcome:          "Graduate successfully",
			SuccessCriteria:  "Complete all required credits",
			Priority:         domain.PriorityP1,
		},
	)
	if err != nil {
		t.Fatalf("update goal: %v", err)
	}

	if updated.Title() != "Complete master's degree" {
		t.Fatalf("title = %q", updated.Title())
	}

	if updated.Revision() != 2 {
		t.Fatalf("revision = %d, want 2", updated.Revision())
	}
}

func TestUpdateGoalRejectsStaleRevision(t *testing.T) {
	service, _, _, area := newGoalTestService(t)

	created, err := service.CreateGoal(
		context.Background(),
		CreateGoalCommand{
			AreaID: area.ID,
			Title:  "Complete degree",
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	_, err = service.UpdateGoal(
		context.Background(),
		UpdateGoalCommand{
			GoalID:           created.ID(),
			ExpectedRevision: 2,
			AreaID:           area.ID,
			Title:            "New title",
			Priority:         domain.DefaultPriority,
		},
	)

	if !errors.Is(err, ports.ErrGoalRevisionConflict) {
		t.Fatalf("got %v, want ErrGoalRevisionConflict", err)
	}
}

func TestUpdateGoalRequiresActiveDestination(t *testing.T) {
	service, _, lifeAreas, area := newGoalTestService(t)

	created, err := service.CreateGoal(
		context.Background(),
		CreateGoalCommand{
			AreaID: area.ID,
			Title:  "Complete degree",
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	archived := newGoalTestArea(
		t,
		goalApplicationTestTime(),
		true,
	)
	lifeAreas.areas[archived.ID] = archived

	_, err = service.UpdateGoal(
		context.Background(),
		UpdateGoalCommand{
			GoalID:           created.ID(),
			ExpectedRevision: 1,
			AreaID:           archived.ID,
			Title:            created.Title(),
			Outcome:          created.Outcome(),
			SuccessCriteria:  created.SuccessCriteria(),
			TargetDate:       created.TargetDate(),
			Priority:         created.Priority(),
		},
	)

	if !errors.Is(err, ErrGoalLifeAreaArchived) {
		t.Fatalf("got %v, want ErrGoalLifeAreaArchived", err)
	}
}

func TestUpdateGoalDoesNotRevalidateUnchangedLifeArea(t *testing.T) {
	service, _, lifeAreas, area := newGoalTestService(t)

	created, err := service.CreateGoal(
		context.Background(),
		CreateGoalCommand{
			AreaID: area.ID,
			Title:  "Complete degree",
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	previousCalls := lifeAreas.calls

	_, err = service.UpdateGoal(
		context.Background(),
		UpdateGoalCommand{
			GoalID:           created.ID(),
			ExpectedRevision: 1,
			AreaID:           area.ID,
			Title:            "Complete master's degree",
			Priority:         created.Priority(),
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	if lifeAreas.calls != previousCalls {
		t.Fatal("unchanged life area was unnecessarily revalidated")
	}
}

func TestChangeGoalStatus(t *testing.T) {
	service, _, _, area := newGoalTestService(t)

	created, err := service.CreateGoal(
		context.Background(),
		CreateGoalCommand{
			AreaID: area.ID,
			Title:  "Complete degree",
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	active, err := service.ChangeGoalStatus(
		context.Background(),
		ChangeGoalStatusCommand{
			GoalID:           created.ID(),
			ExpectedRevision: 1,
			Status:           domain.StatusActive,
		},
	)
	if err != nil {
		t.Fatalf("activate goal: %v", err)
	}

	if active.Status() != domain.StatusActive ||
		active.Revision() != 2 {
		t.Fatal("goal activation failed")
	}

	completed, err := service.ChangeGoalStatus(
		context.Background(),
		ChangeGoalStatusCommand{
			GoalID:           created.ID(),
			ExpectedRevision: 2,
			Status:           domain.StatusCompleted,
		},
	)
	if err != nil {
		t.Fatalf("complete goal: %v", err)
	}

	if completed.Status() != domain.StatusCompleted {
		t.Fatal("goal completion failed")
	}
}

func TestChangeGoalStatusRejectsInvalidTransition(t *testing.T) {
	service, _, _, area := newGoalTestService(t)

	created, err := service.CreateGoal(
		context.Background(),
		CreateGoalCommand{
			AreaID: area.ID,
			Title:  "Complete degree",
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	_, err = service.ChangeGoalStatus(
		context.Background(),
		ChangeGoalStatusCommand{
			GoalID:           created.ID(),
			ExpectedRevision: 1,
			Status:           domain.StatusCompleted,
		},
	)

	if !errors.Is(err, domain.ErrInvalidGoalTransition) {
		t.Fatalf("got %v, want ErrInvalidGoalTransition", err)
	}
}

func TestArchiveAndRestoreGoal(t *testing.T) {
	service, _, _, area := newGoalTestService(t)

	created, err := service.CreateGoal(
		context.Background(),
		CreateGoalCommand{
			AreaID: area.ID,
			Title:  "Complete degree",
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	archived, err := service.ArchiveGoal(
		context.Background(),
		ArchiveGoalCommand{
			GoalID:           created.ID(),
			ExpectedRevision: 1,
		},
	)
	if err != nil {
		t.Fatalf("archive goal: %v", err)
	}

	if !archived.IsArchived() || archived.Revision() != 2 {
		t.Fatal("goal archive failed")
	}

	restored, err := service.RestoreGoal(
		context.Background(),
		RestoreGoalCommand{
			GoalID:           created.ID(),
			ExpectedRevision: 2,
		},
	)
	if err != nil {
		t.Fatalf("restore goal: %v", err)
	}

	if restored.IsArchived() || restored.Revision() != 3 {
		t.Fatal("goal restore failed")
	}
}

func TestListGoalsValidatesFilters(t *testing.T) {
	service, _, _, _ := newGoalTestService(t)

	invalidStatus := domain.Status("unknown")

	_, err := service.ListGoals(
		context.Background(),
		ListGoalsQuery{
			Status: &invalidStatus,
		},
	)

	if !errors.Is(err, domain.ErrInvalidGoalStatus) {
		t.Fatalf("got %v, want ErrInvalidGoalStatus", err)
	}

	invalidPriority := domain.Priority(9)

	_, err = service.ListGoals(
		context.Background(),
		ListGoalsQuery{
			Priority: &invalidPriority,
		},
	)

	if !errors.Is(err, domain.ErrInvalidGoalPriority) {
		t.Fatalf("got %v, want ErrInvalidGoalPriority", err)
	}
}

func TestListGoalsValidatesPagination(t *testing.T) {
	service, _, _, _ := newGoalTestService(t)

	_, err := service.ListGoals(
		context.Background(),
		ListGoalsQuery{
			Limit: 201,
		},
	)
	if err == nil {
		t.Fatal("expected page size validation error")
	}

	_, err = service.ListGoals(
		context.Background(),
		ListGoalsQuery{
			Offset: -1,
		},
	)
	if err == nil {
		t.Fatal("expected offset validation error")
	}
}

func TestGoalServiceRejectsNilContext(t *testing.T) {
	service, _, _, _ := newGoalTestService(t)

	var nilContext context.Context

	_, err := service.ListGoals(
		nilContext,
		ListGoalsQuery{},
	)

	if err == nil {
		t.Fatal("expected nil context error")
	}
}
