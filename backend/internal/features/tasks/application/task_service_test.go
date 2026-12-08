package application

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/features/tasks/domain"
	"github.com/ashklucy5/finishline/backend/internal/features/tasks/ports"
	sharedclock "github.com/ashklucy5/finishline/backend/internal/shared/clock"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type taskServiceTestClock struct {
	now time.Time
}

func (c taskServiceTestClock) Now() time.Time {
	return c.now
}

type taskServiceMemoryRepository struct {
	tasks map[id.UUID]*domain.Task
}

func newTaskServiceMemoryRepository() *taskServiceMemoryRepository {
	return &taskServiceMemoryRepository{
		tasks: make(map[id.UUID]*domain.Task),
	}
}

func (r *taskServiceMemoryRepository) Create(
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

func (r *taskServiceMemoryRepository) FindByID(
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

func (r *taskServiceMemoryRepository) Save(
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

	if task.Revision() != expectedRevision+1 {
		return errors.New("unexpected task revision")
	}

	copy, err := domain.ReconstituteTask(task.Snapshot())
	if err != nil {
		return err
	}

	r.tasks[task.ID()] = copy
	return nil
}

type taskServiceMemoryProjectReader struct {
	references map[id.UUID]ports.ProjectReference
}

func (r *taskServiceMemoryProjectReader) FindProject(
	ctx context.Context,
	projectID id.UUID,
) (ports.ProjectReference, error) {
	if err := ctx.Err(); err != nil {
		return ports.ProjectReference{}, err
	}

	reference, exists := r.references[projectID]
	if !exists {
		return ports.ProjectReference{}, domain.ErrTaskProjectNotFound
	}

	return reference, nil
}

type taskServiceMemoryLifeAreaReader struct {
	references map[id.UUID]ports.LifeAreaReference
}

func (r *taskServiceMemoryLifeAreaReader) FindLifeArea(
	ctx context.Context,
	areaID id.UUID,
) (ports.LifeAreaReference, error) {
	if err := ctx.Err(); err != nil {
		return ports.LifeAreaReference{}, err
	}

	reference, exists := r.references[areaID]
	if !exists {
		return ports.LifeAreaReference{}, domain.ErrTaskLifeAreaNotFound
	}

	return reference, nil
}

type taskServiceMemoryMilestoneReader struct {
	references map[id.UUID]ports.MilestoneReference
}

func (r *taskServiceMemoryMilestoneReader) FindMilestone(
	ctx context.Context,
	milestoneID id.UUID,
) (ports.MilestoneReference, error) {
	if err := ctx.Err(); err != nil {
		return ports.MilestoneReference{}, err
	}

	reference, exists := r.references[milestoneID]
	if !exists {
		return ports.MilestoneReference{}, domain.ErrTaskMilestoneNotFound
	}

	return reference, nil
}

func newTaskServiceTestID(
	t *testing.T,
	offset time.Duration,
) id.UUID {
	t.Helper()

	value, err := id.NewUUIDv7At(
		time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC).Add(offset),
	)
	if err != nil {
		t.Fatal(err)
	}

	return value
}

func newTaskServiceFixture(
	t *testing.T,
) (
	*TaskService,
	*taskServiceMemoryRepository,
	*taskServiceMemoryProjectReader,
	*taskServiceMemoryLifeAreaReader,
	*taskServiceMemoryMilestoneReader,
) {
	t.Helper()

	repository := newTaskServiceMemoryRepository()

	projects := &taskServiceMemoryProjectReader{
		references: make(map[id.UUID]ports.ProjectReference),
	}

	lifeAreas := &taskServiceMemoryLifeAreaReader{
		references: make(map[id.UUID]ports.LifeAreaReference),
	}

	milestones := &taskServiceMemoryMilestoneReader{
		references: make(map[id.UUID]ports.MilestoneReference),
	}

	service, err := NewTaskService(
		repository,
		projects,
		lifeAreas,
		milestones,
		taskServiceTestClock{
			now: time.Date(
				2026, 12, 3, 12, 0, 0, 0, time.UTC,
			),
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	return service, repository, projects, lifeAreas, milestones
}

func TestNewTaskServiceRequiresRepositoryAndClock(t *testing.T) {
	clock := taskServiceTestClock{now: time.Now().UTC()}
	repository := newTaskServiceMemoryRepository()

	if _, err := NewTaskService(
		nil, nil, nil, nil, clock,
	); err == nil {
		t.Fatal("expected missing repository error")
	}

	if _, err := NewTaskService(
		repository, nil, nil, nil, nil,
	); err == nil {
		t.Fatal("expected missing clock error")
	}

	if _, err := NewTaskService(
		repository, nil, nil, nil, clock,
	); err != nil {
		t.Fatalf("unexpected constructor error: %v", err)
	}
}

func TestTaskServiceCreatesIndependentTask(t *testing.T) {
	service, repository, _, _, _ := newTaskServiceFixture(t)

	task, err := service.CreateTask(
		context.Background(),
		CreateTaskCommand{
			Title:       "Complete university homework",
			Description: "Review and submit the assignment",
			Priority:    domain.TaskPriority2,
		},
	)
	if err != nil {
		t.Fatalf("create independent task: %v", err)
	}

	if task.ID().IsZero() {
		t.Fatal("task ID was not generated")
	}

	if task.Title() != "Complete university homework" {
		t.Fatal("task title was not preserved")
	}

	if task.ProjectID() != nil {
		t.Fatal("independent task unexpectedly has a Project")
	}

	if task.Status() != domain.TaskStatusReady {
		t.Fatal("new task should be ready")
	}

	persisted, err := repository.FindByID(
		context.Background(),
		task.ID(),
	)
	if err != nil {
		t.Fatal(err)
	}

	if persisted.Title() != task.Title() {
		t.Fatal("created task was not persisted")
	}
}

func TestTaskServiceCreatesProjectLinkedTask(t *testing.T) {
	service, _, projects, _, _ := newTaskServiceFixture(t)

	projectID := newTaskServiceTestID(t, time.Minute)

	projects.references[projectID] = ports.ProjectReference{
		ID: projectID,
	}

	task, err := service.CreateTask(
		context.Background(),
		CreateTaskCommand{
			ProjectID: &projectID,
			Title:     "Prepare project report",
		},
	)
	if err != nil {
		t.Fatalf("create Project-linked task: %v", err)
	}

	if task.ProjectID() == nil || *task.ProjectID() != projectID {
		t.Fatal("Project association was not preserved")
	}
}

func TestTaskServiceRejectsArchivedProject(t *testing.T) {
	service, repository, projects, _, _ := newTaskServiceFixture(t)

	projectID := newTaskServiceTestID(t, time.Minute)

	projects.references[projectID] = ports.ProjectReference{
		ID:       projectID,
		Archived: true,
	}

	_, err := service.CreateTask(
		context.Background(),
		CreateTaskCommand{
			ProjectID: &projectID,
			Title:     "Task for archived Project",
		},
	)

	if !errors.Is(err, domain.ErrTaskProjectArchived) {
		t.Fatalf("got %v, want archived Project error", err)
	}

	if len(repository.tasks) != 0 {
		t.Fatal("invalid task was persisted")
	}
}

func TestTaskServiceRejectsMissingProjectReader(t *testing.T) {
	repository := newTaskServiceMemoryRepository()

	service, err := NewTaskService(
		repository,
		nil,
		nil,
		nil,
		taskServiceTestClock{now: time.Now().UTC()},
	)
	if err != nil {
		t.Fatal(err)
	}

	projectID := newTaskServiceTestID(t, time.Minute)

	_, err = service.CreateTask(
		context.Background(),
		CreateTaskCommand{
			ProjectID: &projectID,
			Title:     "Project-linked task",
		},
	)

	if !errors.Is(err, domain.ErrTaskReaderUnavailable) {
		t.Fatalf("got %v, want missing reader error", err)
	}
}

func TestTaskServiceValidatesLifeArea(t *testing.T) {
	service, _, _, lifeAreas, _ := newTaskServiceFixture(t)

	areaID := newTaskServiceTestID(t, time.Minute)

	lifeAreas.references[areaID] = ports.LifeAreaReference{
		ID: areaID,
	}

	task, err := service.CreateTask(
		context.Background(),
		CreateTaskCommand{
			LifeAreaID: &areaID,
			Title:      "Improve technical skills",
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	if task.LifeAreaID() == nil || *task.LifeAreaID() != areaID {
		t.Fatal("Life Area association was not preserved")
	}
}

func TestTaskServiceRejectsArchivedLifeArea(t *testing.T) {
	service, _, _, lifeAreas, _ := newTaskServiceFixture(t)

	areaID := newTaskServiceTestID(t, time.Minute)

	lifeAreas.references[areaID] = ports.LifeAreaReference{
		ID:       areaID,
		Archived: true,
	}

	_, err := service.CreateTask(
		context.Background(),
		CreateTaskCommand{
			LifeAreaID: &areaID,
			Title:      "Task with archived Life Area",
		},
	)

	if !errors.Is(err, domain.ErrTaskLifeAreaArchived) {
		t.Fatalf("got %v, want archived Life Area error", err)
	}
}

func TestTaskServiceValidatesMilestoneOwnership(t *testing.T) {
	service, _, projects, _, milestones := newTaskServiceFixture(t)

	projectID := newTaskServiceTestID(t, time.Minute)
	milestoneID := newTaskServiceTestID(t, 2*time.Minute)
	otherProjectID := newTaskServiceTestID(t, 3*time.Minute)

	projects.references[projectID] = ports.ProjectReference{
		ID: projectID,
	}

	milestones.references[milestoneID] = ports.MilestoneReference{
		ID:        milestoneID,
		ProjectID: otherProjectID,
	}

	_, err := service.CreateTask(
		context.Background(),
		CreateTaskCommand{
			ProjectID:   &projectID,
			MilestoneID: &milestoneID,
			Title:       "Task with mismatched milestone",
		},
	)

	if !errors.Is(err, domain.ErrTaskMilestoneProjectMismatch) {
		t.Fatalf("got %v, want milestone Project mismatch", err)
	}
}

func TestTaskServiceUpdatesTaskWithRevisionControl(t *testing.T) {
	service, _, _, _, _ := newTaskServiceFixture(t)

	task, err := service.CreateTask(
		context.Background(),
		CreateTaskCommand{
			Title: "Original title",
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	title := "Updated title"
	priority := domain.TaskPriority1

	updated, err := service.UpdateTask(
		context.Background(),
		UpdateTaskCommand{
			TaskID:           task.ID(),
			ExpectedRevision: 1,
			Title:            &title,
			Priority:         &priority,
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	if updated.Title() != title {
		t.Fatal("updated title was not persisted")
	}

	if updated.Priority() != priority {
		t.Fatal("updated priority was not persisted")
	}

	if updated.Revision() != 2 {
		t.Fatalf("revision = %d, want 2", updated.Revision())
	}
}

func TestTaskServiceRejectsStaleRevision(t *testing.T) {
	service, _, _, _, _ := newTaskServiceFixture(t)

	task, err := service.CreateTask(
		context.Background(),
		CreateTaskCommand{Title: "Revision test"},
	)
	if err != nil {
		t.Fatal(err)
	}

	title := "First update"

	_, err = service.UpdateTask(
		context.Background(),
		UpdateTaskCommand{
			TaskID:           task.ID(),
			ExpectedRevision: 1,
			Title:            &title,
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	secondTitle := "Stale update"

	_, err = service.UpdateTask(
		context.Background(),
		UpdateTaskCommand{
			TaskID:           task.ID(),
			ExpectedRevision: 1,
			Title:            &secondTitle,
		},
	)

	if !errors.Is(err, ports.ErrTaskRevisionConflict) {
		t.Fatalf("got %v, want revision conflict", err)
	}
}

func TestTaskServiceRejectsInvalidPriority(t *testing.T) {
	service, _, _, _, _ := newTaskServiceFixture(t)

	task, err := service.CreateTask(
		context.Background(),
		CreateTaskCommand{Title: "Priority test"},
	)
	if err != nil {
		t.Fatal(err)
	}

	priority := domain.TaskPriority(0)

	_, err = service.UpdateTask(
		context.Background(),
		UpdateTaskCommand{
			TaskID:           task.ID(),
			ExpectedRevision: 1,
			Priority:         &priority,
		},
	)

	if !errors.Is(err, domain.ErrInvalidTaskPriority) {
		t.Fatalf("got %v, want invalid priority", err)
	}
}

func TestTaskServiceRejectsConflictingUpdateFlags(t *testing.T) {
	service, _, _, _, _ := newTaskServiceFixture(t)

	task, err := service.CreateTask(
		context.Background(),
		CreateTaskCommand{Title: "Flag validation"},
	)
	if err != nil {
		t.Fatal(err)
	}

	projectID := newTaskServiceTestID(t, time.Minute)

	_, err = service.UpdateTask(
		context.Background(),
		UpdateTaskCommand{
			TaskID:           task.ID(),
			ExpectedRevision: 1,
			ProjectID:        &projectID,
			ClearProject:     true,
		},
	)

	if err == nil {
		t.Fatal("expected conflicting Project update error")
	}
}

func TestTaskServiceNoOpUpdatePreservesRevision(t *testing.T) {
	service, _, _, _, _ := newTaskServiceFixture(t)

	task, err := service.CreateTask(
		context.Background(),
		CreateTaskCommand{Title: "No-op update"},
	)
	if err != nil {
		t.Fatal(err)
	}

	title := task.Title()

	updated, err := service.UpdateTask(
		context.Background(),
		UpdateTaskCommand{
			TaskID:           task.ID(),
			ExpectedRevision: 1,
			Title:            &title,
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	if updated.Revision() != 1 {
		t.Fatal("no-op update should preserve revision")
	}
}

func TestTaskServiceChangesStatus(t *testing.T) {
	service, _, _, _, _ := newTaskServiceFixture(t)

	task, err := service.CreateTask(
		context.Background(),
		CreateTaskCommand{Title: "Status test"},
	)
	if err != nil {
		t.Fatal(err)
	}

	updated, err := service.ChangeTaskStatus(
		context.Background(),
		ChangeTaskStatusCommand{
			TaskID:           task.ID(),
			ExpectedRevision: 1,
			Status:           domain.TaskStatusInProgress,
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	if updated.Status() != domain.TaskStatusInProgress {
		t.Fatal("task status was not updated")
	}

	if updated.Revision() != 2 {
		t.Fatal("status update should increment revision")
	}
}

func TestTaskServiceArchivesAndRestoresTask(t *testing.T) {
	service, _, _, _, _ := newTaskServiceFixture(t)

	task, err := service.CreateTask(
		context.Background(),
		CreateTaskCommand{Title: "Archive test"},
	)
	if err != nil {
		t.Fatal(err)
	}

	archived, err := service.ArchiveTask(
		context.Background(),
		ArchiveTaskCommand{
			TaskID:           task.ID(),
			ExpectedRevision: 1,
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	if !archived.IsArchived() {
		t.Fatal("task was not archived")
	}

	if _, err := service.ChangeTaskStatus(
		context.Background(),
		ChangeTaskStatusCommand{
			TaskID:           task.ID(),
			ExpectedRevision: 2,
			Status:           domain.TaskStatusCompleted,
		},
	); !errors.Is(err, domain.ErrTaskArchived) {
		t.Fatalf("got %v, want archived task error", err)
	}

	restored, err := service.RestoreTask(
		context.Background(),
		RestoreTaskCommand{
			TaskID:           task.ID(),
			ExpectedRevision: 2,
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	if restored.IsArchived() {
		t.Fatal("task was not restored")
	}
}

func TestTaskServiceRejectsMissingTask(t *testing.T) {
	service, _, _, _, _ := newTaskServiceFixture(t)

	missingID := newTaskServiceTestID(t, time.Minute)

	_, err := service.GetTask(context.Background(), missingID)

	if !errors.Is(err, ports.ErrTaskNotFound) {
		t.Fatalf("got %v, want task not found", err)
	}
}

func TestTaskServiceRejectsNilContext(t *testing.T) {
	service, _, _, _, _ := newTaskServiceFixture(t)

	var nilContext context.Context

	_, err := service.CreateTask(
		nilContext,
		CreateTaskCommand{Title: "Invalid context"},
	)

	if err == nil {
		t.Fatal("expected nil context error")
	}
}

// Ensure the test clock follows the production Clock contract.
var _ sharedclock.Clock = taskServiceTestClock{}
