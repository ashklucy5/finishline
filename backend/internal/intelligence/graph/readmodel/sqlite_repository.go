package readmodel

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	projecttaskdomain "github.com/ashklucy5/finishline/backend/internal/features/tasks/domain"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/graph"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type SQLiteRepository struct {
	db *sql.DB
}

func NewSQLiteRepository(
	db *sql.DB,
) (*SQLiteRepository, error) {
	if db == nil {
		return nil, errors.New("graph read-model database is required")
	}

	return &SQLiteRepository{db: db}, nil
}

func (repository *SQLiteRepository) GraphRevision(
	ctx context.Context,
	projectID id.UUID,
) (int64, error) {
	if err := validateGraphContext(ctx); err != nil {
		return 0, err
	}

	if projectID.IsZero() {
		return 0, ErrProjectNotFound
	}

	var revision int64

	err := repository.db.QueryRowContext(
		ctx,
		`SELECT graph_revision
		 FROM projects
		 WHERE id = ?
		   AND deleted_at_ms IS NULL`,
		projectID.Bytes(),
	).Scan(&revision)

	if errors.Is(err, sql.ErrNoRows) {
		return 0, ErrProjectNotFound
	}

	if err != nil {
		return 0, fmt.Errorf(
			"read Project graph revision: %w",
			err,
		)
	}

	if revision < 1 {
		return 0, ErrInvalidReadModel
	}

	return revision, nil
}

// LoadProjectGraph reads all graph data inside one consistent SQLite
// read transaction and verifies the expected graph revision.
func (repository *SQLiteRepository) LoadProjectGraph(
	ctx context.Context,
	projectID id.UUID,
	expectedRevision int64,
) (*Snapshot, error) {
	if err := validateGraphContext(ctx); err != nil {
		return nil, err
	}

	if projectID.IsZero() || expectedRevision < 1 {
		return nil, ErrInvalidReadModel
	}

	tx, err := repository.db.BeginTx(
		ctx,
		&sql.TxOptions{ReadOnly: true},
	)
	if err != nil {
		return nil, fmt.Errorf(
			"begin graph read transaction: %w",
			err,
		)
	}
	defer tx.Rollback()

	var (
		project ProjectNode

		rawProjectID []byte

		graphRevision int64

		startDate  sql.NullString
		targetDate sql.NullString
	)

	err = tx.QueryRowContext(
		ctx,
		`SELECT
			id,
			title,
			description,
			status,
			priority,
			start_date,
			target_date,
			timezone,
			revision,
			graph_revision
		FROM projects
		WHERE id = ?
		  AND deleted_at_ms IS NULL`,
		projectID.Bytes(),
	).Scan(
		&rawProjectID,
		&project.Title,
		&project.Description,
		&project.Status,
		&project.Priority,
		&startDate,
		&targetDate,
		&project.Timezone,
		&project.Revision,
		&graphRevision,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrProjectNotFound
	}
	if err != nil {
		return nil, fmt.Errorf(
			"read graph Project: %w",
			err,
		)
	}

	project.ID, err = decodeGraphUUID(rawProjectID)
	if err != nil {
		return nil, err
	}

	if project.Revision < 1 || project.Title == "" {
		return nil, ErrInvalidReadModel
	}

	if graphRevision != expectedRevision {
		return nil, ErrGraphRevisionChanged
	}

	if startDate.Valid {
		value := startDate.String
		project.StartDate = &value
	}

	if targetDate.Valid {
		value := targetDate.String
		project.TargetDate = &value
	}

	milestones, err := loadGraphMilestones(
		ctx,
		tx,
		projectID,
	)
	if err != nil {
		return nil, err
	}

	tasks, err := loadGraphTasks(
		ctx,
		tx,
		projectID,
	)
	if err != nil {
		return nil, err
	}

	dependencies, err := loadGraphDependencies(
		ctx,
		tx,
		projectID,
	)
	if err != nil {
		return nil, err
	}

	hierarchy := buildHierarchyEdges(tasks)

	nodes := make([]graph.Node, 0, len(tasks))

	for _, task := range tasks {
		nodes = append(nodes, graph.Node{
			ID:    task.ID,
			State: task.GraphState,
		})
	}

	domainDependencies := make(
		[]projecttaskdomain.TaskDependency,
		0,
		len(dependencies),
	)

	for _, dependency := range dependencies {
		item, err := projecttaskdomain.NewTaskDependency(
			dependency.PredecessorTaskID,
			dependency.SuccessorTaskID,
			projecttaskdomain.DependencyType(dependency.Type),
			dependency.LagMinutes,
		)
		if err != nil {
			return nil, fmt.Errorf(
				"reconstitute graph dependency: %w",
				err,
			)
		}

		domainDependencies = append(
			domainDependencies,
			*item,
		)
	}

	taskGraph, err := graph.NewGraph(
		nodes,
		domainDependencies,
	)
	if err != nil {
		return nil, fmt.Errorf(
			"construct Project dependency graph: %w",
			err,
		)
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf(
			"finish graph read transaction: %w",
			err,
		)
	}

	return &Snapshot{
		ReadModelVersion: ReadModelVersion,
		ProjectID:        projectID,
		GraphRevision:    graphRevision,
		Project:          project,
		Milestones:       milestones,
		Tasks:            tasks,
		Dependencies:     dependencies,
		Hierarchy:        hierarchy,
		Graph:            taskGraph,
		LoadedAt:         time.Now().UTC(),
	}, nil
}

