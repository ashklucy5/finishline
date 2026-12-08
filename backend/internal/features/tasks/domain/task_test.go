package domain

import (
	"errors"
	"testing"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

func newTaskTestIDs(
	t *testing.T,
) (id.UUID, id.UUID, id.UUID, id.UUID) {
	t.Helper()

	now := time.Date(
		2026, 12, 3, 12, 0, 0, 0, time.UTC,
	)

	taskID, err := id.NewUUIDv7At(now)
	if err != nil {
		t.Fatal(err)
	}

	projectID, err := id.NewUUIDv7At(now.Add(time.Minute))
	if err != nil {
		t.Fatal(err)
	}

	lifeAreaID, err := id.NewUUIDv7At(now.Add(2 * time.Minute))
	if err != nil {
		t.Fatal(err)
	}

	milestoneID, err := id.NewUUIDv7At(now.Add(3 * time.Minute))
	if err != nil {
		t.Fatal(err)
	}

	return taskID, projectID, lifeAreaID, milestoneID
}

func taskTestTime() time.Time {
	return time.Date(
		2026, 12, 3, 12, 0, 0, 0, time.UTC,
	)
}

func TestNewTaskDefaults(t *testing.T) {
	taskID, _, _, _ := newTaskTestIDs(t)

	task, err := NewTask(
		taskID,
		TaskCreateParams{
			Title: "  Complete homework  ",
		},
		taskTestTime(),
	)
	if err != nil {
		t.Fatalf("create task: %v", err)
	}

	if task.ID() != taskID {
		t.Fatal("task ID was not preserved")
	}

	if task.Title() != "Complete homework" {
		t.Fatalf("title = %q", task.Title())
	}

	if task.Type() != TaskTypeTask {
		t.Fatalf("type = %q, want task", task.Type())
	}

	if task.Status() != TaskStatusReady {
		t.Fatalf("status = %q, want ready", task.Status())
	}

	if task.Priority() != TaskPriority3 {
		t.Fatalf("priority = %d, want 3", task.Priority())
	}

	if task.ProjectID() != nil {
		t.Fatal("independent task unexpectedly has a Project")
	}

	if task.LifeAreaID() != nil ||
		task.MilestoneID() != nil ||
		task.ParentTaskID() != nil {
		t.Fatal("unexpected optional relationship")
	}

	if task.Revision() != 1 {
		t.Fatalf("revision = %d, want 1", task.Revision())
	}

	if task.Estimate() != nil || task.Deadline() != nil {
		t.Fatal("unexpected initial estimate or deadline")
	}
}

func TestNewTaskWithRelationships(t *testing.T) {
	taskID, projectID, lifeAreaID, milestoneID := newTaskTestIDs(t)
	now := taskTestTime()

	parentID, err := id.NewUUIDv7At(now.Add(4 * time.Minute))
	if err != nil {
		t.Fatal(err)
	}

	task, err := NewTask(
		taskID,
		TaskCreateParams{
			ProjectID:    &projectID,
			LifeAreaID:   &lifeAreaID,
			MilestoneID:  &milestoneID,
			ParentTaskID: &parentID,
			Title:        "Prepare research report",
			Type:         TaskTypeTask,
			Priority:     TaskPriority2,
		},
		now,
	)
	if err != nil {
		t.Fatalf("create related task: %v", err)
	}

	if task.ProjectID() == nil || *task.ProjectID() != projectID {
		t.Fatal("Project association was not preserved")
	}

	if task.LifeAreaID() == nil || *task.LifeAreaID() != lifeAreaID {
		t.Fatal("Life Area association was not preserved")
	}

	if task.MilestoneID() == nil || *task.MilestoneID() != milestoneID {
		t.Fatal("Milestone association was not preserved")
	}

	if task.ParentTaskID() == nil || *task.ParentTaskID() != parentID {
		t.Fatal("parent task association was not preserved")
	}

	if task.Priority() != TaskPriority2 {
		t.Fatalf("priority = %d, want 2", task.Priority())
	}
}

func TestNewTaskRejectsInvalidInputs(t *testing.T) {
	taskID, projectID, lifeAreaID, milestoneID := newTaskTestIDs(t)
	now := taskTestTime()

	zeroID := id.UUID{}

	tests := []struct {
		name   string
		id     id.UUID
		params TaskCreateParams
		now    time.Time
		want   error
	}{
		{
			name: "invalid task ID",
			params: TaskCreateParams{
				Title: "Task",
			},
			now:  now,
			want: ErrInvalidTaskID,
		},
		{
			name: "empty title",
			id:   taskID,
			params: TaskCreateParams{
				Title: "   ",
			},
			now:  now,
			want: ErrTaskTitleRequired,
		},
		{
			name: "invalid project ID",
			id:   taskID,
			params: TaskCreateParams{
				Title:     "Task",
				ProjectID: &zeroID,
			},
			now:  now,
			want: ErrInvalidTaskProjectID,
		},
		{
			name: "invalid Life Area ID",
			id:   taskID,
			params: TaskCreateParams{
				Title:      "Task",
				LifeAreaID: &zeroID,
			},
			now:  now,
			want: ErrInvalidTaskLifeAreaID,
		},
		{
			name: "invalid milestone ID",
			id:   taskID,
			params: TaskCreateParams{
				Title:       "Task",
				ProjectID:   &projectID,
				MilestoneID: &zeroID,
			},
			now:  now,
			want: ErrInvalidTaskMilestoneID,
		},
		{
			name: "milestone without Project",
			id:   taskID,
			params: TaskCreateParams{
				Title:       "Task",
				MilestoneID: &milestoneID,
			},
			now:  now,
			want: ErrInvalidTaskMilestoneID,
		},
		{
			name: "invalid parent ID",
			id:   taskID,
			params: TaskCreateParams{
				Title:        "Task",
				ParentTaskID: &zeroID,
			},
			now:  now,
			want: ErrInvalidTaskParentID,
		},
		{
			name: "task cannot parent itself",
			id:   taskID,
			params: TaskCreateParams{
				Title:        "Task",
				ParentTaskID: &taskID,
			},
			now:  now,
			want: ErrInvalidTaskHierarchy,
		},
		{
			name: "invalid task type",
			id:   taskID,
			params: TaskCreateParams{
				Title: "Task",
				Type:  "unknown",
			},
			now:  now,
			want: ErrInvalidTaskType,
		},
		{
			name: "invalid priority",
			id:   taskID,
			params: TaskCreateParams{
				Title:    "Task",
				Priority: 6,
			},
			now:  now,
			want: ErrInvalidTaskPriority,
		},
		{
			name: "zero timestamp",
			id:   taskID,
			params: TaskCreateParams{
				Title: "Task",
			},
			want: ErrInvalidTaskTimestamp,
		},
		{
			name: "unused valid Life Area",
			id:   taskID,
			params: TaskCreateParams{
				Title:      "Task",
				LifeAreaID: &lifeAreaID,
			},
			now:  now,
			want: nil,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := NewTask(
				test.id,
				test.params,
				test.now,
			)

			if test.want == nil {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				return
			}

			if !errors.Is(err, test.want) {
				t.Fatalf("got %v, want %v", err, test.want)
			}
		})
	}
}

