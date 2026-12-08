package application

import (
	"context"
	"errors"
	"sort"
	"testing"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/features/tasks/domain"
	"github.com/ashklucy5/finishline/backend/internal/features/tasks/ports"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

// ------------------------------------------------------------
// IN-MEMORY DEFINITION OF DONE REPOSITORY
// ------------------------------------------------------------

type definitionMemoryRepository struct {
	tasks *taskServiceMemoryRepository
	items map[id.UUID]*domain.DefinitionOfDoneItem
}

func newDefinitionMemoryRepository(
	tasks *taskServiceMemoryRepository,
) *definitionMemoryRepository {
	return &definitionMemoryRepository{
		tasks: tasks,
		items: make(map[id.UUID]*domain.DefinitionOfDoneItem),
	}
}

func (r *definitionMemoryRepository) Create(
	ctx context.Context,
	item *domain.DefinitionOfDoneItem,
) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	task, err := r.tasks.FindByID(ctx, item.TaskID())
	if err != nil {
		return err
	}

	if task.IsArchived() {
		return domain.ErrTaskArchived
	}
	if task.Status() == domain.TaskStatusCompleted {
		return domain.ErrTaskCompletionLocked
	}

	if _, exists := r.items[item.ID()]; exists {
		return ports.ErrDefinitionItemAlreadyExists
	}

	copy, err := domain.ReconstituteDefinitionOfDoneItem(item.Snapshot())
	if err != nil {
		return err
	}

	r.items[item.ID()] = copy
	return nil
}

func (r *definitionMemoryRepository) FindByID(
	ctx context.Context,
	itemID id.UUID,
) (*domain.DefinitionOfDoneItem, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	item, exists := r.items[itemID]
	if !exists {
		return nil, ports.ErrDefinitionItemNotFound
	}

	return domain.ReconstituteDefinitionOfDoneItem(item.Snapshot())
}

func (r *definitionMemoryRepository) Save(
	ctx context.Context,
	item *domain.DefinitionOfDoneItem,
	expectedRevision int64,
) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	current, exists := r.items[item.ID()]
	if !exists {
		return ports.ErrDefinitionItemNotFound
	}

	if current.TaskID() != item.TaskID() {
		return domain.ErrTaskCompletionReviewMismatch
	}

	if current.Revision() != expectedRevision {
		return ports.ErrDefinitionItemRevisionConflict
	}

	if item.Revision() != expectedRevision+1 {
		return errors.New("unexpected definition item revision")
	}

	task, err := r.tasks.FindByID(ctx, item.TaskID())
	if err != nil {
		return err
	}

	if task.IsArchived() {
		return domain.ErrTaskArchived
	}
	if task.Status() == domain.TaskStatusCompleted {
		return domain.ErrTaskCompletionLocked
	}

	copy, err := domain.ReconstituteDefinitionOfDoneItem(item.Snapshot())
	if err != nil {
		return err
	}

	r.items[item.ID()] = copy
	return nil
}

func (r *definitionMemoryRepository) ListByTaskID(
	ctx context.Context,
	taskID id.UUID,
) ([]*domain.DefinitionOfDoneItem, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	result := make([]*domain.DefinitionOfDoneItem, 0)

	for _, item := range r.items {
		if item.TaskID() != taskID {
			continue
		}

		copy, err := domain.ReconstituteDefinitionOfDoneItem(item.Snapshot())
		if err != nil {
			return nil, err
		}

		result = append(result, copy)
	}

	sort.Slice(result, func(i, j int) bool {
		if result[i].Position() != result[j].Position() {
			return result[i].Position() < result[j].Position()
		}
		return result[i].ID().String() < result[j].ID().String()
	})

	return result, nil
}

// ------------------------------------------------------------
// IN-MEMORY ATOMIC COMPLETION REPOSITORY
// ------------------------------------------------------------

type definitionMemoryCompletionRepository struct {
	tasks     *taskServiceMemoryRepository
	items     *definitionMemoryRepository
	decisions map[id.UUID][]*domain.TaskCompletionDecision
}

