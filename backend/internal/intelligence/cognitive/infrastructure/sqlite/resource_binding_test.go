package sqlite

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/intelligence/cognitive"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

func bindingFixture(
	t *testing.T,
) (*fixture, cognitive.Proposal, id.UUID) {
	t.Helper()

	f := newFixture(t)
	f.initialize(t)

	resourceID := id.UUID{50}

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
		resourceID.Bytes(),
		"Existing resume",
		at.UnixMilli(),
		at.UnixMilli(),
	)

	p, err := cognitive.ProposeResourceBinding(
		f.root,
		f.history,
		cognitive.ResourceBinding{
			NodeID: nodeID,
			Resource: cognitive.ResourceStamp{
				Reference: cognitive.Reference{
					Kind: cognitive.TaskReference,
					ID:   resourceID,
				},
				Revision:    1,
				Title:       "Existing resume",
				TaskStatus:  "ready",
				UpdatedAtMS: at.UnixMilli(),
			},
		},
		"Reuse my resume",
		at,
	)
	if err != nil {
		t.Fatal(err)
	}

	return f, p, resourceID
}

func TestResourceBindingApprovalAndRestart(t *testing.T) {
	f, p, resourceID := bindingFixture(t)
	ctx := context.Background()

	if err := f.repo.SaveProposal(
		ctx, taskID, p,
	); err != nil {
		t.Fatal(err)
	}

	f.reopen(t)

	pending, err := f.repo.ListPendingProposals(
		ctx, taskID,
	)

	if err != nil ||
		len(pending) != 1 ||
		pending[0].Stale {
		t.Fatal(pending, err)
	}

	cmd := decisionCommand(
		p, cognitive.ApproveProposal,
	)

	result, err := f.repo.DecideProposal(
		ctx, taskID, p.Digest(), cmd,
	)

	if err != nil ||
		result.Receipt.HistorySequence != 2 ||
		result.AlreadyDecided {
		t.Fatal(result, err)
	}

	f.reopen(t)
	f.restore(t)

	n, err := f.history.Current(f.root)
	if err != nil {
		t.Fatal(err)
	}

	node, ok := n.Node(nodeID)

	if !ok ||
		node.Reference.ID != resourceID ||
		node.Reference.Kind != cognitive.TaskReference {
		t.Fatal(node)
	}

	var revision int64
	var title string
	var status string

	err = f.db.Reader().QueryRowContext(
		ctx,
		`
		SELECT revision, title, status
		FROM tasks
		WHERE id = ?
		`,
		resourceID.Bytes(),
	).Scan(
		&revision,
		&title,
		&status,
	)

	if err != nil ||
		revision != 1 ||
		title != "Existing resume" ||
		status != "ready" {
		t.Fatal(revision, title, status, err)
	}

	// A later canonical change must not undo an
	// already committed decision receipt.
	f.exec(
		t,
		`
		UPDATE tasks
		SET title = ?,
		    revision = revision + 1,
		    updated_at_ms = ?
		WHERE id = ?
		`,
		"Updated resume",
		at.Add(time.Second).UnixMilli(),
		resourceID.Bytes(),
	)

	result, err = f.repo.DecideProposal(
		ctx, taskID, p.Digest(), cmd,
	)

	if err != nil || !result.AlreadyDecided {
		t.Fatal(result, err)
	}
}

func TestResourceBindingStaleAtSaveAndDecision(t *testing.T) {
	for _, when := range []string{
		"save",
		"decision",
	} {
		t.Run(when, func(t *testing.T) {
			f, p, resourceID := bindingFixture(t)
			ctx := context.Background()

			if when == "decision" {
				if err := f.repo.SaveProposal(
					ctx, taskID, p,
				); err != nil {
					t.Fatal(err)
				}
			}

			f.exec(
				t,
				`
				UPDATE tasks
				SET deleted_at_ms = ?,
				    updated_at_ms = ?,
				    revision = revision + 1
				WHERE id = ?
				`,
				at.Add(time.Second).UnixMilli(),
				at.Add(time.Second).UnixMilli(),
				resourceID.Bytes(),
			)

			if when == "save" {
				if err := f.repo.SaveProposal(
					ctx, taskID, p,
				); !errors.Is(
					err,
					cognitive.ErrStaleResource,
				) {
					t.Fatal(err)
				}

				return
			}

			pending, err := f.repo.ListPendingProposals(
				ctx, taskID,
			)

			if err != nil ||
				len(pending) != 1 ||
				!pending[0].Stale {
				t.Fatal(pending, err)
			}

			if _, err = f.repo.DecideProposal(
				ctx,
				taskID,
				p.Digest(),
				decisionCommand(
					p, cognitive.ApproveProposal,
				),
			); !errors.Is(
				err,
				cognitive.ErrStaleProposal,
			) {
				t.Fatal(err)
			}

			_, entries := f.load(t)

			if len(entries) != 1 {
				t.Fatal("stale resource changed network")
			}

			if _, err = f.repo.LoadDecision(
				ctx, taskID, p.Digest(),
			); !errors.Is(
				err,
				cognitive.ErrDecisionNotFound,
			) {
				t.Fatal(err)
			}
		})
	}
}

