package sqlite

import (
	"context"
	"crypto/rand"
	"errors"
	"io"
	"log/slog"
	"path/filepath"
	"testing"
	"time"

	taskapplication "github.com/ashklucy5/finishline/backend/internal/features/tasks/application"
	"github.com/ashklucy5/finishline/backend/internal/features/tasks/domain"
	"github.com/ashklucy5/finishline/backend/internal/features/tasks/ports"
	"github.com/ashklucy5/finishline/backend/internal/platform/database/migrator"
	platformsqlite "github.com/ashklucy5/finishline/backend/internal/platform/database/sqlite"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type taskSQLiteFixture struct {
	database         *platformsqlite.Database
	path             string
	key              []byte
	now              time.Time
	tasks            *Repository
	goalLinks        *TaskGoalLinkRepository
	deliverableLinks *TaskDeliverableLinkRepository
	dependencies     *TaskDependencyRepository
	definitions      *DefinitionRepository
	completions      *CompletionRepository
}

type taskReferenceIDs struct {
	projectID     id.UUID
	lifeAreaID    id.UUID
	goalID        id.UUID
	milestoneID   id.UUID
	deliverableID id.UUID
}

func newTaskSQLiteFixture(t *testing.T) *taskSQLiteFixture {
	t.Helper()

	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		t.Fatalf("generate SQLCipher test key: %v", err)
	}

	fixture := &taskSQLiteFixture{
		key: key,
		path: filepath.Join(
			t.TempDir(),
			"task-engine.db",
		),
		now: time.Date(
			2026, time.December, 4,
			10, 0, 0, 123_000_000,
			time.UTC,
		),
	}
	fixture.open(t)

	t.Cleanup(func() {
		if fixture.database != nil {
			if err := fixture.database.Close(); err != nil {
				t.Errorf("close Task SQLite test database: %v", err)
			}
		}
		clear(fixture.key)
	})

	return fixture
}

func (f *taskSQLiteFixture) open(t *testing.T) {
	t.Helper()

	database, err := platformsqlite.Open(
		context.Background(),
		platformsqlite.Config{
			Path:           f.path,
			Key:            f.key,
			ReaderPoolSize: 2,
			BusyTimeout:    5 * time.Second,
		},
	)
	if err != nil {
		t.Fatalf("open Task SQLCipher database: %v", err)
	}
	f.database = database

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	if _, err := migrator.Apply(
		context.Background(),
		database.Writer(),
		logger,
	); err != nil {
		t.Fatalf("apply Task SQLite test migrations: %v", err)
	}

	f.tasks, err = NewRepository(database.Writer())
	if err != nil {
		t.Fatalf("construct Task repository: %v", err)
	}
	f.goalLinks, err = NewTaskGoalLinkRepository(database.Writer())
	if err != nil {
		t.Fatalf("construct Task-Goal repository: %v", err)
	}
	f.deliverableLinks, err = NewTaskDeliverableLinkRepository(database.Writer())
	if err != nil {
		t.Fatalf("construct Task-Deliverable repository: %v", err)
	}
	f.dependencies, err = NewTaskDependencyRepository(database.Writer())
	if err != nil {
		t.Fatalf("construct Task dependency repository: %v", err)
	}
	f.definitions, err = NewDefinitionOfDoneRepository(database.Writer())
	if err != nil {
		t.Fatalf("construct Definition of Done repository: %v", err)
	}
	f.completions, err = NewTaskCompletionRepository(database.Writer())
	if err != nil {
		t.Fatalf("construct Task completion repository: %v", err)
	}
}

func (f *taskSQLiteFixture) reopen(t *testing.T) {
	t.Helper()
	if err := f.database.Close(); err != nil {
		t.Fatalf("close Task database before reopen: %v", err)
	}
	f.open(t)
}

func (f *taskSQLiteFixture) newTask(
	t *testing.T,
	title string,
	offset time.Duration,
) *domain.Task {
	t.Helper()

	now := f.now.Add(offset)
	taskID, err := id.NewUUIDv7At(now)
	if err != nil {
		t.Fatalf("generate Task ID: %v", err)
	}
	task, err := domain.NewTask(
		taskID,
		domain.TaskCreateParams{Title: title},
		now,
	)
	if err != nil {
		t.Fatalf("construct Task: %v", err)
	}
	if err := f.tasks.Create(context.Background(), task); err != nil {
		t.Fatalf("persist Task: %v", err)
	}
	return task
}

func (f *taskSQLiteFixture) newDefinitionItem(
	t *testing.T,
	taskID id.UUID,
	title string,
	required bool,
	position int,
	offset time.Duration,
) *domain.DefinitionOfDoneItem {
	t.Helper()

	now := f.now.Add(offset)
	itemID, err := id.NewUUIDv7At(now)
	if err != nil {
		t.Fatalf("generate Definition of Done item ID: %v", err)
	}
	item, err := domain.NewDefinitionOfDoneItem(
		itemID,
		domain.DefinitionItemCreateParams{
			TaskID:      taskID,
			Title:       title,
			Description: "Initial description",
			Required:    required,
			Position:    position,
		},
		now,
	)
	if err != nil {
		t.Fatalf("construct Definition of Done item: %v", err)
	}
	if err := f.definitions.Create(context.Background(), item); err != nil {
		t.Fatalf("persist Definition of Done item: %v", err)
	}
	return item
}

