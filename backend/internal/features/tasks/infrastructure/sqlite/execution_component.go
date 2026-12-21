package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"github.com/ashklucy5/finishline/backend/internal/features/tasks/domain"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

const maxExecutionComponent = 4096
const maxExecutionDependencies = 32768

var ErrExecutionComponentLimit = errors.New(
	"execution component exceeds supported size",
)

// ExecutionComponent contains canonical Tasks in the dependency-connected
// component of selected IDs, including archived Tasks. Missing IDs are
// not invented. HierarchyOverlap identifies potentially overlapping effort.
type ExecutionComponent struct {
	Tasks            []*domain.Task
	Dependencies     []domain.TaskDependency
	HierarchyOverlap bool
}

// ReadExecutionComponent borrows the caller's transaction and the canonical
// Task decoder. It does not begin or commit a transaction or mutate records.
func ReadExecutionComponent(
	ctx context.Context,
	tx *sql.Tx,
	selected []id.UUID,
) (ExecutionComponent, error) {
	var result ExecutionComponent

	if ctx == nil || tx == nil {
		return result, errors.New(
			"execution component requires context and transaction",
		)
	}

	if err := ctx.Err(); err != nil {
		return result, err
	}

	if len(selected) == 0 {
		return result, nil
	}

	if len(selected) > maxExecutionComponent {
		return result, ErrExecutionComponentLimit
	}

	args := make([]any, 0, len(selected))
	seen := make(map[id.UUID]bool, len(selected))

	for _, key := range selected {
		if key.IsZero() || seen[key] {
			return result, domain.ErrInvalidTaskID
		}

		seen[key] = true
		args = append(args, key.Bytes())
	}

	seed := `WITH RECURSIVE selected(id) AS (VALUES ` +
		strings.TrimSuffix(
			strings.Repeat("(?),", len(args)),
			",",
		) + `)`

	// UNION deduplicates shared prerequisites and prevents
	// repeated traversal of cyclic dependency relationships.
	cte := seed + `,
	component(id) AS (
		SELECT id FROM selected

		UNION

		SELECT d.predecessor_task_id
		FROM task_dependencies d
		JOIN component c
		  ON d.successor_task_id = c.id

		UNION

		SELECT d.successor_task_id
		FROM task_dependencies d
		JOIN component c
		  ON d.predecessor_task_id = c.id

		LIMIT 4097
	) `

	var count int

	err := tx.QueryRowContext(
		ctx,
		cte+`SELECT COUNT(*) FROM component`,
		args...,
	).Scan(&count)
	if err != nil {
		return result, err
	}

	if count > maxExecutionComponent {
		return result, ErrExecutionComponentLimit
	}

	rows, err := tx.QueryContext(
		ctx,
		cte+`SELECT `+taskColumns+`
		FROM tasks
		WHERE id IN (SELECT id FROM component)
		ORDER BY id`,
		args...,
	)
	if err != nil {
		return result, err
	}
	defer rows.Close()

	for rows.Next() {
		t, err := scanTask(rows)
		if err != nil {
			return ExecutionComponent{}, err
		}

		result.Tasks = append(result.Tasks, t)
	}

	if err = rows.Err(); err != nil {
		return ExecutionComponent{}, err
	}

	if err = rows.Close(); err != nil {
		return ExecutionComponent{}, err
	}

	edges, err := tx.QueryContext(
		ctx,
		cte+`
		SELECT
			predecessor_task_id,
			successor_task_id,
			dependency_type,
			lag_minutes
		FROM task_dependencies
		WHERE successor_task_id IN (
			SELECT id FROM component
		)
		ORDER BY predecessor_task_id, successor_task_id
		LIMIT 32769`,
		args...,
	)
	if err != nil {
		return ExecutionComponent{}, err
	}
	defer edges.Close()

	for edges.Next() {
		if len(result.Dependencies) >= maxExecutionDependencies {
			return ExecutionComponent{}, ErrExecutionComponentLimit
		}

		var a, b []byte
		var kind string
		var lag int

		if err = edges.Scan(&a, &b, &kind, &lag); err != nil {
			return ExecutionComponent{}, err
		}

		from, err := uuidFromBytes(a)
		if err != nil {
			return ExecutionComponent{}, err
		}

		to, err := uuidFromBytes(b)
		if err != nil {
			return ExecutionComponent{}, err
		}

		d, err := domain.NewTaskDependency(
			from,
			to,
			domain.DependencyType(kind),
			lag,
		)
		if err != nil {
			return ExecutionComponent{}, err
		}

		result.Dependencies = append(result.Dependencies, *d)
	}

	if err = edges.Err(); err != nil {
		return ExecutionComponent{}, err
	}

	if err = edges.Close(); err != nil {
		return ExecutionComponent{}, err
	}

	// Follow parent chains even when an intermediate Task
	// is outside the selected dependency component.
	ancestry, err := tx.QueryContext(
		ctx,
		seed+`,
		ancestors(child, ancestor) AS (
			SELECT t.id, t.parent_task_id
			FROM tasks t
			JOIN selected s ON t.id = s.id
			WHERE t.parent_task_id IS NOT NULL

			UNION

			SELECT a.child, t.parent_task_id
			FROM ancestors a
			JOIN tasks t ON t.id = a.ancestor
			WHERE t.parent_task_id IS NOT NULL

			LIMIT 4097
		)
		SELECT child, ancestor FROM ancestors`,
		args...,
	)
	if err != nil {
		return ExecutionComponent{}, err
	}
	defer ancestry.Close()

	count = 0

	for ancestry.Next() {
		count++

		if count > maxExecutionComponent {
			return ExecutionComponent{}, ErrExecutionComponentLimit
		}

		var childRaw, ancestorRaw []byte

		if err = ancestry.Scan(&childRaw, &ancestorRaw); err != nil {
			return ExecutionComponent{}, err
		}

		child, err := uuidFromBytes(childRaw)
		if err != nil {
			return ExecutionComponent{}, err
		}

		ancestor, err := uuidFromBytes(ancestorRaw)
		if err != nil {
			return ExecutionComponent{}, err
		}

		if child == ancestor {
			return ExecutionComponent{}, errors.New(
				"cyclic canonical Task hierarchy",
			)
		}

		if seen[ancestor] {
			result.HierarchyOverlap = true
		}
	}

	if err = ancestry.Err(); err != nil {
		return ExecutionComponent{}, err
	}

	if err = ancestry.Close(); err != nil {
		return ExecutionComponent{}, err
	}

	return result, ctx.Err()
}
