package application

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/features/tasks/domain"
	"github.com/ashklucy5/finishline/backend/internal/features/tasks/ports"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

// ------------------------------------------------------------
// TEST TASK REPOSITORY
// ------------------------------------------------------------

type relationshipMemoryTaskRepository struct {
	tasks map[id.UUID]*domain.Task
}

func newRelationshipMemoryTaskRepository() *relationshipMemoryTaskRepository {
	return &relationshipMemoryTaskRepository{
		tasks: make(map[id.UUID]*domain.Task),
	}
}

func (r *relationshipMemoryTaskRepository) Create(
	ctx context.Context,
	task *domain.Task,
) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	if _, exists := r.tasks[task.ID()]; exists {
		return ports.ErrTaskAlreadyExists
	}

	copy, err := domain.ReconstituteTask(task.Snapshot())
	if err != nil {
		return err
	}

	r.tasks[task.ID()] = copy
	return nil
}

func (r *relationshipMemoryTaskRepository) FindByID(
	ctx context.Context,
	taskID id.UUID,
) (*domain.Task, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	task, exists := r.tasks[taskID]
	if !exists {
		return nil, ports.ErrTaskNotFound
	}

	return domain.ReconstituteTask(task.Snapshot())
}

func (r *relationshipMemoryTaskRepository) Save(
	ctx context.Context,
	task *domain.Task,
	expectedRevision int64,
) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	current, exists := r.tasks[task.ID()]
	if !exists {
		return ports.ErrTaskNotFound
	}

	if current.Revision() != expectedRevision {
		return ports.ErrTaskRevisionConflict
	}

	copy, err := domain.ReconstituteTask(task.Snapshot())
	if err != nil {
		return err
	}

	r.tasks[task.ID()] = copy
	return nil
}

// ------------------------------------------------------------
// TEST GOAL READER
// ------------------------------------------------------------

type relationshipMemoryGoalReader struct {
	references map[id.UUID]ports.GoalReference
}

func (r *relationshipMemoryGoalReader) FindGoal(
	ctx context.Context,
	goalID id.UUID,
) (ports.GoalReference, error) {
	if err := ctx.Err(); err != nil {
		return ports.GoalReference{}, err
	}

	reference, exists := r.references[goalID]
	if !exists {
		return ports.GoalReference{}, domain.ErrTaskGoalNotFound
	}

	return reference, nil
}

// ------------------------------------------------------------
// TEST DELIVERABLE READER
// ------------------------------------------------------------

type relationshipMemoryDeliverableReader struct {
	references map[id.UUID]ports.DeliverableReference
}

func (r *relationshipMemoryDeliverableReader) FindDeliverable(
	ctx context.Context,
	deliverableID id.UUID,
) (ports.DeliverableReference, error) {
	if err := ctx.Err(); err != nil {
		return ports.DeliverableReference{}, err
	}

	reference, exists := r.references[deliverableID]
	if !exists {
		return ports.DeliverableReference{}, domain.ErrTaskDeliverableNotFound
	}

	return reference, nil
}

// ------------------------------------------------------------
// TEST TASK-GOAL REPOSITORY
// ------------------------------------------------------------

type relationshipGoalKey struct {
	taskID id.UUID
	goalID id.UUID
}

type relationshipMemoryGoalLinkRepository struct {
	links map[relationshipGoalKey]*domain.TaskGoalLink
}

func newRelationshipMemoryGoalLinkRepository() *relationshipMemoryGoalLinkRepository {
	return &relationshipMemoryGoalLinkRepository{
		links: make(map[relationshipGoalKey]*domain.TaskGoalLink),
	}
}

func (r *relationshipMemoryGoalLinkRepository) Create(
	ctx context.Context,
	link *domain.TaskGoalLink,
) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	key := relationshipGoalKey{
		taskID: link.TaskID(),
		goalID: link.GoalID(),
	}

	if _, exists := r.links[key]; exists {
		return ports.ErrTaskGoalLinkConflict
	}

	copy, err := domain.ReconstituteTaskGoalLink(link.Snapshot())
	if err != nil {
		return err
	}

	r.links[key] = copy
	return nil
}

func (r *relationshipMemoryGoalLinkRepository) Delete(
	ctx context.Context,
	taskID id.UUID,
	goalID id.UUID,
) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	key := relationshipGoalKey{
		taskID: taskID,
		goalID: goalID,
	}

	if _, exists := r.links[key]; !exists {
		return ports.ErrTaskGoalLinkNotFound
	}

	delete(r.links, key)
	return nil
}

func (r *relationshipMemoryGoalLinkRepository) ListByTaskID(
	ctx context.Context,
	taskID id.UUID,
) ([]*domain.TaskGoalLink, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	result := make([]*domain.TaskGoalLink, 0)

	for _, link := range r.links {
		if link.TaskID() != taskID {
			continue
		}

		copy, err := domain.ReconstituteTaskGoalLink(link.Snapshot())
		if err != nil {
			return nil, err
		}

		result = append(result, copy)
	}

	return result, nil
}

func (r *relationshipMemoryGoalLinkRepository) ListByGoalID(
	ctx context.Context,
	goalID id.UUID,
) ([]*domain.TaskGoalLink, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	result := make([]*domain.TaskGoalLink, 0)

	for _, link := range r.links {
		if link.GoalID() != goalID {
			continue
		}

		copy, err := domain.ReconstituteTaskGoalLink(link.Snapshot())
		if err != nil {
			return nil, err
		}

		result = append(result, copy)
	}

	return result, nil
}

// ------------------------------------------------------------
// TEST TASK-DELIVERABLE REPOSITORY
// ------------------------------------------------------------

