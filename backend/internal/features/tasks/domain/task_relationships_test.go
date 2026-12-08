package domain

import (
	"errors"
	"testing"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

func newRelationshipTestID(
	t *testing.T,
	offset time.Duration,
) id.UUID {
	t.Helper()

	value, err := id.NewUUIDv7At(taskTestTime().Add(offset))
	if err != nil {
		t.Fatal(err)
	}

	return value
}

func TestTaskDependencyCreation(t *testing.T) {
	predecessor := newRelationshipTestID(t, time.Minute)
	successor := newRelationshipTestID(t, 2*time.Minute)

	dependency, err := NewTaskDependency(
		predecessor,
		successor,
		DependencyFinishToStart,
		30,
	)
	if err != nil {
		t.Fatalf("create dependency: %v", err)
	}

	if dependency.PredecessorTaskID() != predecessor {
		t.Fatal("predecessor ID was not preserved")
	}
	if dependency.SuccessorTaskID() != successor {
		t.Fatal("successor ID was not preserved")
	}
	if dependency.Type() != DependencyFinishToStart {
		t.Fatal("dependency type was not preserved")
	}
	if dependency.LagMinutes() != 30 {
		t.Fatalf("lag = %d, want 30", dependency.LagMinutes())
	}
}

func TestTaskDependencySupportsAllFourTypes(t *testing.T) {
	types := []DependencyType{
		DependencyFinishToStart,
		DependencyStartToStart,
		DependencyFinishToFinish,
		DependencyStartToFinish,
	}

	for _, dependencyType := range types {
		t.Run(string(dependencyType), func(t *testing.T) {
			predecessor := newRelationshipTestID(t, time.Minute)
			successor := newRelationshipTestID(t, 2*time.Minute)

			dependency, err := NewTaskDependency(
				predecessor,
				successor,
				dependencyType,
				0,
			)
			if err != nil {
				t.Fatal(err)
			}

			if dependency.Type() != dependencyType {
				t.Fatalf(
					"got %s, want %s",
					dependency.Type(),
					dependencyType,
				)
			}
		})
	}
}

func TestTaskDependencyRejectsInvalidInputs(t *testing.T) {
	predecessor := newRelationshipTestID(t, time.Minute)
	successor := newRelationshipTestID(t, 2*time.Minute)
	zeroID := id.UUID{}

	tests := []struct {
		name string
		from id.UUID
		to   id.UUID
		kind DependencyType
		lag  int
		want error
	}{
		{
			name: "zero predecessor",
			from: zeroID,
			to:   successor,
			kind: DependencyFinishToStart,
			want: ErrInvalidTaskDependencyID,
		},
		{
			name: "zero successor",
			from: predecessor,
			to:   zeroID,
			kind: DependencyFinishToStart,
			want: ErrInvalidTaskDependencyID,
		},
		{
			name: "self dependency",
			from: predecessor,
			to:   predecessor,
			kind: DependencyFinishToStart,
			want: ErrTaskDependencySelfReference,
		},
		{
			name: "invalid dependency type",
			from: predecessor,
			to:   successor,
			kind: "unknown",
			want: ErrInvalidTaskDependencyType,
		},
		{
			name: "negative lag",
			from: predecessor,
			to:   successor,
			kind: DependencyFinishToStart,
			lag:  -1,
			want: ErrInvalidTaskDependencyLag,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := NewTaskDependency(
				test.from,
				test.to,
				test.kind,
				test.lag,
			)

			if !errors.Is(err, test.want) {
				t.Fatalf("got %v, want %v", err, test.want)
			}
		})
	}
}

func TestTaskDependencySnapshotReconstitution(t *testing.T) {
	predecessor := newRelationshipTestID(t, time.Minute)
	successor := newRelationshipTestID(t, 2*time.Minute)

	original, err := NewTaskDependency(
		predecessor,
		successor,
		DependencyStartToStart,
		45,
	)
	if err != nil {
		t.Fatal(err)
	}

	restored, err := ReconstituteTaskDependency(original.Snapshot())
	if err != nil {
		t.Fatal(err)
	}

	if restored.PredecessorTaskID() != predecessor ||
		restored.SuccessorTaskID() != successor ||
		restored.Type() != DependencyStartToStart ||
		restored.LagMinutes() != 45 {
		t.Fatal("reconstituted dependency differs from original")
	}
}