func newDefinitionMemoryCompletionRepository(
	tasks *taskServiceMemoryRepository,
	items *definitionMemoryRepository,
) *definitionMemoryCompletionRepository {
	return &definitionMemoryCompletionRepository{
		tasks:     tasks,
		items:     items,
		decisions: make(map[id.UUID][]*domain.TaskCompletionDecision),
	}
}

func (r *definitionMemoryCompletionRepository) CompleteTask(
	ctx context.Context,
	task *domain.Task,
	decision *domain.TaskCompletionDecision,
	expectedTaskRevision int64,
	expectedItems []ports.DefinitionItemVersion,
) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	currentTask, err := r.tasks.FindByID(ctx, task.ID())
	if err != nil {
		return err
	}

	if currentTask.Revision() != expectedTaskRevision {
		return ports.ErrTaskRevisionConflict
	}

	if currentTask.IsArchived() {
		return domain.ErrTaskArchived
	}

	if currentTask.Status() == domain.TaskStatusCompleted {
		return domain.ErrTaskAlreadyCompleted
	}

	if task.Revision() != expectedTaskRevision+1 ||
		task.Status() != domain.TaskStatusCompleted {
		return errors.New("invalid completed Task state")
	}

	// Verify the complete checklist version set.
	// This simulates the atomic consistency check required by SQLite.
	expected := make(map[id.UUID]int64, len(expectedItems))

	for _, version := range expectedItems {
		if version.ItemID.IsZero() || version.Revision < 1 {
			return ports.ErrTaskCompletionRevisionConflict
		}

		if _, exists := expected[version.ItemID]; exists {
			return ports.ErrTaskCompletionRevisionConflict
		}

		expected[version.ItemID] = version.Revision
	}

	currentItems, err := r.items.ListByTaskID(ctx, task.ID())
	if err != nil {
		return err
	}

	if len(currentItems) != len(expected) {
		return ports.ErrTaskCompletionRevisionConflict
	}

	for _, item := range currentItems {
		expectedRevision, exists := expected[item.ID()]
		if !exists || expectedRevision != item.Revision() {
			return ports.ErrTaskCompletionRevisionConflict
		}

		delete(expected, item.ID())
	}

	if len(expected) != 0 {
		return ports.ErrTaskCompletionRevisionConflict
	}

	decisionCopy, err := domain.ReconstituteTaskCompletionDecision(
		decision.Snapshot(),
	)
	if err != nil {
		return err
	}

	taskCopy, err := domain.ReconstituteTask(task.Snapshot())
	if err != nil {
		return err
	}

	// All validations and copies are complete before the Task is saved.
	if err := r.tasks.Save(
		ctx,
		taskCopy,
		expectedTaskRevision,
	); err != nil {
		return err
	}

	r.decisions[task.ID()] = append(
		r.decisions[task.ID()],
		decisionCopy,
	)

	return nil
}

func (r *definitionMemoryCompletionRepository) ListByTaskID(
	ctx context.Context,
	taskID id.UUID,
) ([]*domain.TaskCompletionDecision, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	result := make([]*domain.TaskCompletionDecision, 0)

	for _, decision := range r.decisions[taskID] {
		copy, err := domain.ReconstituteTaskCompletionDecision(
			decision.Snapshot(),
		)
		if err != nil {
			return nil, err
		}

		result = append(result, copy)
	}

	return result, nil
}

// Allows a test to simulate another transaction modifying a checklist
// between review and completion commit.
type definitionCompletionHook struct {
	delegate ports.TaskCompletionRepository
	before   func()
}

func (r *definitionCompletionHook) CompleteTask(
	ctx context.Context,
	task *domain.Task,
	decision *domain.TaskCompletionDecision,
	expectedTaskRevision int64,
	expectedItems []ports.DefinitionItemVersion,
) error {
	if r.before != nil {
		r.before()
	}

	return r.delegate.CompleteTask(
		ctx,
		task,
		decision,
		expectedTaskRevision,
		expectedItems,
	)
}

