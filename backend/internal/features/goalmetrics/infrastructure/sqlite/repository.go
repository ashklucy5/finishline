package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/features/goalmetrics/domain"
	"github.com/ashklucy5/finishline/backend/internal/features/goalmetrics/ports"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

const maxGoalMetricPageSize = 200

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) (*Repository, error) {
	if db == nil {
		return nil, errors.New("goal metric database connection is required")
	}

	return &Repository{db: db}, nil
}

const goalMetricColumns = `
    id,
    goal_id,
    metric,
    target_value,
    current_value,
    unit,
    direction,
    created_at_ms,
    updated_at_ms,
    baseline_value,
    maintain_min_value,
    maintain_max_value,
    revision
`

// Create inserts a new goal metric. The owning goal foreign key is enforced by SQLite.
func (r *Repository) Create(
	ctx context.Context,
	metric *domain.GoalMetric,
) error {
	if ctx == nil {
		return errors.New("goal metric context cannot be nil")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if metric == nil {
		return errors.New("goal metric cannot be nil")
	}

	snapshot := metric.Snapshot()

	const query = `
        INSERT INTO goal_metrics (
            id,
            goal_id,
            metric,
            target_value,
            current_value,
            unit,
            direction,
            created_at_ms,
            updated_at_ms,
            baseline_value,
            maintain_min_value,
            maintain_max_value,
            revision
        )
        VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?);
    `

	_, err := r.db.ExecContext(
		ctx,
		query,
		snapshot.ID.Bytes(),
		snapshot.GoalID.Bytes(),
		snapshot.Name,
		snapshot.TargetValue,
		snapshot.CurrentValue,
		snapshot.Unit,
		string(snapshot.Direction),
		snapshot.CreatedAt.UnixMilli(),
		snapshot.UpdatedAt.UnixMilli(),
		float64Argument(snapshot.BaselineValue),
		float64Argument(snapshot.MaintainMinValue),
		float64Argument(snapshot.MaintainMaxValue),
		snapshot.Revision,
	)
	if err != nil {
		return fmt.Errorf("insert goal metric %s: %w", snapshot.ID.String(), err)
	}

	return nil
}

// FindByID retrieves a metric, including metrics whose parent goal is archived.
func (r *Repository) FindByID(
	ctx context.Context,
	metricID id.UUID,
) (*domain.GoalMetric, error) {
	if ctx == nil {
		return nil, errors.New("goal metric context cannot be nil")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if metricID.IsZero() {
		return nil, domain.ErrInvalidGoalMetricID
	}

	query := `
        SELECT ` + goalMetricColumns + `
        FROM goal_metrics
        WHERE id = ?;
    `

	metric, err := scanGoalMetric(
		r.db.QueryRowContext(ctx, query, metricID.Bytes()),
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ports.ErrGoalMetricNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("read goal metric %s: %w", metricID.String(), err)
	}

	return metric, nil
}

// ListByGoalID returns metrics for one goal in deterministic update order.
func (r *Repository) ListByGoalID(
	ctx context.Context,
	goalID id.UUID,
	options ports.ListOptions,
) ([]*domain.GoalMetric, error) {
	if ctx == nil {
		return nil, errors.New("goal metric context cannot be nil")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if goalID.IsZero() {
		return nil, domain.ErrInvalidGoalMetricGoalID
	}
	if options.Limit < 1 || options.Limit > maxGoalMetricPageSize {
		return nil, fmt.Errorf(
			"goal metric list limit must be between 1 and %d",
			maxGoalMetricPageSize,
		)
	}
	if options.Offset < 0 {
		return nil, errors.New("goal metric list offset cannot be negative")
	}

	query := `
        SELECT ` + goalMetricColumns + `
        FROM goal_metrics
        WHERE goal_id = ?
        ORDER BY updated_at_ms DESC, id ASC
        LIMIT ? OFFSET ?;
    `

	rows, err := r.db.QueryContext(
		ctx,
		query,
		goalID.Bytes(),
		options.Limit,
		options.Offset,
	)
	if err != nil {
		return nil, fmt.Errorf(
			"query goal metrics for goal %s: %w",
			goalID.String(),
			err,
		)
	}
	defer rows.Close()

	metrics := make([]*domain.GoalMetric, 0)

	for rows.Next() {
		metric, err := scanGoalMetric(rows)
		if err != nil {
			return nil, fmt.Errorf("scan goal metric: %w", err)
		}
		metrics = append(metrics, metric)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate goal metric results: %w", err)
	}

	return metrics, nil
}

// Save persists a changed metric only when its stored revision matches expectedRevision.
func (r *Repository) Save(
	ctx context.Context,
	metric *domain.GoalMetric,
	expectedRevision int64,
) error {
	if ctx == nil {
		return errors.New("goal metric context cannot be nil")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if metric == nil {
		return errors.New("goal metric cannot be nil")
	}
	if expectedRevision < 1 {
		return errors.New("expected goal metric revision must be positive")
	}

	snapshot := metric.Snapshot()

	if snapshot.Revision <= expectedRevision {
		return errors.New("updated goal metric revision must exceed expected revision")
	}

	const query = `
        UPDATE goal_metrics
        SET
            metric = ?,
            target_value = ?,
            current_value = ?,
            unit = ?,
            direction = ?,
            updated_at_ms = ?,
            baseline_value = ?,
            maintain_min_value = ?,
            maintain_max_value = ?,
            revision = ?
        WHERE id = ?
          AND revision = ?;
    `

	result, err := r.db.ExecContext(
		ctx,
		query,
		snapshot.Name,
		snapshot.TargetValue,
		snapshot.CurrentValue,
		snapshot.Unit,
		string(snapshot.Direction),
		snapshot.UpdatedAt.UnixMilli(),
		float64Argument(snapshot.BaselineValue),
		float64Argument(snapshot.MaintainMinValue),
		float64Argument(snapshot.MaintainMaxValue),
		snapshot.Revision,
		snapshot.ID.Bytes(),
		expectedRevision,
	)
	if err != nil {
		return fmt.Errorf("update goal metric %s: %w", snapshot.ID.String(), err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("read goal metric update result: %w", err)
	}
	if affected == 0 {
		return r.resolveSaveConflict(ctx, snapshot.ID)
	}

	return nil
}

func (r *Repository) resolveSaveConflict(
	ctx context.Context,
	metricID id.UUID,
) error {
	var exists int

	err := r.db.QueryRowContext(
		ctx,
		`SELECT 1 FROM goal_metrics WHERE id = ?;`,
		metricID.Bytes(),
	).Scan(&exists)

	if errors.Is(err, sql.ErrNoRows) {
		return ports.ErrGoalMetricNotFound
	}
	if err != nil {
		return fmt.Errorf("resolve goal metric update conflict: %w", err)
	}

	return ports.ErrGoalMetricRevisionConflict
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanGoalMetric(row rowScanner) (*domain.GoalMetric, error) {
	var (
		rawID        []byte
		rawGoalID    []byte
		name         string
		targetValue  float64
		currentValue float64
		unit         string
		direction    string
		createdAtMS  int64
		updatedAtMS  int64
		baseline     sql.NullFloat64
		maintainMin  sql.NullFloat64
		maintainMax  sql.NullFloat64
		revision     int64
	)

	err := row.Scan(
		&rawID,
		&rawGoalID,
		&name,
		&targetValue,
		&currentValue,
		&unit,
		&direction,
		&createdAtMS,
		&updatedAtMS,
		&baseline,
		&maintainMin,
		&maintainMax,
		&revision,
	)
	if err != nil {
		return nil, err
	}

	if len(rawID) != 16 {
		return nil, errors.New("invalid goal metric UUID binary length")
	}
	if len(rawGoalID) != 16 {
		return nil, errors.New("invalid goal metric parent UUID binary length")
	}

	var metricID id.UUID
	copy(metricID[:], rawID)

	var goalID id.UUID
	copy(goalID[:], rawGoalID)

	return domain.ReconstituteGoalMetricFromStorage(domain.Snapshot{
		ID:               metricID,
		GoalID:           goalID,
		Name:             name,
		TargetValue:      targetValue,
		CurrentValue:     currentValue,
		BaselineValue:    nullableFloat64(baseline),
		Unit:             unit,
		Direction:        domain.Direction(direction),
		MaintainMinValue: nullableFloat64(maintainMin),
		MaintainMaxValue: nullableFloat64(maintainMax),
		CreatedAt:        time.UnixMilli(createdAtMS).UTC(),
		UpdatedAt:        time.UnixMilli(updatedAtMS).UTC(),
		Revision:         revision,
	})
}

func float64Argument(value *float64) any {
	if value == nil {
		return nil
	}
	return *value
}

func nullableFloat64(value sql.NullFloat64) *float64 {
	if !value.Valid {
		return nil
	}

	result := value.Float64
	return &result
}

var _ ports.Repository = (*Repository)(nil)
