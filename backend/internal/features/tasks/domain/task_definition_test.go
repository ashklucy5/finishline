package domain

import (
	"errors"
	"testing"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

func newDefinitionTestID(
	t *testing.T,
	offset time.Duration,
) id.UUID {
	t.Helper()

	value, err := id.NewUUIDv7At(
		taskTestTime().Add(offset),
	)
	if err != nil {
		t.Fatal(err)
	}

	return value
}

func newDefinitionTestItem(
	t *testing.T,
	taskID id.UUID,
	offset time.Duration,
	required bool,
	position int,
) *DefinitionOfDoneItem {
	t.Helper()

	item, err := NewDefinitionOfDoneItem(
		newDefinitionTestID(t, offset),
		DefinitionItemCreateParams{
			TaskID:   taskID,
			Title:    "Completion criterion",
			Required: required,
			Position: position,
		},
		taskTestTime(),
	)
	if err != nil {
		t.Fatal(err)
	}

	return item
}

func TestNewDefinitionOfDoneItem(t *testing.T) {
	taskID := newDefinitionTestID(t, time.Minute)

	item := newDefinitionTestItem(
		t,
		taskID,
		2*time.Minute,
		true,
		1,
	)

	if item.TaskID() != taskID {
		t.Fatal("task association was not preserved")
	}
	if item.Status() != DefinitionItemOpen {
		t.Fatal("new criterion should be open")
	}
	if !item.Required() {
		t.Fatal("required flag was not preserved")
	}
	if item.Position() != 1 {
		t.Fatalf("position = %d, want 1", item.Position())
	}
	if item.Revision() != 1 {
		t.Fatalf("revision = %d, want 1", item.Revision())
	}
}

func TestDefinitionItemRejectsInvalidInputs(t *testing.T) {
	taskID := newDefinitionTestID(t, time.Minute)
	itemID := newDefinitionTestID(t, 2*time.Minute)
	zeroID := id.UUID{}

	tests := []struct {
		name   string
		id     id.UUID
		params DefinitionItemCreateParams
		now    time.Time
		want   error
	}{
		{
			name: "invalid item ID",
			params: DefinitionItemCreateParams{
				TaskID: taskID,
				Title:  "Criterion",
			},
			now:  taskTestTime(),
			want: ErrInvalidDefinitionItemID,
		},
		{
			name: "invalid task ID",
			id:   itemID,
			params: DefinitionItemCreateParams{
				Title: "Criterion",
			},
			now:  taskTestTime(),
			want: ErrInvalidDefinitionTaskID,
		},
		{
			name: "empty title",
			id:   itemID,
			params: DefinitionItemCreateParams{
				TaskID: taskID,
				Title:  "   ",
			},
			now:  taskTestTime(),
			want: ErrDefinitionItemTitleRequired,
		},
		{
			name: "negative position",
			id:   itemID,
			params: DefinitionItemCreateParams{
				TaskID:   taskID,
				Title:    "Criterion",
				Position: -1,
			},
			now:  taskTestTime(),
			want: ErrInvalidDefinitionItemPosition,
		},
		{
			name: "zero timestamp",
			id:   itemID,
			params: DefinitionItemCreateParams{
				TaskID: taskID,
				Title:  "Criterion",
			},
			want: ErrInvalidTaskTimestamp,
		},
		{
			name: "zero ID validation",
			id:   zeroID,
			params: DefinitionItemCreateParams{
				TaskID: taskID,
				Title:  "Criterion",
			},
			now:  taskTestTime(),
			want: ErrInvalidDefinitionItemID,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := NewDefinitionOfDoneItem(
				test.id,
				test.params,
				test.now,
			)

			if !errors.Is(err, test.want) {
				t.Fatalf("got %v, want %v", err, test.want)
			}
		})
	}
}

func TestDefinitionItemCompletion(t *testing.T) {
	taskID := newDefinitionTestID(t, time.Minute)

	item := newDefinitionTestItem(
		t,
		taskID,
		2*time.Minute,
		true,
		0,
	)

	err := item.Complete(
		"Final document reviewed",
		taskTestTime().Add(time.Minute),
	)
	if err != nil {
		t.Fatal(err)
	}

	if item.Status() != DefinitionItemCompleted {
		t.Fatal("criterion was not completed")
	}
	if item.Evidence() != "Final document reviewed" {
		t.Fatal("completion evidence was not preserved")
	}
	if item.CompletedAt() == nil {
		t.Fatal("completion timestamp was not recorded")
	}
	if item.Revision() != 2 {
		t.Fatalf("revision = %d, want 2", item.Revision())
	}
}