type relationshipDeliverableKey struct {
	taskID        id.UUID
	deliverableID id.UUID
}

type relationshipMemoryDeliverableLinkRepository struct {
	links map[relationshipDeliverableKey]*domain.TaskDeliverableLink
}

func newRelationshipMemoryDeliverableLinkRepository() *relationshipMemoryDeliverableLinkRepository {
	return &relationshipMemoryDeliverableLinkRepository{
		links: make(map[relationshipDeliverableKey]*domain.TaskDeliverableLink),
	}
}

func (r *relationshipMemoryDeliverableLinkRepository) Create(
	ctx context.Context,
	link *domain.TaskDeliverableLink,
) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	key := relationshipDeliverableKey{
		taskID:        link.TaskID(),
		deliverableID: link.DeliverableID(),
	}

	if _, exists := r.links[key]; exists {
		return ports.ErrTaskDeliverableLinkConflict
	}

	copy, err := domain.ReconstituteTaskDeliverableLink(link.Snapshot())
	if err != nil {
		return err
	}

	r.links[key] = copy
	return nil
}

func (r *relationshipMemoryDeliverableLinkRepository) UpdateRole(
	ctx context.Context,
	taskID id.UUID,
	deliverableID id.UUID,
	role domain.DeliverableContributionRole,
) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	key := relationshipDeliverableKey{
		taskID:        taskID,
		deliverableID: deliverableID,
	}

	if _, exists := r.links[key]; !exists {
		return ports.ErrTaskDeliverableLinkNotFound
	}

	updated, err := domain.NewTaskDeliverableLink(
		taskID,
		deliverableID,
		role,
	)
	if err != nil {
		return err
	}

	r.links[key] = updated
	return nil
}

func (r *relationshipMemoryDeliverableLinkRepository) Delete(
	ctx context.Context,
	taskID id.UUID,
	deliverableID id.UUID,
) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	key := relationshipDeliverableKey{
		taskID:        taskID,
		deliverableID: deliverableID,
	}

	if _, exists := r.links[key]; !exists {
		return ports.ErrTaskDeliverableLinkNotFound
	}

	delete(r.links, key)
	return nil
}

func (r *relationshipMemoryDeliverableLinkRepository) ListByTaskID(
	ctx context.Context,
	taskID id.UUID,
) ([]*domain.TaskDeliverableLink, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	result := make([]*domain.TaskDeliverableLink, 0)

	for _, link := range r.links {
		if link.TaskID() != taskID {
			continue
		}

		copy, err := domain.ReconstituteTaskDeliverableLink(link.Snapshot())
		if err != nil {
			return nil, err
		}

		result = append(result, copy)
	}

	return result, nil
}

func (r *relationshipMemoryDeliverableLinkRepository) ListByDeliverableID(
	ctx context.Context,
	deliverableID id.UUID,
) ([]*domain.TaskDeliverableLink, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	result := make([]*domain.TaskDeliverableLink, 0)

	for _, link := range r.links {
		if link.DeliverableID() != deliverableID {
			continue
		}

		copy, err := domain.ReconstituteTaskDeliverableLink(link.Snapshot())
		if err != nil {
			return nil, err
		}

		result = append(result, copy)
	}

	return result, nil
}

// ------------------------------------------------------------
// TEST DEPENDENCY REPOSITORY
// ------------------------------------------------------------

type relationshipDependencyKey struct {
	predecessor id.UUID
	successor   id.UUID
}

type relationshipMemoryDependencyRepository struct {
	links map[relationshipDependencyKey]*domain.TaskDependency
}

func newRelationshipMemoryDependencyRepository() *relationshipMemoryDependencyRepository {
	return &relationshipMemoryDependencyRepository{
		links: make(map[relationshipDependencyKey]*domain.TaskDependency),
	}
}

func (r *relationshipMemoryDependencyRepository) Create(
	ctx context.Context,
	dependency *domain.TaskDependency,
) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	key := relationshipDependencyKey{
		predecessor: dependency.PredecessorTaskID(),
		successor:   dependency.SuccessorTaskID(),
	}

	if _, exists := r.links[key]; exists {
		return ports.ErrTaskDependencyConflict
	}

	copy, err := domain.ReconstituteTaskDependency(dependency.Snapshot())
	if err != nil {
		return err
	}

	r.links[key] = copy
	return nil
}

func (r *relationshipMemoryDependencyRepository) Delete(
	ctx context.Context,
	predecessorTaskID id.UUID,
	successorTaskID id.UUID,
) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	key := relationshipDependencyKey{
		predecessor: predecessorTaskID,
		successor:   successorTaskID,
	}

	if _, exists := r.links[key]; !exists {
		return ports.ErrTaskDependencyNotFound
	}

	delete(r.links, key)
	return nil
}

// ListByTaskID returns both incoming and outgoing dependencies.
func (r *relationshipMemoryDependencyRepository) ListByTaskID(
	ctx context.Context,
	taskID id.UUID,
) ([]*domain.TaskDependency, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	result := make([]*domain.TaskDependency, 0)

	for _, dependency := range r.links {
		if dependency.PredecessorTaskID() != taskID &&
			dependency.SuccessorTaskID() != taskID {
			continue
		}

		copy, err := domain.ReconstituteTaskDependency(dependency.Snapshot())
		if err != nil {
			return nil, err
		}

		result = append(result, copy)
	}

	return result, nil
}

// ------------------------------------------------------------
// SHARED TEST FIXTURE
// ------------------------------------------------------------