func (f *taskSQLiteFixture) seedReferences(t *testing.T) taskReferenceIDs {
	t.Helper()

	ctx := context.Background()
	makeID := func(offset time.Duration) id.UUID {
		t.Helper()
		value, err := id.NewUUIDv7At(f.now.Add(offset))
		if err != nil {
			t.Fatal(err)
		}
		return value
	}

	refs := taskReferenceIDs{
		projectID:     makeID(time.Second),
		lifeAreaID:    makeID(2 * time.Second),
		goalID:        makeID(3 * time.Second),
		milestoneID:   makeID(4 * time.Second),
		deliverableID: makeID(5 * time.Second),
	}

	_, err := f.database.Writer().ExecContext(
		ctx,
		`INSERT INTO projects (id, title, created_at_ms, updated_at_ms)
		 VALUES (?, ?, ?, ?);`,
		refs.projectID.Bytes(),
		"Task Repository Project",
		f.now.UnixMilli(),
		f.now.UnixMilli(),
	)
	if err != nil {
		t.Fatalf("insert reference project: %v", err)
	}

	_, err = f.database.Writer().ExecContext(
		ctx,
		`INSERT INTO life_areas (id, name, created_at_ms, updated_at_ms)
		 VALUES (?, ?, ?, ?);`,
		refs.lifeAreaID.Bytes(),
		"Task Repository Life Area",
		f.now.UnixMilli(),
		f.now.UnixMilli(),
	)
	if err != nil {
		t.Fatalf("insert reference Life Area: %v", err)
	}

	_, err = f.database.Writer().ExecContext(
		ctx,
		`INSERT INTO goals (id, area_id, title, created_at_ms, updated_at_ms)
		 VALUES (?, ?, ?, ?, ?);`,
		refs.goalID.Bytes(),
		refs.lifeAreaID.Bytes(),
		"Task Repository Goal",
		f.now.UnixMilli(),
		f.now.UnixMilli(),
	)
	if err != nil {
		t.Fatalf("insert reference Goal: %v", err)
	}

	_, err = f.database.Writer().ExecContext(
		ctx,
		`INSERT INTO milestones (id, project_id, title, sequence, created_at_ms, updated_at_ms)
		 VALUES (?, ?, ?, ?, ?, ?);`,
		refs.milestoneID.Bytes(),
		refs.projectID.Bytes(),
		"Task Repository Milestone",
		1,
		f.now.UnixMilli(),
		f.now.UnixMilli(),
	)
	if err != nil {
		t.Fatalf("insert reference Milestone: %v", err)
	}

	_, err = f.database.Writer().ExecContext(
		ctx,
		`INSERT INTO deliverables (id, project_id, milestone_id, title, created_at_ms, updated_at_ms)
		 VALUES (?, ?, ?, ?, ?, ?);`,
		refs.deliverableID.Bytes(),
		refs.projectID.Bytes(),
		refs.milestoneID.Bytes(),
		"Task Repository Deliverable",
		f.now.UnixMilli(),
		f.now.UnixMilli(),
	)
	if err != nil {
		t.Fatalf("insert reference Deliverable: %v", err)
	}

	return refs
}

func cloneTask(t *testing.T, task *domain.Task) *domain.Task {
	t.Helper()
	clone, err := domain.ReconstituteTask(task.Snapshot())
	if err != nil {
		t.Fatalf("clone Task: %v", err)
	}
	return clone
}

func TestNewTaskSQLiteRepositoriesRequireDatabase(t *testing.T) {
	if repository, err := NewRepository(nil); err == nil || repository != nil {
		t.Fatal("Task repository must reject a nil database")
	}
	if repository, err := NewTaskGoalLinkRepository(nil); err == nil || repository != nil {
		t.Fatal("Task-Goal repository must reject a nil database")
	}
	if repository, err := NewTaskDeliverableLinkRepository(nil); err == nil || repository != nil {
		t.Fatal("Task-Deliverable repository must reject a nil database")
	}
	if repository, err := NewTaskDependencyRepository(nil); err == nil || repository != nil {
		t.Fatal("Task dependency repository must reject a nil database")
	}
	if repository, err := NewDefinitionOfDoneRepository(nil); err == nil || repository != nil {
		t.Fatal("Definition of Done repository must reject a nil database")
	}
	if repository, err := NewTaskCompletionRepository(nil); err == nil || repository != nil {
		t.Fatal("Task completion repository must reject a nil database")
	}
}

