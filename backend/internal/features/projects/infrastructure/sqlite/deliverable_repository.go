package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/features/projects/domain"
	"github.com/ashklucy5/finishline/backend/internal/features/projects/ports"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type DeliverableRepository struct {
	db *sql.DB
}

func NewDeliverableRepository(db *sql.DB) (*DeliverableRepository, error) {
	if db == nil {
		return nil, errors.New("deliverable database connection is required")
	}

	return &DeliverableRepository{db: db}, nil
}

const deliverableColumns = `
	id,
	project_id,
	milestone_id,
	title,
	acceptance_criteria,
	status,
	created_at_ms,
	updated_at_ms,
	revision,
	deleted_at_ms
`

func (r *DeliverableRepository) Create(
	ctx context.Context,
	deliverable *domain.Deliverable,
) error {
	if err := validateDeliverableContext(ctx); err != nil {
		return err
	}
	if deliverable == nil {
		return errors.New("deliverable cannot be nil")
	}

	snapshot := deliverable.Snapshot()

	if snapshot.MilestoneID != nil {
		if err := r.validateMilestoneProject(
			ctx,
			*snapshot.MilestoneID,
			snapshot.ProjectID,
		); err != nil {
			return err
		}
	}

	const query = `
		INSERT INTO deliverables (
			id,
			project_id,
			milestone_id,
			title,
			acceptance_criteria,
			status,
			created_at_ms,
			updated_at_ms,
			revision,
			deleted_at_ms
		)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?);
	`

	_, err := r.db.ExecContext(
		ctx,
		query,
		snapshot.ID.Bytes(),
		snapshot.ProjectID.Bytes(),
		encodeOptionalUUID(snapshot.MilestoneID),
		snapshot.Title,
		snapshot.AcceptanceCriteria,
		string(snapshot.Status),
		snapshot.CreatedAt.UnixMilli(),
		snapshot.UpdatedAt.UnixMilli(),
		snapshot.Revision,
		encodeTimestamp(snapshot.DeletedAt),
	)
	if err != nil {
		return fmt.Errorf(
			"insert deliverable %s: %w",
			snapshot.ID.String(),
			err,
		)
	}

	return nil
}

// FindByID includes archived deliverables.
func (r *DeliverableRepository) FindByID(
	ctx context.Context,
	deliverableID id.UUID,
) (*domain.Deliverable, error) {
	if err := validateDeliverableContext(ctx); err != nil {
		return nil, err
	}
	if deliverableID.IsZero() {
		return nil, domain.ErrInvalidDeliverableID
	}

	query := `
		SELECT ` + deliverableColumns + `
		FROM deliverables
		WHERE id = ?;
	`

	deliverable, err := scanDeliverable(
		r.db.QueryRowContext(ctx, query, deliverableID.Bytes()),
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ports.ErrDeliverableNotFound
	}
	if err != nil {
		return nil, fmt.Errorf(
			"read deliverable %s: %w",
			deliverableID.String(),
			err,
		)
	}

	return deliverable, nil
}

func (r *DeliverableRepository) ListByProjectID(
	ctx context.Context,
	projectID id.UUID,
	options ports.ProjectChildListOptions,
) ([]*domain.Deliverable, error) {
	if err := validateDeliverableContext(ctx); err != nil {
		return nil, err
	}
	if projectID.IsZero() {
		return nil, domain.ErrInvalidDeliverableProjectID
	}
	if err := validateProjectChildPagination(options); err != nil {
		return nil, err
	}

	query := `
		SELECT ` + deliverableColumns + `
		FROM deliverables
		WHERE project_id = ?
	`

	if !options.IncludeArchived {
		query += " AND deleted_at_ms IS NULL"
	}

	query += `
		ORDER BY created_at_ms ASC, id ASC
		LIMIT ? OFFSET ?;
	`

	return r.list(
		ctx,
		query,
		projectID.Bytes(),
		options,
	)
}

func (r *DeliverableRepository) ListByMilestoneID(
	ctx context.Context,
	milestoneID id.UUID,
	options ports.ProjectChildListOptions,
) ([]*domain.Deliverable, error) {
	if err := validateDeliverableContext(ctx); err != nil {
		return nil, err
	}
	if milestoneID.IsZero() {
		return nil, domain.ErrInvalidDeliverableMilestoneID
	}
	if err := validateProjectChildPagination(options); err != nil {
		return nil, err
	}

	query := `
		SELECT ` + deliverableColumns + `
		FROM deliverables
		WHERE milestone_id = ?
	`

	if !options.IncludeArchived {
		query += " AND deleted_at_ms IS NULL"
	}

	query += `
		ORDER BY created_at_ms ASC, id ASC
		LIMIT ? OFFSET ?;
	`

	return r.list(
		ctx,
		query,
		milestoneID.Bytes(),
		options,
	)
}

// Save persists a deliverable using optimistic revision control.
func (r *DeliverableRepository) Save(
	ctx context.Context,
	deliverable *domain.Deliverable,
	expectedRevision int64,
) error {
	if err := validateDeliverableContext(ctx); err != nil {
		return err
	}
	if deliverable == nil {
		return errors.New("deliverable cannot be nil")
	}
	if expectedRevision < 1 {
		return errors.New("expected deliverable revision must be positive")
	}

	snapshot := deliverable.Snapshot()

	if snapshot.Revision <= expectedRevision {
		return errors.New(
			"updated deliverable revision must exceed expected revision",
		)
	}

	if snapshot.MilestoneID != nil {
		if err := r.validateMilestoneProject(
			ctx,
			*snapshot.MilestoneID,
			snapshot.ProjectID,
		); err != nil {
			return err
		}
	}

	const query = `
		UPDATE deliverables
		SET
			milestone_id = ?,
			title = ?,
			acceptance_criteria = ?,
			status = ?,
			updated_at_ms = ?,
			revision = ?,
			deleted_at_ms = ?
		WHERE id = ?
		  AND revision = ?;
	`

	result, err := r.db.ExecContext(
		ctx,
		query,
		encodeOptionalUUID(snapshot.MilestoneID),
		snapshot.Title,
		snapshot.AcceptanceCriteria,
		string(snapshot.Status),
		snapshot.UpdatedAt.UnixMilli(),
		snapshot.Revision,
		encodeTimestamp(snapshot.DeletedAt),
		snapshot.ID.Bytes(),
		expectedRevision,
	)
	if err != nil {
		return fmt.Errorf(
			"update deliverable %s: %w",
			snapshot.ID.String(),
			err,
		)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("read deliverable update result: %w", err)
	}

	if affected == 0 {
		return r.resolveDeliverableUpdateConflict(ctx, snapshot.ID)
	}

	return nil
}