func TestTaskTypeValidation(t *testing.T) {
	valid := []TaskType{
		TaskTypeTask,
		TaskTypeHabit,
		TaskTypeEvent,
	}

	for _, value := range valid {
		if !value.IsValid() {
			t.Errorf("%q should be valid", value)
		}
	}

	if TaskType("unknown").IsValid() {
		t.Fatal("unknown task type should be invalid")
	}
}

func TestTaskPriorityValidation(t *testing.T) {
	for priority := TaskPriority1; priority <= TaskPriority5; priority++ {
		if !priority.IsValid() {
			t.Errorf("priority %d should be valid", priority)
		}
	}

	if TaskPriority(0).IsValid() || TaskPriority(6).IsValid() {
		t.Fatal("out-of-range priority should be invalid")
	}
}

func TestDurationEstimateValidation(t *testing.T) {
	estimate, err := NewDurationEstimate(30, 60, 100)
	if err != nil {
		t.Fatal(err)
	}

	if *estimate.MinimumMinutes != 30 ||
		*estimate.LikelyMinutes != 60 ||
		*estimate.MaximumMinutes != 100 {
		t.Fatal("duration range was not preserved")
	}

	_, err = NewDurationEstimate(60, 30, 100)
	if !errors.Is(err, ErrInvalidDurationEstimate) {
		t.Fatalf("got %v, want invalid estimate", err)
	}

	_, err = NewDurationEstimate(30, 100, 60)
	if !errors.Is(err, ErrInvalidDurationEstimate) {
		t.Fatalf("got %v, want invalid estimate", err)
	}

	_, err = NewDurationEstimate(-1, 30, 60)
	if !errors.Is(err, ErrInvalidDurationEstimate) {
		t.Fatalf("got %v, want invalid estimate", err)
	}
}

