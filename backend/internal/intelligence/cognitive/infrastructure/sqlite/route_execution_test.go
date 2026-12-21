package sqlite

import (
	"context"
	"errors"
	"testing"
	"time"

	tasksqlite "github.com/ashklucy5/finishline/backend/internal/features/tasks/infrastructure/sqlite"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/cognitive"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/objective"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/scheduling"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

func TestRouteExecutionCanonicalSnapshot(t *testing.T) {
	f := newFixture(t)
	f.initialize(t)

	ctx := context.Background()

	if _, err := f.repo.LoadRouteExecution(
		ctx,
		taskID,
	); !errors.Is(err, cognitive.ErrNoApprovedRoute) {
		t.Fatal(err)
	}

	predecessor := id.UUID{61}
	transitive := id.UUID{62}

	for _, key := range []id.UUID{
		predecessor,
		transitive,
	} {
		f.exec(
			t,
			`
			INSERT INTO tasks (
				id,
				title,
				created_at_ms,
				updated_at_ms
			)
			VALUES (?, ?, ?, ?)
			`,
			key.Bytes(),
			"External prerequisite",
			at.UnixMilli(),
			at.UnixMilli(),
		)
	}

	f.exec(
		t,
		`
		UPDATE tasks
		SET estimate_minutes = 20,
		    revision = revision + 1
		WHERE id = ?
		`,
		taskID.Bytes(),
	)

	f.exec(
		t,
		`
		INSERT INTO task_dependencies (
			predecessor_task_id,
			successor_task_id,
			dependency_type,
			lag_minutes
		)
		VALUES (?, ?, 'finish_to_start', 15)
		`,
		predecessor.Bytes(),
		taskID.Bytes(),
	)

	f.exec(
		t,
		`
		INSERT INTO task_dependencies (
			predecessor_task_id,
			successor_task_id,
			dependency_type,
			lag_minutes
		)
		VALUES (?, ?, 'finish_to_start', 0)
		`,
		transitive.Bytes(),
		predecessor.Bytes(),
	)

	p := makeRouteApproval(
		t,
		f,
		0,
		true,
		"Execute the objective Task directly",
	)

	if err := f.repo.SaveRouteProposal(
		ctx,
		taskID,
		p,
	); err != nil {
		t.Fatal(err)
	}

	if _, err := f.repo.DecideRouteProposal(
		ctx,
		taskID,
		p.Digest(),
		routeDecisionCommand(
			p,
			cognitive.ApproveProposal,
		),
	); err != nil {
		t.Fatal(err)
	}

	f.reopen(t)

	v, err := f.repo.LoadRouteExecution(ctx, taskID)
	if err != nil {
		t.Fatal(err)
	}

	if v.Approval.ApprovalSequence != 1 ||
		len(v.Tasks) != 1 ||
		v.Tasks[0].ID != taskID ||
		len(v.Projection.ExternalDependencies) != 1 {
		t.Fatal(v)
	}

	if v.Projection.Work[0].Evaluation == nil ||
		v.Projection.Work[0].Evaluation.ReadyToStart {
		t.Fatal("external prerequisite was not preserved")
	}

	horizon := scheduling.Interval{
		Start: at,
		End:   at.Add(time.Hour),
	}

	decisions, err := v.PreviewSlots(
		ctx,
		horizon,
		[]scheduling.Interval{horizon},
		scheduling.FocusPolicy{},
	)

	if err != nil ||
		len(decisions) != 1 ||
		decisions[0].Block != nil ||
		decisions[0].Reason != "external_dependency_unverified" {
		t.Fatal(decisions, err)
	}

	// Establish a reader snapshot by loading the route ledger.
	tx, err := f.db.Reader().BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()

	ledger, err := readRouteLedger(ctx, tx, taskID)
	if err != nil {
		t.Fatal(err)
	}

	rec, ok := ledger.state.LatestApproved()
	if !ok {
		t.Fatal("approved route missing")
	}

	// Commit newer canonical changes while the existing
	// read transaction remains open.
	f.exec(
		t,
		`
		UPDATE tasks
		SET estimate_minutes = 30,
		    revision = revision + 1,
		    updated_at_ms = ?
		WHERE id = ?
		`,
		at.Add(time.Second).UnixMilli(),
		taskID.Bytes(),
	)

	f.exec(
		t,
		`
		DELETE FROM task_dependencies
		WHERE predecessor_task_id = ?
		  AND successor_task_id = ?
		`,
		predecessor.Bytes(),
		taskID.Bytes(),
	)

	component, err := tasksqlite.ReadExecutionComponent(
		ctx,
		tx,
		[]id.UUID{taskID},
	)
	if err != nil {
		t.Fatal(err)
	}

	// The old reader must still observe the complete
	// transitive dependency component.
	if len(component.Tasks) != 3 ||
		len(component.Dependencies) != 2 {
		t.Fatal("reader snapshot changed", component)
	}

	old, err := cognitive.BuildRouteExecution(
		ledger.root,
		ledger.history,
		rec,
		component.Tasks,
		component.Dependencies,
		component.HierarchyOverlap,
	)
	if err != nil {
		t.Fatal(err)
	}

	if len(old.Tasks) != 1 ||
		old.Tasks[0].Estimate == nil ||
		old.Tasks[0].Estimate.LikelyMinutes == nil ||
		*old.Tasks[0].Estimate.LikelyMinutes != 20 ||
		len(old.Projection.ExternalDependencies) != 1 {
		t.Fatal("old snapshot contains newer canonical state")
	}

	if err = tx.Commit(); err != nil {
		t.Fatal(err)
	}

	// A new execution read must now see the newer state.
	current, err := f.repo.LoadRouteExecution(
		ctx,
		taskID,
	)
	if err != nil {
		t.Fatal(err)
	}

	if len(current.Projection.ExternalDependencies) != 0 ||
		len(current.Tasks) != 1 ||
		current.Tasks[0].Estimate == nil ||
		current.Tasks[0].Estimate.LikelyMinutes == nil ||
		*current.Tasks[0].Estimate.LikelyMinutes != 30 {
		t.Fatal(current)
	}

	decisions, err = current.PreviewSlots(
		ctx,
		horizon,
		[]scheduling.Interval{horizon},
		scheduling.FocusPolicy{},
	)

	if err != nil ||
		len(decisions) != 1 ||
		decisions[0].Block == nil ||
		decisions[0].Block.End.Sub(
			decisions[0].Block.Start,
		) != 30*time.Minute {
		t.Fatal(decisions, err)
	}

	// Canonical Task updates do not rewrite human route
	// decisions. An objective HOW change invalidates the route.
	f.rootChange(
		t,
		objective.Change{
			Kind: objective.SubmitObjectiveAnswer,
			At:   at.Add(3 * time.Second),
			Answer: &objective.AnswerChange{
				Question: objective.How,
				Text:     "Follow a different method",
			},
		},
	)

	if _, err = f.repo.LoadRouteExecution(
		ctx,
		taskID,
	); !errors.Is(err, cognitive.ErrStaleRoute) {
		t.Fatal(err)
	}
}

func TestExecutionComponentIndirectHierarchy(t *testing.T) {
	f := newFixture(t)

	ctx := context.Background()

	middle := id.UUID{71}
	descendant := id.UUID{72}

	f.exec(
		t,
		`
		INSERT INTO tasks (
			id,
			parent_task_id,
			title,
			created_at_ms,
			updated_at_ms
		)
		VALUES (?, ?, ?, ?, ?)
		`,
		middle.Bytes(),
		taskID.Bytes(),
		"Intermediate Task",
		at.UnixMilli(),
		at.UnixMilli(),
	)

	f.exec(
		t,
		`
		INSERT INTO tasks (
			id,
			parent_task_id,
			title,
			created_at_ms,
			updated_at_ms
		)
		VALUES (?, ?, ?, ?, ?)
		`,
		descendant.Bytes(),
		middle.Bytes(),
		"Descendant Task",
		at.UnixMilli(),
		at.UnixMilli(),
	)

	tx, err := f.db.Reader().BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()

	component, err := tasksqlite.ReadExecutionComponent(
		ctx,
		tx,
		[]id.UUID{
			taskID,
			descendant,
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	// The middle Task is not selected and does not belong
	// to the dependency component, but ancestry must still
	// be followed through it.
	if len(component.Tasks) != 2 ||
		!component.HierarchyOverlap {
		t.Fatal("indirect parent/descendant overlap was missed")
	}

	if err = tx.Commit(); err != nil {
		t.Fatal(err)
	}
}
