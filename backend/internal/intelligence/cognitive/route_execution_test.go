package cognitive

import (
	"context"
	"errors"
	"testing"
	"time"

	task "github.com/ashklucy5/finishline/backend/internal/features/tasks/domain"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/graph"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/objective"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/scheduling"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

func approvedExecutionRecord(
	t *testing.T,
	root objective.JournalState,
	h History,
	ids []id.UUID,
	includeRoot bool,
) RouteRecord {
	t.Helper()

	r, err := SelectRoute(root, h, ids, includeRoot)
	if err != nil {
		t.Fatal(err)
	}

	p, err := NewRouteProposal(
		root,
		h,
		r,
		0,
		"Reviewed route",
		now,
	)
	if err != nil {
		t.Fatal(err)
	}

	receipt, err := ResolveRouteDecision(
		root,
		h,
		p,
		0,
		DecisionCommand{
			ExpectedDigest: p.Digest(),
			Action:         ApproveProposal,
			Actor:          "local-user",
			Reason:         "Confirmed",
			At:             now,
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	return RouteRecord{
		Proposal: p,
		Receipt:  &receipt,
	}
}

func executionTask(
	t *testing.T,
	key id.UUID,
) *task.Task {
	t.Helper()

	estimate, err := task.NewLikelyDurationEstimate(20)
	if err != nil {
		t.Fatal(err)
	}

	v, err := task.NewTask(
		key,
		task.TaskCreateParams{
			Title:    "Canonical work",
			Estimate: estimate,
		},
		now,
	)
	if err != nil {
		t.Fatal(err)
	}

	return v
}

func TestRouteExecutionExternalDependencyAndPreview(t *testing.T) {
	root, _, h, _ := historyWithScope(t)

	rec := approvedExecutionRecord(
		t,
		root,
		h,
		[]id.UUID{uid(11)},
		false,
	)

	selected := executionTask(t, uid(2))
	external := executionTask(t, uid(90))

	dep, err := task.NewTaskDependency(
		uid(90),
		uid(2),
		task.DependencyFinishToStart,
		15,
	)
	if err != nil {
		t.Fatal(err)
	}

	v, err := BuildRouteExecution(
		root,
		h,
		rec,
		[]*task.Task{selected, external},
		[]task.TaskDependency{*dep},
		false,
	)
	if err != nil {
		t.Fatal(err)
	}

	if v.EvidenceScope != RouteExecutionEvidenceScope ||
		len(v.Tasks) != 1 ||
		len(v.Projection.ExternalDependencies) != 1 ||
		v.Projection.Work[0].Evaluation.ReadyToStart {
		t.Fatal(v)
	}

	horizon := scheduling.Interval{
		Start: now,
		End:   now.Add(time.Hour),
	}

	ctx := context.Background()

	got, err := v.PreviewSlots(
		ctx,
		horizon,
		[]scheduling.Interval{horizon},
		scheduling.FocusPolicy{},
	)

	if err != nil ||
		len(got) != 1 ||
		got[0].Block != nil ||
		got[0].Reason != "external_dependency_unverified" {
		t.Fatal(got, err)
	}

	// Without an external prerequisite, the stored
	// estimate can be passed to the existing allocator.
	v, err = BuildRouteExecution(
		root,
		h,
		rec,
		[]*task.Task{selected},
		nil,
		false,
	)
	if err != nil {
		t.Fatal(err)
	}

	got, err = v.PreviewSlots(
		ctx,
		horizon,
		[]scheduling.Interval{horizon},
		scheduling.FocusPolicy{},
	)

	if err != nil ||
		len(got) != 1 ||
		got[0].Block == nil ||
		got[0].Block.End.Sub(got[0].Block.Start) != 20*time.Minute {
		t.Fatal(got, err)
	}
}

func TestRouteExecutionIncompleteOverlapAndStale(t *testing.T) {
	root, _, h, _ := historyWithScope(t)

	horizon := scheduling.Interval{
		Start: now,
		End:   now.Add(time.Hour),
	}

	ctx := context.Background()

	rec := approvedExecutionRecord(
		t,
		root,
		h,
		[]id.UUID{uid(11), uid(13)},
		false,
	)

	selected := executionTask(t, uid(2))

	v, err := BuildRouteExecution(
		root,
		h,
		rec,
		[]*task.Task{selected},
		nil,
		false,
	)
	if err != nil {
		t.Fatal(err)
	}

	if _, err = v.PreviewSlots(
		ctx,
		horizon,
		[]scheduling.Interval{horizon},
		scheduling.FocusPolicy{},
	); !errors.Is(err, ErrIncompleteRouteWork) {
		t.Fatal(err)
	}

	// Root and selected work must not be double-counted.
	rec = approvedExecutionRecord(
		t,
		root,
		h,
		[]id.UUID{uid(11)},
		true,
	)

	v, err = BuildRouteExecution(
		root,
		h,
		rec,
		[]*task.Task{
			selected,
			executionTask(t, uid(1)),
		},
		nil,
		false,
	)
	if err != nil {
		t.Fatal(err)
	}

	if _, err = v.PreviewSlots(
		ctx,
		horizon,
		[]scheduling.Interval{horizon},
		scheduling.FocusPolicy{},
	); !errors.Is(err, ErrOverlappingRouteWork) {
		t.Fatal(err)
	}

	rec = approvedExecutionRecord(
		t,
		root,
		h,
		[]id.UUID{uid(11)},
		false,
	)

	if err := selected.Archive(now.Add(time.Second)); err != nil {
		t.Fatal(err)
	}

	v, err = BuildRouteExecution(
		root,
		h,
		rec,
		[]*task.Task{selected},
		nil,
		false,
	)
	if err != nil {
		t.Fatal(err)
	}

	if v.Projection.Work[0].Evaluation.State != graph.NodeUnavailable {
		t.Fatal(v)
	}

	if _, err = v.PreviewSlots(
		ctx,
		horizon,
		[]scheduling.Interval{horizon},
		scheduling.FocusPolicy{},
	); !errors.Is(err, ErrIncompleteRouteWork) {
		t.Fatal(err)
	}

	rec.Stale = true

	if _, err = BuildRouteExecution(
		root,
		h,
		rec,
		nil,
		nil,
		false,
	); !errors.Is(err, ErrStaleRoute) {
		t.Fatal(err)
	}
}