func (r *DeliverableRepository) list(
	ctx context.Context,
	query string,
	parentID []byte,
	options ports.ProjectChildListOptions,
) ([]*domain.Deliverable, error) {
	rows, err := r.db.QueryContext(
		ctx,
		query,
		parentID,
		options.Limit,
		options.Offset,
	)
	if err != nil {
		return nil, fmt.Errorf("query deliverables: %w", err)
	}
	defer rows.Close()

	result := make([]*domain.Deliverable, 0)

	for rows.Next() {
		deliverable, err := scanDeliverable(rows)
		if err != nil {
			return nil, fmt.Errorf("scan deliverable: %w", err)
		}
		result = append(result, deliverable)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate deliverables: %w", err)
	}

	return result, nil
}

func (r *DeliverableRepository) validateMilestoneProject(
	ctx context.Context,
	milestoneID id.UUID,
	projectID id.UUID,
) error {
	if milestoneID.IsZero() {
		return domain.ErrInvalidDeliverableMilestoneID
	}
	if projectID.IsZero() {
		return domain.ErrInvalidDeliverableProjectID
	}

	var rawProjectID []byte

	err := r.db.QueryRowContext(
		ctx,
		`SELECT project_id FROM milestones WHERE id = ?;`,
		milestoneID.Bytes(),
	).Scan(&rawProjectID)

	if errors.Is(err, sql.ErrNoRows) {
		return ports.ErrMilestoneNotFound
	}
	if err != nil {
		return fmt.Errorf("validate deliverable milestone: %w", err)
	}
	if len(rawProjectID) != 16 {
		return errors.New("invalid milestone project UUID binary length")
	}

	var actualProjectID id.UUID
	copy(actualProjectID[:], rawProjectID)

	if actualProjectID != projectID {
		return ports.ErrDeliverableMilestoneProjectMismatch
	}

	return nil
}

func (r *DeliverableRepository) resolveDeliverableUpdateConflict(
	ctx context.Context,
	deliverableID id.UUID,
) error {
	var exists int

	err := r.db.QueryRowContext(
		ctx,
		`SELECT 1 FROM deliverables WHERE id = ?;`,
		deliverableID.Bytes(),
	).Scan(&exists)

	if errors.Is(err, sql.ErrNoRows) {
		return ports.ErrDeliverableNotFound
	}
	if err != nil {
		return fmt.Errorf("resolve deliverable update conflict: %w", err)
	}

	return ports.ErrDeliverableRevisionConflict
}

func scanDeliverable(row rowScanner) (*domain.Deliverable, error) {
	var (
		rawID              []byte
		rawProjectID       []byte
		rawMilestoneID     []byte
		title              string
		acceptanceCriteria string
		status             string
		createdAt          int64
		updatedAt          int64
		revision           int64
		deletedAt          sql.NullInt64
	)

	err := row.Scan(
		&rawID,
		&rawProjectID,
		&rawMilestoneID,
		&title,
		&acceptanceCriteria,
		&status,
		&createdAt,
		&updatedAt,
		&revision,
		&deletedAt,
	)
	if err != nil {
		return nil, err
	}

	if len(rawID) != 16 {
		return nil, errors.New("invalid deliverable UUID binary length")
	}
	if len(rawProjectID) != 16 {
		return nil, errors.New("invalid deliverable project UUID binary length")
	}

	var deliverableID id.UUID
	copy(deliverableID[:], rawID)

	var projectID id.UUID
	copy(projectID[:], rawProjectID)

	var milestoneID *id.UUID
	if rawMilestoneID != nil {
		if len(rawMilestoneID) != 16 {
			return nil, errors.New("invalid deliverable milestone UUID binary length")
		}

		value := new(id.UUID)
		copy(value[:], rawMilestoneID)
		milestoneID = value
	}

	snapshot := domain.DeliverableSnapshot{
		ID:                 deliverableID,
		ProjectID:          projectID,
		MilestoneID:        milestoneID,
		Title:              title,
		AcceptanceCriteria: acceptanceCriteria,
		Status:             domain.DeliverableStatus(status),
		CreatedAt:          time.UnixMilli(createdAt).UTC(),
		UpdatedAt:          time.UnixMilli(updatedAt).UTC(),
		Revision:           revision,
	}

	if deletedAt.Valid {
		value := time.UnixMilli(deletedAt.Int64).UTC()
		snapshot.DeletedAt = &value
	}

	return domain.ReconstituteDeliverable(snapshot)
}

func validateDeliverableContext(ctx context.Context) error {
	if ctx == nil {
		return errors.New("deliverable context cannot be nil")
	}
	return ctx.Err()
}

func encodeOptionalUUID(value *id.UUID) any {
	if value == nil {
		return nil
	}
	return value.Bytes()
}

var _ ports.DeliverableRepository = (*DeliverableRepository)(nil)