func TestLegacyLikelyOnlyEstimate(t *testing.T) {
	estimate, err := NewLikelyDurationEstimate(60)
	if err != nil {
		t.Fatal(err)
	}

	if estimate.MinimumMinutes != nil ||
		estimate.MaximumMinutes != nil ||
		estimate.LikelyMinutes == nil ||
		*estimate.LikelyMinutes != 60 {
		t.Fatal("legacy estimate representation is incorrect")
	}
}

func TestDeadlineValidation(t *testing.T) {
	date := "2027-01-15"

	deadline := &Deadline{
		DueDate: &date,
	}

	if err := deadline.Validate(); !errors.Is(err, ErrInvalidDeadlineKind) {
		t.Fatalf("expected explicit kind validation, got %v", err)
	}

	taskID, _, _, _ := newTaskTestIDs(t)

	task, err := NewTask(
		taskID,
		TaskCreateParams{
			Title:    "Submit homework",
			Deadline: deadline,
		},
		taskTestTime(),
	)
	if err != nil {
		t.Fatalf("create task with default flexible deadline: %v", err)
	}

	if task.Deadline().Kind != DeadlineFlexible {
		t.Fatal("unspecified deadline should default to flexible")
	}

	invalidDate := "15-01-2027"

	invalid := &Deadline{
		Kind:    DeadlineFlexible,
		DueDate: &invalidDate,
	}

	if !errors.Is(invalid.Validate(), ErrInvalidDeadline) {
		t.Fatal("invalid date format should be rejected")
	}
}

func TestHardDeadlineRequiresExplicitClassification(t *testing.T) {
	date := "2027-01-15"

	deadline := &Deadline{
		Kind:    DeadlineHard,
		DueDate: &date,
	}

	if err := deadline.Validate(); err != nil {
		t.Fatalf("valid hard deadline: %v", err)
	}

	until := time.Date(2027, 1, 18, 0, 0, 0, 0, time.UTC)
	deadline.FlexibleUntil = &until

	if !errors.Is(deadline.Validate(), ErrInvalidDeadline) {
		t.Fatal("hard deadline cannot have flexible boundary")
	}
}

func TestFlexibleDeadlineBoundary(t *testing.T) {
	date := "2027-01-15"

	validBoundary := time.Date(
		2027, 1, 18, 0, 0, 0, 0, time.UTC,
	)

	deadline := &Deadline{
		Kind:          DeadlineFlexible,
		DueDate:       &date,
		FlexibleUntil: &validBoundary,
	}

	if err := deadline.Validate(); err != nil {
		t.Fatalf("valid flexible deadline: %v", err)
	}

	invalidBoundary := time.Date(
		2027, 1, 14, 0, 0, 0, 0, time.UTC,
	)

	deadline.FlexibleUntil = &invalidBoundary

	if !errors.Is(deadline.Validate(), ErrInvalidDeadlineBoundary) {
		t.Fatal("earlier flexible boundary should be rejected")
	}
}

func TestDeadlineRejectsMultipleRepresentations(t *testing.T) {
	date := "2027-01-15"
	dueAt := taskTestTime()

	deadline := &Deadline{
		Kind:    DeadlineFlexible,
		DueAt:   &dueAt,
		DueDate: &date,
	}

	if !errors.Is(deadline.Validate(), ErrInvalidDeadline) {
		t.Fatal("deadline must not contain both timestamp and date")
	}
}

