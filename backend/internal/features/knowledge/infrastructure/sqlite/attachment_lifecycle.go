package sqlite

import (
	"context"
	"errors"
	"fmt"

	"github.com/ashklucy5/finishline/backend/internal/features/knowledge/domain"
	"github.com/ashklucy5/finishline/backend/internal/features/knowledge/ports"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

func (r *Repository) SaveAttachment(
	ctx context.Context,
	attachment *domain.Attachment,
	expectedRevision int64,
) error {
	if err := validateContextAndAttachment(ctx, attachment); err != nil {
		return err
	}

	if expectedRevision < 1 {
		return domain.ErrInvalidRevision
	}

	snapshot := attachment.Snapshot()

	if snapshot.Revision != expectedRevision+1 {
		return errors.New(
			"attachment revision must advance by exactly one",
		)
	}

	result, err := r.writer.ExecContext(ctx, `
		UPDATE attachment_metadata
		SET lifecycle_state = ?, revision = ?
		WHERE id = ? AND revision = ?;
	`,
		string(snapshot.LifecycleState),
		snapshot.Revision,
		snapshot.ID.Bytes(),
		expectedRevision,
	)
	if err != nil {
		return fmt.Errorf(
			"update attachment lifecycle %s: %w",
			snapshot.ID.String(),
			err,
		)
	}

	return r.resolveRowsAffected(
		ctx,
		result,
		snapshot.ID,
		"attachment_metadata",
		ports.ErrAttachmentNotFound,
	)
}

func (r *Repository) DeleteAttachment(
	ctx context.Context,
	attachmentID id.UUID,
	expectedRevision int64,
) error {
	if err := validateContext(ctx); err != nil {
		return err
	}

	if attachmentID.IsZero() {
		return domain.ErrInvalidAttachmentID
	}

	if expectedRevision < 1 {
		return domain.ErrInvalidRevision
	}

	result, err := r.writer.ExecContext(ctx, `
		DELETE FROM attachment_metadata
		WHERE id = ?
		  AND lifecycle_state = ?
		  AND revision = ?;
	`,
		attachmentID.Bytes(),
		string(domain.AttachmentStateDeleting),
		expectedRevision,
	)
	if err != nil {
		return fmt.Errorf(
			"delete attachment metadata %s: %w",
			attachmentID.String(),
			err,
		)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf(
			"inspect attachment metadata deletion: %w",
			err,
		)
	}

	if affected == 1 {
		return nil
	}

	current, err := r.FindAttachment(ctx, attachmentID)
	if err != nil {
		return err
	}

	if !current.IsDeleting() {
		return domain.ErrInvalidAttachmentState
	}

	return ports.ErrRevisionConflict
}

func (r *Repository) ListAttachmentsByState(
	ctx context.Context,
	state domain.AttachmentLifecycleState,
	limit int,
	offset int,
) ([]*domain.Attachment, error) {
	if err := validateContext(ctx); err != nil {
		return nil, err
	}

	switch state {
	case domain.AttachmentStateActive,
		domain.AttachmentStateDeleting,
		domain.AttachmentStateMissing:
	default:
		return nil, domain.ErrInvalidAttachmentState
	}

	if limit < 1 || limit > 200 {
		return nil, errors.New(
			"attachment page size must be between 1 and 200",
		)
	}

	if offset < 0 {
		return nil, errors.New(
			"attachment offset cannot be negative",
		)
	}

	rows, err := r.reader.QueryContext(ctx, `
		SELECT `+attachmentColumns+`
		FROM attachment_metadata
		WHERE lifecycle_state = ?
		ORDER BY created_at_ms, id
		LIMIT ? OFFSET ?;
	`,
		string(state),
		limit,
		offset,
	)
	if err != nil {
		return nil, fmt.Errorf(
			"query attachments by lifecycle state: %w",
			err,
		)
	}
	defer rows.Close()

	result := make([]*domain.Attachment, 0)

	for rows.Next() {
		attachment, err := scanAttachment(rows)
		if err != nil {
			return nil, fmt.Errorf(
				"scan attachment lifecycle: %w",
				err,
			)
		}

		result = append(result, attachment)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf(
			"iterate attachment lifecycle records: %w",
			err,
		)
	}

	return result, nil
}

func (r *Repository) ListAttachmentIDs(
	ctx context.Context,
) ([]id.UUID, error) {
	if err := validateContext(ctx); err != nil {
		return nil, err
	}

	rows, err := r.reader.QueryContext(ctx, `
		SELECT id
		FROM attachment_metadata
		ORDER BY id;
	`)
	if err != nil {
		return nil, fmt.Errorf(
			"query attachment metadata IDs: %w",
			err,
		)
	}
	defer rows.Close()

	result := make([]id.UUID, 0)

	for rows.Next() {
		var rawID []byte

		if err := rows.Scan(&rawID); err != nil {
			return nil, fmt.Errorf(
				"scan attachment metadata ID: %w",
				err,
			)
		}

		attachmentID, err := uuidFromBytes(rawID)
		if err != nil {
			return nil, fmt.Errorf(
				"decode attachment metadata ID: %w",
				err,
			)
		}

		result = append(result, attachmentID)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf(
			"iterate attachment metadata IDs: %w",
			err,
		)
	}

	return result, nil
}

var _ ports.AttachmentLifecycleRepository = (*Repository)(nil)
