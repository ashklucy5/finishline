package sqlite

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/intelligence/cognitive"
)

func initialProposal(
	t *testing.T,
	f *fixture,
) cognitive.Proposal {
	t.Helper()

	network, err := cognitive.NewNetwork(
		f.root,
		rootID,
		[]cognitive.Node{
			{
				ID:    rootID,
				Kind:  cognitive.Objective,
				Title: "Find a job",
				Reference: cognitive.Reference{
					Kind: cognitive.TaskReference,
					ID:   taskID,
				},
			},
			{
				ID:    nodeID,
				Kind:  cognitive.Preparation,
				Title: "Prepare resume",
			},
		},
		[]cognitive.Link{
			{
				From:     nodeID,
				To:       rootID,
				Relation: cognitive.PartOf,
			},
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	proposal, err := cognitive.ProposeManualNetwork(
		f.root,
		f.history,
		network.Snapshot(),
		"Create the initial objective network",
		at,
	)
	if err != nil {
		t.Fatal(err)
	}

	return proposal
}

func decisionCommand(
	proposal cognitive.Proposal,
	action cognitive.ProposalAction,
) cognitive.DecisionCommand {
	return cognitive.DecisionCommand{
		ExpectedDigest: proposal.Digest(),
		Action:         action,
		Actor:          "local-user",
		Reason:         "Reviewed and confirmed by the user",
		At:             at.Add(time.Second),
	}
}

func TestProposalPersistenceRestartAndApprovalIsIdempotent(
	t *testing.T,
) {
	f := newFixture(t)
	ctx := context.Background()
	proposal := initialProposal(t, f)

	if err := f.repo.SaveProposal(ctx, taskID, proposal); err != nil {
		t.Fatal(err)
	}
	if err := f.repo.SaveProposal(ctx, taskID, proposal); err != nil {
		t.Fatalf("same pending proposal save should be idempotent: %v", err)
	}

	f.reopen(t)

	pending, err := f.repo.ListPendingProposals(ctx, taskID)
	if err != nil {
		t.Fatal(err)
	}
	if len(pending) != 1 ||
		pending[0].Proposal.Digest() != proposal.Digest() ||
		pending[0].Stale {
		t.Fatalf("unexpected recovered proposals: %#v", pending)
	}

	command := decisionCommand(proposal, cognitive.ApproveProposal)
	result, err := f.repo.DecideProposal(
		ctx,
		taskID,
		proposal.Digest(),
		command,
	)
	if err != nil {
		t.Fatal(err)
	}
	if result.AlreadyDecided ||
		result.Receipt.Action != cognitive.ApproveProposal ||
		result.Receipt.HistorySequence != 1 {
		t.Fatalf("unexpected first decision result: %#v", result)
	}

	_, entries, err := f.repo.Load(ctx, taskID)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 {
		t.Fatalf("approved proposal appended %d cognitive entries, want 1", len(entries))
	}

	retried, err := f.repo.DecideProposal(
		ctx,
		taskID,
		proposal.Digest(),
		command,
	)
	if err != nil {
		t.Fatal(err)
	}
	if !retried.AlreadyDecided ||
		retried.Receipt.ProposalDigest != proposal.Digest() {
		t.Fatalf("identical retry was not recognized: %#v", retried)
	}

	_, entries, err = f.repo.Load(ctx, taskID)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 {
		t.Fatalf("idempotent retry appended duplicate history: %d entries", len(entries))
	}

	loadedProposal, err := f.repo.LoadProposal(ctx, taskID, proposal.Digest())
	if err != nil {
		t.Fatal(err)
	}
	if loadedProposal.JSON() != proposal.JSON() {
		t.Fatal("approved proposal could not be recovered for audit")
	}

	receipt, err := f.repo.LoadDecision(ctx, taskID, proposal.Digest())
	if err != nil {
		t.Fatal(err)
	}
	if receipt.Action != cognitive.ApproveProposal ||
		!receipt.At.Equal(command.At) ||
		receipt.Actor != command.Actor {
		t.Fatalf("unexpected persisted receipt: %#v", receipt)
	}

	decisions, err := f.repo.ListDecisions(ctx, taskID)
	if err != nil {
		t.Fatal(err)
	}
	if len(decisions) != 1 {
		t.Fatalf("decision audit contains %d rows, want 1", len(decisions))
	}

	pending, err = f.repo.ListPendingProposals(ctx, taskID)
	if err != nil {
		t.Fatal(err)
	}
	if len(pending) != 0 {
		t.Fatalf("approved proposal remained pending: %#v", pending)
	}
}

func TestRejectedProposalCannotBeApprovedLater(
	t *testing.T,
) {
	f := newFixture(t)
	ctx := context.Background()
	proposal := initialProposal(t, f)

	if err := f.repo.SaveProposal(ctx, taskID, proposal); err != nil {
		t.Fatal(err)
	}

	reject := decisionCommand(proposal, cognitive.RejectProposal)
	result, err := f.repo.DecideProposal(
		ctx,
		taskID,
		proposal.Digest(),
		reject,
	)
	if err != nil {
		t.Fatal(err)
	}
	if result.Receipt.Action != cognitive.RejectProposal ||
		result.Receipt.HistorySequence != 0 {
		t.Fatalf("unexpected rejection receipt: %#v", result.Receipt)
	}

	retried, err := f.repo.DecideProposal(
		ctx,
		taskID,
		proposal.Digest(),
		reject,
	)
	if err != nil || !retried.AlreadyDecided {
		t.Fatalf("identical rejection retry was not idempotent: %#v %v", retried, err)
	}

	approve := decisionCommand(proposal, cognitive.ApproveProposal)
	if _, err := f.repo.DecideProposal(
		ctx,
		taskID,
		proposal.Digest(),
		approve,
	); !errors.Is(err, cognitive.ErrProposalAlreadyDecided) {
		t.Fatalf("rejected proposal was not closed: %v", err)
	}

	var historyCount int
	if err := f.db.Reader().QueryRowContext(
		ctx,
		`SELECT COUNT(*) FROM cognitive_history_entries WHERE task_id = ?`,
		taskID.Bytes(),
	).Scan(&historyCount); err != nil {
		t.Fatal(err)
	}
	if historyCount != 0 {
		t.Fatalf("rejection unexpectedly appended cognitive history: %d", historyCount)
	}

	if _, err := f.repo.LoadDecision(ctx, taskID, proposal.Digest()); err != nil {
		t.Fatal(err)
	}
	if err := f.repo.SaveProposal(ctx, taskID, proposal); !errors.Is(
		err,
		cognitive.ErrProposalAlreadyDecided,
	) {
		t.Fatalf("decided proposal was reopened by save: %v", err)
	}
}

func TestStaleProposalIsMarkedAndCannotBeDecided(
	t *testing.T,
) {
	f := newFixture(t)
	ctx := context.Background()
	proposal := initialProposal(t, f)

	if err := f.repo.SaveProposal(ctx, taskID, proposal); err != nil {
		t.Fatal(err)
	}

	candidate, err := cognitive.NewNetwork(
		f.root,
		rootID,
		[]cognitive.Node{
			{
				ID:    rootID,
				Kind:  cognitive.Objective,
				Title: "Find a job",
				Reference: cognitive.Reference{
					Kind: cognitive.TaskReference,
					ID:   taskID,
				},
			},
			{
				ID:    nodeID,
				Kind:  cognitive.Preparation,
				Title: "Prepare resume",
			},
		},
		[]cognitive.Link{
			{
				From:     nodeID,
				To:       rootID,
				Relation: cognitive.PartOf,
			},
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	snapshot := candidate.Snapshot()
	f.append(
		t,
		cognitive.HistoryChange{
			Kind:    cognitive.RecordNetwork,
			At:      at,
			Network: &snapshot,
		},
	)

	pending, err := f.repo.ListPendingProposals(ctx, taskID)
	if err != nil {
		t.Fatal(err)
	}
	if len(pending) != 1 || !pending[0].Stale {
		t.Fatalf("changed source was not exposed as stale: %#v", pending)
	}

	if _, err := f.repo.DecideProposal(
		ctx,
		taskID,
		proposal.Digest(),
		decisionCommand(proposal, cognitive.ApproveProposal),
	); !errors.Is(err, cognitive.ErrStaleProposal) {
		t.Fatalf("stale proposal decision was accepted: %v", err)
	}

	pending, err = f.repo.ListPendingProposals(ctx, taskID)
	if err != nil {
		t.Fatal(err)
	}
	if len(pending) != 0 {
		t.Fatalf("stale proposal remained actionable: %#v", pending)
	}

	decisions, err := f.repo.ListDecisions(ctx, taskID)
	if err != nil {
		t.Fatal(err)
	}
	if len(decisions) != 0 {
		t.Fatalf("stale proposal created a human decision receipt: %#v", decisions)
	}
}

func TestConcurrentIdenticalDecisionsCommitOnce(
	t *testing.T,
) {
	f := newFixture(t)
	ctx := context.Background()
	proposal := initialProposal(t, f)
	if err := f.repo.SaveProposal(ctx, taskID, proposal); err != nil {
		t.Fatal(err)
	}

	command := decisionCommand(proposal, cognitive.ApproveProposal)
	const callers = 2

	results := make(chan cognitive.DecisionResult, callers)
	errorsFound := make(chan error, callers)
	var wait sync.WaitGroup
	wait.Add(callers)

	for range callers {
		go func() {
			defer wait.Done()
			result, err := f.repo.DecideProposal(
				ctx,
				taskID,
				proposal.Digest(),
				command,
			)
			if err != nil {
				errorsFound <- err
				return
			}
			results <- result
		}()
	}

	wait.Wait()
	close(results)
	close(errorsFound)

	for err := range errorsFound {
		t.Fatal(err)
	}

	var firstCommits int
	var retries int
	for result := range results {
		if result.AlreadyDecided {
			retries++
		} else {
			firstCommits++
		}
	}
	if firstCommits != 1 || retries != 1 {
		t.Fatalf("unexpected concurrent results: first=%d retries=%d", firstCommits, retries)
	}

	_, entries, err := f.repo.Load(ctx, taskID)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 {
		t.Fatalf("concurrent decision appended %d history records, want 1", len(entries))
	}

	decisions, err := f.repo.ListDecisions(ctx, taskID)
	if err != nil {
		t.Fatal(err)
	}
	if len(decisions) != 1 {
		t.Fatalf("concurrent decision wrote %d receipts, want 1", len(decisions))
	}
}

func TestProposalRepositoryCancelledContext(
	t *testing.T,
) {
	f := newFixture(t)
	proposal := initialProposal(t, f)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if err := f.repo.SaveProposal(ctx, taskID, proposal); !errors.Is(
		err,
		context.Canceled,
	) {
		t.Fatalf("cancelled save returned %v", err)
	}

	if _, err := f.repo.ListPendingProposals(ctx, taskID); !errors.Is(
		err,
		context.Canceled,
	) {
		t.Fatalf("cancelled list returned %v", err)
	}

	if _, err := f.repo.DecideProposal(
		ctx,
		taskID,
		proposal.Digest(),
		cognitive.DecisionCommand{
			ExpectedDigest: proposal.Digest(),
			Action:         cognitive.ApproveProposal,
			Actor:          "local-user",
			Reason:         "cancelled",
			At:             at.Add(time.Second),
		},
	); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled decision returned %v", err)
	}
}

func TestApprovalReceiptFailureRollsBackHistoryAndProposalState(
	t *testing.T,
) {
	f := newFixture(t)
	ctx := context.Background()
	proposal := initialProposal(t, f)
	if err := f.repo.SaveProposal(ctx, taskID, proposal); err != nil {
		t.Fatal(err)
	}

	f.exec(
		t,
		`
		CREATE TRIGGER test_reject_cognitive_receipt
		BEFORE INSERT ON cognitive_proposal_decisions
		BEGIN
			SELECT RAISE(ABORT, 'injected receipt failure');
		END;
		`,
	)

	command := decisionCommand(proposal, cognitive.ApproveProposal)
	if _, err := f.repo.DecideProposal(
		ctx,
		taskID,
		proposal.Digest(),
		command,
	); err == nil {
		t.Fatal("injected receipt failure unexpectedly committed")
	}

	var historyCount int
	if err := f.db.Reader().QueryRowContext(
		ctx,
		`SELECT COUNT(*) FROM cognitive_history_entries WHERE task_id = ?`,
		taskID.Bytes(),
	).Scan(&historyCount); err != nil {
		t.Fatal(err)
	}
	if historyCount != 0 {
		t.Fatalf("failed decision left %d cognitive history rows", historyCount)
	}

	pending, err := f.repo.ListPendingProposals(ctx, taskID)
	if err != nil {
		t.Fatal(err)
	}
	if len(pending) != 1 || pending[0].Stale {
		t.Fatalf("failed decision changed pending proposal state: %#v", pending)
	}

	f.exec(t, `DROP TRIGGER test_reject_cognitive_receipt`)

	if _, err := f.repo.DecideProposal(
		ctx,
		taskID,
		proposal.Digest(),
		command,
	); err != nil {
		t.Fatalf("retry after transaction rollback failed: %v", err)
	}

	_, entries, err := f.repo.Load(ctx, taskID)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 {
		t.Fatalf("successful retry produced %d history entries, want 1", len(entries))
	}
}
