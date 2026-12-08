package domain

import (
	"errors"
	"testing"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

func newTaskTreeTestTask(
	t *testing.T,
	offset time.Duration,
	projectID *id.UUID,
	parentID *id.UUID,
	title string,
) *Task {
	t.Helper()

	now := taskTestTime().Add(offset)

	taskID, err := id.NewUUIDv7At(now)
	if err != nil {
		t.Fatal(err)
	}

	return newTaskTreeTestTaskWithID(
		t,
		taskID,
		now,
		projectID,
		parentID,
		title,
	)
}

func newTaskTreeTestTaskWithID(
	t *testing.T,
	taskID id.UUID,
	now time.Time,
	projectID *id.UUID,
	parentID *id.UUID,
	title string,
) *Task {
	t.Helper()

	task, err := NewTask(
		taskID,
		TaskCreateParams{
			ProjectID:    projectID,
			ParentTaskID: parentID,
			Title:        title,
		},
		now,
	)
	if err != nil {
		t.Fatalf("create tree task: %v", err)
	}

	return task
}

func TestBuildTaskTree(t *testing.T) {
	projectID, err := id.NewUUIDv7At(taskTestTime())
	if err != nil {
		t.Fatal(err)
	}

	root := newTaskTreeTestTask(
		t,
		time.Minute,
		&projectID,
		nil,
		"Main task",
	)

	rootID := root.ID()

	child := newTaskTreeTestTask(
		t,
		2*time.Minute,
		&projectID,
		&rootID,
		"First subtask",
	)

	childID := child.ID()

	grandchild := newTaskTreeTestTask(
		t,
		3*time.Minute,
		&projectID,
		&childID,
		"Nested subtask",
	)

	secondRoot := newTaskTreeTestTask(
		t,
		4*time.Minute,
		nil,
		nil,
		"Independent task",
	)

	tree, err := BuildTaskTree(
		[]*Task{
			grandchild,
			secondRoot,
			root,
			child,
		},
	)
	if err != nil {
		t.Fatalf("build task tree: %v", err)
	}

	roots := tree.Roots()
	if len(roots) != 2 {
		t.Fatalf("root count = %d, want 2", len(roots))
	}

	if roots[0].Task().ID != root.ID() {
		t.Fatal("root ordering is incorrect")
	}

	children := roots[0].Children()
	if len(children) != 1 {
		t.Fatalf("child count = %d, want 1", len(children))
	}

	if children[0].Task().ID != child.ID() {
		t.Fatal("first child was not preserved")
	}

	grandchildren := children[0].Children()
	if len(grandchildren) != 1 {
		t.Fatalf("grandchild count = %d, want 1", len(grandchildren))
	}

	if grandchildren[0].Task().ID != grandchild.ID() {
		t.Fatal("grandchild relationship is incorrect")
	}

	summary := tree.Summary()

	if summary.TotalTasks != 4 {
		t.Fatalf("total tasks = %d, want 4", summary.TotalTasks)
	}

	if summary.RootTasks != 2 {
		t.Fatalf("root tasks = %d, want 2", summary.RootTasks)
	}

	if summary.MaximumDepth != 3 {
		t.Fatalf("maximum depth = %d, want 3", summary.MaximumDepth)
	}

	found, exists := tree.Find(grandchild.ID())
	if !exists {
		t.Fatal("grandchild was not found")
	}

	if found.Task().Title != "Nested subtask" {
		t.Fatal("incorrect task returned by tree lookup")
	}
}

func TestBuildTaskTreeAllowsEmptyCollection(t *testing.T) {
	tree, err := BuildTaskTree(nil)
	if err != nil {
		t.Fatal(err)
	}

	if len(tree.Roots()) != 0 {
		t.Fatal("empty tree should have no roots")
	}

	if tree.Summary().TotalTasks != 0 {
		t.Fatal("empty tree should have zero tasks")
	}
}

func TestBuildTaskTreeRejectsNilTask(t *testing.T) {
	_, err := BuildTaskTree([]*Task{nil})

	if !errors.Is(err, ErrTaskTreeNilTask) {
		t.Fatalf("got %v, want nil task error", err)
	}
}

func TestBuildTaskTreeRejectsDuplicateIDs(t *testing.T) {
	task := newTaskTreeTestTask(
		t,
		time.Minute,
		nil,
		nil,
		"Duplicate task",
	)

	_, err := BuildTaskTree([]*Task{task, task})

	if !errors.Is(err, ErrTaskTreeDuplicateID) {
		t.Fatalf("got %v, want duplicate ID error", err)
	}
}

func TestBuildTaskTreeRejectsMissingParent(t *testing.T) {
	projectID, err := id.NewUUIDv7At(taskTestTime())
	if err != nil {
		t.Fatal(err)
	}

	missingParentID, err := id.NewUUIDv7At(
		taskTestTime().Add(time.Hour),
	)
	if err != nil {
		t.Fatal(err)
	}

	child := newTaskTreeTestTask(
		t,
		time.Minute,
		&projectID,
		&missingParentID,
		"Orphan task",
	)

	_, err = BuildTaskTree([]*Task{child})

	if !errors.Is(err, ErrTaskParentNotFound) {
		t.Fatalf("got %v, want missing parent error", err)
	}
}

func TestBuildTaskTreeRejectsCrossProjectParent(t *testing.T) {
	projectA, err := id.NewUUIDv7At(taskTestTime())
	if err != nil {
		t.Fatal(err)
	}

	projectB, err := id.NewUUIDv7At(
		taskTestTime().Add(time.Hour),
	)
	if err != nil {
		t.Fatal(err)
	}

	parent := newTaskTreeTestTask(
		t,
		time.Minute,
		&projectA,
		nil,
		"Project A parent",
	)

	parentID := parent.ID()

	child := newTaskTreeTestTask(
		t,
		2*time.Minute,
		&projectB,
		&parentID,
		"Project B child",
	)

	_, err = BuildTaskTree([]*Task{parent, child})

	if !errors.Is(err, ErrTaskParentProjectMismatch) {
		t.Fatalf("got %v, want project mismatch", err)
	}
}

func TestBuildTaskTreeRejectsIndirectCycle(t *testing.T) {
	projectID, err := id.NewUUIDv7At(taskTestTime())
	if err != nil {
		t.Fatal(err)
	}

	nowA := taskTestTime().Add(time.Minute)
	nowB := taskTestTime().Add(2 * time.Minute)

	aID, err := id.NewUUIDv7At(nowA)
	if err != nil {
		t.Fatal(err)
	}

	bID, err := id.NewUUIDv7At(nowB)
	if err != nil {
		t.Fatal(err)
	}

	taskA := newTaskTreeTestTaskWithID(
		t,
		aID,
		nowA,
		&projectID,
		&bID,
		"Task A",
	)

	taskB := newTaskTreeTestTaskWithID(
		t,
		bID,
		nowB,
		&projectID,
		&aID,
		"Task B",
	)

	_, err = BuildTaskTree([]*Task{taskA, taskB})

	if !errors.Is(err, ErrTaskHierarchyCycle) {
		t.Fatalf("got %v, want hierarchy cycle", err)
	}
}

func TestBuildTaskTreeKeepsArchivedHistoricalTasks(t *testing.T) {
	projectID, err := id.NewUUIDv7At(taskTestTime())
	if err != nil {
		t.Fatal(err)
	}

	parent := newTaskTreeTestTask(
		t,
		time.Minute,
		&projectID,
		nil,
		"Archived parent",
	)

	if err := parent.Archive(taskTestTime().Add(2 * time.Minute)); err != nil {
		t.Fatal(err)
	}

	parentID := parent.ID()

	child := newTaskTreeTestTask(
		t,
		3*time.Minute,
		&projectID,
		&parentID,
		"Historical child",
	)

	tree, err := BuildTaskTree([]*Task{parent, child})
	if err != nil {
		t.Fatalf("build historical tree: %v", err)
	}

	if len(tree.Roots()) != 1 {
		t.Fatal("archived parent was not retained")
	}

	if len(tree.Roots()[0].Children()) != 1 {
		t.Fatal("child was disconnected from archived parent")
	}

	if tree.Summary().ArchivedTasks != 1 {
		t.Fatal("archived task count is incorrect")
	}
}

func TestTaskTreeSummaryCountsStatuses(t *testing.T) {
	ready := newTaskTreeTestTask(
		t, time.Minute, nil, nil, "Ready",
	)

	inProgress := newTaskTreeTestTask(
		t, 2*time.Minute, nil, nil, "In progress",
	)

	onHold := newTaskTreeTestTask(
		t, 3*time.Minute, nil, nil, "On hold",
	)

	completed := newTaskTreeTestTask(
		t, 4*time.Minute, nil, nil, "Completed",
	)

	cancelled := newTaskTreeTestTask(
		t, 5*time.Minute, nil, nil, "Cancelled",
	)

	now := taskTestTime()

	transitions := []struct {
		task   *Task
		status TaskStatus
	}{
		{inProgress, TaskStatusInProgress},
		{onHold, TaskStatusOnHold},
		{completed, TaskStatusCompleted},
		{cancelled, TaskStatusCancelled},
	}

	for _, transition := range transitions {
		if err := transition.task.ChangeStatus(
			transition.status,
			now.Add(10*time.Minute),
		); err != nil {
			t.Fatal(err)
		}
	}

	if err := ready.Archive(now.Add(11 * time.Minute)); err != nil {
		t.Fatal(err)
	}

	tree, err := BuildTaskTree([]*Task{
		ready,
		inProgress,
		onHold,
		completed,
		cancelled,
	})
	if err != nil {
		t.Fatal(err)
	}

	summary := tree.Summary()

	if summary.TotalTasks != 5 ||
		summary.ReadyTasks != 1 ||
		summary.InProgressTasks != 1 ||
		summary.OnHoldTasks != 1 ||
		summary.CompletedTasks != 1 ||
		summary.CancelledTasks != 1 ||
		summary.ArchivedTasks != 1 {
		t.Fatalf("unexpected tree summary: %+v", summary)
	}
}