type relationshipServiceFixture struct {
	service *RelationshipService

	tasks        *relationshipMemoryTaskRepository
	goals        *relationshipMemoryGoalReader
	deliverables *relationshipMemoryDeliverableReader

	goalLinks        *relationshipMemoryGoalLinkRepository
	deliverableLinks *relationshipMemoryDeliverableLinkRepository
	dependencies     *relationshipMemoryDependencyRepository
}

func newRelationshipServiceFixture(
	t *testing.T,
) *relationshipServiceFixture {
	t.Helper()

	fixture := &relationshipServiceFixture{
		tasks: newRelationshipMemoryTaskRepository(),

		goals: &relationshipMemoryGoalReader{
			references: make(map[id.UUID]ports.GoalReference),
		},

		deliverables: &relationshipMemoryDeliverableReader{
			references: make(map[id.UUID]ports.DeliverableReference),
		},

		goalLinks:        newRelationshipMemoryGoalLinkRepository(),
		deliverableLinks: newRelationshipMemoryDeliverableLinkRepository(),
		dependencies:     newRelationshipMemoryDependencyRepository(),
	}

	service, err := NewRelationshipService(
		fixture.tasks,
		fixture.goals,
		fixture.deliverables,
		fixture.goalLinks,
		fixture.deliverableLinks,
		fixture.dependencies,
	)
	if err != nil {
		t.Fatalf("construct relationship service: %v", err)
	}

	fixture.service = service
	return fixture
}

func newRelationshipServiceTestID(
	t *testing.T,
	offset time.Duration,
) id.UUID {
	t.Helper()

	now := time.Date(
		2026, 12, 3, 12, 0, 0, 0, time.UTC,
	)

	value, err := id.NewUUIDv7At(now.Add(offset))
	if err != nil {
		t.Fatal(err)
	}

	return value
}

func (f *relationshipServiceFixture) addTask(
	t *testing.T,
	offset time.Duration,
	projectID *id.UUID,
) *domain.Task {
	t.Helper()

	taskID := newRelationshipServiceTestID(t, offset)

	task, err := domain.NewTask(
		taskID,
		domain.TaskCreateParams{
			ProjectID: projectID,
			Title:     "Relationship test task",
		},
		time.Date(
			2026, 12, 3, 12, 0, 0, 0, time.UTC,
		),
	)
	if err != nil {
		t.Fatal(err)
	}

	if err := f.tasks.Create(context.Background(), task); err != nil {
		t.Fatal(err)
	}

	return task
}

// ------------------------------------------------------------
// CONSTRUCTOR TESTS
// ------------------------------------------------------------

func TestNewRelationshipServiceRequiresDependencies(t *testing.T) {
	fixture := newRelationshipServiceFixture(t)

	tests := []struct {
		name string
		args func() (
			ports.TaskRepository,
			ports.GoalReader,
			ports.DeliverableReader,
			ports.TaskGoalLinkRepository,
			ports.TaskDeliverableLinkRepository,
			ports.TaskDependencyRepository,
		)
	}{
		{
			name: "task repository",
			args: func() (
				ports.TaskRepository,
				ports.GoalReader,
				ports.DeliverableReader,
				ports.TaskGoalLinkRepository,
				ports.TaskDeliverableLinkRepository,
				ports.TaskDependencyRepository,
			) {
				return nil, fixture.goals, fixture.deliverables,
					fixture.goalLinks, fixture.deliverableLinks,
					fixture.dependencies
			},
		},
		{
			name: "goal reader",
			args: func() (
				ports.TaskRepository,
				ports.GoalReader,
				ports.DeliverableReader,
				ports.TaskGoalLinkRepository,
				ports.TaskDeliverableLinkRepository,
				ports.TaskDependencyRepository,
			) {
				return fixture.tasks, nil, fixture.deliverables,
					fixture.goalLinks, fixture.deliverableLinks,
					fixture.dependencies
			},
		},
		{
			name: "deliverable reader",
			args: func() (
				ports.TaskRepository,
				ports.GoalReader,
				ports.DeliverableReader,
				ports.TaskGoalLinkRepository,
				ports.TaskDeliverableLinkRepository,
				ports.TaskDependencyRepository,
			) {
				return fixture.tasks, fixture.goals, nil,
					fixture.goalLinks, fixture.deliverableLinks,
					fixture.dependencies
			},
		},
		{
			name: "goal link repository",
			args: func() (
				ports.TaskRepository,
				ports.GoalReader,
				ports.DeliverableReader,
				ports.TaskGoalLinkRepository,
				ports.TaskDeliverableLinkRepository,
				ports.TaskDependencyRepository,
			) {
				return fixture.tasks, fixture.goals, fixture.deliverables,
					nil, fixture.deliverableLinks,
					fixture.dependencies
			},
		},
		{
			name: "deliverable link repository",
			args: func() (
				ports.TaskRepository,
				ports.GoalReader,
				ports.DeliverableReader,
				ports.TaskGoalLinkRepository,
				ports.TaskDeliverableLinkRepository,
				ports.TaskDependencyRepository,
			) {
				return fixture.tasks, fixture.goals, fixture.deliverables,
					fixture.goalLinks, nil,
					fixture.dependencies
			},
		},
		{
			name: "dependency repository",
			args: func() (
				ports.TaskRepository,
				ports.GoalReader,
				ports.DeliverableReader,
				ports.TaskGoalLinkRepository,
				ports.TaskDeliverableLinkRepository,
				ports.TaskDependencyRepository,
			) {
				return fixture.tasks, fixture.goals, fixture.deliverables,
					fixture.goalLinks, fixture.deliverableLinks,
					nil
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			repository, goals, deliverables, goalLinks, deliverableLinks, dependencies :=
				test.args()

			_, err := NewRelationshipService(
				repository,
				goals,
				deliverables,
				goalLinks,
				deliverableLinks,
				dependencies,
			)

			if err == nil {
				t.Fatal("expected missing dependency error")
			}
		})
	}
}

