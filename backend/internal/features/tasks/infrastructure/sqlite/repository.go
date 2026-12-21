package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/features/tasks/domain"
	"github.com/ashklucy5/finishline/backend/internal/features/tasks/ports"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

// Repository persists Tasks in the application's SQLCipher-backed SQLite DB.
type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) (*Repository, error) {
	if db == nil {
		return nil, errors.New("task database connection is required")
	}

	return &Repository{db: db}, nil
}

const taskColumns = `
    id,
    project_id,
    life_area_id,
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
    created_at_ms,
    updated_at_ms,
    revision,
    deleted_at_ms
`

func (r *Repository) Create(
	ctx context.Context,
	task *domain.Task,
) error {
	if err := validateTaskRepositoryInput(ctx, task); err != nil {
		return err
	}

	s := task.Snapshot()

	query := `INSERT INTO tasks (
        id, project_id, life_area_id, milestone_id, parent_task_id,
        title, description, task_type, status, priority,
        estimate_minutes, estimate_min_minutes, estimate_max_minutes,
        deadline_kind, due_at_ms, due_date, flexible_until_ms,
        created_at_ms, updated_at_ms, revision, deleted_at_ms
    ) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?);`

	_, err := r.db.ExecContext(
		ctx,
		query,
		s.ID.Bytes(),
		uuidBytes(s.ProjectID),
		uuidBytes(s.LifeAreaID),
		uuidBytes(s.MilestoneID),
		uuidBytes(s.ParentTaskID),
		s.Title,
		s.Description,
		string(s.Type),
		string(s.Status),
		int(s.Priority),
		estimateValue(s.Estimate, estimateLikely),
		estimateValue(s.Estimate, estimateMinimum),
		estimateValue(s.Estimate, estimateMaximum),
		deadlineKind(s.Deadline),
		deadlineValue(s.Deadline, deadlineTimestamp),
		deadlineValue(s.Deadline, deadlineDate),
		deadlineValue(s.Deadline, deadlineFlexibleUntil),
		s.CreatedAt.UTC().UnixMilli(),
		s.UpdatedAt.UTC().UnixMilli(),
		s.Revision,
		nullableTimeMillis(s.DeletedAt),
	)

	if err != nil {
		return fmt.Errorf(
			"insert task %s: %w",
			s.ID.String(),
			err,
		)
	}

	return nil
}

func (r *Repository) FindByID(
	ctx context.Context,
	taskID id.UUID,
) (*domain.Task, error) {
	if ctx == nil {
		return nil, errors.New("task context cannot be nil")
	}

	if taskID.IsZero() {
		return nil, domain.ErrInvalidTaskID
	}

	query := `SELECT ` + taskColumns + ` FROM tasks WHERE id = ?;`

	task, err := scanTask(
		r.db.QueryRowContext(
			ctx,
			query,
			taskID.Bytes(),
		),
	)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, ports.ErrTaskNotFound
	}

	if err != nil {
		return nil, fmt.Errorf(
			"read task %s: %w",
			taskID.String(),
			err,
		)
	}

	return task, nil
}

// Save performs an optimistic update.
func (r *Repository) Save(ctx context.Context, task *domain.Task, expectedRevision int64) error {
	return saveTask(ctx, r.db, task, expectedRevision)
}

