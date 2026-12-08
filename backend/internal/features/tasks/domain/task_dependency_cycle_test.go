package domain

import (
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

func TestFindDependencyCyclePathReturnsActualCycle(t *testing.T) {
	a := newRelationshipTestID(t, time.Minute)
	b := newRelationshipTestID(t, 2*time.Minute)
	c := newRelationshipTestID(t, 3*time.Minute)

	ab, _ := NewTaskDependency(a, b, DependencyFinishToStart, 0)
	bc, _ := NewTaskDependency(b, c, DependencyFinishToStart, 0)
	candidate, _ := NewTaskDependency(c, a, DependencyStartToStart, 10)

	path := FindDependencyCyclePath([]TaskDependency{*ab, *bc}, *candidate)
	want := []id.UUID{c, a, b, c}

	if !reflect.DeepEqual(path, want) {
		t.Fatalf("cycle path = %v, want %v", path, want)
	}
}

func TestTaskDependencyCycleErrorSupportsErrorsIsAndAs(t *testing.T) {
	a := newRelationshipTestID(t, time.Minute)
	b := newRelationshipTestID(t, 2*time.Minute)
	c := newRelationshipTestID(t, 3*time.Minute)

	cycleErr := NewTaskDependencyCycleError([]id.UUID{a, b, c, a})

	if !errors.Is(cycleErr, ErrTaskDependencyCycle) {
		t.Fatal("cycle error does not unwrap to ErrTaskDependencyCycle")
	}

	var typed *TaskDependencyCycleError

	if !errors.As(cycleErr, &typed) {
		t.Fatal("cycle error cannot be retrieved with errors.As")
	}

	path := typed.Path()
	path[0] = id.UUID{}

	if typed.Path()[0] != a {
		t.Fatal("cycle path was not defensively copied")
	}
}

func TestFindDependencyCyclePathIsDeterministic(t *testing.T) {
	a := newRelationshipTestID(t, time.Minute)
	b := newRelationshipTestID(t, 2*time.Minute)
	c := newRelationshipTestID(t, 3*time.Minute)
	d := newRelationshipTestID(t, 4*time.Minute)

	ab, _ := NewTaskDependency(a, b, DependencyFinishToStart, 0)
	ac, _ := NewTaskDependency(a, c, DependencyFinishToStart, 0)
	bd, _ := NewTaskDependency(b, d, DependencyFinishToStart, 0)
	cd, _ := NewTaskDependency(c, d, DependencyFinishToStart, 0)
	candidate, _ := NewTaskDependency(d, a, DependencyFinishToStart, 0)

	existing := []TaskDependency{*cd, *ac, *bd, *ab}

	first := FindDependencyCyclePath(existing, *candidate)
	second := FindDependencyCyclePath(existing, *candidate)

	if !reflect.DeepEqual(first, second) {
		t.Fatalf("cycle path changed between runs: %v vs %v", first, second)
	}

	if len(first) != 4 || first[0] != d || first[len(first)-1] != d {
		t.Fatalf("unexpected deterministic cycle path: %v", first)
	}
}
