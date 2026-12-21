package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"

	"github.com/ashklucy5/finishline/backend/internal/features/tasks/domain"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

// SaveManual is used by the user-facing detail-edit command, never by
// recurrence, rescheduling, completion or AI proposal application.
func (r *Repository) SaveManual(ctx context.Context, task *domain.Task, expected int64) error {
	if err := validateTaskRepositoryInput(ctx, task); err != nil {
		return err
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var previous []byte
	err = tx.QueryRowContext(ctx, "SELECT project_id FROM tasks WHERE id=?", task.ID().Bytes()).Scan(&previous)
	if err == sql.ErrNoRows {
		return saveTask(ctx, tx, task, expected)
	}
	if err != nil {
		return err
	}
	if err := saveTask(ctx, tx, task, expected); err != nil {
		return err
	}
	if task.Revision() == expected {
		return tx.Commit()
	}
	current := task.ProjectID()
	projects := map[id.UUID]bool{}
	if len(previous) == 16 {
		var p id.UUID
		copy(p[:], previous)
		projects[p] = true
	}
	if current != nil {
		projects[*current] = true
	}
	if err := recordManualOrigin(ctx, tx, task, projects); err != nil {
		return err
	}
	return tx.Commit()
}

func (r *Repository) CreateManual(ctx context.Context, task *domain.Task) error {
	if err := validateTaskRepositoryInput(ctx, task); err != nil {
		return err
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := CreateInTransaction(ctx, tx, task); err != nil {
		return err
	}
	projects := map[id.UUID]bool{}
	if project := task.ProjectID(); project != nil {
		projects[*project] = true
	}
	if err := recordManualOrigin(ctx, tx, task, projects); err != nil {
		return err
	}
	return tx.Commit()
}

func recordManualOrigin(ctx context.Context, tx *sql.Tx, task *domain.Task, projects map[id.UUID]bool) error {
	for project := range projects {
		var exists int
		if err := tx.QueryRowContext(ctx, `
			SELECT EXISTS(SELECT 1 FROM ai_objective_draft_approvals WHERE project_id=?)`,
			project.Bytes()).Scan(&exists); err != nil {
			return err
		}
		if exists == 0 {
			continue
		}
		s := task.Snapshot()
		payload, err := json.Marshal(map[string]any{"origin": "manual", "task_id": s.ID.String(), "task_revision": s.Revision})
		if err != nil {
			return err
		}
		eventID, err := id.NewUUIDv7At(s.UpdatedAt)
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO domain_events(id,aggregate_type,aggregate_id,event_type,event_version,source_revision,payload_json,occurred_at_ms)
			VALUES(?,'project',?,'objective_manual_task_change',1,?,?,?)`,
			eventID.Bytes(), project.Bytes(), s.Revision, string(payload), s.UpdatedAt.UnixMilli()); err != nil {
			return err
		}
	}
	return nil
}