func TestNoteBindingRevalidatesRevision(t *testing.T) {
	f := newFixture(t)
	f.initialize(t)

	ctx := context.Background()

	resourceNode := id.UUID{51}
	noteID := id.UUID{52}

	n, err := f.history.Current(f.root)
	if err != nil {
		t.Fatal(err)
	}

	snap := n.Snapshot()

	snap.Nodes = append(
		snap.Nodes,
		cognitive.Node{
			ID:    resourceNode,
			Kind:  cognitive.Resource,
			Title: "Resume template",
		},
	)

	snap.Links = append(
		snap.Links,
		cognitive.Link{
			From:     resourceNode,
			To:       nodeID,
			Relation: cognitive.Supports,
		},
	)

	f.append(
		t,
		cognitive.HistoryChange{
			Kind:    cognitive.RecordNetwork,
			At:      at,
			Network: &snap,
		},
	)

	f.exec(
		t,
		`
		INSERT INTO notes (
			id,
			owner_type,
			task_id,
			title,
			body,
			created_at_ms,
			updated_at_ms
		)
		VALUES (?, 'task', ?, ?, ?, ?, ?)
		`,
		noteID.Bytes(),
		taskID.Bytes(),
		"Existing template",
		"My notes",
		at.UnixMilli(),
		at.UnixMilli(),
	)

	b := cognitive.ResourceBinding{
		NodeID: resourceNode,
		Resource: cognitive.ResourceStamp{
			Reference: cognitive.Reference{
				Kind: cognitive.NoteReference,
				ID:   noteID,
			},
			Revision:    1,
			Title:       "Existing template",
			UpdatedAtMS: at.UnixMilli(),
		},
	}

	p, err := cognitive.ProposeResourceBinding(
		f.root,
		f.history,
		b,
		"Reuse note",
		at,
	)
	if err != nil {
		t.Fatal(err)
	}

	if err = f.repo.SaveProposal(
		ctx, taskID, p,
	); err != nil {
		t.Fatal(err)
	}

	// The title is unchanged, but the body and revision
	// have changed. Approval must still be rejected.
	f.exec(
		t,
		`
		UPDATE notes
		SET body = ?,
		    revision = revision + 1,
		    updated_at_ms = ?
		WHERE id = ?
		`,
		"New content",
		at.Add(time.Second).UnixMilli(),
		noteID.Bytes(),
	)

	if _, err = f.repo.DecideProposal(
		ctx,
		taskID,
		p.Digest(),
		decisionCommand(p, cognitive.ApproveProposal),
	); !errors.Is(
		err,
		cognitive.ErrStaleProposal,
	) {
		t.Fatal(err)
	}

	b.Resource.Revision = 2
	b.Resource.UpdatedAtMS = at.Add(time.Second).UnixMilli()

	fresh, err := cognitive.ProposeResourceBinding(
		f.root,
		f.history,
		b,
		"Review revised note",
		at.Add(time.Second),
	)
	if err != nil {
		t.Fatal(err)
	}

	if err = f.repo.SaveProposal(
		ctx, taskID, fresh,
	); err != nil {
		t.Fatal(err)
	}

	result, err := f.repo.DecideProposal(
		ctx,
		taskID,
		fresh.Digest(),
		decisionCommand(fresh, cognitive.ApproveProposal),
	)

	if err != nil ||
		result.Receipt.HistorySequence != 3 {
		t.Fatal(result, err)
	}

	f.restore(t)

	n, err = f.history.Current(f.root)
	if err != nil {
		t.Fatal(err)
	}

	node, ok := n.Node(resourceNode)

	if !ok || node.Reference != b.Resource.Reference {
		t.Fatal(node)
	}
}
