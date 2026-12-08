package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	sqlite3 "github.com/0xCarbon/go-sqlite3"
	"github.com/ashklucy5/finishline/backend/internal/features/projects/domain"
	"github.com/ashklucy5/finishline/backend/internal/features/projects/ports"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

const maxMilestonePageSize = 200

type MilestoneRepository struct {
	db *sql.DB
}

func NewMilestoneRepository(db *sql.DB) (*MilestoneRepository, error) {
	if db == nil {
		return nil, errors.New("milestone database connection is required")
	}

	return &MilestoneRepository{db: db}, nil
}

const milestoneColumns = `
	id,
	project_id,
	title,
	description,
	target_at_ms,
	sequence,
	status,
	created_at_ms,
	updated_at_ms,
	revision,
	deleted_at_ms
`

func (r *MilestoneRepository) Create(
	ctx context.Context,
	milestone *domain.Milestone,
) error {
	if err := validateMilestoneContext(ctx); err != nil {
		return err
	}
	if milestone == nil {
		return errors.New("milestone cannot be nil")
	}

	snapshot := milestone.Snapshot()

	const query = `
		INSERT INTO milestones (
			id,
			project_id,
			title,
			description,
			target_at_ms,
			sequence,
			status,
			created_at_ms,
			updated_at_ms,
			revision,
			deleted_at_ms
		)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?);
	`

	_, err := r.db.ExecContext(
		ctx,
		query,
		snapshot.ID.Bytes(),
		snapshot.ProjectID.Bytes(),
		snapshot.Title,
		snapshot.Description,
		encodeTimestamp(snapshot.TargetAt),
		snapshot.Sequence,
		string(snapshot.Status),
		snapshot.CreatedAt.UnixMilli(),
		snapshot.UpdatedAt.UnixMilli(),
		snapshot.Revision,
		encodeTimestamp(snapshot.DeletedAt),
	)
	if err != nil {
		if isSQLiteUniqueConstraint(err) {
			return fmt.Errorf(
				"%w: project %s, sequence %d",
				ports.ErrMilestoneSequenceConflict,
				snapshot.ProjectID.String(),
				snapshot.Sequence,
			)
		}

		return fmt.Errorf(
			"insert milestone %s: %w",
			snapshot.ID.String(),
			err,
		)
	}

	return nil
}

// FindByID includes archived milestones.
func (r *MilestoneRepository) FindByID(
	ctx context.Context,
	milestoneID id.UUID,
) (*domain.Milestone, error) {
	if err := validateMilestoneContext(ctx); err != nil {
		return nil, err
	}
	if milestoneID.IsZero() {
		return nil, domain.ErrInvalidMilestoneID
	}

	query := `
		SELECT ` + milestoneColumns + `
		FROM milestones
		WHERE id = ?;
	`

	milestone, err := scanMilestone(
		r.db.QueryRowContext(ctx, query, milestoneID.Bytes()),
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ports.ErrMilestoneNotFound
	}
	if err != nil {
		return nil, fmt.Errorf(
			"read milestone %s: %w",
			milestoneID.String(),
			err,
		)
	}

	return milestone, nil
}

func (r *MilestoneRepository) ListByProjectID(
	ctx context.Context,
	projectID id.UUID,
	options ports.ProjectChildListOptions,
) ([]*domain.Milestone, error) {
	if err := validateMilestoneContext(ctx); err != nil {
		return nil, err
	}
	if projectID.IsZero() {
		return nil, domain.ErrInvalidMilestoneProjectID
	}
	if err := validateProjectChildPagination(options); err != nil {
		return nil, err
	}

	query := `
		SELECT ` + milestoneColumns + `
		FROM milestones
		WHERE project_id = ?
	`

	if !options.IncludeArchived {
		query += " AND deleted_at_ms IS NULL"
	}

	query += `
		ORDER BY sequence ASC, id ASC
		LIMIT ? OFFSET ?;
	`

	rows, err := r.db.QueryContext(
		ctx,
		query,
		projectID.Bytes(),
		options.Limit,
		options.Offset,
	)
	if err != nil {
		return nil, fmt.Errorf("query project milestones: %w", err)
	}
	defer rows.Close()

	result := make([]*domain.Milestone, 0)

	for rows.Next() {
		milestone, err := scanMilestone(rows)
		if err != nil {
			return nil, fmt.Errorf("scan milestone: %w", err)
		}
		result = append(result, milestone)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate milestones: %w", err)
	}

	return result, nil
}