func TestDefinitionItemCompletionIsIdempotent(t *testing.T) {
	item := newDefinitionTestItem(
		t,
		newDefinitionTestID(t, time.Minute),
		2*time.Minute,
		true,
		0,
	)

	now := taskTestTime()

	if err := item.Complete("Evidence", now.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}

	if err := item.Complete("Evidence", now.Add(2*time.Minute)); err != nil {
		t.Fatal(err)
	}

	if item.Revision() != 2 {
		t.Fatal("identical completion should not increment revision")
	}

	if err := item.Complete("Different evidence", now.Add(3*time.Minute)); !errors.Is(
		err,
		ErrDefinitionItemNotOpen,
	) {
		t.Fatalf("got %v, want ErrDefinitionItemNotOpen", err)
	}
}

func TestDefinitionItemWaiver(t *testing.T) {
	item := newDefinitionTestItem(
		t,
		newDefinitionTestID(t, time.Minute),
		2*time.Minute,
		true,
		0,
	)

	now := taskTestTime()

	if err := item.Waive(
		"Requirement does not apply to this submission",
		now.Add(time.Minute),
	); err != nil {
		t.Fatal(err)
	}

	if item.Status() != DefinitionItemWaived {
		t.Fatal("criterion was not waived")
	}
	if item.WaiverReason() == "" {
		t.Fatal("waiver reason was not preserved")
	}
	if item.WaivedAt() == nil {
		t.Fatal("waiver timestamp was not recorded")
	}

	if err := item.Waive(
		"Requirement does not apply to this submission",
		now.Add(2*time.Minute),
	); err != nil {
		t.Fatal(err)
	}

	if item.Revision() != 2 {
		t.Fatal("identical waiver should not increment revision")
	}
}

func TestDefinitionItemWaiverRequiresExplanation(t *testing.T) {
	item := newDefinitionTestItem(
		t,
		newDefinitionTestID(t, time.Minute),
		2*time.Minute,
		false,
		0,
	)

	err := item.Waive(
		"   ",
		taskTestTime().Add(time.Minute),
	)

	if !errors.Is(err, ErrDefinitionItemWaiverReasonRequired) {
		t.Fatalf("got %v, want waiver explanation error", err)
	}
}

func TestDefinitionItemReopen(t *testing.T) {
	item := newDefinitionTestItem(
		t,
		newDefinitionTestID(t, time.Minute),
		2*time.Minute,
		true,
		0,
	)

	now := taskTestTime()

	if err := item.Complete("Evidence", now.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}

	if err := item.Reopen(now.Add(2 * time.Minute)); err != nil {
		t.Fatal(err)
	}

	if item.Status() != DefinitionItemOpen {
		t.Fatal("criterion was not reopened")
	}
	if item.CompletedAt() != nil || item.Evidence() != "" {
		t.Fatal("old completion data was not cleared")
	}
	if item.Revision() != 3 {
		t.Fatalf("revision = %d, want 3", item.Revision())
	}

	if err := item.Reopen(now.Add(3 * time.Minute)); err != nil {
		t.Fatal(err)
	}

	if item.Revision() != 3 {
		t.Fatal("reopening an open criterion should be idempotent")
	}
}

func TestDefinitionItemCannotBeEditedAfterCompletion(t *testing.T) {
	item := newDefinitionTestItem(
		t,
		newDefinitionTestID(t, time.Minute),
		2*time.Minute,
		true,
		0,
	)

	now := taskTestTime()

	if err := item.Complete("Evidence", now.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}

	err := item.UpdateDetails(
		DefinitionItemUpdateParams{
			Title:    "Changed criterion",
			Required: true,
		},
		now.Add(2*time.Minute),
	)

	if !errors.Is(err, ErrDefinitionItemNotOpen) {
		t.Fatalf("got %v, want ErrDefinitionItemNotOpen", err)
	}
}