func (r *definitionCompletionHook) ListByTaskID(
	ctx context.Context,
	taskID id.UUID,
) ([]*domain.TaskCompletionDecision, error) {
	return r.delegate.ListByTaskID(ctx, taskID)
}

// ------------------------------------------------------------
// SHARED FIXTURE
// ------------------------------------------------------------

type definitionApplicationFixture struct {
	taskService    *TaskService
	tasks          *taskServiceMemoryRepository
	items          *definitionMemoryRepository
	completionRepo *definitionMemoryCompletionRepository
	definitions    *DefinitionOfDoneService
	completions    *TaskCompletionService
	clock          taskServiceTestClock
	task           *domain.Task
}

func newDefinitionApplicationFixture(
	t *testing.T,
) *definitionApplicationFixture {
	t.Helper()

	taskService, tasks, _, _, _ := newTaskServiceFixture(t)

	clock := taskServiceTestClock{
		now: taskTestApplicationTime(),
	}

	task, err := taskService.CreateTask(
		context.Background(),
		CreateTaskCommand{
			Title: "Definition of Done application test",
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	items := newDefinitionMemoryRepository(tasks)

	completionRepo := newDefinitionMemoryCompletionRepository(
		tasks,
		items,
	)

	definitions, err := NewDefinitionOfDoneService(
		tasks,
		items,
		clock,
	)
	if err != nil {
		t.Fatal(err)
	}

	completions, err := NewTaskCompletionService(
		tasks,
		items,
		completionRepo,
		clock,
	)
	if err != nil {
		t.Fatal(err)
	}

	return &definitionApplicationFixture{
		taskService:    taskService,
		tasks:          tasks,
		items:          items,
		completionRepo: completionRepo,
		definitions:    definitions,
		completions:    completions,
		clock:          clock,
		task:           task,
	}
}

func taskTestApplicationTime() time.Time {
	return time.Date(
		2026, 12, 3, 12, 0, 0, 0, time.UTC,
	)
}

func (f *definitionApplicationFixture) createItem(
	t *testing.T,
	title string,
	required bool,
	position int,
) *domain.DefinitionOfDoneItem {
	t.Helper()

	item, err := f.definitions.CreateItem(
		context.Background(),
		CreateDefinitionItemCommand{
			TaskID:   f.task.ID(),
			Title:    title,
			Required: required,
			Position: position,
		},
	)
	if err != nil {
		t.Fatalf("create definition item: %v", err)
	}

	return item
}

// ------------------------------------------------------------
// DEFINITION OF DONE SERVICE TESTS
// ------------------------------------------------------------

func TestDefinitionServiceCreatesAndListsItems(t *testing.T) {
	f := newDefinitionApplicationFixture(t)

	f.createItem(t, "First requirement", true, 1)
	f.createItem(t, "Second requirement", false, 2)

	items, err := f.definitions.ListItems(
		context.Background(),
		f.task.ID(),
	)
	if err != nil {
		t.Fatal(err)
	}

	if len(items) != 2 {
		t.Fatalf("item count = %d, want 2", len(items))
	}

	if items[0].Title() != "First requirement" ||
		items[1].Title() != "Second requirement" {
		t.Fatal("definition items are not correctly ordered")
	}
}

func TestDefinitionServiceUpdatesItemWithRevisionControl(t *testing.T) {
	f := newDefinitionApplicationFixture(t)

	item := f.createItem(t, "Original criterion", true, 1)

	title := "Updated criterion"
	required := false

	updated, err := f.definitions.UpdateItem(
		context.Background(),
		UpdateDefinitionItemCommand{
			TaskID:           f.task.ID(),
			ItemID:           item.ID(),
			ExpectedRevision: 1,
			Title:            &title,
			Required:         &required,
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	if updated.Title() != title ||
		updated.Required() {
		t.Fatal("criterion update was not preserved")
	}

	if updated.Revision() != 2 {
		t.Fatalf("revision = %d, want 2", updated.Revision())
	}

	_, err = f.definitions.UpdateItem(
		context.Background(),
		UpdateDefinitionItemCommand{
			TaskID:           f.task.ID(),
			ItemID:           item.ID(),
			ExpectedRevision: 1,
			Title:            &title,
		},
	)

	if !errors.Is(err, ports.ErrDefinitionItemRevisionConflict) {
		t.Fatalf("got %v, want item revision conflict", err)
	}
}

func TestDefinitionServiceCompletesItem(t *testing.T) {
	f := newDefinitionApplicationFixture(t)

	item := f.createItem(t, "Review document", true, 1)

	updated, err := f.definitions.CompleteItem(
		context.Background(),
		CompleteDefinitionItemCommand{
			TaskID:           f.task.ID(),
			ItemID:           item.ID(),
			ExpectedRevision: 1,
			Evidence:         "Document reviewed and verified",
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	if updated.Status() != domain.DefinitionItemCompleted {
		t.Fatal("criterion was not completed")
	}

	if updated.Evidence() != "Document reviewed and verified" {
		t.Fatal("completion evidence was not preserved")
	}

	if updated.Revision() != 2 {
		t.Fatal("completion should increment item revision")
	}
}

func TestDefinitionServiceWaivesAndReopensItem(t *testing.T) {
	f := newDefinitionApplicationFixture(t)

	item := f.createItem(t, "Optional verification", false, 1)

	waived, err := f.definitions.WaiveItem(
		context.Background(),
		WaiveDefinitionItemCommand{
			TaskID:           f.task.ID(),
			ItemID:           item.ID(),
			ExpectedRevision: 1,
			Reason:           "Not applicable to this Task",
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	if waived.Status() != domain.DefinitionItemWaived {
		t.Fatal("criterion was not waived")
	}

	reopened, err := f.definitions.ReopenItem(
		context.Background(),
		ReopenDefinitionItemCommand{
			TaskID:           f.task.ID(),
			ItemID:           item.ID(),
			ExpectedRevision: 2,
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	if reopened.Status() != domain.DefinitionItemOpen {
		t.Fatal("criterion was not reopened")
	}

	if reopened.WaiverReason() != "" {
		t.Fatal("old waiver reason was not cleared")
	}

	if reopened.Revision() != 3 {
		t.Fatal("reopening should increment revision")
	}
}

func TestDefinitionServiceRejectsMissingWaiverReason(t *testing.T) {
	f := newDefinitionApplicationFixture(t)

	item := f.createItem(t, "Criterion", true, 1)

	_, err := f.definitions.WaiveItem(
		context.Background(),
		WaiveDefinitionItemCommand{
			TaskID:           f.task.ID(),
			ItemID:           item.ID(),
			ExpectedRevision: 1,
			Reason:           " ",
		},
	)

	if !errors.Is(err, domain.ErrDefinitionItemWaiverReasonRequired) {
		t.Fatalf("got %v, want waiver reason error", err)
	}
}

func TestDefinitionServiceRejectsForeignTaskItem(t *testing.T) {
	f := newDefinitionApplicationFixture(t)

	item := f.createItem(t, "Original criterion", true, 1)

	otherTask, err := f.taskService.CreateTask(
		context.Background(),
		CreateTaskCommand{
			Title: "Different Task",
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	_, err = f.definitions.CompleteItem(
		context.Background(),
		CompleteDefinitionItemCommand{
			TaskID:           otherTask.ID(),
			ItemID:           item.ID(),
			ExpectedRevision: 1,
		},
	)

	if !errors.Is(err, domain.ErrTaskCompletionReviewMismatch) {
		t.Fatalf("got %v, want Task mismatch", err)
	}
}

func TestDefinitionServiceRejectsArchivedTask(t *testing.T) {
	f := newDefinitionApplicationFixture(t)

	_, err := f.taskService.ArchiveTask(
		context.Background(),
		ArchiveTaskCommand{
			TaskID:           f.task.ID(),
			ExpectedRevision: 1,
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	_, err = f.definitions.CreateItem(
		context.Background(),
		CreateDefinitionItemCommand{
			TaskID: f.task.ID(),
			Title:  "Should not be created",
		},
	)

	if !errors.Is(err, domain.ErrTaskArchived) {
		t.Fatalf("got %v, want archived Task error", err)
	}
}

func TestDefinitionServiceRequiresExpectedRevision(t *testing.T) {
	f := newDefinitionApplicationFixture(t)

	item := f.createItem(t, "Criterion", true, 1)

	_, err := f.definitions.CompleteItem(
		context.Background(),
		CompleteDefinitionItemCommand{
			TaskID: f.task.ID(),
			ItemID: item.ID(),
		},
	)

	if err == nil {
		t.Fatal("expected missing revision error")
	}
}

// ------------------------------------------------------------
// COMPLETION REVIEW TESTS
// ------------------------------------------------------------

func TestDefinitionServiceReviewsCompletion(t *testing.T) {
	f := newDefinitionApplicationFixture(t)

	required := f.createItem(t, "Required criterion", true, 1)
	f.createItem(t, "Optional criterion", false, 2)

	review, err := f.definitions.ReviewTask(
		context.Background(),
		ReviewTaskCompletionQuery{
			TaskID: f.task.ID(),
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	if review.CanCompleteNormally {
		t.Fatal("required outstanding criterion should prevent normal completion")
	}

	if len(review.OutstandingRequiredIDs) != 1 ||
		review.OutstandingRequiredIDs[0] != required.ID() {
		t.Fatal("required outstanding criterion was not identified")
	}

	_, err = f.definitions.CompleteItem(
		context.Background(),
		CompleteDefinitionItemCommand{
			TaskID:           f.task.ID(),
			ItemID:           required.ID(),
			ExpectedRevision: 1,
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	review, err = f.definitions.ReviewTask(
		context.Background(),
		ReviewTaskCompletionQuery{
			TaskID: f.task.ID(),
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	if !review.CanCompleteNormally {
		t.Fatal("optional outstanding criteria should not prevent normal completion")
	}
}

// ------------------------------------------------------------
// TASK COMPLETION TESTS
// ------------------------------------------------------------

func TestCompletionServiceCompletesTaskNormally(t *testing.T) {
	f := newDefinitionApplicationFixture(t)

	item := f.createItem(t, "Required criterion", true, 1)

	_, err := f.definitions.CompleteItem(
		context.Background(),
		CompleteDefinitionItemCommand{
			TaskID:           f.task.ID(),
			ItemID:           item.ID(),
			ExpectedRevision: 1,
			Evidence:         "Verified",
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	result, err := f.completions.CompleteTask(
		context.Background(),
		CompleteTaskCommand{
			TaskID:           f.task.ID(),
			ExpectedRevision: 1,
			Mode:             domain.TaskCompletionNormal,
		},
	)
	if err != nil {
		t.Fatalf("complete Task: %v", err)
	}

	if result.Task.Status() != domain.TaskStatusCompleted {
		t.Fatal("Task was not completed")
	}

	if result.Task.Revision() != 2 {
		t.Fatal("Task revision was not incremented")
	}

	if result.Decision.Mode() != domain.TaskCompletionNormal {
		t.Fatal("incorrect completion mode")
	}

	decisions, err := f.completions.ListDecisions(
		context.Background(),
		f.task.ID(),
	)
	if err != nil {
		t.Fatal(err)
	}

	if len(decisions) != 1 {
		t.Fatalf("decision count = %d, want 1", len(decisions))
	}
}

func TestCompletionServiceRejectsOutstandingRequiredCriteria(t *testing.T) {
	f := newDefinitionApplicationFixture(t)

	f.createItem(t, "Outstanding criterion", true, 1)

	_, err := f.completions.CompleteTask(
		context.Background(),
		CompleteTaskCommand{
			TaskID:           f.task.ID(),
			ExpectedRevision: 1,
			Mode:             domain.TaskCompletionNormal,
		},
	)

	if !errors.Is(err, domain.ErrTaskCompletionCriteriaOutstanding) {
		t.Fatalf("got %v, want outstanding criteria error", err)
	}

	persisted, err := f.taskService.GetTask(
		context.Background(),
		f.task.ID(),
	)
	if err != nil {
		t.Fatal(err)
	}

	if persisted.Status() != domain.TaskStatusReady {
		t.Fatal("rejected completion changed Task status")
	}
}

func TestCompletionServiceRequiresExceptionExplanation(t *testing.T) {
	f := newDefinitionApplicationFixture(t)

	f.createItem(t, "Outstanding criterion", true, 1)

	_, err := f.completions.CompleteTask(
		context.Background(),
		CompleteTaskCommand{
			TaskID:           f.task.ID(),
			ExpectedRevision: 1,
			Mode:             domain.TaskCompletionWithExceptions,
		},
	)

	if !errors.Is(err, domain.ErrTaskCompletionExceptionReasonRequired) {
		t.Fatalf("got %v, want exception explanation error", err)
	}
}

func TestCompletionServiceCompletesWithExceptions(t *testing.T) {
	f := newDefinitionApplicationFixture(t)

	item := f.createItem(t, "Outstanding requirement", true, 1)

	result, err := f.completions.CompleteTask(
		context.Background(),
		CompleteTaskCommand{
			TaskID:           f.task.ID(),
			ExpectedRevision: 1,
			Mode:             domain.TaskCompletionWithExceptions,
			Explanation:      "The remaining requirement was reviewed and explicitly accepted as an exception.",
		},
	)
	if err != nil {
		t.Fatalf("complete with exceptions: %v", err)
	}

	if result.Task.Status() != domain.TaskStatusCompleted {
		t.Fatal("Task was not completed")
	}

	if result.Decision.Mode() != domain.TaskCompletionWithExceptions {
		t.Fatal("incorrect completion decision mode")
	}

	if len(result.Decision.OutstandingRequiredIDs()) != 1 ||
		result.Decision.OutstandingRequiredIDs()[0] != item.ID() {
		t.Fatal("outstanding requirement was not recorded")
	}

	if result.Decision.Explanation() == "" {
		t.Fatal("completion exception explanation was not preserved")
	}
}

func TestCompletionServiceAllowsTaskWithoutChecklist(t *testing.T) {
	f := newDefinitionApplicationFixture(t)

	result, err := f.completions.CompleteTask(
		context.Background(),
		CompleteTaskCommand{
			TaskID:           f.task.ID(),
			ExpectedRevision: 1,
			Mode:             domain.TaskCompletionNormal,
		},
	)
	if err != nil {
		t.Fatalf("complete Task without checklist: %v", err)
	}

	if result.Task.Status() != domain.TaskStatusCompleted {
		t.Fatal("Task without checklist should be completable")
	}
}

func TestCompletionServiceRejectsStaleTaskRevision(t *testing.T) {
	f := newDefinitionApplicationFixture(t)

	_, err := f.completions.CompleteTask(
		context.Background(),
		CompleteTaskCommand{
			TaskID:           f.task.ID(),
			ExpectedRevision: 99,
			Mode:             domain.TaskCompletionNormal,
		},
	)

	if !errors.Is(err, ports.ErrTaskRevisionConflict) {
		t.Fatalf("got %v, want Task revision conflict", err)
	}
}

func TestCompletionServiceRejectsAlreadyCompletedTask(t *testing.T) {
	f := newDefinitionApplicationFixture(t)

	_, err := f.completions.CompleteTask(
		context.Background(),
		CompleteTaskCommand{
			TaskID:           f.task.ID(),
			ExpectedRevision: 1,
			Mode:             domain.TaskCompletionNormal,
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	_, err = f.completions.CompleteTask(
		context.Background(),
		CompleteTaskCommand{
			TaskID:           f.task.ID(),
			ExpectedRevision: 2,
			Mode:             domain.TaskCompletionNormal,
		},
	)

	if !errors.Is(err, domain.ErrTaskAlreadyCompleted) {
		t.Fatalf("got %v, want already completed error", err)
	}
}

func TestCompletionServiceRejectsChecklistChangesDuringReview(t *testing.T) {
	f := newDefinitionApplicationFixture(t)

	item := f.createItem(t, "Required criterion", true, 1)

	// Simulate another operation changing the checklist after the
	// completion service has reviewed it but before its transaction.
	hook := &definitionCompletionHook{
		delegate: f.completionRepo,
		before: func() {
			current, err := f.items.FindByID(
				context.Background(),
				item.ID(),
			)
			if err != nil {
				t.Fatal(err)
			}

			if err := current.Complete(
				"Completed concurrently",
				f.clock.Now(),
			); err != nil {
				t.Fatal(err)
			}

			if err := f.items.Save(
				context.Background(),
				current,
				1,
			); err != nil {
				t.Fatal(err)
			}
		},
	}

	service, err := NewTaskCompletionService(
		f.tasks,
		f.items,
		hook,
		f.clock,
	)
	if err != nil {
		t.Fatal(err)
	}

	_, err = service.CompleteTask(
		context.Background(),
		CompleteTaskCommand{
			TaskID:           f.task.ID(),
			ExpectedRevision: 1,
			Mode:             domain.TaskCompletionWithExceptions,
			Explanation:      "Explicit completion exception",
		},
	)

	if !errors.Is(err, ports.ErrTaskCompletionRevisionConflict) {
		t.Fatalf("got %v, want checklist revision conflict", err)
	}

	persisted, err := f.taskService.GetTask(
		context.Background(),
		f.task.ID(),
	)
	if err != nil {
		t.Fatal(err)
	}

	if persisted.Status() != domain.TaskStatusReady {
		t.Fatal("Task changed despite rejected checklist snapshot")
	}
}

func TestTaskServiceCannotBypassCompletionReview(t *testing.T) {
	f := newDefinitionApplicationFixture(t)

	_, err := f.taskService.ChangeTaskStatus(
		context.Background(),
		ChangeTaskStatusCommand{
			TaskID:           f.task.ID(),
			ExpectedRevision: 1,
			Status:           domain.TaskStatusCompleted,
		},
	)

	if !errors.Is(err, domain.ErrTaskCompletionRequiresReview) {
		t.Fatalf("got %v, want completion review requirement", err)
	}

	persisted, err := f.taskService.GetTask(
		context.Background(),
		f.task.ID(),
	)
	if err != nil {
		t.Fatal(err)
	}

	if persisted.Status() != domain.TaskStatusReady {
		t.Fatal("direct completion unexpectedly changed Task status")
	}
}

func TestDefinitionServiceLocksChecklistAfterCompletion(t *testing.T) {
	f := newDefinitionApplicationFixture(t)

	item := f.createItem(t, "Required criterion", true, 1)

	_, err := f.definitions.CompleteItem(
		context.Background(),
		CompleteDefinitionItemCommand{
			TaskID:           f.task.ID(),
			ItemID:           item.ID(),
			ExpectedRevision: 1,
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	_, err = f.completions.CompleteTask(
		context.Background(),
		CompleteTaskCommand{
			TaskID:           f.task.ID(),
			ExpectedRevision: 1,
			Mode:             domain.TaskCompletionNormal,
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	_, err = f.definitions.CreateItem(
		context.Background(),
		CreateDefinitionItemCommand{
			TaskID: f.task.ID(),
			Title:  "New criterion",
		},
	)

	if !errors.Is(err, domain.ErrTaskCompletionLocked) {
		t.Fatalf("got %v, want completed Task lock", err)
	}

	title := "Changed criterion"

	_, err = f.definitions.UpdateItem(
		context.Background(),
		UpdateDefinitionItemCommand{
			TaskID:           f.task.ID(),
			ItemID:           item.ID(),
			ExpectedRevision: 2,
			Title:            &title,
		},
	)

	if !errors.Is(err, domain.ErrTaskCompletionLocked) {
		t.Fatalf("got %v, want completed Task lock", err)
	}
}