type taskWriteExecutor interface {
	ExecContext(context.Context, string, ...any) (sql.Result, error)
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

func saveTask(ctx context.Context, executor taskWriteExecutor, task *domain.Task, expectedRevision int64) error {
	if ctx == nil {
		return errors.New("task context cannot be nil")
	}

	if task == nil {
		return errors.New("task cannot be nil")
	}

	if expectedRevision < 1 {
		return errors.New("expected task revision must be positive")
	}

	s := task.Snapshot()

	if s.Revision < expectedRevision {
		return errors.New(
			"updated task revision cannot be lower than expected revision",
		)
	}

	if s.Revision > expectedRevision+1 {
		return errors.New(
			"updated task revision cannot advance by more than one",
		)
	}

	if s.Revision == expectedRevision {
		return nil
	}

	query := `UPDATE tasks SET
        project_id = ?,
        life_area_id = ?,
        milestone_id = ?,
        parent_task_id = ?,
        title = ?,
        description = ?,
        task_type = ?,
        status = ?,
        priority = ?,
        estimate_minutes = ?,
        estimate_min_minutes = ?,
        estimate_max_minutes = ?,
        deadline_kind = ?,
        due_at_ms = ?,
        due_date = ?,
        flexible_until_ms = ?,
        updated_at_ms = ?,
        revision = ?,
        deleted_at_ms = ?
    WHERE id = ? AND revision = ?;`

	result, err := executor.ExecContext(
		ctx,
		query,
		uuidBytes(s.ProjectID),
		uuidBytes(s.LifeAreaID),
		uuidBytes(s.MilestoneID),
		uuidBytes(s.ParentTaskID),
		s.Title,
		s.Description,
		string(s.Type),
		string(s.Status),
		int(s.Priority),
		estimateValue(s.Estimate, estimateLikely),
		estimateValue(s.Estimate, estimateMinimum),
		estimateValue(s.Estimate, estimateMaximum),
		deadlineKind(s.Deadline),
		deadlineValue(s.Deadline, deadlineTimestamp),
		deadlineValue(s.Deadline, deadlineDate),
		deadlineValue(s.Deadline, deadlineFlexibleUntil),
		s.UpdatedAt.UTC().UnixMilli(),
		s.Revision,
		nullableTimeMillis(s.DeletedAt),
		s.ID.Bytes(),
		expectedRevision,
	)

	if err != nil {
		return fmt.Errorf(
			"update task %s: %w",
			s.ID.String(),
			err,
		)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf(
			"inspect task update result: %w",
			err,
		)
	}

	if affected == 0 {
		var exists int

		lookupErr := executor.QueryRowContext(
			ctx,
			`SELECT 1 FROM tasks WHERE id = ?;`,
			s.ID.Bytes(),
		).Scan(&exists)

		if errors.Is(lookupErr, sql.ErrNoRows) {
			return ports.ErrTaskNotFound
		}

		if lookupErr != nil {
			return fmt.Errorf(
				"resolve task update conflict: %w",
				lookupErr,
			)
		}

		return ports.ErrTaskRevisionConflict
	}

	return nil
}

type taskRowScanner interface {
	Scan(dest ...any) error
}

func scanTask(row taskRowScanner) (*domain.Task, error) {
	var (
		rawID           []byte
		rawProjectID    []byte
		rawLifeAreaID   []byte
		rawMilestoneID  []byte
		rawParentTaskID []byte

		title             string
		description       string
		taskType          string
		status            string
		deadlineKindValue string

		priority int64

		likely  sql.NullInt64
		minimum sql.NullInt64
		maximum sql.NullInt64

		dueAt         sql.NullInt64
		dueDate       sql.NullString
		flexibleUntil sql.NullInt64

		createdAt int64
		updatedAt int64
		revision  int64

		deletedAt sql.NullInt64
	)

	if err := row.Scan(
		&rawID,
		&rawProjectID,
		&rawLifeAreaID,
		&rawMilestoneID,
		&rawParentTaskID,
		&title,
		&description,
		&taskType,
		&status,
		&priority,
		&likely,
		&minimum,
		&maximum,
		&deadlineKindValue,
		&dueAt,
		&dueDate,
		&flexibleUntil,
		&createdAt,
		&updatedAt,
		&revision,
		&deletedAt,
	); err != nil {
		return nil, err
	}

	taskID, err := uuidFromBytes(rawID)
	if err != nil {
		return nil, fmt.Errorf("decode task ID: %w", err)
	}

	projectID, err := nullableUUIDFromBytes(rawProjectID)
	if err != nil {
		return nil, fmt.Errorf("decode project ID: %w", err)
	}

	lifeAreaID, err := nullableUUIDFromBytes(rawLifeAreaID)
	if err != nil {
		return nil, fmt.Errorf("decode Life Area ID: %w", err)
	}

	milestoneID, err := nullableUUIDFromBytes(rawMilestoneID)
	if err != nil {
		return nil, fmt.Errorf("decode milestone ID: %w", err)
	}

	parentTaskID, err := nullableUUIDFromBytes(rawParentTaskID)
	if err != nil {
		return nil, fmt.Errorf("decode parent Task ID: %w", err)
	}

	estimate, err := decodeEstimate(
		likely,
		minimum,
		maximum,
	)
	if err != nil {
		return nil, err
	}

	deadline, err := decodeDeadline(
		deadlineKindValue,
		dueAt,
		dueDate,
		flexibleUntil,
	)
	if err != nil {
		return nil, err
	}

	var archivedAt *time.Time

	if deletedAt.Valid {
		value := time.UnixMilli(
			deletedAt.Int64,
		).UTC()

		archivedAt = &value
	}

	return domain.ReconstituteTask(
		domain.TaskSnapshot{
			ID:           taskID,
			ProjectID:    projectID,
			LifeAreaID:   lifeAreaID,
			MilestoneID:  milestoneID,
			ParentTaskID: parentTaskID,

			Title:       title,
			Description: description,

			Type:     domain.TaskType(taskType),
			Status:   domain.TaskStatus(status),
			Priority: domain.TaskPriority(priority),

			Estimate: estimate,
			Deadline: deadline,

			CreatedAt: time.UnixMilli(createdAt).UTC(),
			UpdatedAt: time.UnixMilli(updatedAt).UTC(),
			Revision:  revision,
			DeletedAt: archivedAt,
		},
	)
}

func validateTaskRepositoryInput(
	ctx context.Context,
	task *domain.Task,
) error {
	if ctx == nil {
		return errors.New("task context cannot be nil")
	}

	if task == nil {
		return errors.New("task cannot be nil")
	}

	if err := ctx.Err(); err != nil {
		return err
	}

	return nil
}

func uuidBytes(value *id.UUID) any {
	if value == nil {
		return nil
	}

	return value.Bytes()
}

func uuidFromBytes(raw []byte) (id.UUID, error) {
	var value id.UUID

	if len(raw) != len(value) {
		return value, fmt.Errorf(
			"invalid UUID binary length: got %d, want %d",
			len(raw),
			len(value),
		)
	}

	copy(value[:], raw)

	return value, nil
}

func nullableUUIDFromBytes(raw []byte) (*id.UUID, error) {
	if raw == nil {
		return nil, nil
	}

	value, err := uuidFromBytes(raw)
	if err != nil {
		return nil, err
	}

	return &value, nil
}

type estimateField int

const (
	estimateLikely estimateField = iota
	estimateMinimum
	estimateMaximum
)

func estimateValue(
	value *domain.DurationEstimate,
	field estimateField,
) any {
	if value == nil {
		return nil
	}

	var number *int

	switch field {
	case estimateLikely:
		number = value.LikelyMinutes
	case estimateMinimum:
		number = value.MinimumMinutes
	case estimateMaximum:
		number = value.MaximumMinutes
	}

	if number == nil {
		return nil
	}

	return *number
}

func decodeEstimate(
	likely sql.NullInt64,
	minimum sql.NullInt64,
	maximum sql.NullInt64,
) (*domain.DurationEstimate, error) {
	if !likely.Valid && !minimum.Valid && !maximum.Valid {
		return nil, nil
	}

	if minimum.Valid || maximum.Valid {
		if !minimum.Valid || !likely.Valid || !maximum.Valid {
			return nil, domain.ErrInvalidDurationEstimate
		}

		return domain.NewDurationEstimate(
			int(minimum.Int64),
			int(likely.Int64),
			int(maximum.Int64),
		)
	}

	if !likely.Valid {
		return nil, domain.ErrInvalidDurationEstimate
	}

	return domain.NewLikelyDurationEstimate(
		int(likely.Int64),
	)
}

type deadlineField int

const (
	deadlineTimestamp deadlineField = iota
	deadlineDate
	deadlineFlexibleUntil
)

func deadlineKind(value *domain.Deadline) any {
	if value == nil {
		return "flexible"
	}

	return string(value.Kind)
}

func deadlineValue(
	value *domain.Deadline,
	field deadlineField,
) any {
	if value == nil {
		return nil
	}

	switch field {
	case deadlineTimestamp:
		if value.DueAt == nil {
			return nil
		}

		return value.DueAt.UTC().UnixMilli()

	case deadlineDate:
		if value.DueDate == nil {
			return nil
		}

		return *value.DueDate

	case deadlineFlexibleUntil:
		if value.FlexibleUntil == nil {
			return nil
		}

		return value.FlexibleUntil.UTC().UnixMilli()

	default:
		return nil
	}
}

func decodeDeadline(
	kind string,
	dueAt sql.NullInt64,
	dueDate sql.NullString,
	flexibleUntil sql.NullInt64,
) (*domain.Deadline, error) {
	if !dueAt.Valid &&
		!dueDate.Valid &&
		!flexibleUntil.Valid {
		return nil, nil
	}

	value := &domain.Deadline{
		Kind: domain.DeadlineKind(kind),
	}

	if dueAt.Valid {
		timestamp := time.UnixMilli(
			dueAt.Int64,
		).UTC()

		value.DueAt = &timestamp
	}

	if dueDate.Valid {
		date := dueDate.String
		value.DueDate = &date
	}

	if flexibleUntil.Valid {
		boundary := time.UnixMilli(
			flexibleUntil.Int64,
		).UTC()

		value.FlexibleUntil = &boundary
	}

	if err := value.Validate(); err != nil {
		return nil, fmt.Errorf(
			"decode task deadline: %w",
			err,
		)
	}

	return value, nil
}

func nullableTimeMillis(value *time.Time) any {
	if value == nil {
		return nil
	}

	return value.UTC().UnixMilli()
}