func TestDefinitionItemUpdateAndNoOpRevision(t *testing.T) {
	item := newDefinitionTestItem(
		t,
		newDefinitionTestID(t, time.Minute),
		2*time.Minute,
		true,
		0,
	)

	now := taskTestTime()

	params := DefinitionItemUpdateParams{
		Title:       "Updated criterion",
		Description: "Updated description",
		Required:    false,
		Position:    2,
	}

	if err := item.UpdateDetails(params, now.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}

	if item.Revision() != 2 ||
		item.Required() ||
		item.Position() != 2 {
		t.Fatal("criterion update was incorrect")
	}

	if err := item.UpdateDetails(params, now.Add(2*time.Minute)); err != nil {
		t.Fatal(err)
	}

	if item.Revision() != 2 {
		t.Fatal("no-op update should not increment revision")
	}
}

func TestDefinitionItemSnapshotReconstitution(t *testing.T) {
	item := newDefinitionTestItem(
		t,
		newDefinitionTestID(t, time.Minute),
		2*time.Minute,
		true,
		0,
	)

	if err := item.Complete(
		"Reviewed",
		taskTestTime().Add(time.Minute),
	); err != nil {
		t.Fatal(err)
	}

	restored, err := ReconstituteDefinitionOfDoneItem(item.Snapshot())
	if err != nil {
		t.Fatalf("reconstitute: %v", err)
	}

	if restored.ID() != item.ID() ||
		restored.TaskID() != item.TaskID() ||
		restored.Status() != item.Status() ||
		restored.Evidence() != item.Evidence() {
		t.Fatal("reconstituted criterion differs from original")
	}
}

func TestDefinitionItemReconstitutionRejectsInvalidState(t *testing.T) {
	item := newDefinitionTestItem(
		t,
		newDefinitionTestID(t, time.Minute),
		2*time.Minute,
		true,
		0,
	)

	snapshot := item.Snapshot()
	snapshot.Status = DefinitionItemCompleted

	_, err := ReconstituteDefinitionOfDoneItem(snapshot)
	if !errors.Is(err, ErrInvalidDefinitionItemStatus) {
		t.Fatalf("got %v, want invalid state error", err)
	}
}