func TestTaskRepositoryPersistsRelationshipsEstimatesDeadlinesAndReopens(t *testing.T) {
	f := newTaskSQLiteFixture(t)
	ctx := context.Background()
	refs := f.seedReferences(t)

	parent := f.newTask(t, "Parent Task", time.Minute)

	minimum, likely, maximum := 25, 40, 75
	dueAt := f.now.Add(48 * time.Hour)
	deadline := &domain.Deadline{
		Kind:  domain.DeadlineHard,
		DueAt: &dueAt,
	}
	estimate, err := domain.NewDurationEstimate(minimum, likely, maximum)
	if err != nil {
		t.Fatal(err)
	}

	childID, err := id.NewUUIDv7At(f.now.Add(2 * time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	child, err := domain.NewTask(
		childID,
		domain.TaskCreateParams{
			ProjectID:    &refs.projectID,
			LifeAreaID:   &refs.lifeAreaID,
			MilestoneID:  &refs.milestoneID,
			ParentTaskID: pointerUUID(parent.ID()),
			Title:        "Persisted Task",
			Description:  "Task persistence round trip",
			Type:         domain.TaskTypeEvent,
			Priority:     domain.TaskPriority2,
			Estimate:     estimate,
			Deadline:     deadline,
		},
		f.now.Add(2*time.Minute),
	)
	if err != nil {
		t.Fatal(err)
	}
	if err := f.tasks.Create(ctx, child); err != nil {
		t.Fatalf("create Task: %v", err)
	}

	f.reopen(t)

	stored, err := f.tasks.FindByID(ctx, childID)
	if err != nil {
		t.Fatalf("find Task after database reopen: %v", err)
	}
	if stored.ID() != childID || stored.Title() != "Persisted Task" {
		t.Fatal("Task identity or title did not survive database reopen")
	}
	if stored.ProjectID() == nil || *stored.ProjectID() != refs.projectID {
		t.Fatal("Project relationship was not persisted")
	}
	if stored.LifeAreaID() == nil || *stored.LifeAreaID() != refs.lifeAreaID {
		t.Fatal("Life Area relationship was not persisted")
	}
	if stored.MilestoneID() == nil || *stored.MilestoneID() != refs.milestoneID {
		t.Fatal("Milestone relationship was not persisted")
	}
	if stored.ParentTaskID() == nil || *stored.ParentTaskID() != parent.ID() {
		t.Fatal("parent Task relationship was not persisted")
	}
	if stored.Type() != domain.TaskTypeEvent || stored.Priority() != domain.TaskPriority2 {
		t.Fatal("Task type or priority was not persisted")
	}
	persistedEstimate := stored.Estimate()
	if persistedEstimate == nil ||
		persistedEstimate.MinimumMinutes == nil ||
		persistedEstimate.LikelyMinutes == nil ||
		persistedEstimate.MaximumMinutes == nil ||
		*persistedEstimate.MinimumMinutes != minimum ||
		*persistedEstimate.LikelyMinutes != likely ||
		*persistedEstimate.MaximumMinutes != maximum {
		t.Fatal("three-point duration estimate was not persisted")
	}
	persistedDeadline := stored.Deadline()
	if persistedDeadline == nil || persistedDeadline.Kind != domain.DeadlineHard ||
		persistedDeadline.DueAt == nil ||
		!persistedDeadline.DueAt.Equal(time.UnixMilli(dueAt.UnixMilli()).UTC()) {
		t.Fatal("hard deadline was not persisted")
	}
}

func TestTaskRepositoryRevisionConflictArchiveAndRestore(t *testing.T) {
	f := newTaskSQLiteFixture(t)
	ctx := context.Background()
	task := f.newTask(t, "Initial Task", time.Minute)

	updated := cloneTask(t, task)
	if err := updated.UpdateDetails(
		domain.TaskUpdateParams{
			Title:       "Updated Task",
			Description: "Updated description",
		},
		f.now.Add(2*time.Minute),
	); err != nil {
		t.Fatal(err)
	}
	if err := f.tasks.Save(ctx, updated, 1); err != nil {
		t.Fatalf("save Task revision 2: %v", err)
	}

	stale := cloneTask(t, task)
	if err := stale.UpdateDetails(
		domain.TaskUpdateParams{
			Title:       "Stale Update",
			Description: "Should not overwrite revision 2",
		},
		f.now.Add(3*time.Minute),
	); err != nil {
		t.Fatal(err)
	}
	if err := f.tasks.Save(ctx, stale, 1); !errors.Is(err, ports.ErrTaskRevisionConflict) {
		t.Fatalf("got %v, want Task revision conflict", err)
	}

	current, err := f.tasks.FindByID(ctx, task.ID())
	if err != nil {
		t.Fatal(err)
	}
	if current.Title() != "Updated Task" || current.Revision() != 2 {
		t.Fatal("stale update changed the stored Task")
	}

	if err := current.Archive(f.now.Add(4 * time.Minute)); err != nil {
		t.Fatal(err)
	}
	if err := f.tasks.Save(ctx, current, 2); err != nil {
		t.Fatalf("archive Task: %v", err)
	}
	archived, err := f.tasks.FindByID(ctx, task.ID())
	if err != nil {
		t.Fatal(err)
	}
	if !archived.IsArchived() || archived.Revision() != 3 {
		t.Fatal("Task archive state was not persisted")
	}

	if err := archived.Restore(f.now.Add(5 * time.Minute)); err != nil {
		t.Fatal(err)
	}
	if err := f.tasks.Save(ctx, archived, 3); err != nil {
		t.Fatalf("restore Task: %v", err)
	}
	restored, err := f.tasks.FindByID(ctx, task.ID())
	if err != nil {
		t.Fatal(err)
	}
	if restored.IsArchived() || restored.Revision() != 4 {
		t.Fatal("Task restore state was not persisted")
	}

	if err := f.tasks.Create(ctx, restored); err == nil {
		t.Fatal("duplicate Task create unexpectedly succeeded")
	}
}

func TestTaskRelationshipRepositoriesDuplicatesReverseLookupsAndDependencyTypes(t *testing.T) {
	f := newTaskSQLiteFixture(t)
	ctx := context.Background()
	refs := f.seedReferences(t)

	tasks := []*domain.Task{
		f.newTask(t, "Dependency A", time.Minute),
		f.newTask(t, "Dependency B", 2*time.Minute),
		f.newTask(t, "Dependency C", 3*time.Minute),
		f.newTask(t, "Dependency D", 4*time.Minute),
		f.newTask(t, "Dependency E", 5*time.Minute),
	}

	goalLink, err := domain.NewTaskGoalLink(tasks[0].ID(), refs.goalID)
	if err != nil {
		t.Fatal(err)
	}
	if err := f.goalLinks.Create(ctx, goalLink); err != nil {
		t.Fatalf("create Task-Goal link: %v", err)
	}
	if err := f.goalLinks.Create(ctx, goalLink); !errors.Is(err, ports.ErrTaskGoalLinkConflict) {
		t.Fatalf("duplicate Task-Goal link returned %v", err)
	}
	byGoal, err := f.goalLinks.ListByGoalID(ctx, refs.goalID)
	if err != nil || len(byGoal) != 1 || byGoal[0].TaskID() != tasks[0].ID() {
		t.Fatalf("reverse Task-Goal lookup = %v, error = %v", byGoal, err)
	}
	byTaskGoal, err := f.goalLinks.ListByTaskID(ctx, tasks[0].ID())
	if err != nil || len(byTaskGoal) != 1 || byTaskGoal[0].GoalID() != refs.goalID {
		t.Fatalf("Task-Goal lookup by Task = %v, error = %v", byTaskGoal, err)
	}

	deliverableLink, err := domain.NewTaskDeliverableLink(
		tasks[0].ID(),
		refs.deliverableID,
		domain.DeliverableContributionRequired,
	)
	if err != nil {
		t.Fatal(err)
	}
	if err := f.deliverableLinks.Create(ctx, deliverableLink); err != nil {
		t.Fatalf("create Task-Deliverable link: %v", err)
	}
	if err := f.deliverableLinks.Create(ctx, deliverableLink); !errors.Is(err, ports.ErrTaskDeliverableLinkConflict) {
		t.Fatalf("duplicate Task-Deliverable link returned %v", err)
	}
	if err := f.deliverableLinks.UpdateRole(
		ctx,
		tasks[0].ID(),
		refs.deliverableID,
		domain.DeliverableContributionSupporting,
	); err != nil {
		t.Fatalf("update Task-Deliverable role: %v", err)
	}
	byDeliverable, err := f.deliverableLinks.ListByDeliverableID(ctx, refs.deliverableID)
	if err != nil || len(byDeliverable) != 1 ||
		byDeliverable[0].Role() != domain.DeliverableContributionSupporting {
		t.Fatalf("reverse Task-Deliverable lookup = %v, error = %v", byDeliverable, err)
	}
	byTaskDeliverable, err := f.deliverableLinks.ListByTaskID(ctx, tasks[0].ID())
	if err != nil || len(byTaskDeliverable) != 1 ||
		byTaskDeliverable[0].DeliverableID() != refs.deliverableID {
		t.Fatalf("Task-Deliverable lookup by Task = %v, error = %v", byTaskDeliverable, err)
	}

	dependencyCases := []struct {
		predecessor int
		successor   int
		typeValue   domain.DependencyType
	}{
		{0, 1, domain.DependencyFinishToStart},
		{1, 2, domain.DependencyStartToStart},
		{2, 3, domain.DependencyFinishToFinish},
		{3, 4, domain.DependencyStartToFinish},
	}
	for _, testCase := range dependencyCases {
		dependency, err := domain.NewTaskDependency(
			tasks[testCase.predecessor].ID(),
			tasks[testCase.successor].ID(),
			testCase.typeValue,
			15,
		)
		if err != nil {
			t.Fatal(err)
		}
		if err := f.dependencies.Create(ctx, dependency); err != nil {
			t.Fatalf("persist %s dependency: %v", testCase.typeValue, err)
		}
	}

	middle, err := f.dependencies.ListByTaskID(ctx, tasks[2].ID())
	if err != nil || len(middle) != 2 {
		t.Fatalf("dependency reverse lookup returned %d edges, error = %v", len(middle), err)
	}
	foundTypes := map[domain.DependencyType]bool{}
	for _, dependency := range middle {
		foundTypes[dependency.Type()] = true
	}
	if !foundTypes[domain.DependencyStartToStart] ||
		!foundTypes[domain.DependencyFinishToFinish] {
		t.Fatal("dependency lookup did not preserve the four-type relationship graph")
	}

	duplicate, _ := domain.NewTaskDependency(
		tasks[0].ID(),
		tasks[1].ID(),
		domain.DependencyFinishToStart,
		15,
	)
	if err := f.dependencies.Create(ctx, duplicate); !errors.Is(err, ports.ErrTaskDependencyConflict) {
		t.Fatalf("duplicate dependency returned %v", err)
	}

	missingTaskDependency, _ := domain.NewTaskDependency(
		newTaskID(t, f.now.Add(6*time.Minute)),
		tasks[0].ID(),
		domain.DependencyStartToFinish,
		0,
	)
	if err := f.dependencies.Create(ctx, missingTaskDependency); err == nil {
		t.Fatal("Task dependency repository accepted a missing Task foreign key")
	}

	missingGoalLink, _ := domain.NewTaskGoalLink(tasks[1].ID(), newTaskID(t, f.now.Add(7*time.Minute)))
	if err := f.goalLinks.Create(ctx, missingGoalLink); err == nil {
		t.Fatal("Task-Goal repository accepted a missing Goal foreign key")
	}
}

func TestDefinitionRepositoryOrderingRevisionEvidenceWaiverAndReopen(t *testing.T) {
	f := newTaskSQLiteFixture(t)
	ctx := context.Background()
	task := f.newTask(t, "Checklist Task", time.Minute)

	later := f.newDefinitionItem(t, task.ID(), "Later criterion", true, 2, 3*time.Minute)
	earlier := f.newDefinitionItem(t, task.ID(), "Earlier criterion", true, 1, 2*time.Minute)
	optional := f.newDefinitionItem(t, task.ID(), "Optional criterion", false, 3, 4*time.Minute)

	items, err := f.definitions.ListByTaskID(ctx, task.ID())
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 3 || items[0].ID() != earlier.ID() || items[1].ID() != later.ID() || items[2].ID() != optional.ID() {
		t.Fatal("Definition of Done items were not returned in stable position order")
	}

	staleOriginal, err := domain.ReconstituteDefinitionOfDoneItem(items[0].Snapshot())
	if err != nil {
		t.Fatal(err)
	}
	updated := items[0]
	if err := updated.UpdateDetails(
		domain.DefinitionItemUpdateParams{
			Title:       "Earlier criterion updated",
			Description: "Revised description",
			Required:    true,
			Position:    1,
		},
		f.now.Add(5*time.Minute),
	); err != nil {
		t.Fatal(err)
	}
	if err := f.definitions.Save(ctx, updated, 1); err != nil {
		t.Fatalf("save Definition of Done update: %v", err)
	}

	if err := staleOriginal.UpdateDetails(
		domain.DefinitionItemUpdateParams{
			Title:       "Stale criterion update",
			Description: "Must not overwrite",
			Required:    true,
			Position:    1,
		},
		f.now.Add(6*time.Minute),
	); err != nil {
		t.Fatal(err)
	}
	if err := f.definitions.Save(ctx, staleOriginal, 1); !errors.Is(err, ports.ErrDefinitionItemRevisionConflict) {
		t.Fatalf("stale Definition of Done update returned %v", err)
	}

	completed, err := f.definitions.FindByID(ctx, later.ID())
	if err != nil {
		t.Fatal(err)
	}
	if err := completed.Complete("Evidence retained", f.now.Add(7*time.Minute)); err != nil {
		t.Fatal(err)
	}
	if err := f.definitions.Save(ctx, completed, 1); err != nil {
		t.Fatalf("save completed criterion: %v", err)
	}

	waived, err := f.definitions.FindByID(ctx, optional.ID())
	if err != nil {
		t.Fatal(err)
	}
	if err := waived.Waive("Not needed for this task", f.now.Add(8*time.Minute)); err != nil {
		t.Fatal(err)
	}
	if err := f.definitions.Save(ctx, waived, 1); err != nil {
		t.Fatalf("save waived criterion: %v", err)
	}
	if err := waived.Reopen(f.now.Add(9 * time.Minute)); err != nil {
		t.Fatal(err)
	}
	if err := f.definitions.Save(ctx, waived, 2); err != nil {
		t.Fatalf("reopen waived criterion: %v", err)
	}

	stored, err := f.definitions.FindByID(ctx, later.ID())
	if err != nil {
		t.Fatal(err)
	}
	if stored.Status() != domain.DefinitionItemCompleted || stored.Evidence() != "Evidence retained" {
		t.Fatal("completed criterion evidence was not persisted")
	}
	storedWaived, err := f.definitions.FindByID(ctx, optional.ID())
	if err != nil {
		t.Fatal(err)
	}
	if storedWaived.Status() != domain.DefinitionItemOpen || storedWaived.WaiverReason() != "" {
		t.Fatal("reopened criterion did not clear waiver state")
	}

	archivedTask, err := f.tasks.FindByID(ctx, task.ID())
	if err != nil {
		t.Fatal(err)
	}
	if err := archivedTask.Archive(f.now.Add(10 * time.Minute)); err != nil {
		t.Fatal(err)
	}
	if err := f.tasks.Save(ctx, archivedTask, 1); err != nil {
		t.Fatal(err)
	}
	newID, err := id.NewUUIDv7At(f.now.Add(11 * time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	newItem, err := domain.NewDefinitionOfDoneItem(
		newID,
		domain.DefinitionItemCreateParams{
			TaskID:   task.ID(),
			Title:    "Archived parent item",
			Required: true,
		},
		f.now.Add(11*time.Minute),
	)
	if err != nil {
		t.Fatal(err)
	}
	if err := f.definitions.Create(ctx, newItem); !errors.Is(err, domain.ErrTaskArchived) {
		t.Fatalf("create item for archived Task returned %v", err)
	}
}

func TestCompletionRepositoryAtomicCompletionAndImmutableChecklistSnapshot(t *testing.T) {
	f := newTaskSQLiteFixture(t)
	ctx := context.Background()
	task := f.newTask(t, "Completion Task", time.Minute)

	required := f.newDefinitionItem(t, task.ID(), "Original required criterion", true, 1, 2*time.Minute)
	optional := f.newDefinitionItem(t, task.ID(), "Optional criterion", false, 2, 3*time.Minute)
	if err := required.Complete("Original evidence", f.now.Add(4*time.Minute)); err != nil {
		t.Fatal(err)
	}
	if err := f.definitions.Save(ctx, required, 1); err != nil {
		t.Fatal(err)
	}

	items, err := f.definitions.ListByTaskID(ctx, task.ID())
	if err != nil {
		t.Fatal(err)
	}
	decisionID, err := id.NewUUIDv7At(f.now.Add(5 * time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	decision, err := domain.NewTaskCompletionDecision(
		decisionID,
		task.ID(),
		items,
		domain.TaskCompletionNormal,
		"",
		f.now.Add(5*time.Minute),
	)
	if err != nil {
		t.Fatalf("construct completion decision: %v", err)
	}

	versions := make([]ports.DefinitionItemVersion, 0, len(items))
	for _, item := range items {
		versions = append(versions, ports.DefinitionItemVersion{
			ItemID:   item.ID(),
			Revision: item.Revision(),
		})
	}

	completedTask := cloneTask(t, task)
	if err := completedTask.ChangeStatus(domain.TaskStatusCompleted, f.now.Add(5*time.Minute)); err != nil {
		t.Fatal(err)
	}
	if err := f.completions.CompleteTask(
		ctx,
		completedTask,
		decision,
		1,
		versions,
	); err != nil {
		t.Fatalf("complete Task atomically: %v", err)
	}

	storedTask, err := f.tasks.FindByID(ctx, task.ID())
	if err != nil {
		t.Fatal(err)
	}
	if storedTask.Status() != domain.TaskStatusCompleted || storedTask.Revision() != 2 {
		t.Fatal("Task completion status and revision were not committed")
	}
	if err := f.definitions.Save(ctx, required, required.Revision()); !errors.Is(err, domain.ErrTaskCompletionLocked) {
		t.Fatalf("checklist mutation while Task is completed returned %v", err)
	}

	// The decision and its immutable event payload must survive a complete
	// SQLCipher connection close and application-style reopen.
	f.reopen(t)
	storedTask, err = f.tasks.FindByID(ctx, task.ID())
	if err != nil {
		t.Fatalf("read completed Task after database reopen: %v", err)
	}

	history, err := f.completions.ListByTaskID(ctx, task.ID())
	if err != nil {
		t.Fatalf("read Task completion history: %v", err)
	}
	if len(history) != 1 {
		t.Fatalf("completion history entries = %d, want 1", len(history))
	}
	snapshots := history[0].ChecklistItems()
	if len(snapshots) != 2 {
		t.Fatalf("historical checklist items = %d, want 2", len(snapshots))
	}
	if snapshots[0].ID != required.ID() ||
		snapshots[0].Title != "Original required criterion" ||
		snapshots[0].Status != domain.DefinitionItemCompleted ||
		snapshots[0].Evidence != "Original evidence" ||
		snapshots[0].Revision != 2 {
		t.Fatal("completion history did not preserve the full required item snapshot")
	}
	if snapshots[1].ID != optional.ID() || snapshots[1].Title != "Optional criterion" {
		t.Fatal("completion history did not preserve the optional item snapshot")
	}

	// Reopening the Task permits checklist changes, but must not rewrite
	// the immutable completion snapshot.
	if err := storedTask.ChangeStatus(domain.TaskStatusInProgress, f.now.Add(6*time.Minute)); err != nil {
		t.Fatal(err)
	}
	if err := f.tasks.Save(ctx, storedTask, 2); err != nil {
		t.Fatalf("reopen completed Task: %v", err)
	}

	currentRequired, err := f.definitions.FindByID(ctx, required.ID())
	if err != nil {
		t.Fatal(err)
	}
	if err := currentRequired.Reopen(f.now.Add(7 * time.Minute)); err != nil {
		t.Fatal(err)
	}
	if err := f.definitions.Save(ctx, currentRequired, 2); err != nil {
		t.Fatalf("reopen completion criterion: %v", err)
	}
	if err := currentRequired.UpdateDetails(
		domain.DefinitionItemUpdateParams{
			Title:       "Revised criterion after reopening",
			Description: "Changed after the historical decision",
			Required:    true,
			Position:    1,
		},
		f.now.Add(8*time.Minute),
	); err != nil {
		t.Fatal(err)
	}
	if err := f.definitions.Save(ctx, currentRequired, 3); err != nil {
		t.Fatalf("update criterion after reopening: %v", err)
	}

	history, err = f.completions.ListByTaskID(ctx, task.ID())
	if err != nil {
		t.Fatal(err)
	}
	preserved := history[0].ChecklistItems()[0]
	if preserved.Title != "Original required criterion" ||
		preserved.Evidence != "Original evidence" ||
		preserved.Revision != 2 {
		t.Fatal("later checklist edits changed the immutable historical snapshot")
	}
}

type taskFixedClock struct {
	now time.Time
}

func (c taskFixedClock) Now() time.Time {
	return c.now
}

func TestTaskCompletionApplicationServiceUsesAtomicPersistence(t *testing.T) {
	f := newTaskSQLiteFixture(t)
	ctx := context.Background()
	task := f.newTask(t, "Application Completion Task", time.Minute)
	required := f.newDefinitionItem(t, task.ID(), "Required criterion", true, 1, 2*time.Minute)
	optional := f.newDefinitionItem(t, task.ID(), "Optional criterion", false, 2, 3*time.Minute)

	if err := required.Complete("Evidence from application test", f.now.Add(4*time.Minute)); err != nil {
		t.Fatal(err)
	}
	if err := f.definitions.Save(ctx, required, 1); err != nil {
		t.Fatal(err)
	}

	service, err := taskapplication.NewTaskCompletionService(
		f.tasks,
		f.definitions,
		f.completions,
		taskFixedClock{now: f.now.Add(5 * time.Minute)},
	)
	if err != nil {
		t.Fatalf("construct Task completion application service: %v", err)
	}

	result, err := service.CompleteTask(
		ctx,
		taskapplication.CompleteTaskCommand{
			TaskID:           task.ID(),
			ExpectedRevision: 1,
			Mode:             domain.TaskCompletionNormal,
		},
	)
	if err != nil {
		t.Fatalf("complete Task through application service: %v", err)
	}
	if result.Task.Status() != domain.TaskStatusCompleted ||
		result.Task.Revision() != 2 || len(result.Decision.ChecklistItems()) != 2 ||
		len(result.Review.OptionalOutstandingIDs) != 1 ||
		result.Review.OptionalOutstandingIDs[0] != optional.ID() {
		t.Fatal("application completion result did not preserve Task and checklist review")
	}

	history, err := service.ListDecisions(ctx, task.ID())
	if err != nil || len(history) != 1 {
		t.Fatalf("application completion history = %d, error = %v", len(history), err)
	}
	if history[0].ChecklistItems()[0].Evidence != "Evidence from application test" {
		t.Fatal("application completion history lost checklist evidence")
	}
}

func TestCompletionRepositoryTaskRevisionConflictLeavesTaskUnchanged(t *testing.T) {
	f := newTaskSQLiteFixture(t)
	ctx := context.Background()
	task := f.newTask(t, "Task Revision Concurrency", time.Minute)
	stale := cloneTask(t, task)

	updated := cloneTask(t, task)
	if err := updated.UpdateDetails(
		domain.TaskUpdateParams{
			Title:       "Changed before completion",
			Description: "New canonical revision",
		},
		f.now.Add(2*time.Minute),
	); err != nil {
		t.Fatal(err)
	}
	if err := f.tasks.Save(ctx, updated, 1); err != nil {
		t.Fatal(err)
	}

	decisionID, err := id.NewUUIDv7At(f.now.Add(3 * time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	decision, err := domain.NewTaskCompletionDecision(
		decisionID,
		task.ID(),
		nil,
		domain.TaskCompletionNormal,
		"",
		f.now.Add(3*time.Minute),
	)
	if err != nil {
		t.Fatal(err)
	}
	if err := stale.ChangeStatus(domain.TaskStatusCompleted, f.now.Add(3*time.Minute)); err != nil {
		t.Fatal(err)
	}
	if err := f.completions.CompleteTask(ctx, stale, decision, 1, nil); !errors.Is(err, ports.ErrTaskRevisionConflict) {
		t.Fatalf("got %v, want Task revision conflict", err)
	}

	stored, err := f.tasks.FindByID(ctx, task.ID())
	if err != nil {
		t.Fatal(err)
	}
	if stored.Status() != domain.TaskStatusReady || stored.Revision() != 2 ||
		stored.Title() != "Changed before completion" {
		t.Fatal("stale completion changed the canonical Task")
	}
	history, err := f.completions.ListByTaskID(ctx, task.ID())
	if err != nil || len(history) != 0 {
		t.Fatalf("completion history after Task revision conflict = %d, error = %v", len(history), err)
	}
}

func TestCompletionRepositoryPersistsCompletionWithExceptions(t *testing.T) {
	f := newTaskSQLiteFixture(t)
	ctx := context.Background()
	task := f.newTask(t, "Completion With Exceptions", time.Minute)
	item := f.newDefinitionItem(t, task.ID(), "Required but outstanding", true, 1, 2*time.Minute)

	decisionID, err := id.NewUUIDv7At(f.now.Add(3 * time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	decision, err := domain.NewTaskCompletionDecision(
		decisionID,
		task.ID(),
		[]*domain.DefinitionOfDoneItem{item},
		domain.TaskCompletionWithExceptions,
		"The remaining requirement is documented and accepted for this completion.",
		f.now.Add(3*time.Minute),
	)
	if err != nil {
		t.Fatal(err)
	}

	completedTask := cloneTask(t, task)
	if err := completedTask.ChangeStatus(domain.TaskStatusCompleted, f.now.Add(3*time.Minute)); err != nil {
		t.Fatal(err)
	}
	if err := f.completions.CompleteTask(
		ctx,
		completedTask,
		decision,
		1,
		[]ports.DefinitionItemVersion{{ItemID: item.ID(), Revision: item.Revision()}},
	); err != nil {
		t.Fatalf("persist completion with exceptions: %v", err)
	}

	history, err := f.completions.ListByTaskID(ctx, task.ID())
	if err != nil || len(history) != 1 {
		t.Fatalf("completion history = %d, error = %v", len(history), err)
	}
	if history[0].Mode() != domain.TaskCompletionWithExceptions ||
		history[0].Explanation() != decision.Explanation() ||
		len(history[0].OutstandingRequiredIDs()) != 1 {
		t.Fatal("completion-with-exceptions decision was not persisted correctly")
	}
}

func TestCompletionRepositoryChecklistRevisionConflictLeavesTaskUnchanged(t *testing.T) {
	f := newTaskSQLiteFixture(t)
	ctx := context.Background()
	task := f.newTask(t, "Checklist Concurrency Task", time.Minute)
	item := f.newDefinitionItem(t, task.ID(), "Required criterion", true, 1, 2*time.Minute)

	decisionID, err := id.NewUUIDv7At(f.now.Add(3 * time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	decision, err := domain.NewTaskCompletionDecision(
		decisionID,
		task.ID(),
		[]*domain.DefinitionOfDoneItem{item},
		domain.TaskCompletionWithExceptions,
		"Proceeding with an explicitly recorded exception",
		f.now.Add(3*time.Minute),
	)
	if err != nil {
		t.Fatal(err)
	}

	if err := item.UpdateDetails(
		domain.DefinitionItemUpdateParams{
			Title:       "Changed after review",
			Description: "New revision",
			Required:    true,
			Position:    1,
		},
		f.now.Add(4*time.Minute),
	); err != nil {
		t.Fatal(err)
	}
	if err := f.definitions.Save(ctx, item, 1); err != nil {
		t.Fatal(err)
	}

	completedTask := cloneTask(t, task)
	if err := completedTask.ChangeStatus(domain.TaskStatusCompleted, f.now.Add(5*time.Minute)); err != nil {
		t.Fatal(err)
	}
	err = f.completions.CompleteTask(
		ctx,
		completedTask,
		decision,
		1,
		[]ports.DefinitionItemVersion{{ItemID: item.ID(), Revision: 1}},
	)
	if !errors.Is(err, ports.ErrTaskCompletionRevisionConflict) {
		t.Fatalf("got %v, want checklist revision conflict", err)
	}

	stored, err := f.tasks.FindByID(ctx, task.ID())
	if err != nil {
		t.Fatal(err)
	}
	if stored.Status() != domain.TaskStatusReady || stored.Revision() != 1 {
		t.Fatal("checklist conflict partially changed the Task")
	}
	history, err := f.completions.ListByTaskID(ctx, task.ID())
	if err != nil || len(history) != 0 {
		t.Fatalf("completion history after checklist conflict = %d, error = %v", len(history), err)
	}
}

func TestCompletionRepositoryRollsBackTaskWhenDecisionInsertFails(t *testing.T) {
	f := newTaskSQLiteFixture(t)
	ctx := context.Background()
	first := f.newTask(t, "First completion", time.Minute)
	second := f.newTask(t, "Second completion", 2*time.Minute)
	sharedDecisionID, err := id.NewUUIDv7At(f.now.Add(3 * time.Minute))
	if err != nil {
		t.Fatal(err)
	}

	complete := func(task *domain.Task, decisionID id.UUID, at time.Time) error {
		t.Helper()
		decision, err := domain.NewTaskCompletionDecision(
			decisionID,
			task.ID(),
			nil,
			domain.TaskCompletionNormal,
			"",
			at,
		)
		if err != nil {
			return err
		}
		candidate := cloneTask(t, task)
		if err := candidate.ChangeStatus(domain.TaskStatusCompleted, at); err != nil {
			return err
		}
		return f.completions.CompleteTask(
			ctx,
			candidate,
			decision,
			1,
			nil,
		)
	}

	if err := complete(first, sharedDecisionID, f.now.Add(3*time.Minute)); err != nil {
		t.Fatalf("first completion: %v", err)
	}
	if err := complete(second, sharedDecisionID, f.now.Add(4*time.Minute)); err == nil {
		t.Fatal("duplicate completion decision ID unexpectedly succeeded")
	}

	storedSecond, err := f.tasks.FindByID(ctx, second.ID())
	if err != nil {
		t.Fatal(err)
	}
	if storedSecond.Status() != domain.TaskStatusReady || storedSecond.Revision() != 1 {
		t.Fatal("failed completion decision insert did not roll back Task status")
	}
	history, err := f.completions.ListByTaskID(ctx, second.ID())
	if err != nil || len(history) != 0 {
		t.Fatalf("second Task history = %d, error = %v", len(history), err)
	}
}

func TestTaskRepositoriesRespectContextCancellation(t *testing.T) {
	f := newTaskSQLiteFixture(t)
	task := f.newTask(t, "Cancellation Task", time.Minute)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := f.tasks.FindByID(ctx, task.ID()); !errors.Is(err, context.Canceled) {
		t.Fatalf("Task repository returned %v for cancelled context", err)
	}
	if _, err := f.definitions.ListByTaskID(ctx, task.ID()); !errors.Is(err, context.Canceled) {
		t.Fatalf("Definition repository returned %v for cancelled context", err)
	}
	if _, err := f.completions.ListByTaskID(ctx, task.ID()); !errors.Is(err, context.Canceled) {
		t.Fatalf("Completion repository returned %v for cancelled context", err)
	}
}

func pointerUUID(value id.UUID) *id.UUID {
	return &value
}

func newTaskID(t *testing.T, now time.Time) id.UUID {
	t.Helper()
	value, err := id.NewUUIDv7At(now)
	if err != nil {
		t.Fatal(err)
	}
	return value
}

var (
	_ ports.TaskRepository                = (*Repository)(nil)
	_ ports.TaskGoalLinkRepository        = (*TaskGoalLinkRepository)(nil)
	_ ports.TaskDeliverableLinkRepository = (*TaskDeliverableLinkRepository)(nil)
	_ ports.TaskDependencyRepository      = (*TaskDependencyRepository)(nil)
	_ ports.DefinitionOfDoneRepository    = (*DefinitionRepository)(nil)
	_ ports.TaskCompletionRepository      = (*CompletionRepository)(nil)
)
