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

// DefinitionRepository persists Definition of Done checklist items.
type DefinitionRepository struct {
	db *sql.DB
}

func NewDefinitionOfDoneRepository(
	db *sql.DB,
) (*DefinitionRepository, error) {
	if db == nil {
		return nil, errors.New("definition of done database connection is required")
	}
	return &DefinitionRepository{db: db}, nil
}

const definitionItemColumns = `
	id,
	task_id,
	title,
	description,
	required,
	position,
	status,
	evidence,
	waiver_reason,
	created_at_ms,
	updated_at_ms,
	completed_at_ms,
	waived_at_ms,
	revision
`

func (r *DefinitionRepository) Create(
	ctx context.Context,
	item *domain.DefinitionOfDoneItem,
) error {
	if err := validateTaskRelationshipContext(ctx); err != nil {
		return err
	}
	if item == nil {
		return errors.New("definition of done item cannot be nil")
	}

	snapshot := item.Snapshot()
	if _, err := domain.ReconstituteDefinitionOfDoneItem(snapshot); err != nil {
		return fmt.Errorf("validate definition of done item: %w", err)
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin definition item creation: %w", err)
	}
	defer rollbackTaskTx(tx)

	if err := ensureTaskAllowsChecklistChanges(
		ctx,
		tx,
		snapshot.TaskID,
	); err != nil {
		return err
	}

	const query = `
		INSERT INTO task_definition_items (
			id,
			task_id,
			title,
			description,
			required,
			position,
			status,
			evidence,
			waiver_reason,
			created_at_ms,
			updated_at_ms,
			completed_at_ms,
			waived_at_ms,
			revision
		)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?);
	`

	_, err = tx.ExecContext(
		ctx,
		query,
		snapshot.ID.Bytes(),
		snapshot.TaskID.Bytes(),
		snapshot.Title,
		snapshot.Description,
		boolInteger(snapshot.Required),
		snapshot.Position,
		string(snapshot.Status),
		snapshot.Evidence,
		snapshot.WaiverReason,
		snapshot.CreatedAt.UTC().UnixMilli(),
		snapshot.UpdatedAt.UTC().UnixMilli(),
		nullableTimeMillis(snapshot.CompletedAt),
		nullableTimeMillis(snapshot.WaivedAt),
		snapshot.Revision,
	)
	if err != nil {
		if isSQLiteUniqueOrPrimaryKey(err) {
			return ports.ErrDefinitionItemAlreadyExists
		}
		return fmt.Errorf("insert definition of done item: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit definition item creation: %w", err)
	}
	return nil
}

func (r *DefinitionRepository) FindByID(
	ctx context.Context,
	itemID id.UUID,
) (*domain.DefinitionOfDoneItem, error) {
	if err := validateTaskRelationshipContext(ctx); err != nil {
		return nil, err
	}
	if itemID.IsZero() {
		return nil, domain.ErrInvalidDefinitionItemID
	}

	item, err := scanDefinitionItem(
		r.db.QueryRowContext(
			ctx,
			`SELECT `+definitionItemColumns+` FROM task_definition_items WHERE id = ?;`,
			itemID.Bytes(),
		),
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ports.ErrDefinitionItemNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("read definition of done item: %w", err)
	}
	return item, nil
}

