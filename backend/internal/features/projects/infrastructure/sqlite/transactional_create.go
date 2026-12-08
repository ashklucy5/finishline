package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/ashklucy5/finishline/backend/internal/features/projects/domain"
)

// CreateProjectInTransaction inserts a new Project using the caller's
// transaction. The caller owns commit and rollback.
func CreateProjectInTransaction(
	ctx context.Context,
	tx *sql.Tx,
	project *domain.Project,
) error {
	if ctx == nil {
		return errors.New("project context cannot be nil")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if tx == nil {
		return errors.New("project transaction is required")
	}
	if project == nil {
		return errors.New("project cannot be nil")
	}

	s := project.Snapshot()

	if s.ID.IsZero() ||
		s.Revision != 1 ||
		s.Status != domain.StatusPlanning ||
		s.DeletedAt != nil {
		return errors.New("transactional Project creation requires a new planning Project")
	}

	const query = `
		INSERT INTO projects (
			id, title, description, status, priority,
			start_date, target_date, timezone,
			created_at_ms, updated_at_ms, revision, deleted_at_ms
		)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?);
	`

	_, err := tx.ExecContext(
		ctx,
		query,
		s.ID.Bytes(),
		s.Title,
		s.Description,
		string(s.Status),
		int(s.Priority),
		encodeDate(s.StartDate),
		encodeDate(s.TargetDate),
		s.Timezone,
		s.CreatedAt.UnixMilli(),
		s.UpdatedAt.UnixMilli(),
		s.Revision,
		encodeTimestamp(s.DeletedAt),
	)
	if err != nil {
		return fmt.Errorf("insert approved Project %s: %w", s.ID.String(), err)
	}

	return nil
}

// CreateMilestoneInTransaction inserts a new Milestone using the caller's
// transaction. The parent Project must already exist in that transaction.
func CreateMilestoneInTransaction(
	ctx context.Context,
	tx *sql.Tx,
	milestone *domain.Milestone,
) error {
	if ctx == nil {
		return errors.New("milestone context cannot be nil")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if tx == nil {
		return errors.New("milestone transaction is required")
	}
	if milestone == nil {
		return errors.New("milestone cannot be nil")
	}

	s := milestone.Snapshot()

	if s.ID.IsZero() ||
		s.ProjectID.IsZero() ||
		s.Revision != 1 ||
		s.Status != domain.MilestoneStatusPlanned ||
		s.DeletedAt != nil ||
		s.Sequence < 0 {
		return errors.New("transactional Milestone creation requires a new planned Milestone")
	}

	const query = `
		INSERT INTO milestones (
			id, project_id, title, description, target_at_ms,
			sequence, status, created_at_ms, updated_at_ms,
			revision, deleted_at_ms
		)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?);
	`

	_, err := tx.ExecContext(
		ctx,
		query,
		s.ID.Bytes(),
		s.ProjectID.Bytes(),
		s.Title,
		s.Description,
		encodeTimestamp(s.TargetAt),
		s.Sequence,
		string(s.Status),
		s.CreatedAt.UnixMilli(),
		s.UpdatedAt.UnixMilli(),
		s.Revision,
		encodeTimestamp(s.DeletedAt),
	)
	if err != nil {
		return fmt.Errorf("insert approved Milestone %s: %w", s.ID.String(), err)
	}

	return nil
}
