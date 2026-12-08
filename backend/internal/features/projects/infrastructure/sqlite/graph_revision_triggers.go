package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

// EnsureGraphRevisionTriggers installs the graph cache invalidation triggers.
//
// These triggers are installed after Atlas migrations by the normal
// application bootstrap. They are intentionally kept outside Atlas-generated
// SQL because the application owns this rebuildable runtime infrastructure.
//
// Every graph-relevant canonical change increments the affected Project's
// graph_revision. Manual graph layout changes do not.
func EnsureGraphRevisionTriggers(
	ctx context.Context,
	writer *sql.DB,
) error {
	if ctx == nil {
		return errors.New("graph revision initialization context is required")
	}
	if writer == nil {
		return errors.New("graph revision writer database is required")
	}

	tx, err := writer.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin graph revision trigger installation: %w", err)
	}
	defer tx.Rollback()

	statements := []string{
		`
		CREATE TRIGGER IF NOT EXISTS trg_graph_revision_projects_update
		AFTER UPDATE OF
			title,
			description,
			status,
			priority,
			start_date,
			target_date,
			timezone,
			deleted_at_ms
		ON projects
		WHEN
			OLD.title IS NOT NEW.title
			OR OLD.description IS NOT NEW.description
			OR OLD.status IS NOT NEW.status
			OR OLD.priority IS NOT NEW.priority
			OR OLD.start_date IS NOT NEW.start_date
			OR OLD.target_date IS NOT NEW.target_date
			OR OLD.timezone IS NOT NEW.timezone
			OR OLD.deleted_at_ms IS NOT NEW.deleted_at_ms
		BEGIN
			UPDATE projects
			SET graph_revision = graph_revision + 1
			WHERE id = NEW.id;
		END;
		`,

		`
		CREATE TRIGGER IF NOT EXISTS trg_graph_revision_milestones_insert
		AFTER INSERT ON milestones
		BEGIN
			UPDATE projects
			SET graph_revision = graph_revision + 1
			WHERE id = NEW.project_id;
		END;
		`,

		`
		CREATE TRIGGER IF NOT EXISTS trg_graph_revision_milestones_update
		AFTER UPDATE OF
			project_id,
			title,
			description,
			target_at_ms,
			sequence,
			status,
			deleted_at_ms
		ON milestones
		WHEN
			OLD.project_id IS NOT NEW.project_id
			OR OLD.title IS NOT NEW.title
			OR OLD.description IS NOT NEW.description
			OR OLD.target_at_ms IS NOT NEW.target_at_ms
			OR OLD.sequence IS NOT NEW.sequence
			OR OLD.status IS NOT NEW.status
			OR OLD.deleted_at_ms IS NOT NEW.deleted_at_ms
		BEGIN
			UPDATE projects
			SET graph_revision = graph_revision + 1
			WHERE id = OLD.project_id;

			UPDATE projects
			SET graph_revision = graph_revision + 1
			WHERE id = NEW.project_id
			  AND NEW.project_id IS NOT OLD.project_id;
		END;
		`,

		`
		CREATE TRIGGER IF NOT EXISTS trg_graph_revision_milestones_delete
		AFTER DELETE ON milestones
		BEGIN
			UPDATE projects
			SET graph_revision = graph_revision + 1
			WHERE id = OLD.project_id;
		END;
		`,

		`
		CREATE TRIGGER IF NOT EXISTS trg_graph_revision_tasks_insert
		AFTER INSERT ON tasks
		WHEN NEW.project_id IS NOT NULL
		BEGIN
			UPDATE projects
			SET graph_revision = graph_revision + 1
			WHERE id = NEW.project_id;
		END;
		`,

		`
		CREATE TRIGGER IF NOT EXISTS trg_graph_revision_tasks_update
		AFTER UPDATE OF
			project_id,
			milestone_id,
			parent_task_id,
			title,
			description,
			task_type,
			status,
			priority,
			estimate_minutes,
			estimate_min_minutes,
			estimate_max_minutes,
			deadline_kind,
			due_at_ms,
			due_date,
			flexible_until_ms,
			deleted_at_ms
		ON tasks
		WHEN
			OLD.project_id IS NOT NEW.project_id
			OR OLD.milestone_id IS NOT NEW.milestone_id
			OR OLD.parent_task_id IS NOT NEW.parent_task_id
			OR OLD.title IS NOT NEW.title
			OR OLD.description IS NOT NEW.description
			OR OLD.task_type IS NOT NEW.task_type
			OR OLD.status IS NOT NEW.status
			OR OLD.priority IS NOT NEW.priority
			OR OLD.estimate_minutes IS NOT NEW.estimate_minutes
			OR OLD.estimate_min_minutes IS NOT NEW.estimate_min_minutes
			OR OLD.estimate_max_minutes IS NOT NEW.estimate_max_minutes
			OR OLD.deadline_kind IS NOT NEW.deadline_kind
			OR OLD.due_at_ms IS NOT NEW.due_at_ms
			OR OLD.due_date IS NOT NEW.due_date
			OR OLD.flexible_until_ms IS NOT NEW.flexible_until_ms
			OR OLD.deleted_at_ms IS NOT NEW.deleted_at_ms
		BEGIN
			UPDATE projects
			SET graph_revision = graph_revision + 1
			WHERE id = OLD.project_id
			  AND OLD.project_id IS NOT NULL;

			UPDATE projects
			SET graph_revision = graph_revision + 1
			WHERE id = NEW.project_id
			  AND NEW.project_id IS NOT NULL
			  AND NEW.project_id IS NOT OLD.project_id;
		END;
		`,

		`
		CREATE TRIGGER IF NOT EXISTS trg_graph_revision_tasks_delete
		AFTER DELETE ON tasks
		WHEN OLD.project_id IS NOT NULL
		BEGIN
			UPDATE projects
			SET graph_revision = graph_revision + 1
			WHERE id = OLD.project_id;
		END;
		`,

		`
		CREATE TRIGGER IF NOT EXISTS trg_graph_revision_dependencies_insert
		AFTER INSERT ON task_dependencies
		BEGIN
			UPDATE projects
			SET graph_revision = graph_revision + 1
			WHERE id IN (
				SELECT DISTINCT project_id
				FROM tasks
				WHERE id IN (
					NEW.predecessor_task_id,
					NEW.successor_task_id
				)
				AND project_id IS NOT NULL
			);
		END;
		`,

		`
		CREATE TRIGGER IF NOT EXISTS trg_graph_revision_dependencies_update
		AFTER UPDATE OF
			predecessor_task_id,
			successor_task_id,
			dependency_type,
			lag_minutes
		ON task_dependencies
		WHEN
			OLD.predecessor_task_id IS NOT NEW.predecessor_task_id
			OR OLD.successor_task_id IS NOT NEW.successor_task_id
			OR OLD.dependency_type IS NOT NEW.dependency_type
			OR OLD.lag_minutes IS NOT NEW.lag_minutes
		BEGIN
			UPDATE projects
			SET graph_revision = graph_revision + 1
			WHERE id IN (
				SELECT DISTINCT project_id
				FROM tasks
				WHERE id IN (
					OLD.predecessor_task_id,
					OLD.successor_task_id,
					NEW.predecessor_task_id,
					NEW.successor_task_id
				)
				AND project_id IS NOT NULL
			);
		END;
		`,

		`
		CREATE TRIGGER IF NOT EXISTS trg_graph_revision_dependencies_delete
		AFTER DELETE ON task_dependencies
		BEGIN
			UPDATE projects
			SET graph_revision = graph_revision + 1
			WHERE id IN (
				SELECT DISTINCT project_id
				FROM tasks
				WHERE id IN (
					OLD.predecessor_task_id,
					OLD.successor_task_id
				)
				AND project_id IS NOT NULL
			);
		END;
		`,
	}

	for _, statement := range statements {
		if err := ctx.Err(); err != nil {
			return err
		}

		if _, err := tx.ExecContext(ctx, statement); err != nil {
			return fmt.Errorf(
				"install graph revision trigger: %w",
				err,
			)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf(
			"commit graph revision trigger installation: %w",
			err,
		)
	}

	return nil
}