func (r *DefinitionRepository) Save(
	ctx context.Context,
	item *domain.DefinitionOfDoneItem,
	expectedRevision int64,
) error {
	if err := validateTaskRelationshipContext(ctx); err != nil {
		return err
	}
	if item == nil {
		return errors.New("definition of done item cannot be nil")
	}
	if expectedRevision < 1 {
		return errors.New("expected definition item revision must be positive")
	}

	snapshot := item.Snapshot()
	if snapshot.Revision < expectedRevision || snapshot.Revision > expectedRevision+1 {
		return errors.New("definition item revision must remain unchanged or advance by one")
	}
	if _, err := domain.ReconstituteDefinitionOfDoneItem(snapshot); err != nil {
		return fmt.Errorf("validate definition of done item update: %w", err)
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin definition item update: %w", err)
	}
	defer rollbackTaskTx(tx)

	if err := ensureTaskAllowsChecklistChanges(
		ctx,
		tx,
		snapshot.TaskID,
	); err != nil {
		return err
	}

	if snapshot.Revision == expectedRevision {
		var currentRevision int64
		lookupErr := tx.QueryRowContext(
			ctx,
			`SELECT revision FROM task_definition_items WHERE id = ? AND task_id = ?;`,
			snapshot.ID.Bytes(),
			snapshot.TaskID.Bytes(),
		).Scan(&currentRevision)
		if errors.Is(lookupErr, sql.ErrNoRows) {
			return ports.ErrDefinitionItemNotFound
		}
		if lookupErr != nil {
			return fmt.Errorf("verify unchanged definition item: %w", lookupErr)
		}
		if currentRevision != expectedRevision {
			return ports.ErrDefinitionItemRevisionConflict
		}
		if err := tx.Commit(); err != nil {
			return fmt.Errorf("commit unchanged definition item: %w", err)
		}
		return nil
	}

	const query = `
		UPDATE task_definition_items SET
			title = ?,
			description = ?,
			required = ?,
			position = ?,
			status = ?,
			evidence = ?,
			waiver_reason = ?,
			updated_at_ms = ?,
			completed_at_ms = ?,
			waived_at_ms = ?,
			revision = ?
		WHERE id = ?
		  AND task_id = ?
		  AND revision = ?;
	`

	result, err := tx.ExecContext(
		ctx,
		query,
		snapshot.Title,
		snapshot.Description,
		boolInteger(snapshot.Required),
		snapshot.Position,
		string(snapshot.Status),
		snapshot.Evidence,
		snapshot.WaiverReason,
		snapshot.UpdatedAt.UTC().UnixMilli(),
		nullableTimeMillis(snapshot.CompletedAt),
		nullableTimeMillis(snapshot.WaivedAt),
		snapshot.Revision,
		snapshot.ID.Bytes(),
		snapshot.TaskID.Bytes(),
		expectedRevision,
	)
	if err != nil {
		return fmt.Errorf("update definition of done item: %w", err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("inspect definition item update: %w", err)
	}
	if affected == 0 {
		var currentTaskID []byte
		var currentRevision int64
		lookupErr := tx.QueryRowContext(
			ctx,
			`SELECT task_id, revision FROM task_definition_items WHERE id = ?;`,
			snapshot.ID.Bytes(),
		).Scan(&currentTaskID, &currentRevision)
		if errors.Is(lookupErr, sql.ErrNoRows) {
			return ports.ErrDefinitionItemNotFound
		}
		if lookupErr != nil {
			return fmt.Errorf("resolve definition item update: %w", lookupErr)
		}
		storedTaskID, decodeErr := uuidFromBytes(currentTaskID)
		if decodeErr != nil {
			return fmt.Errorf("decode definition item task ID: %w", decodeErr)
		}
		if storedTaskID != snapshot.TaskID {
			return domain.ErrTaskCompletionReviewMismatch
		}
		if currentRevision != expectedRevision {
			return ports.ErrDefinitionItemRevisionConflict
		}
		return ports.ErrDefinitionItemRevisionConflict
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit definition item update: %w", err)
	}
	return nil
}

func (r *DefinitionRepository) ListByTaskID(
	ctx context.Context,
	taskID id.UUID,
) ([]*domain.DefinitionOfDoneItem, error) {
	if err := validateTaskRelationshipContext(ctx); err != nil {
		return nil, err
	}
	if taskID.IsZero() {
		return nil, domain.ErrInvalidTaskID
	}

	rows, err := r.db.QueryContext(
		ctx,
		`SELECT `+definitionItemColumns+`
		 FROM task_definition_items
		 WHERE task_id = ?
		 ORDER BY position, created_at_ms, id;`,
		taskID.Bytes(),
	)
	if err != nil {
		return nil, fmt.Errorf("query definition of done items: %w", err)
	}
	defer rows.Close()

	items := make([]*domain.DefinitionOfDoneItem, 0)
	for rows.Next() {
		item, err := scanDefinitionItem(rows)
		if err != nil {
			return nil, fmt.Errorf("scan definition of done item: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate definition of done items: %w", err)
	}
	return items, nil
}

type definitionItemRowScanner interface {
	Scan(dest ...any) error
}

func scanDefinitionItem(
	row definitionItemRowScanner,
) (*domain.DefinitionOfDoneItem, error) {
	var (
		rawID        []byte
		rawTaskID    []byte
		title        string
		description  string
		required     int64
		position     int
		status       string
		evidence     string
		waiverReason string
		createdAt    int64
		updatedAt    int64
		completedAt  sql.NullInt64
		waivedAt     sql.NullInt64
		revision     int64
	)

	if err := row.Scan(
		&rawID,
		&rawTaskID,
		&title,
		&description,
		&required,
		&position,
		&status,
		&evidence,
		&waiverReason,
		&createdAt,
		&updatedAt,
		&completedAt,
		&waivedAt,
		&revision,
	); err != nil {
		return nil, err
	}

	itemID, err := uuidFromBytes(rawID)
	if err != nil {
		return nil, fmt.Errorf("decode definition item ID: %w", err)
	}
	taskID, err := uuidFromBytes(rawTaskID)
	if err != nil {
		return nil, fmt.Errorf("decode definition task ID: %w", err)
	}

	snapshot := domain.DefinitionOfDoneItemSnapshot{
		ID:           itemID,
		TaskID:       taskID,
		Title:        title,
		Description:  description,
		Required:     required == 1,
		Position:     position,
		Status:       domain.DefinitionItemStatus(status),
		Evidence:     evidence,
		WaiverReason: waiverReason,
		CreatedAt:    time.UnixMilli(createdAt).UTC(),
		UpdatedAt:    time.UnixMilli(updatedAt).UTC(),
		Revision:     revision,
	}
	if completedAt.Valid {
		value := time.UnixMilli(completedAt.Int64).UTC()
		snapshot.CompletedAt = &value
	}
	if waivedAt.Valid {
		value := time.UnixMilli(waivedAt.Int64).UTC()
		snapshot.WaivedAt = &value
	}

	return domain.ReconstituteDefinitionOfDoneItem(snapshot)
}

func ensureTaskAllowsChecklistChanges(
	ctx context.Context,
	tx *sql.Tx,
	taskID id.UUID,
) error {
	var (
		status    string
		deletedAt sql.NullInt64
	)

	err := tx.QueryRowContext(
		ctx,
		`SELECT status, deleted_at_ms FROM tasks WHERE id = ?;`,
		taskID.Bytes(),
	).Scan(&status, &deletedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return ports.ErrTaskNotFound
	}
	if err != nil {
		return fmt.Errorf("verify checklist parent task: %w", err)
	}
	if deletedAt.Valid {
		return domain.ErrTaskArchived
	}
	if domain.TaskStatus(status) == domain.TaskStatusCompleted {
		return domain.ErrTaskCompletionLocked
	}
	return nil
}

func boolInteger(value bool) int {
	if value {
		return 1
	}
	return 0
}

var _ ports.DefinitionOfDoneRepository = (*DefinitionRepository)(nil)