func TestDependencyGraphAcceptsAcyclicDependencies(t *testing.T) {
	a := newRelationshipTestID(t, time.Minute)
	b := newRelationshipTestID(t, 2*time.Minute)
	c := newRelationshipTestID(t, 3*time.Minute)
	d := newRelationshipTestID(t, 4*time.Minute)

	ab, err := NewTaskDependency(
		a, b, DependencyFinishToStart, 0,
	)
	if err != nil {
		t.Fatal(err)
	}

	bc, err := NewTaskDependency(
		b, c, DependencyStartToStart, 10,
	)
	if err != nil {
		t.Fatal(err)
	}

	cd, err := NewTaskDependency(
		c, d, DependencyFinishToFinish, 15,
	)
	if err != nil {
		t.Fatal(err)
	}

	err = ValidateDependencyGraph([]TaskDependency{
		*ab,
		*bc,
		*cd,
	})
	if err != nil {
		t.Fatalf("valid dependency graph rejected: %v", err)
	}
}

func TestDependencyGraphRejectsDirectCycle(t *testing.T) {
	a := newRelationshipTestID(t, time.Minute)
	b := newRelationshipTestID(t, 2*time.Minute)

	ab, err := NewTaskDependency(
		a, b, DependencyFinishToStart, 0,
	)
	if err != nil {
		t.Fatal(err)
	}

	ba, err := NewTaskDependency(
		b, a, DependencyFinishToStart, 0,
	)
	if err != nil {
		t.Fatal(err)
	}

	err = ValidateDependencyGraph([]TaskDependency{
		*ab,
		*ba,
	})

	if !errors.Is(err, ErrTaskDependencyCycle) {
		t.Fatalf("got %v, want dependency cycle", err)
	}
}

func TestDependencyGraphRejectsIndirectCycle(t *testing.T) {
	a := newRelationshipTestID(t, time.Minute)
	b := newRelationshipTestID(t, 2*time.Minute)
	c := newRelationshipTestID(t, 3*time.Minute)
	d := newRelationshipTestID(t, 4*time.Minute)

	ab, _ := NewTaskDependency(a, b, DependencyFinishToStart, 0)
	bc, _ := NewTaskDependency(b, c, DependencyFinishToStart, 0)
	cd, _ := NewTaskDependency(c, d, DependencyFinishToStart, 0)
	da, _ := NewTaskDependency(d, a, DependencyFinishToStart, 0)

	err := ValidateDependencyGraph([]TaskDependency{
		*ab,
		*bc,
		*cd,
		*da,
	})

	if !errors.Is(err, ErrTaskDependencyCycle) {
		t.Fatalf("got %v, want indirect dependency cycle", err)
	}
}

func TestValidateNewTaskDependency(t *testing.T) {
	a := newRelationshipTestID(t, time.Minute)
	b := newRelationshipTestID(t, 2*time.Minute)
	c := newRelationshipTestID(t, 3*time.Minute)

	ab, _ := NewTaskDependency(a, b, DependencyFinishToStart, 0)
	bc, _ := NewTaskDependency(b, c, DependencyFinishToStart, 0)
	ca, _ := NewTaskDependency(c, a, DependencyFinishToStart, 0)

	existing := []TaskDependency{*ab, *bc}

	if err := ValidateNewTaskDependency(existing, *ca); !errors.Is(
		err,
		ErrTaskDependencyCycle,
	) {
		t.Fatalf("got %v, want cycle error", err)
	}
}

func TestDependencyGraphRejectsDuplicateRelationships(t *testing.T) {
	a := newRelationshipTestID(t, time.Minute)
	b := newRelationshipTestID(t, 2*time.Minute)

	first, _ := NewTaskDependency(a, b, DependencyFinishToStart, 0)
	second, _ := NewTaskDependency(a, b, DependencyStartToStart, 10)

	err := ValidateDependencyGraph([]TaskDependency{
		*first,
		*second,
	})

	if !errors.Is(err, ErrTaskDependencyAlreadyExists) {
		t.Fatalf("got %v, want duplicate dependency error", err)
	}
}