// Save persists a milestone using optimistic revision control.
func (r *MilestoneRepository) Save(
	ctx context.Context,
	milestone *domain.Milestone,
	expectedRevision int64,
) error {
	if err := validateMilestoneContext(ctx); err != nil {
		return err
	}
	if milestone == nil {
		return errors.New("milestone cannot be nil")
	}
	if expectedRevision < 1 {
		return errors.New("expected milestone revision must be positive")
	}

	snapshot := milestone.Snapshot()

	if snapshot.Revision <= expectedRevision {
		return errors.New(
			"updated milestone revision must exceed expected revision",
		)
	}

	const query = `
		UPDATE milestones
		SET
			title = ?,
			description = ?,
			target_at_ms = ?,
			sequence = ?,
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
		snapshot.Title,
		snapshot.Description,
		encodeTimestamp(snapshot.TargetAt),
		snapshot.Sequence,
		string(snapshot.Status),
		snapshot.UpdatedAt.UnixMilli(),
		snapshot.Revision,
		encodeTimestamp(snapshot.DeletedAt),
		snapshot.ID.Bytes(),
		expectedRevision,
	)
	if err != nil {
		if isSQLiteUniqueConstraint(err) {
			return fmt.Errorf(
				"%w: project %s, sequence %d",
				ports.ErrMilestoneSequenceConflict,
				snapshot.ProjectID.String(),
				snapshot.Sequence,
			)
		}

		return fmt.Errorf(
			"update milestone %s: %w",
			snapshot.ID.String(),
			err,
		)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("read milestone update result: %w", err)
	}

	if affected == 0 {
		return r.resolveMilestoneUpdateConflict(ctx, snapshot.ID)
	}

	return nil
}

func (r *MilestoneRepository) resolveMilestoneUpdateConflict(
	ctx context.Context,
	milestoneID id.UUID,
) error {
	var exists int

	err := r.db.QueryRowContext(
		ctx,
		`SELECT 1 FROM milestones WHERE id = ?;`,
		milestoneID.Bytes(),
	).Scan(&exists)

	if errors.Is(err, sql.ErrNoRows) {
		return ports.ErrMilestoneNotFound
	}
	if err != nil {
		return fmt.Errorf("resolve milestone update conflict: %w", err)
	}

	return ports.ErrMilestoneRevisionConflict
}

func scanMilestone(row rowScanner) (*domain.Milestone, error) {
	var (
		rawID        []byte
		rawProjectID []byte
		title        string
		description  string
		targetAt     sql.NullInt64
		sequence     int64
		status       string
		createdAt    int64
		updatedAt    int64
		revision     int64
		deletedAt    sql.NullInt64
	)

	err := row.Scan(
		&rawID,
		&rawProjectID,
		&title,
		&description,
		&targetAt,
		&sequence,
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
		return nil, errors.New("invalid milestone UUID binary length")
	}
	if len(rawProjectID) != 16 {
		return nil, errors.New("invalid milestone project UUID binary length")
	}
	if int64(int(sequence)) != sequence {
		return nil, errors.New("milestone sequence exceeds platform integer range")
	}

	var milestoneID id.UUID
	copy(milestoneID[:], rawID)

	var projectID id.UUID
	copy(projectID[:], rawProjectID)

	snapshot := domain.MilestoneSnapshot{
		ID:          milestoneID,
		ProjectID:   projectID,
		Title:       title,
		Description: description,
		Sequence:    int(sequence),
		Status:      domain.MilestoneStatus(status),
		CreatedAt:   time.UnixMilli(createdAt).UTC(),
		UpdatedAt:   time.UnixMilli(updatedAt).UTC(),
		Revision:    revision,
	}

	if targetAt.Valid {
		value := time.UnixMilli(targetAt.Int64).UTC()
		snapshot.TargetAt = &value
	}

	if deletedAt.Valid {
		value := time.UnixMilli(deletedAt.Int64).UTC()
		snapshot.DeletedAt = &value
	}

	return domain.ReconstituteMilestone(snapshot)
}

func validateMilestoneContext(ctx context.Context) error {
	if ctx == nil {
		return errors.New("milestone context cannot be nil")
	}
	return ctx.Err()
}

func validateProjectChildPagination(
	options ports.ProjectChildListOptions,
) error {
	if options.Limit < 1 || options.Limit > maxMilestonePageSize {
		return fmt.Errorf(
			"project child list limit must be between 1 and %d",
			maxMilestonePageSize,
		)
	}
	if options.Offset < 0 {
		return errors.New("project child list offset cannot be negative")
	}
	return nil
}

func isSQLiteUniqueConstraint(err error) bool {
	var sqliteError sqlite3.Error
	return errors.As(err, &sqliteError) &&
		sqliteError.ExtendedCode == sqlite3.ErrConstraintUnique
}

var _ ports.MilestoneRepository = (*MilestoneRepository)(nil)