func TestReviewTaskCompletion(t *testing.T) {
	taskID := newDefinitionTestID(t, time.Minute)
	now := taskTestTime()

	requiredCompleted := newDefinitionTestItem(
		t, taskID, 2*time.Minute, true, 0,
	)
	requiredOpen := newDefinitionTestItem(
		t, taskID, 3*time.Minute, true, 1,
	)
	optionalOpen := newDefinitionTestItem(
		t, taskID, 4*time.Minute, false, 2,
	)

	if err := requiredCompleted.Complete(
		"Verified",
		now.Add(time.Minute),
	); err != nil {
		t.Fatal(err)
	}

	review, err := ReviewTaskCompletion(
		taskID,
		[]*DefinitionOfDoneItem{
			requiredCompleted,
			requiredOpen,
			optionalOpen,
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	if review.TotalItems != 3 ||
		review.RequiredItems != 2 ||
		review.CompletedRequiredItems != 1 {
		t.Fatal("completion review counts are incorrect")
	}

	if len(review.OutstandingRequiredIDs) != 1 ||
		review.OutstandingRequiredIDs[0] != requiredOpen.ID() {
		t.Fatal("outstanding required criterion was not identified")
	}

	if len(review.OptionalOutstandingIDs) != 1 ||
		review.OptionalOutstandingIDs[0] != optionalOpen.ID() {
		t.Fatal("optional outstanding criterion was not identified")
	}

	if review.CanCompleteNormally ||
		!review.CanCompleteWithExceptions {
		t.Fatal("completion readiness was calculated incorrectly")
	}

	if err := requiredOpen.Complete(
		"Verified",
		now.Add(2*time.Minute),
	); err != nil {
		t.Fatal(err)
	}

	review, err = ReviewTaskCompletion(
		taskID,
		[]*DefinitionOfDoneItem{
			requiredCompleted,
			requiredOpen,
			optionalOpen,
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	if !review.CanCompleteNormally {
		t.Fatal("optional outstanding criterion should not prevent completion")
	}
}

func TestReviewTaskCompletionWithWaivedRequiredItem(t *testing.T) {
	taskID := newDefinitionTestID(t, time.Minute)
	item := newDefinitionTestItem(
		t, taskID, 2*time.Minute, true, 0,
	)

	if err := item.Waive(
		"Requirement is not applicable",
		taskTestTime().Add(time.Minute),
	); err != nil {
		t.Fatal(err)
	}

	review, err := ReviewTaskCompletion(taskID, []*DefinitionOfDoneItem{item})
	if err != nil {
		t.Fatal(err)
	}

	if review.CanCompleteNormally {
		t.Fatal("waived required criterion should be recorded as an exception")
	}

	if len(review.WaivedRequiredIDs) != 1 {
		t.Fatal("waived required criterion was not identified")
	}
}

func TestTaskCompletionNormalDecision(t *testing.T) {
	taskID := newDefinitionTestID(t, time.Minute)
	item := newDefinitionTestItem(
		t, taskID, 2*time.Minute, true, 0,
	)

	if err := item.Complete(
		"Submission checked",
		taskTestTime().Add(time.Minute),
	); err != nil {
		t.Fatal(err)
	}

	decision, err := NewTaskCompletionDecision(
		newDefinitionTestID(t, 3*time.Minute),
		taskID,
		[]*DefinitionOfDoneItem{item},
		TaskCompletionNormal,
		"",
		taskTestTime().Add(2*time.Minute),
	)
	if err != nil {
		t.Fatalf("create normal completion decision: %v", err)
	}

	if decision.Mode() != TaskCompletionNormal {
		t.Fatal("incorrect completion mode")
	}

	if decision.TaskID() != taskID {
		t.Fatal("task ID was not preserved")
	}
}

func TestTaskCompletionRejectsNormalDecisionWithOutstandingItems(t *testing.T) {
	taskID := newDefinitionTestID(t, time.Minute)
	item := newDefinitionTestItem(
		t, taskID, 2*time.Minute, true, 0,
	)

	_, err := NewTaskCompletionDecision(
		newDefinitionTestID(t, 3*time.Minute),
		taskID,
		[]*DefinitionOfDoneItem{item},
		TaskCompletionNormal,
		"",
		taskTestTime(),
	)

	if !errors.Is(err, ErrTaskCompletionCriteriaOutstanding) {
		t.Fatalf("got %v, want outstanding criteria error", err)
	}
}

func TestTaskCompletionWithExceptionsRequiresExplanation(t *testing.T) {
	taskID := newDefinitionTestID(t, time.Minute)
	item := newDefinitionTestItem(
		t, taskID, 2*time.Minute, true, 0,
	)

	_, err := NewTaskCompletionDecision(
		newDefinitionTestID(t, 3*time.Minute),
		taskID,
		[]*DefinitionOfDoneItem{item},
		TaskCompletionWithExceptions,
		"",
		taskTestTime(),
	)

	if !errors.Is(err, ErrTaskCompletionExceptionReasonRequired) {
		t.Fatalf("got %v, want explanation required error", err)
	}
}

func TestTaskCompletionWithExceptions(t *testing.T) {
	taskID := newDefinitionTestID(t, time.Minute)

	requiredOpen := newDefinitionTestItem(
		t, taskID, 2*time.Minute, true, 0,
	)
	requiredWaived := newDefinitionTestItem(
		t, taskID, 3*time.Minute, true, 1,
	)
	optionalOpen := newDefinitionTestItem(
		t, taskID, 4*time.Minute, false, 2,
	)

	now := taskTestTime()

	if err := requiredWaived.Waive(
		"Not applicable to this task",
		now.Add(time.Minute),
	); err != nil {
		t.Fatal(err)
	}

	decision, err := NewTaskCompletionDecision(
		newDefinitionTestID(t, 5*time.Minute),
		taskID,
		[]*DefinitionOfDoneItem{
			requiredOpen,
			requiredWaived,
			optionalOpen,
		},
		TaskCompletionWithExceptions,
		"Completed with documented exceptions after reviewing the remaining requirements.",
		now.Add(2*time.Minute),
	)
	if err != nil {
		t.Fatalf("create exception decision: %v", err)
	}

	if decision.Mode() != TaskCompletionWithExceptions {
		t.Fatal("incorrect completion mode")
	}

	if len(decision.OutstandingRequiredIDs()) != 1 {
		t.Fatal("outstanding required item was not recorded")
	}

	if len(decision.WaivedRequiredIDs()) != 1 {
		t.Fatal("waived required item was not recorded")
	}

	if len(decision.OptionalOutstandingIDs()) != 1 {
		t.Fatal("optional outstanding item was not recorded")
	}

	if decision.Explanation() == "" {
		t.Fatal("completion explanation was not recorded")
	}
}

func TestTaskCompletionExceptionsNotNeeded(t *testing.T) {
	taskID := newDefinitionTestID(t, time.Minute)

	item := newDefinitionTestItem(
		t, taskID, 2*time.Minute, true, 0,
	)

	if err := item.Complete(
		"Verified",
		taskTestTime().Add(time.Minute),
	); err != nil {
		t.Fatal(err)
	}

	_, err := NewTaskCompletionDecision(
		newDefinitionTestID(t, 3*time.Minute),
		taskID,
		[]*DefinitionOfDoneItem{item},
		TaskCompletionWithExceptions,
		"Unnecessary exception",
		taskTestTime().Add(2*time.Minute),
	)

	if !errors.Is(err, ErrTaskCompletionExceptionNotRequired) {
		t.Fatalf("got %v, want exception not required", err)
	}
}

func TestTaskCompletionWithNoCriteria(t *testing.T) {
	taskID := newDefinitionTestID(t, time.Minute)

	review, err := ReviewTaskCompletion(taskID, nil)
	if err != nil {
		t.Fatal(err)
	}

	if !review.CanCompleteNormally {
		t.Fatal("task without checklist criteria should allow normal completion")
	}

	if review.TotalItems != 0 {
		t.Fatal("unexpected checklist items")
	}
}

func TestTaskCompletionReviewRejectsForeignTaskItems(t *testing.T) {
	taskID := newDefinitionTestID(t, time.Minute)
	otherTaskID := newDefinitionTestID(t, 2*time.Minute)

	item := newDefinitionTestItem(
		t, otherTaskID, 3*time.Minute, true, 0,
	)

	_, err := ReviewTaskCompletion(
		taskID,
		[]*DefinitionOfDoneItem{item},
	)

	if !errors.Is(err, ErrTaskCompletionReviewMismatch) {
		t.Fatalf("got %v, want review mismatch", err)
	}
}

func TestTaskCompletionDecisionSnapshot(t *testing.T) {
	taskID := newDefinitionTestID(t, time.Minute)

	item := newDefinitionTestItem(
		t, taskID, 2*time.Minute, true, 0,
	)

	decision, err := NewTaskCompletionDecision(
		newDefinitionTestID(t, 3*time.Minute),
		taskID,
		[]*DefinitionOfDoneItem{item},
		TaskCompletionWithExceptions,
		"Explicit completion exception",
		taskTestTime(),
	)
	if err != nil {
		t.Fatal(err)
	}

	restored, err := ReconstituteTaskCompletionDecision(decision.Snapshot())
	if err != nil {
		t.Fatalf("reconstitute decision: %v", err)
	}

	if restored.ID() != decision.ID() ||
		restored.TaskID() != decision.TaskID() ||
		restored.Mode() != decision.Mode() ||
		restored.Explanation() != decision.Explanation() {
		t.Fatal("completion decision was not preserved")
	}
}

func TestTaskCompletionDecisionRejectsDuplicateCriterionIDs(t *testing.T) {
	taskID := newDefinitionTestID(t, time.Minute)
	itemID := newDefinitionTestID(t, 2*time.Minute)

	snapshot := TaskCompletionDecisionSnapshot{
		ID:          newDefinitionTestID(t, 3*time.Minute),
		TaskID:      taskID,
		Mode:        TaskCompletionWithExceptions,
		Explanation: "Documented exception",
		DecidedAt:   taskTestTime(),
		OutstandingRequiredIDs: []id.UUID{
			itemID,
		},
		WaivedRequiredIDs: []id.UUID{
			itemID,
		},
	}

	_, err := ReconstituteTaskCompletionDecision(snapshot)
	if !errors.Is(err, ErrTaskCompletionReviewMismatch) {
		t.Fatalf("got %v, want review mismatch", err)
	}
}
