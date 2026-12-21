package sqlite

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/intelligence/cognitive"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/objective"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

func makeRouteApproval(
	t *testing.T,
	f *fixture,
	base int64,
	rootOnly bool,
	reason string,
) cognitive.RouteProposal {
	t.Helper()

	selected := []id.UUID{nodeID}

	if rootOnly {
		selected = nil
	}

	route, err := cognitive.SelectRoute(
		f.root,
		f.history,
		selected,
		rootOnly,
	)
	if err != nil {
		t.Fatal(err)
	}

	proposal, err := cognitive.NewRouteProposal(
		f.root,
		f.history,
		route,
		base,
		reason,
		at,
	)
	if err != nil {
		t.Fatal(err)
	}

	return proposal
}

func routeDecisionCommand(
	p cognitive.RouteProposal,
	action cognitive.ProposalAction,
) cognitive.DecisionCommand {
	return cognitive.DecisionCommand{
		ExpectedDigest: p.Digest(),
		Action:         action,
		Actor:          "local-user",
		Reason:         "Reviewed selected route",
		At:             at.Add(time.Second),
	}
}

func TestRouteLedgerRecoveryAndSupersession(t *testing.T) {
	f := newFixture(t)
	f.initialize(t)

	ctx := context.Background()

	first := makeRouteApproval(
		t, f, 0, false, "First route",
	)

	competing := makeRouteApproval(
		t, f, 0, true, "Competing route",
	)

	rejected := makeRouteApproval(
		t, f, 0, true, "Unwanted route",
	)

	for _, p := range []cognitive.RouteProposal{
		first,
		competing,
		rejected,
	} {
		if err := f.repo.SaveRouteProposal(
			ctx, taskID, p,
		); err != nil {
			t.Fatal(err)
		}
	}

	// Duplicate pending saves must be idempotent.
	if err := f.repo.SaveRouteProposal(
		ctx, taskID, first,
	); err != nil {
		t.Fatal(err)
	}

	f.reopen(t)

	state, err := f.repo.LoadRouteApprovals(ctx, taskID)
	if err != nil ||
		len(state.Records) != 3 ||
		state.LatestSequence != 0 {
		t.Fatal(state, err)
	}

	if _, exists := state.LatestApproved(); exists {
		t.Fatal("pending proposal became approved")
	}

	reject := routeDecisionCommand(
		rejected, cognitive.RejectProposal,
	)

	result, err := f.repo.DecideRouteProposal(
		ctx, taskID, rejected.Digest(), reject,
	)
	if err != nil ||
		result.Receipt.ApprovalSequence != 0 ||
		result.AlreadyDecided {
		t.Fatal(result, err)
	}

	result, err = f.repo.DecideRouteProposal(
		ctx, taskID, rejected.Digest(), reject,
	)
	if err != nil || !result.AlreadyDecided {
		t.Fatal(result, err)
	}

	// Rejected proposals cannot be reopened.
	if _, err = f.repo.DecideRouteProposal(
		ctx,
		taskID,
		rejected.Digest(),
		routeDecisionCommand(
			rejected, cognitive.ApproveProposal,
		),
	); !errors.Is(err, cognitive.ErrRouteAlreadyDecided) {
		t.Fatal(err)
	}

	firstCommand := routeDecisionCommand(
		first, cognitive.ApproveProposal,
	)

	result, err = f.repo.DecideRouteProposal(
		ctx, taskID, first.Digest(), firstCommand,
	)
	if err != nil ||
		result.Receipt.ApprovalSequence != 1 ||
		result.AlreadyDecided {
		t.Fatal(result, err)
	}

	if err = f.repo.SaveRouteProposal(
		ctx, taskID, first,
	); !errors.Is(err, cognitive.ErrRouteAlreadyDecided) {
		t.Fatal(err)
	}

	// A competing proposal based on version zero cannot
	// overwrite the user's version-one approval.
	if _, err = f.repo.DecideRouteProposal(
		ctx,
		taskID,
		competing.Digest(),
		routeDecisionCommand(
			competing, cognitive.ApproveProposal,
		),
	); !errors.Is(err, cognitive.ErrRouteApprovalConflict) {
		t.Fatal(err)
	}

	second := makeRouteApproval(
		t, f, 1, true, "Choose a different route",
	)

	if err = f.repo.SaveRouteProposal(
		ctx, taskID, second,
	); err != nil {
		t.Fatal(err)
	}

	result, err = f.repo.DecideRouteProposal(
		ctx,
		taskID,
		second.Digest(),
		routeDecisionCommand(
			second, cognitive.ApproveProposal,
		),
	)
	if err != nil || result.Receipt.ApprovalSequence != 2 {
		t.Fatal(result, err)
	}

	f.reopen(t)

	state, err = f.repo.LoadRouteApprovals(ctx, taskID)
	if err != nil || state.LatestSequence != 2 {
		t.Fatal(state, err)
	}

	latest, exists := state.LatestApproved()
	if !exists ||
		latest.Stale ||
		latest.Superseded ||
		latest.Proposal.Digest() != second.Digest() {
		t.Fatal(latest)
	}

	for _, rec := range state.Records {
		switch rec.Proposal.Digest() {
		case first.Digest():
			if !rec.Superseded || rec.Receipt == nil {
				t.Fatal("first approval was not superseded")
			}

		case competing.Digest():
			if !rec.Stale || rec.Receipt != nil {
				t.Fatal("competing proposal was not stale")
			}
		}
	}

	// Changing HOW invalidates the approved selection,
	// but must not erase the user's historical decision.
	f.rootChange(
		t,
		objective.Change{
			Kind: objective.SubmitObjectiveAnswer,
			At:   at.Add(3 * time.Second),
			Answer: &objective.AnswerChange{
				Question: objective.How,
				Text:     "Apply through an agency",
			},
		},
	)

	state, err = f.repo.LoadRouteApprovals(ctx, taskID)
	if err != nil {
		t.Fatal(err)
	}

	latest, exists = state.LatestApproved()

	if !exists ||
		!latest.Stale ||
		latest.Proposal.Digest() != second.Digest() {
		t.Fatal("latest stale approval was lost", latest)
	}

	// A historical, identical decision retry remains safe.
	result, err = f.repo.DecideRouteProposal(
		ctx, taskID, first.Digest(), firstCommand,
	)
	if err != nil ||
		!result.AlreadyDecided ||
		result.Receipt.ApprovalSequence != 1 {
		t.Fatal(result, err)
	}

	// Route decisions must not append cognitive history.
	_, entries := f.load(t)

	if len(entries) != 1 {
		t.Fatal("route approval changed cognitive history")
	}
}