func TestWouldCreateDependencyCycle(t *testing.T) {
	a := newRelationshipTestID(t, time.Minute)
	b := newRelationshipTestID(t, 2*time.Minute)
	c := newRelationshipTestID(t, 3*time.Minute)

	ab, _ := NewTaskDependency(a, b, DependencyFinishToStart, 0)
	bc, _ := NewTaskDependency(b, c, DependencyFinishToStart, 0)

	ca, _ := NewTaskDependency(c, a, DependencyFinishToStart, 0)
	ac, _ := NewTaskDependency(a, c, DependencyFinishToStart, 0)

	existing := []TaskDependency{*ab, *bc}

	if !WouldCreateDependencyCycle(existing, *ca) {
		t.Fatal("expected cycle detection")
	}

	if WouldCreateDependencyCycle(existing, *ac) {
		t.Fatal("unexpected cycle detection")
	}
}

func TestTaskGoalLink(t *testing.T) {
	taskID := newRelationshipTestID(t, time.Minute)
	goalID := newRelationshipTestID(t, 2*time.Minute)

	link, err := NewTaskGoalLink(taskID, goalID)
	if err != nil {
		t.Fatal(err)
	}

	if !link.IsValid() {
		t.Fatal("valid Goal association reported invalid")
	}

	restored, err := ReconstituteTaskGoalLink(link.Snapshot())
	if err != nil {
		t.Fatal(err)
	}

	if restored.TaskID() != taskID ||
		restored.GoalID() != goalID {
		t.Fatal("Goal association was not preserved")
	}

	if _, err := NewTaskGoalLink(id.UUID{}, goalID); !errors.Is(
		err,
		ErrInvalidTaskGoalLink,
	) {
		t.Fatalf("got %v, want invalid Goal association", err)
	}
}

func TestTaskDeliverableLink(t *testing.T) {
	taskID := newRelationshipTestID(t, time.Minute)
	deliverableID := newRelationshipTestID(t, 2*time.Minute)

	link, err := NewTaskDeliverableLink(
		taskID,
		deliverableID,
		"",
	)
	if err != nil {
		t.Fatal(err)
	}

	if link.Role() != DeliverableContributionRequired {
		t.Fatal("default contribution role should be required")
	}

	supporting, err := NewTaskDeliverableLink(
		taskID,
		deliverableID,
		DeliverableContributionSupporting,
	)
	if err != nil {
		t.Fatal(err)
	}

	if supporting.Role() != DeliverableContributionSupporting {
		t.Fatal("supporting role was not preserved")
	}

	restored, err := ReconstituteTaskDeliverableLink(supporting.Snapshot())
	if err != nil {
		t.Fatal(err)
	}

	if !restored.IsValid() ||
		restored.Role() != DeliverableContributionSupporting {
		t.Fatal("Deliverable association reconstitution failed")
	}

	_, err = NewTaskDeliverableLink(
		taskID,
		deliverableID,
		"optional",
	)
	if !errors.Is(err, ErrInvalidTaskDeliverableRole) {
		t.Fatalf("got %v, want invalid contribution role", err)
	}
}

func TestValidateTaskParent(t *testing.T) {
	taskID, projectID, _, _ := newTaskTestIDs(t)
	parentID := newRelationshipTestID(t, 5*time.Minute)

	now := taskTestTime()

	parent, err := NewTask(
		parentID,
		TaskCreateParams{
			ProjectID: &projectID,
			Title:     "Parent task",
		},
		now,
	)
	if err != nil {
		t.Fatal(err)
	}

	child, err := NewTask(
		taskID,
		TaskCreateParams{
			ProjectID:    &projectID,
			ParentTaskID: &parentID,
			Title:        "Child task",
		},
		now,
	)
	if err != nil {
		t.Fatal(err)
	}

	err = ValidateTaskParent(
		child,
		parent,
		[]id.UUID{parentID},
	)
	if err != nil {
		t.Fatalf("valid parent relationship rejected: %v", err)
	}
}