// ------------------------------------------------------------
// TASK-GOAL ASSOCIATION TESTS
// ------------------------------------------------------------

func TestRelationshipServiceLinksMultipleGoals(t *testing.T) {
	fixture := newRelationshipServiceFixture(t)
	task := fixture.addTask(t, time.Minute, nil)

	goalA := newRelationshipServiceTestID(t, 2*time.Minute)
	goalB := newRelationshipServiceTestID(t, 3*time.Minute)

	fixture.goals.references[goalA] = ports.GoalReference{ID: goalA}
	fixture.goals.references[goalB] = ports.GoalReference{ID: goalB}

	first, err := fixture.service.LinkTaskGoal(
		context.Background(),
		LinkTaskGoalCommand{
			TaskID: task.ID(),
			GoalID: goalA,
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	second, err := fixture.service.LinkTaskGoal(
		context.Background(),
		LinkTaskGoalCommand{
			TaskID: task.ID(),
			GoalID: goalB,
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	if first.GoalID() != goalA || second.GoalID() != goalB {
		t.Fatal("Goal associations were not preserved")
	}

	links, err := fixture.service.ListTaskGoals(
		context.Background(),
		task.ID(),
	)
	if err != nil {
		t.Fatal(err)
	}

	if len(links) != 2 {
		t.Fatalf("Goal link count = %d, want 2", len(links))
	}

	byGoal, err := fixture.service.ListTasksByGoal(
		context.Background(),
		goalA,
	)
	if err != nil {
		t.Fatal(err)
	}

	if len(byGoal) != 1 || byGoal[0].TaskID() != task.ID() {
		t.Fatal("reverse Goal lookup failed")
	}
}

func TestRelationshipServiceRejectsDuplicateGoalLink(t *testing.T) {
	fixture := newRelationshipServiceFixture(t)
	task := fixture.addTask(t, time.Minute, nil)

	goalID := newRelationshipServiceTestID(t, 2*time.Minute)
	fixture.goals.references[goalID] = ports.GoalReference{ID: goalID}

	command := LinkTaskGoalCommand{
		TaskID: task.ID(),
		GoalID: goalID,
	}

	if _, err := fixture.service.LinkTaskGoal(
		context.Background(),
		command,
	); err != nil {
		t.Fatal(err)
	}

	_, err := fixture.service.LinkTaskGoal(
		context.Background(),
		command,
	)

	if !errors.Is(err, ports.ErrTaskGoalLinkConflict) {
		t.Fatalf("got %v, want duplicate Goal link conflict", err)
	}
}

func TestRelationshipServiceRejectsArchivedGoal(t *testing.T) {
	fixture := newRelationshipServiceFixture(t)
	task := fixture.addTask(t, time.Minute, nil)

	goalID := newRelationshipServiceTestID(t, 2*time.Minute)

	fixture.goals.references[goalID] = ports.GoalReference{
		ID:       goalID,
		Archived: true,
	}

	_, err := fixture.service.LinkTaskGoal(
		context.Background(),
		LinkTaskGoalCommand{
			TaskID: task.ID(),
			GoalID: goalID,
		},
	)

	if !errors.Is(err, domain.ErrTaskGoalArchived) {
		t.Fatalf("got %v, want archived Goal error", err)
	}
}

func TestRelationshipServiceRejectsMissingGoal(t *testing.T) {
	fixture := newRelationshipServiceFixture(t)
	task := fixture.addTask(t, time.Minute, nil)

	goalID := newRelationshipServiceTestID(t, 2*time.Minute)

	_, err := fixture.service.LinkTaskGoal(
		context.Background(),
		LinkTaskGoalCommand{
			TaskID: task.ID(),
			GoalID: goalID,
		},
	)

	if !errors.Is(err, domain.ErrTaskGoalNotFound) {
		t.Fatalf("got %v, want missing Goal error", err)
	}
}

func TestRelationshipServiceUnlinksGoal(t *testing.T) {
	fixture := newRelationshipServiceFixture(t)
	task := fixture.addTask(t, time.Minute, nil)

	goalID := newRelationshipServiceTestID(t, 2*time.Minute)
	fixture.goals.references[goalID] = ports.GoalReference{ID: goalID}

	_, err := fixture.service.LinkTaskGoal(
		context.Background(),
		LinkTaskGoalCommand{
			TaskID: task.ID(),
			GoalID: goalID,
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	err = fixture.service.UnlinkTaskGoal(
		context.Background(),
		UnlinkTaskGoalCommand{
			TaskID: task.ID(),
			GoalID: goalID,
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	links, err := fixture.service.ListTaskGoals(
		context.Background(),
		task.ID(),
	)
	if err != nil {
		t.Fatal(err)
	}

	if len(links) != 0 {
		t.Fatal("Goal association was not removed")
	}
}

func TestRelationshipServiceRejectsArchivedTaskForGoalLink(t *testing.T) {
	fixture := newRelationshipServiceFixture(t)
	task := fixture.addTask(t, time.Minute, nil)

	if err := fixture.tasks.tasks[task.ID()].Archive(
		time.Date(2026, 12, 3, 13, 0, 0, 0, time.UTC),
	); err != nil {
		t.Fatal(err)
	}

	goalID := newRelationshipServiceTestID(t, 2*time.Minute)
	fixture.goals.references[goalID] = ports.GoalReference{ID: goalID}

	_, err := fixture.service.LinkTaskGoal(
		context.Background(),
		LinkTaskGoalCommand{
			TaskID: task.ID(),
			GoalID: goalID,
		},
	)

	if !errors.Is(err, domain.ErrTaskArchived) {
		t.Fatalf("got %v, want archived Task error", err)
	}
}

// ------------------------------------------------------------
// TASK-DELIVERABLE ASSOCIATION TESTS
// ------------------------------------------------------------

func TestRelationshipServiceLinksDeliverableWithDefaultRole(t *testing.T) {
	fixture := newRelationshipServiceFixture(t)

	projectID := newRelationshipServiceTestID(t, time.Minute)
	task := fixture.addTask(t, 2*time.Minute, &projectID)

	deliverableID := newRelationshipServiceTestID(t, 3*time.Minute)

	fixture.deliverables.references[deliverableID] = ports.DeliverableReference{
		ID:        deliverableID,
		ProjectID: projectID,
	}

	link, err := fixture.service.LinkTaskDeliverable(
		context.Background(),
		LinkTaskDeliverableCommand{
			TaskID:        task.ID(),
			DeliverableID: deliverableID,
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	if link.Role() != domain.DeliverableContributionRequired {
		t.Fatalf("role = %s, want required", link.Role())
	}
}

func TestRelationshipServiceSupportsSupportingContribution(t *testing.T) {
	fixture := newRelationshipServiceFixture(t)

	projectID := newRelationshipServiceTestID(t, time.Minute)
	task := fixture.addTask(t, 2*time.Minute, &projectID)

	deliverableID := newRelationshipServiceTestID(t, 3*time.Minute)

	fixture.deliverables.references[deliverableID] = ports.DeliverableReference{
		ID:        deliverableID,
		ProjectID: projectID,
	}

	link, err := fixture.service.LinkTaskDeliverable(
		context.Background(),
		LinkTaskDeliverableCommand{
			TaskID:        task.ID(),
			DeliverableID: deliverableID,
			Role:          domain.DeliverableContributionSupporting,
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	if link.Role() != domain.DeliverableContributionSupporting {
		t.Fatal("supporting contribution role was not preserved")
	}
}

func TestRelationshipServiceRejectsDuplicateDeliverableLink(t *testing.T) {
	fixture := newRelationshipServiceFixture(t)

	projectID := newRelationshipServiceTestID(t, time.Minute)
	task := fixture.addTask(t, 2*time.Minute, &projectID)
	deliverableID := newRelationshipServiceTestID(t, 3*time.Minute)

	fixture.deliverables.references[deliverableID] = ports.DeliverableReference{
		ID:        deliverableID,
		ProjectID: projectID,
	}

	command := LinkTaskDeliverableCommand{
		TaskID:        task.ID(),
		DeliverableID: deliverableID,
	}

	if _, err := fixture.service.LinkTaskDeliverable(
		context.Background(),
		command,
	); err != nil {
		t.Fatal(err)
	}

	_, err := fixture.service.LinkTaskDeliverable(
		context.Background(),
		command,
	)

	if !errors.Is(err, ports.ErrTaskDeliverableLinkConflict) {
		t.Fatalf("got %v, want duplicate Deliverable link conflict", err)
	}
}

func TestRelationshipServiceRejectsArchivedDeliverable(t *testing.T) {
	fixture := newRelationshipServiceFixture(t)

	projectID := newRelationshipServiceTestID(t, time.Minute)
	task := fixture.addTask(t, 2*time.Minute, &projectID)
	deliverableID := newRelationshipServiceTestID(t, 3*time.Minute)

	fixture.deliverables.references[deliverableID] = ports.DeliverableReference{
		ID:        deliverableID,
		ProjectID: projectID,
		Archived:  true,
	}

	_, err := fixture.service.LinkTaskDeliverable(
		context.Background(),
		LinkTaskDeliverableCommand{
			TaskID:        task.ID(),
			DeliverableID: deliverableID,
		},
	)

	if !errors.Is(err, domain.ErrTaskDeliverableArchived) {
		t.Fatalf("got %v, want archived Deliverable error", err)
	}
}

func TestRelationshipServiceRejectsCrossProjectDeliverable(t *testing.T) {
	fixture := newRelationshipServiceFixture(t)

	projectA := newRelationshipServiceTestID(t, time.Minute)
	projectB := newRelationshipServiceTestID(t, 2*time.Minute)

	task := fixture.addTask(t, 3*time.Minute, &projectA)
	deliverableID := newRelationshipServiceTestID(t, 4*time.Minute)

	fixture.deliverables.references[deliverableID] = ports.DeliverableReference{
		ID:        deliverableID,
		ProjectID: projectB,
	}

	_, err := fixture.service.LinkTaskDeliverable(
		context.Background(),
		LinkTaskDeliverableCommand{
			TaskID:        task.ID(),
			DeliverableID: deliverableID,
		},
	)

	if !errors.Is(err, domain.ErrTaskDeliverableProjectMismatch) {
		t.Fatalf("got %v, want Project mismatch", err)
	}
}

func TestRelationshipServiceAllowsIndependentTaskToSupportDeliverable(t *testing.T) {
	fixture := newRelationshipServiceFixture(t)

	task := fixture.addTask(t, time.Minute, nil)
	projectID := newRelationshipServiceTestID(t, 2*time.Minute)
	deliverableID := newRelationshipServiceTestID(t, 3*time.Minute)

	fixture.deliverables.references[deliverableID] = ports.DeliverableReference{
		ID:        deliverableID,
		ProjectID: projectID,
	}

	link, err := fixture.service.LinkTaskDeliverable(
		context.Background(),
		LinkTaskDeliverableCommand{
			TaskID:        task.ID(),
			DeliverableID: deliverableID,
			Role:          domain.DeliverableContributionSupporting,
		},
	)
	if err != nil {
		t.Fatalf("independent Task should support Deliverable: %v", err)
	}

	if link.Role() != domain.DeliverableContributionSupporting {
		t.Fatal("contribution role was not preserved")
	}
}

func TestRelationshipServiceUpdatesDeliverableRole(t *testing.T) {
	fixture := newRelationshipServiceFixture(t)

	projectID := newRelationshipServiceTestID(t, time.Minute)
	task := fixture.addTask(t, 2*time.Minute, &projectID)
	deliverableID := newRelationshipServiceTestID(t, 3*time.Minute)

	fixture.deliverables.references[deliverableID] = ports.DeliverableReference{
		ID:        deliverableID,
		ProjectID: projectID,
	}

	_, err := fixture.service.LinkTaskDeliverable(
		context.Background(),
		LinkTaskDeliverableCommand{
			TaskID:        task.ID(),
			DeliverableID: deliverableID,
			Role:          domain.DeliverableContributionRequired,
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	err = fixture.service.UpdateTaskDeliverableRole(
		context.Background(),
		UpdateTaskDeliverableRoleCommand{
			TaskID:        task.ID(),
			DeliverableID: deliverableID,
			Role:          domain.DeliverableContributionSupporting,
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	links, err := fixture.service.ListTaskDeliverables(
		context.Background(),
		task.ID(),
	)
	if err != nil {
		t.Fatal(err)
	}

	if len(links) != 1 ||
		links[0].Role() != domain.DeliverableContributionSupporting {
		t.Fatal("Deliverable contribution role was not updated")
	}
}

func TestRelationshipServiceUpdatesEmptyRoleToRequired(t *testing.T) {
	fixture := newRelationshipServiceFixture(t)

	projectID := newRelationshipServiceTestID(t, time.Minute)
	task := fixture.addTask(t, 2*time.Minute, &projectID)
	deliverableID := newRelationshipServiceTestID(t, 3*time.Minute)

	fixture.deliverables.references[deliverableID] = ports.DeliverableReference{
		ID:        deliverableID,
		ProjectID: projectID,
	}

	_, err := fixture.service.LinkTaskDeliverable(
		context.Background(),
		LinkTaskDeliverableCommand{
			TaskID:        task.ID(),
			DeliverableID: deliverableID,
			Role:          domain.DeliverableContributionSupporting,
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	err = fixture.service.UpdateTaskDeliverableRole(
		context.Background(),
		UpdateTaskDeliverableRoleCommand{
			TaskID:        task.ID(),
			DeliverableID: deliverableID,
			Role:          "",
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	links, err := fixture.service.ListTaskDeliverables(
		context.Background(),
		task.ID(),
	)
	if err != nil {
		t.Fatal(err)
	}

	if len(links) != 1 ||
		links[0].Role() != domain.DeliverableContributionRequired {
		t.Fatal("empty role should persist the required default")
	}
}

func TestRelationshipServiceRejectsInvalidDeliverableRole(t *testing.T) {
	fixture := newRelationshipServiceFixture(t)

	projectID := newRelationshipServiceTestID(t, time.Minute)
	task := fixture.addTask(t, 2*time.Minute, &projectID)
	deliverableID := newRelationshipServiceTestID(t, 3*time.Minute)

	fixture.deliverables.references[deliverableID] = ports.DeliverableReference{
		ID:        deliverableID,
		ProjectID: projectID,
	}

	_, err := fixture.service.LinkTaskDeliverable(
		context.Background(),
		LinkTaskDeliverableCommand{
			TaskID:        task.ID(),
			DeliverableID: deliverableID,
			Role:          "invalid",
		},
	)

	if !errors.Is(err, domain.ErrInvalidTaskDeliverableRole) {
		t.Fatalf("got %v, want invalid contribution role", err)
	}
}

func TestRelationshipServiceUnlinksDeliverable(t *testing.T) {
	fixture := newRelationshipServiceFixture(t)

	projectID := newRelationshipServiceTestID(t, time.Minute)
	task := fixture.addTask(t, 2*time.Minute, &projectID)
	deliverableID := newRelationshipServiceTestID(t, 3*time.Minute)

	fixture.deliverables.references[deliverableID] = ports.DeliverableReference{
		ID:        deliverableID,
		ProjectID: projectID,
	}

	_, err := fixture.service.LinkTaskDeliverable(
		context.Background(),
		LinkTaskDeliverableCommand{
			TaskID:        task.ID(),
			DeliverableID: deliverableID,
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	err = fixture.service.UnlinkTaskDeliverable(
		context.Background(),
		UnlinkTaskDeliverableCommand{
			TaskID:        task.ID(),
			DeliverableID: deliverableID,
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	links, err := fixture.service.ListTaskDeliverables(
		context.Background(),
		task.ID(),
	)
	if err != nil {
		t.Fatal(err)
	}

	if len(links) != 0 {
		t.Fatal("Deliverable association was not removed")
	}
}

func TestRelationshipServiceListsTasksByDeliverable(t *testing.T) {
	fixture := newRelationshipServiceFixture(t)

	projectID := newRelationshipServiceTestID(t, time.Minute)
	task := fixture.addTask(t, 2*time.Minute, &projectID)
	deliverableID := newRelationshipServiceTestID(t, 3*time.Minute)

	fixture.deliverables.references[deliverableID] = ports.DeliverableReference{
		ID:        deliverableID,
		ProjectID: projectID,
	}

	_, err := fixture.service.LinkTaskDeliverable(
		context.Background(),
		LinkTaskDeliverableCommand{
			TaskID:        task.ID(),
			DeliverableID: deliverableID,
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	links, err := fixture.service.ListTasksByDeliverable(
		context.Background(),
		deliverableID,
	)
	if err != nil {
		t.Fatal(err)
	}

	if len(links) != 1 || links[0].TaskID() != task.ID() {
		t.Fatal("reverse Deliverable lookup failed")
	}
}

// ------------------------------------------------------------
// TASK DEPENDENCY TESTS
// ------------------------------------------------------------

func TestRelationshipServiceAddsDependencyWithDefaultType(t *testing.T) {
	fixture := newRelationshipServiceFixture(t)

	predecessor := fixture.addTask(t, time.Minute, nil)
	successor := fixture.addTask(t, 2*time.Minute, nil)

	dependency, err := fixture.service.AddTaskDependency(
		context.Background(),
		AddTaskDependencyCommand{
			PredecessorTaskID: predecessor.ID(),
			SuccessorTaskID:   successor.ID(),
			LagMinutes:        15,
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	if dependency.Type() != domain.DependencyFinishToStart {
		t.Fatalf("type = %s, want finish_to_start", dependency.Type())
	}

	if dependency.LagMinutes() != 15 {
		t.Fatalf("lag = %d, want 15", dependency.LagMinutes())
	}
}

func TestRelationshipServiceSupportsAllDependencyTypes(t *testing.T) {
	tests := []struct {
		name string
		kind domain.DependencyType
	}{
		{"finish to start", domain.DependencyFinishToStart},
		{"start to start", domain.DependencyStartToStart},
		{"finish to finish", domain.DependencyFinishToFinish},
		{"start to finish", domain.DependencyStartToFinish},
	}

	for index, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			fixture := newRelationshipServiceFixture(t)

			predecessor := fixture.addTask(
				t,
				time.Duration(index*10+1)*time.Minute,
				nil,
			)

			successor := fixture.addTask(
				t,
				time.Duration(index*10+2)*time.Minute,
				nil,
			)

			dependency, err := fixture.service.AddTaskDependency(
				context.Background(),
				AddTaskDependencyCommand{
					PredecessorTaskID: predecessor.ID(),
					SuccessorTaskID:   successor.ID(),
					Type:              test.kind,
				},
			)
			if err != nil {
				t.Fatal(err)
			}

			if dependency.Type() != test.kind {
				t.Fatalf("got %s, want %s", dependency.Type(), test.kind)
			}
		})
	}
}

func TestRelationshipServiceRejectsDuplicateDependency(t *testing.T) {
	fixture := newRelationshipServiceFixture(t)

	predecessor := fixture.addTask(t, time.Minute, nil)
	successor := fixture.addTask(t, 2*time.Minute, nil)

	command := AddTaskDependencyCommand{
		PredecessorTaskID: predecessor.ID(),
		SuccessorTaskID:   successor.ID(),
	}

	if _, err := fixture.service.AddTaskDependency(
		context.Background(),
		command,
	); err != nil {
		t.Fatal(err)
	}

	_, err := fixture.service.AddTaskDependency(
		context.Background(),
		command,
	)

	if !errors.Is(err, ports.ErrTaskDependencyConflict) {
		t.Fatalf("got %v, want dependency conflict", err)
	}
}

func TestRelationshipServiceRejectsDirectDependencyCycle(t *testing.T) {
	fixture := newRelationshipServiceFixture(t)

	a := fixture.addTask(t, time.Minute, nil)
	b := fixture.addTask(t, 2*time.Minute, nil)

	_, err := fixture.service.AddTaskDependency(
		context.Background(),
		AddTaskDependencyCommand{
			PredecessorTaskID: a.ID(),
			SuccessorTaskID:   b.ID(),
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	_, err = fixture.service.AddTaskDependency(
		context.Background(),
		AddTaskDependencyCommand{
			PredecessorTaskID: b.ID(),
			SuccessorTaskID:   a.ID(),
		},
	)

	if !errors.Is(err, domain.ErrTaskDependencyCycle) {
		t.Fatalf("got %v, want direct cycle error", err)
	}
}

func TestRelationshipServiceRejectsIndirectDependencyCycle(t *testing.T) {
	fixture := newRelationshipServiceFixture(t)

	a := fixture.addTask(t, time.Minute, nil)
	b := fixture.addTask(t, 2*time.Minute, nil)
	c := fixture.addTask(t, 3*time.Minute, nil)
	d := fixture.addTask(t, 4*time.Minute, nil)

	edges := [][2]id.UUID{
		{a.ID(), b.ID()},
		{b.ID(), c.ID()},
		{c.ID(), d.ID()},
	}

	for _, edge := range edges {
		_, err := fixture.service.AddTaskDependency(
			context.Background(),
			AddTaskDependencyCommand{
				PredecessorTaskID: edge[0],
				SuccessorTaskID:   edge[1],
			},
		)
		if err != nil {
			t.Fatal(err)
		}
	}

	_, err := fixture.service.AddTaskDependency(
		context.Background(),
		AddTaskDependencyCommand{
			PredecessorTaskID: d.ID(),
			SuccessorTaskID:   a.ID(),
		},
	)

	if !errors.Is(err, domain.ErrTaskDependencyCycle) {
		t.Fatalf("got %v, want indirect cycle error", err)
	}
}

func TestRelationshipServiceAllowsAcyclicDependency(t *testing.T) {
	fixture := newRelationshipServiceFixture(t)

	a := fixture.addTask(t, time.Minute, nil)
	b := fixture.addTask(t, 2*time.Minute, nil)
	c := fixture.addTask(t, 3*time.Minute, nil)

	_, err := fixture.service.AddTaskDependency(
		context.Background(),
		AddTaskDependencyCommand{
			PredecessorTaskID: a.ID(),
			SuccessorTaskID:   b.ID(),
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	_, err = fixture.service.AddTaskDependency(
		context.Background(),
		AddTaskDependencyCommand{
			PredecessorTaskID: a.ID(),
			SuccessorTaskID:   c.ID(),
		},
	)
	if err != nil {
		t.Fatalf("valid branching dependency rejected: %v", err)
	}
}

func TestRelationshipServiceRejectsSelfDependency(t *testing.T) {
	fixture := newRelationshipServiceFixture(t)
	task := fixture.addTask(t, time.Minute, nil)

	_, err := fixture.service.AddTaskDependency(
		context.Background(),
		AddTaskDependencyCommand{
			PredecessorTaskID: task.ID(),
			SuccessorTaskID:   task.ID(),
		},
	)

	if !errors.Is(err, domain.ErrTaskDependencySelfReference) {
		t.Fatalf("got %v, want self-dependency error", err)
	}
}

func TestRelationshipServiceRejectsNegativeDependencyLag(t *testing.T) {
	fixture := newRelationshipServiceFixture(t)

	a := fixture.addTask(t, time.Minute, nil)
	b := fixture.addTask(t, 2*time.Minute, nil)

	_, err := fixture.service.AddTaskDependency(
		context.Background(),
		AddTaskDependencyCommand{
			PredecessorTaskID: a.ID(),
			SuccessorTaskID:   b.ID(),
			LagMinutes:        -5,
		},
	)

	if !errors.Is(err, domain.ErrInvalidTaskDependencyLag) {
		t.Fatalf("got %v, want negative lag error", err)
	}
}

func TestRelationshipServiceListsIncomingAndOutgoingDependencies(t *testing.T) {
	fixture := newRelationshipServiceFixture(t)

	a := fixture.addTask(t, time.Minute, nil)
	b := fixture.addTask(t, 2*time.Minute, nil)
	c := fixture.addTask(t, 3*time.Minute, nil)

	for _, edge := range [][2]id.UUID{
		{a.ID(), b.ID()},
		{b.ID(), c.ID()},
	} {
		_, err := fixture.service.AddTaskDependency(
			context.Background(),
			AddTaskDependencyCommand{
				PredecessorTaskID: edge[0],
				SuccessorTaskID:   edge[1],
			},
		)
		if err != nil {
			t.Fatal(err)
		}
	}

	links, err := fixture.service.ListTaskDependencies(
		context.Background(),
		b.ID(),
	)
	if err != nil {
		t.Fatal(err)
	}

	if len(links) != 2 {
		t.Fatalf("dependency count = %d, want 2", len(links))
	}
}

func TestRelationshipServiceRemovesDependency(t *testing.T) {
	fixture := newRelationshipServiceFixture(t)

	a := fixture.addTask(t, time.Minute, nil)
	b := fixture.addTask(t, 2*time.Minute, nil)

	_, err := fixture.service.AddTaskDependency(
		context.Background(),
		AddTaskDependencyCommand{
			PredecessorTaskID: a.ID(),
			SuccessorTaskID:   b.ID(),
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	err = fixture.service.RemoveTaskDependency(
		context.Background(),
		RemoveTaskDependencyCommand{
			PredecessorTaskID: a.ID(),
			SuccessorTaskID:   b.ID(),
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	links, err := fixture.service.ListTaskDependencies(
		context.Background(),
		a.ID(),
	)
	if err != nil {
		t.Fatal(err)
	}

	if len(links) != 0 {
		t.Fatal("dependency was not removed")
	}
}

func TestRelationshipServiceRejectsArchivedTaskForDependency(t *testing.T) {
	fixture := newRelationshipServiceFixture(t)

	a := fixture.addTask(t, time.Minute, nil)
	b := fixture.addTask(t, 2*time.Minute, nil)

	if err := fixture.tasks.tasks[a.ID()].Archive(
		time.Date(2026, 12, 3, 13, 0, 0, 0, time.UTC),
	); err != nil {
		t.Fatal(err)
	}

	_, err := fixture.service.AddTaskDependency(
		context.Background(),
		AddTaskDependencyCommand{
			PredecessorTaskID: a.ID(),
			SuccessorTaskID:   b.ID(),
		},
	)

	if !errors.Is(err, domain.ErrTaskArchived) {
		t.Fatalf("got %v, want archived Task error", err)
	}
}

func TestRelationshipServiceRejectsMissingTask(t *testing.T) {
	fixture := newRelationshipServiceFixture(t)

	missingID := newRelationshipServiceTestID(t, time.Minute)
	successor := fixture.addTask(t, 2*time.Minute, nil)

	_, err := fixture.service.AddTaskDependency(
		context.Background(),
		AddTaskDependencyCommand{
			PredecessorTaskID: missingID,
			SuccessorTaskID:   successor.ID(),
		},
	)

	if !errors.Is(err, ports.ErrTaskNotFound) {
		t.Fatalf("got %v, want missing Task error", err)
	}
}

func TestRelationshipServiceRejectsNilContext(t *testing.T) {
	fixture := newRelationshipServiceFixture(t)

	task := fixture.addTask(t, time.Minute, nil)
	goalID := newRelationshipServiceTestID(t, 2*time.Minute)

	var nilContext context.Context

	_, err := fixture.service.LinkTaskGoal(
		nilContext,
		LinkTaskGoalCommand{
			TaskID: task.ID(),
			GoalID: goalID,
		},
	)

	if err == nil {
		t.Fatal("expected nil context error")
	}
}
