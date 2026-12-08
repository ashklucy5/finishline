package application

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/features/tasks/domain"
	"github.com/ashklucy5/finishline/backend/internal/features/tasks/ports"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

// Adds the optional updater capability to the existing in-memory
// test repository without changing the established relationship fixture.
func (r *relationshipMemoryDependencyRepository) Update(
	ctx context.Context,
	dependency *domain.TaskDependency,
) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	if dependency == nil {
		return errors.New("task dependency cannot be nil")
	}

	key := relationshipDependencyKey{
		predecessor: dependency.PredecessorTaskID(),
		successor:   dependency.SuccessorTaskID(),
	}

	if _, exists := r.links[key]; !exists {
		return ports.ErrTaskDependencyNotFound
	}

	copy, err := domain.ReconstituteTaskDependency(dependency.Snapshot())
	if err != nil {
		return err
	}

	r.links[key] = copy
	return nil
}

func TestRelationshipServiceCycleErrorContainsActualPath(t *testing.T) {
	fixture := newRelationshipServiceFixture(t)

	a := fixture.addTask(t, time.Minute, nil)
	b := fixture.addTask(t, 2*time.Minute, nil)
	c := fixture.addTask(t, 3*time.Minute, nil)

	for _, edge := range [][2]id.UUID{
		{a.ID(), b.ID()},
		{b.ID(), c.ID()},
	} {
		if _, err := fixture.service.AddTaskDependency(
			context.Background(),
			AddTaskDependencyCommand{
				PredecessorTaskID: edge[0],
				SuccessorTaskID:   edge[1],
			},
		); err != nil {
			t.Fatal(err)
		}
	}

	_, err := fixture.service.AddTaskDependency(
		context.Background(),
		AddTaskDependencyCommand{
			PredecessorTaskID: c.ID(),
			SuccessorTaskID:   a.ID(),
		},
	)

	if !errors.Is(err, domain.ErrTaskDependencyCycle) {
		t.Fatalf("error = %v, want ErrTaskDependencyCycle", err)
	}

	var cycleErr *domain.TaskDependencyCycleError

	if !errors.As(err, &cycleErr) {
		t.Fatalf("error %T does not expose the cycle path", err)
	}

	want := []id.UUID{c.ID(), a.ID(), b.ID(), c.ID()}

	if !reflect.DeepEqual(cycleErr.Path(), want) {
		t.Fatalf("cycle path = %v, want %v", cycleErr.Path(), want)
	}
}

func TestRelationshipServiceUpdatesDependencyTypeAndLag(t *testing.T) {
	fixture := newRelationshipServiceFixture(t)

	a := fixture.addTask(t, time.Minute, nil)
	b := fixture.addTask(t, 2*time.Minute, nil)

	if _, err := fixture.service.AddTaskDependency(
		context.Background(),
		AddTaskDependencyCommand{
			PredecessorTaskID: a.ID(),
			SuccessorTaskID:   b.ID(),
			Type:              domain.DependencyFinishToStart,
			LagMinutes:        5,
		},
	); err != nil {
		t.Fatal(err)
	}

	newType := domain.DependencyStartToStart
	newLag := 45

	updated, err := fixture.service.UpdateTaskDependency(
		context.Background(),
		UpdateTaskDependencyCommand{
			PredecessorTaskID: a.ID(),
			SuccessorTaskID:   b.ID(),
			Type:              &newType,
			LagMinutes:        &newLag,
		},
	)
	if err != nil {
		t.Fatalf("UpdateTaskDependency: %v", err)
	}

	if updated.Type() != newType || updated.LagMinutes() != newLag {
		t.Fatalf(
			"updated dependency = %s/%d, want %s/%d",
			updated.Type(),
			updated.LagMinutes(),
			newType,
			newLag,
		)
	}

	listed, err := fixture.service.ListTaskDependencies(
		context.Background(),
		a.ID(),
	)
	if err != nil {
		t.Fatal(err)
	}

	if len(listed) != 1 ||
		listed[0].Type() != newType ||
		listed[0].LagMinutes() != newLag {
		t.Fatalf("listed dependency did not reflect update: %#v", listed)
	}
}

func TestRelationshipServiceUpdateDependencyRejectsInvalidAndMissingEdges(t *testing.T) {
	fixture := newRelationshipServiceFixture(t)

	a := fixture.addTask(t, time.Minute, nil)
	b := fixture.addTask(t, 2*time.Minute, nil)
	c := fixture.addTask(t, 3*time.Minute, nil)

	if _, err := fixture.service.AddTaskDependency(
		context.Background(),
		AddTaskDependencyCommand{
			PredecessorTaskID: a.ID(),
			SuccessorTaskID:   b.ID(),
		},
	); err != nil {
		t.Fatal(err)
	}

	newLag := -1

	_, err := fixture.service.UpdateTaskDependency(
		context.Background(),
		UpdateTaskDependencyCommand{
			PredecessorTaskID: a.ID(),
			SuccessorTaskID:   b.ID(),
			LagMinutes:        &newLag,
		},
	)

	if !errors.Is(err, domain.ErrInvalidTaskDependencyLag) {
		t.Fatalf("negative lag error = %v", err)
	}

	newType := domain.DependencyStartToStart

	_, err = fixture.service.UpdateTaskDependency(
		context.Background(),
		UpdateTaskDependencyCommand{
			PredecessorTaskID: a.ID(),
			SuccessorTaskID:   c.ID(),
			Type:              &newType,
		},
	)

	if !errors.Is(err, ports.ErrTaskDependencyNotFound) {
		t.Fatalf("missing dependency error = %v", err)
	}
}

func TestRelationshipServiceUpdateDependencyRequiresAChange(t *testing.T) {
	fixture := newRelationshipServiceFixture(t)

	a := fixture.addTask(t, time.Minute, nil)
	b := fixture.addTask(t, 2*time.Minute, nil)

	_, err := fixture.service.UpdateTaskDependency(
		context.Background(),
		UpdateTaskDependencyCommand{
			PredecessorTaskID: a.ID(),
			SuccessorTaskID:   b.ID(),
		},
	)

	if err == nil {
		t.Fatal("expected empty update to be rejected")
	}
}