func TestRouteApprovalConcurrencyAndRollback(t *testing.T) {
	f := newFixture(t)
	f.initialize(t)

	ctx := context.Background()

	proposals := []cognitive.RouteProposal{
		makeRouteApproval(t, f, 0, false, "Route A"),
		makeRouteApproval(t, f, 0, true, "Route B"),
	}

	for _, p := range proposals {
		if err := f.repo.SaveRouteProposal(
			ctx, taskID, p,
		); err != nil {
			t.Fatal(err)
		}
	}

	f.exec(
		t,
		`
		CREATE TRIGGER test_route_decision_failure
		BEFORE INSERT ON cognitive_route_decisions
		BEGIN
			SELECT RAISE(ABORT, 'injected decision failure');
		END;
		`,
	)

	first := proposals[0]

	if _, err := f.repo.DecideRouteProposal(
		ctx,
		taskID,
		first.Digest(),
		routeDecisionCommand(
			first, cognitive.ApproveProposal,
		),
	); err == nil {
		t.Fatal("injected failure unexpectedly committed")
	}

	state, err := f.repo.LoadRouteApprovals(ctx, taskID)
	if err != nil || state.LatestSequence != 0 {
		t.Fatal(state, err)
	}

	for _, rec := range state.Records {
		if rec.Receipt != nil || rec.Stale {
			t.Fatal("failed transaction changed proposal state")
		}
	}

	f.exec(t, `DROP TRIGGER test_route_decision_failure`)

	// Competing proposals attempt approval concurrently.
	results := make(chan error, len(proposals))

	var wait sync.WaitGroup

	for _, p := range proposals {
		wait.Add(1)

		go func(p cognitive.RouteProposal) {
			defer wait.Done()

			_, err := f.repo.DecideRouteProposal(
				ctx,
				taskID,
				p.Digest(),
				routeDecisionCommand(
					p, cognitive.ApproveProposal,
				),
			)

			results <- err
		}(p)
	}

	wait.Wait()
	close(results)

	var committed, conflicts int

	for err := range results {
		switch {
		case err == nil:
			committed++

		case errors.Is(err, cognitive.ErrRouteApprovalConflict):
			conflicts++

		default:
			t.Fatal(err)
		}
	}

	if committed != 1 || conflicts != 1 {
		t.Fatalf(
			"committed=%d conflicts=%d",
			committed,
			conflicts,
		)
	}

	state, err = f.repo.LoadRouteApprovals(ctx, taskID)
	if err != nil || state.LatestSequence != 1 {
		t.Fatal(state, err)
	}

	var receipts int

	for _, rec := range state.Records {
		if rec.Receipt != nil {
			receipts++
		}
	}

	if receipts != 1 {
		t.Fatalf("expected one receipt, got %d", receipts)
	}
}

func TestRouteLedgerRejectsTamperedReceipt(t *testing.T) {
	f := newFixture(t)
	f.initialize(t)

	ctx := context.Background()

	p := makeRouteApproval(
		t, f, 0, false, "Original route",
	)

	if err := f.repo.SaveRouteProposal(
		ctx, taskID, p,
	); err != nil {
		t.Fatal(err)
	}

	if _, err := f.repo.DecideRouteProposal(
		ctx,
		taskID,
		p.Digest(),
		routeDecisionCommand(
			p, cognitive.ApproveProposal,
		),
	); err != nil {
		t.Fatal(err)
	}

	digest := p.Digest()

	f.exec(
		t,
		`
		UPDATE cognitive_route_decisions
		SET receipt_json = '{}'
		WHERE task_id = ? AND proposal_digest = ?
		`,
		taskID.Bytes(),
		digest[:],
	)

	if _, err := f.repo.LoadRouteApprovals(
		ctx, taskID,
	); !errors.Is(err, cognitive.ErrRouteLedgerCorrupt) {
		t.Fatal(err)
	}
}