func loadGraphMilestones(
	ctx context.Context,
	tx *sql.Tx,
	projectID id.UUID,
) ([]MilestoneNode, error) {
	const query = `
		SELECT
			id,
			title,
			description,
			target_at_ms,
			sequence,
			status,
			revision
		FROM milestones
		WHERE project_id = ?
		  AND deleted_at_ms IS NULL
		ORDER BY sequence ASC, id ASC;
	`

	rows, err := tx.QueryContext(
		ctx,
		query,
		projectID.Bytes(),
	)
	if err != nil {
		return nil, fmt.Errorf(
			"query graph Milestones: %w",
			err,
		)
	}
	defer rows.Close()

	result := make([]MilestoneNode, 0)

	for rows.Next() {
		var (
			item       MilestoneNode
			rawID      []byte
			targetAtMS sql.NullInt64
		)

		if err := rows.Scan(
			&rawID,
			&item.Title,
			&item.Description,
			&targetAtMS,
			&item.Sequence,
			&item.Status,
			&item.Revision,
		); err != nil {
			return nil, fmt.Errorf(
				"scan graph Milestone: %w",
				err,
			)
		}

		item.ID, err = decodeGraphUUID(rawID)
		if err != nil {
			return nil, err
		}

		if item.Title == "" || item.Revision < 1 {
			return nil, ErrInvalidReadModel
		}

		if targetAtMS.Valid {
			value := targetAtMS.Int64
			item.TargetAtMS = &value
		}

		result = append(result, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf(
			"iterate graph Milestones: %w",
			err,
		)
	}

	return result, nil
}

func loadGraphTasks(
	ctx context.Context,
	tx *sql.Tx,
	projectID id.UUID,
) ([]TaskNode, error) {
	const query = `
		SELECT
			id,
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
			revision
		FROM tasks
		WHERE project_id = ?
		  AND deleted_at_ms IS NULL
		ORDER BY
			milestone_id,
			parent_task_id,
			id;
	`

	rows, err := tx.QueryContext(
		ctx,
		query,
		projectID.Bytes(),
	)
	if err != nil {
		return nil, fmt.Errorf(
			"query graph Tasks: %w",
			err,
		)
	}
	defer rows.Close()

	result := make([]TaskNode, 0)

	for rows.Next() {
		var (
			item TaskNode

			rawID        []byte
			rawMilestone []byte
			rawParent    []byte

			estimate    sql.NullInt64
			estimateMin sql.NullInt64
			estimateMax sql.NullInt64

			dueAt         sql.NullInt64
			dueDate       sql.NullString
			flexibleUntil sql.NullInt64
		)

		if err := rows.Scan(
			&rawID,
			&rawMilestone,
			&rawParent,
			&item.Title,
			&item.Description,
			&item.TaskType,
			&item.Status,
			&item.Priority,
			&estimate,
			&estimateMin,
			&estimateMax,
			&item.DeadlineKind,
			&dueAt,
			&dueDate,
			&flexibleUntil,
			&item.Revision,
		); err != nil {
			return nil, fmt.Errorf(
				"scan graph Task: %w",
				err,
			)
		}

		item.ID, err = decodeGraphUUID(rawID)
		if err != nil {
			return nil, err
		}

		if item.Title == "" || item.Revision < 1 {
			return nil, ErrInvalidReadModel
		}

		if len(rawMilestone) > 0 {
			value, err := decodeGraphUUID(rawMilestone)
			if err != nil {
				return nil, err
			}
			item.MilestoneID = &value
		}

		if len(rawParent) > 0 {
			value, err := decodeGraphUUID(rawParent)
			if err != nil {
				return nil, err
			}
			item.ParentTaskID = &value
		}

		if estimate.Valid {
			value := estimate.Int64
			item.EstimateMinutes = &value
		}

		if estimateMin.Valid {
			value := estimateMin.Int64
			item.EstimateMinMinutes = &value
		}

		if estimateMax.Valid {
			value := estimateMax.Int64
			item.EstimateMaxMinutes = &value
		}

		if dueAt.Valid {
			value := dueAt.Int64
			item.DueAtMillis = &value
		}

		if dueDate.Valid {
			value := dueDate.String
			item.DueDate = &value
		}

		if flexibleUntil.Valid {
			value := flexibleUntil.Int64
			item.FlexibleUntilMS = &value
		}

		state, err := graphStateFromTaskStatus(item.Status)
		if err != nil {
			return nil, fmt.Errorf(
				"map Task %s status: %w",
				item.ID.String(),
				err,
			)
		}

		item.GraphState = state

		result = append(result, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf(
			"iterate graph Tasks: %w",
			err,
		)
	}

	return result, nil
}

func loadGraphDependencies(
	ctx context.Context,
	tx *sql.Tx,
	projectID id.UUID,
) ([]DependencyEdge, error) {
	const query = `
		SELECT
			d.predecessor_task_id,
			d.successor_task_id,
			d.dependency_type,
			d.lag_minutes
		FROM task_dependencies AS d
		INNER JOIN tasks AS predecessor
			ON predecessor.id = d.predecessor_task_id
		INNER JOIN tasks AS successor
			ON successor.id = d.successor_task_id
		WHERE predecessor.project_id = ?
		  AND successor.project_id = ?
		  AND predecessor.deleted_at_ms IS NULL
		  AND successor.deleted_at_ms IS NULL
		ORDER BY
			d.predecessor_task_id,
			d.successor_task_id;
	`

	rows, err := tx.QueryContext(
		ctx,
		query,
		projectID.Bytes(),
		projectID.Bytes(),
	)
	if err != nil {
		return nil, fmt.Errorf(
			"query graph dependencies: %w",
			err,
		)
	}
	defer rows.Close()

	result := make([]DependencyEdge, 0)

	for rows.Next() {
		var (
			item DependencyEdge

			rawPredecessor []byte
			rawSuccessor   []byte
		)

		if err := rows.Scan(
			&rawPredecessor,
			&rawSuccessor,
			&item.Type,
			&item.LagMinutes,
		); err != nil {
			return nil, fmt.Errorf(
				"scan graph dependency: %w",
				err,
			)
		}

		item.PredecessorTaskID, err = decodeGraphUUID(rawPredecessor)
		if err != nil {
			return nil, err
		}

		item.SuccessorTaskID, err = decodeGraphUUID(rawSuccessor)
		if err != nil {
			return nil, err
		}

		if item.LagMinutes < 0 {
			return nil, ErrInvalidReadModel
		}

		result = append(result, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf(
			"iterate graph dependencies: %w",
			err,
		)
	}

	return result, nil
}

func buildHierarchyEdges(
	tasks []TaskNode,
) []HierarchyEdge {
	taskIDs := make(map[id.UUID]struct{}, len(tasks))

	for _, task := range tasks {
		taskIDs[task.ID] = struct{}{}
	}

	result := make([]HierarchyEdge, 0)

	for _, task := range tasks {
		if task.ParentTaskID == nil {
			continue
		}

		if _, exists := taskIDs[*task.ParentTaskID]; !exists {
			continue
		}

		result = append(result, HierarchyEdge{
			ParentTaskID: *task.ParentTaskID,
			ChildTaskID:  task.ID,
		})
	}

	return result
}

func graphStateFromTaskStatus(
	status string,
) (graph.NodeState, error) {
	switch projecttaskdomain.TaskStatus(status) {
	case projecttaskdomain.TaskStatusReady:
		return graph.NodePending, nil

	case projecttaskdomain.TaskStatusInProgress:
		return graph.NodeInProgress, nil

	case projecttaskdomain.TaskStatusOnHold:
		return graph.NodeOnHold, nil

	case projecttaskdomain.TaskStatusCompleted:
		return graph.NodeCompleted, nil

	case projecttaskdomain.TaskStatusCancelled:
		return graph.NodeUnavailable, nil

	default:
		return "", fmt.Errorf(
			"unknown Task status %q",
			status,
		)
	}
}

func validateGraphContext(
	ctx context.Context,
) error {
	if ctx == nil {
		return errors.New("graph context cannot be nil")
	}

	return ctx.Err()
}

func decodeGraphUUID(
	raw []byte,
) (id.UUID, error) {
	var value id.UUID

	if len(raw) != len(value) {
		return value, fmt.Errorf(
			"invalid graph UUID length: got %d, want %d",
			len(raw),
			len(value),
		)
	}

	copy(value[:], raw)

	if value.IsZero() {
		return value, errors.New("zero graph UUID")
	}

	return value, nil
}