func TestTaskStatusTransitions(t *testing.T) {
	tests := []struct {
		from TaskStatus
		to   TaskStatus
		want bool
	}{
		{TaskStatusReady, TaskStatusInProgress, true},
		{TaskStatusReady, TaskStatusOnHold, true},
		{TaskStatusInProgress, TaskStatusCompleted, true},
		{TaskStatusOnHold, TaskStatusReady, true},
		{TaskStatusCompleted, TaskStatusReady, true},
		{TaskStatusCancelled, TaskStatusInProgress, true},
		{TaskStatusCompleted, TaskStatusCancelled, false},
		{TaskStatusCancelled, TaskStatusCompleted, false},
		{"unknown", TaskStatusReady, false},
	}

	for _, test := range tests {
		got := CanTransitionTask(test.from, test.to)
		if got != test.want {
			t.Errorf(
				"CanTransitionTask(%q, %q) = %t, want %t",
				test.from,
				test.to,
				got,
				test.want,
			)
		}
	}
}

func TestTaskUpdateAndRevision(t *testing.T) {
	taskID, projectID, lifeAreaID, milestoneID := newTaskTestIDs(t)
	now := taskTestTime()

	task, err := NewTask(
		taskID,
		TaskCreateParams{
			Title: "Initial task",
		},
		now,
	)
	if err != nil {
		t.Fatal(err)
	}

	estimate, err := NewDurationEstimate(30, 60, 90)
	if err != nil {
		t.Fatal(err)
	}

	date := "2027-01-15"

	err = task.UpdateDetails(
		TaskUpdateParams{
			ProjectID:   &projectID,
			LifeAreaID:  &lifeAreaID,
			MilestoneID: &milestoneID,
			Title:       "Updated task",
			Description: "Updated description",
			Priority:    TaskPriority2,
			Estimate:    estimate,
			Deadline: &Deadline{
				Kind:    DeadlineHard,
				DueDate: &date,
			},
		},
		now.Add(time.Minute),
	)
	if err != nil {
		t.Fatalf("update task: %v", err)
	}

	if task.Revision() != 2 {
		t.Fatalf("revision = %d, want 2", task.Revision())
	}

	if task.Title() != "Updated task" ||
		task.Priority() != TaskPriority2 {
		t.Fatal("task details were not updated")
	}

	if task.Estimate().LikelyMinutes == nil ||
		*task.Estimate().LikelyMinutes != 60 {
		t.Fatal("estimate was not updated")
	}

	// Identical updates must not create artificial revisions.
	err = task.UpdateDetails(
		TaskUpdateParams{
			ProjectID:   &projectID,
			LifeAreaID:  &lifeAreaID,
			MilestoneID: &milestoneID,
			Title:       "Updated task",
			Description: "Updated description",
			Priority:    TaskPriority2,
			Estimate:    estimate,
			Deadline: &Deadline{
				Kind:    DeadlineHard,
				DueDate: &date,
			},
		},
		now.Add(2*time.Minute),
	)
	if err != nil {
		t.Fatal(err)
	}

	if task.Revision() != 2 {
		t.Fatal("no-op update should not increment revision")
	}
}

func TestTaskStatusAndReopening(t *testing.T) {
	taskID, _, _, _ := newTaskTestIDs(t)
	now := taskTestTime()

	task, err := NewTask(
		taskID,
		TaskCreateParams{Title: "Status test"},
		now,
	)
	if err != nil {
		t.Fatal(err)
	}

	transitions := []TaskStatus{
		TaskStatusInProgress,
		TaskStatusOnHold,
		TaskStatusReady,
		TaskStatusInProgress,
		TaskStatusCompleted,
		TaskStatusReady,
	}

	for index, status := range transitions {
		err := task.ChangeStatus(
			status,
			now.Add(time.Duration(index+1)*time.Minute),
		)
		if err != nil {
			t.Fatalf("transition to %s: %v", status, err)
		}
	}

	if task.Status() != TaskStatusReady {
		t.Fatalf("status = %s, want ready", task.Status())
	}

	if task.Revision() != 7 {
		t.Fatalf("revision = %d, want 7", task.Revision())
	}

	if err := task.ChangeStatus(
		TaskStatusCancelled,
		now.Add(10*time.Minute),
	); err != nil {
		t.Fatal(err)
	}

	if err := task.ChangeStatus(
		TaskStatusCompleted,
		now.Add(11*time.Minute),
	); !errors.Is(err, ErrInvalidTaskTransition) {
		t.Fatalf("got %v, want invalid transition", err)
	}
}