func TestValidateTaskParentRejectsProjectMismatch(t *testing.T) {
	taskID, projectID, _, _ := newTaskTestIDs(t)
	parentID := newRelationshipTestID(t, 5*time.Minute)
	otherProjectID := newRelationshipTestID(t, 6*time.Minute)

	now := taskTestTime()

	parent, err := NewTask(
		parentID,
		TaskCreateParams{
			ProjectID: &otherProjectID,
			Title:     "Other project parent",
		},
		now,
	)
	if err != nil {
		t.Fatal(err)
	}

	child, err := NewTask(
		taskID,
		TaskCreateParams{
			ProjectID:    &projectID,
			ParentTaskID: &parentID,
			Title:        "Child task",
		},
		now,
	)
	if err != nil {
		t.Fatal(err)
	}

	err = ValidateTaskParent(
		child,
		parent,
		[]id.UUID{parentID},
	)

	if !errors.Is(err, ErrTaskParentProjectMismatch) {
		t.Fatalf("got %v, want project mismatch", err)
	}
}

func TestValidateTaskParentRejectsCycles(t *testing.T) {
	taskID, projectID, _, _ := newTaskTestIDs(t)
	parentID := newRelationshipTestID(t, 5*time.Minute)

	now := taskTestTime()

	parent, err := NewTask(
		parentID,
		TaskCreateParams{
			ProjectID: &projectID,
			Title:     "Parent task",
		},
		now,
	)
	if err != nil {
		t.Fatal(err)
	}

	child, err := NewTask(
		taskID,
		TaskCreateParams{
			ProjectID:    &projectID,
			ParentTaskID: &parentID,
			Title:        "Child task",
		},
		now,
	)
	if err != nil {
		t.Fatal(err)
	}

	err = ValidateTaskParent(
		child,
		parent,
		[]id.UUID{parentID, taskID},
	)

	if !errors.Is(err, ErrTaskHierarchyCycle) {
		t.Fatalf("got %v, want hierarchy cycle", err)
	}
}

func TestValidateTaskParentRejectsArchivedParent(t *testing.T) {
	taskID, projectID, _, _ := newTaskTestIDs(t)
	parentID := newRelationshipTestID(t, 5*time.Minute)
	now := taskTestTime()

	parent, err := NewTask(
		parentID,
		TaskCreateParams{
			ProjectID: &projectID,
			Title:     "Parent task",
		},
		now,
	)
	if err != nil {
		t.Fatal(err)
	}

	if err := parent.Archive(now.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}

	child, err := NewTask(
		taskID,
		TaskCreateParams{
			ProjectID:    &projectID,
			ParentTaskID: &parentID,
			Title:        "Child task",
		},
		now,
	)
	if err != nil {
		t.Fatal(err)
	}

	err = ValidateTaskParent(
		child,
		parent,
		[]id.UUID{parentID},
	)

	if !errors.Is(err, ErrTaskParentArchived) {
		t.Fatalf("got %v, want archived parent error", err)
	}
}

func TestValidateTaskParentRejectsIncorrectParentReference(t *testing.T) {
	taskID, projectID, _, _ := newTaskTestIDs(t)
	parentID := newRelationshipTestID(t, 5*time.Minute)
	differentParentID := newRelationshipTestID(t, 6*time.Minute)

	now := taskTestTime()

	parent, err := NewTask(
		parentID,
		TaskCreateParams{
			ProjectID: &projectID,
			Title:     "Parent task",
		},
		now,
	)
	if err != nil {
		t.Fatal(err)
	}

	child, err := NewTask(
		taskID,
		TaskCreateParams{
			ProjectID:    &projectID,
			ParentTaskID: &differentParentID,
			Title:        "Child task",
		},
		now,
	)
	if err != nil {
		t.Fatal(err)
	}

	err = ValidateTaskParent(
		child,
		parent,
		[]id.UUID{parentID},
	)

	if !errors.Is(err, ErrTaskParentMismatch) {
		t.Fatalf("got %v, want parent mismatch", err)
	}
}
