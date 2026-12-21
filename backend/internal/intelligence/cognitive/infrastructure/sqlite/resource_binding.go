package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/ashklucy5/finishline/backend/internal/intelligence/cognitive"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/objective"
)

// observeResource reads canonical metadata inside the
// caller's existing transaction.
//
// Missing or ineligible resources produce a zero stamp.
// Actual database errors remain errors.
func observeResource(
	ctx context.Context,
	tx *sql.Tx,
	b cognitive.ResourceBinding,
) (cognitive.ResourceStamp, error) {
	ref := b.Resource.Reference

	observed := cognitive.ResourceStamp{
		Reference: ref,
	}

	var err error

	switch ref.Kind {
	case cognitive.TaskReference:
		err = tx.QueryRowContext(
			ctx,
			`
			SELECT revision, title, status, updated_at_ms
			FROM tasks
			WHERE id = ?
			  AND deleted_at_ms IS NULL
			  AND task_type = 'task'
			  AND status IN (
			      'ready',
			      'in_progress',
			      'on_hold',
			      'completed'
			  )
			`,
			ref.ID.Bytes(),
		).Scan(
			&observed.Revision,
			&observed.Title,
			&observed.TaskStatus,
			&observed.UpdatedAtMS,
		)

	case cognitive.NoteReference:
		err = tx.QueryRowContext(
			ctx,
			`
			SELECT revision, title, updated_at_ms
			FROM notes
			WHERE id = ?
			  AND archived_at_ms IS NULL
			`,
			ref.ID.Bytes(),
		).Scan(
			&observed.Revision,
			&observed.Title,
			&observed.UpdatedAtMS,
		)

	default:
		return cognitive.ResourceStamp{}, cognitive.ErrInvalidProposal
	}

	if errors.Is(err, sql.ErrNoRows) {
		return cognitive.ResourceStamp{}, nil
	}

	if err != nil {
		return cognitive.ResourceStamp{}, fmt.Errorf(
			"observe canonical resource: %w",
			err,
		)
	}

	return observed, nil
}

func validateProposalTx(
	ctx context.Context,
	tx *sql.Tx,
	root objective.JournalState,
	h cognitive.History,
	p cognitive.Proposal,
) error {
	d, err := p.Document()
	if err != nil {
		return err
	}

	if d.Kind != cognitive.BindingProposal {
		return cognitive.ValidateProposal(root, h, p)
	}

	if d.Binding == nil {
		return cognitive.ErrInvalidProposal
	}

	observed, err := observeResource(ctx, tx, *d.Binding)
	if err != nil {
		return err
	}

	return cognitive.ValidateResourceProposal(
		root, h, p, observed,
	)
}

func resolveProposalTx(
	ctx context.Context,
	tx *sql.Tx,
	root objective.JournalState,
	h cognitive.History,
	p cognitive.Proposal,
	cmd cognitive.DecisionCommand,
) (cognitive.Resolution, error) {
	d, err := p.Document()
	if err != nil {
		return cognitive.Resolution{}, err
	}

	if d.Kind != cognitive.BindingProposal {
		return cognitive.ResolveProposal(root, h, p, cmd)
	}

	if d.Binding == nil {
		return cognitive.Resolution{}, cognitive.ErrInvalidProposal
	}

	observed, err := observeResource(ctx, tx, *d.Binding)
	if err != nil {
		return cognitive.Resolution{}, err
	}

	return cognitive.ResolveResourceProposal(
		root, h, p, cmd, observed,
	)
}