func TestTaskArchiveAndRestore(t *testing.T) {
	taskID, _, _, _ := newTaskTestIDs(t)
	now := taskTestTime()

	task, err := NewTask(
		taskID,
		TaskCreateParams{Title: "Archive test"},
		now,
	)
	if err != nil {
		t.Fatal(err)
	}

	if err := task.Archive(now.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}

	if !task.IsArchived() || task.Revision() != 2 {
		t.Fatal("task archive state is incorrect")
	}

	if err := task.ChangeStatus(
		TaskStatusCompleted,
		now.Add(2*time.Minute),
	); !errors.Is(err, ErrTaskArchived) {
		t.Fatalf("got %v, want ErrTaskArchived", err)
	}

	if err := task.Restore(now.Add(3 * time.Minute)); err != nil {
		t.Fatal(err)
	}

	if task.IsArchived() || task.Revision() != 3 {
		t.Fatal("task restoration state is incorrect")
	}
}

func TestTaskSnapshotReconstitution(t *testing.T) {
	taskID, projectID, lifeAreaID, milestoneID := newTaskTestIDs(t)
	now := taskTestTime()

	estimate, err := NewDurationEstimate(30, 60, 100)
	if err != nil {
		t.Fatal(err)
	}

	date := "2027-01-15"

	original, err := NewTask(
		taskID,
		TaskCreateParams{
			ProjectID:   &projectID,
			LifeAreaID:  &lifeAreaID,
			MilestoneID: &milestoneID,
			Title:       "Snapshot test",
			Estimate:    estimate,
			Deadline: &Deadline{
				Kind:    DeadlineFlexible,
				DueDate: &date,
			},
		},
		now,
	)
	if err != nil {
		t.Fatal(err)
	}

	restored, err := ReconstituteTask(original.Snapshot())
	if err != nil {
		t.Fatalf("reconstitute task: %v", err)
	}

	if restored.ID() != original.ID() ||
		restored.ProjectID() == nil ||
		*restored.ProjectID() != projectID ||
		restored.Title() != original.Title() ||
		restored.Revision() != original.Revision() {
		t.Fatal("reconstituted task differs from original")
	}

	if restored.Deadline() == nil ||
		restored.Deadline().Kind != DeadlineFlexible {
		t.Fatal("deadline was not restored")
	}

	snapshot := original.Snapshot()
	snapshot.Status = "invalid"

	if _, err := ReconstituteTask(snapshot); !errors.Is(
		err,
		ErrInvalidTaskStatus,
	) {
		t.Fatalf("got %v, want ErrInvalidTaskStatus", err)
	}
}

func TestTaskSnapshotDoesNotExposeMutableInternalPointers(t *testing.T) {
	taskID, projectID, _, _ := newTaskTestIDs(t)
	now := taskTestTime()

	estimate, err := NewDurationEstimate(30, 60, 90)
	if err != nil {
		t.Fatal(err)
	}

	task, err := NewTask(
		taskID,
		TaskCreateParams{
			ProjectID: &projectID,
			Title:     "Copy isolation test",
			Estimate:  estimate,
		},
		now,
	)
	if err != nil {
		t.Fatal(err)
	}

	returnedProjectID := task.ProjectID()
	*returnedProjectID = id.UUID{}

	returnedEstimate := task.Estimate()
	*returnedEstimate.LikelyMinutes = 999

	if *task.ProjectID() != projectID {
		t.Fatal("mutating returned Project ID changed internal state")
	}

	if *task.Estimate().LikelyMinutes != 60 {
		t.Fatal("mutating returned estimate changed internal state")
	}
}
