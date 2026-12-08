package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/features/tasks/domain"
	"github.com/ashklucy5/finishline/backend/internal/features/tasks/ports"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

const (
	taskCompletionAggregateType = "task"
	taskCompletedEventType      = "task.completed"
	taskCompletionEventVersion  = 1
)

// CompletionRepository persists the Task completion transition, immutable
// decision, checklist projection, and full historical snapshot atomically.
type CompletionRepository struct {
	db *sql.DB
}

func NewTaskCompletionRepository(
	db *sql.DB,
) (*CompletionRepository, error) {
	if db == nil {
		return nil, errors.New("task completion database connection is required")
	}
	return &CompletionRepository{db: db}, nil
}

type taskCompletionEventPayload struct {
	SchemaVersion int                                   `json:"schema_version"`
	TaskRevision  int64                                 `json:"task_revision"`
	Decision      domain.TaskCompletionDecisionSnapshot `json:"decision"`
}

type storedCompletionDecision struct {
	id           id.UUID
	mode         domain.TaskCompletionMode
	explanation  string
	decidedAt    time.Time
	taskRevision int64
}

type storedCompletionItem struct {
	id          id.UUID
	revision    int64
	disposition string
}

func (r *CompletionRepository) CompleteTask(
	ctx context.Context,
	task *domain.Task,
	decision *domain.TaskCompletionDecision,
	expectedTaskRevision int64,
	expectedItems []ports.DefinitionItemVersion,
) error {
	if err := validateTaskRelationshipContext(ctx); err != nil {
		return err
	}
	if task == nil {
		return errors.New("completed task cannot be nil")
	}
	if decision == nil {
		return errors.New("task completion decision cannot be nil")
	}
	if expectedTaskRevision < 1 {
		return errors.New("expected task revision must be positive")
	}

	taskSnapshot := task.Snapshot()
	decisionSnapshot := decision.Snapshot()
	if taskSnapshot.ID.IsZero() || decisionSnapshot.TaskID != taskSnapshot.ID {
		return domain.ErrTaskCompletionReviewMismatch
	}
	if taskSnapshot.Status != domain.TaskStatusCompleted || taskSnapshot.DeletedAt != nil {
		return domain.ErrInvalidTaskStatus
	}
	if taskSnapshot.Revision != expectedTaskRevision+1 {
		return errors.New("completed task revision must advance exactly once")
	}
	if decisionSnapshot.ID.IsZero() || decisionSnapshot.DecidedAt.IsZero() {
		return domain.ErrInvalidTaskCompletionDecisionID
	}

	expectedVersions, err := normalizeDefinitionItemVersions(expectedItems)
	if err != nil {
		return err
	}
	snapshotVersions, err := definitionItemSnapshotVersions(
		decisionSnapshot.TaskID,
		decisionSnapshot.ChecklistItems,
	)
	if err != nil {
		return err
	}
	if !sameDefinitionItemVersions(expectedVersions, snapshotVersions) {
		return ports.ErrTaskCompletionRevisionConflict
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin atomic Task completion: %w", err)
	}
	defer rollbackTaskTx(tx)

	var (
		currentRevision int64
		currentStatus   string
		deletedAt       sql.NullInt64
	)
	err = tx.QueryRowContext(
		ctx,
		`SELECT revision, status, deleted_at_ms FROM tasks WHERE id = ?;`,
		taskSnapshot.ID.Bytes(),
	).Scan(&currentRevision, &currentStatus, &deletedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return ports.ErrTaskNotFound
	}
	if err != nil {
		return fmt.Errorf("read Task before completion: %w", err)
	}
	if deletedAt.Valid {
		return domain.ErrTaskArchived
	}
	if domain.TaskStatus(currentStatus) == domain.TaskStatusCompleted {
		return domain.ErrTaskAlreadyCompleted
	}
	if currentRevision != expectedTaskRevision {
		return ports.ErrTaskRevisionConflict
	}

	currentVersions, err := readDefinitionItemVersions(
		ctx,
		tx,
		taskSnapshot.ID,
	)
	if err != nil {
		return err
	}
	if !sameDefinitionItemVersions(expectedVersions, currentVersions) {
		return ports.ErrTaskCompletionRevisionConflict
	}

	result, err := tx.ExecContext(
		ctx,
		`UPDATE tasks
		 SET status = ?, updated_at_ms = ?, revision = ?
		 WHERE id = ? AND revision = ? AND deleted_at_ms IS NULL AND status <> ?;`,
		string(domain.TaskStatusCompleted),
		taskSnapshot.UpdatedAt.UTC().UnixMilli(),
		taskSnapshot.Revision,
		taskSnapshot.ID.Bytes(),
		expectedTaskRevision,
		string(domain.TaskStatusCompleted),
	)
	if err != nil {
		return fmt.Errorf("persist completed Task status: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("inspect completed Task update: %w", err)
	}
	if affected != 1 {
		return ports.ErrTaskRevisionConflict
	}

	_, err = tx.ExecContext(
		ctx,
		`INSERT INTO task_completion_decisions (
			id, task_id, mode, explanation, decided_at_ms, task_revision
		) VALUES (?, ?, ?, ?, ?, ?);`,
		decisionSnapshot.ID.Bytes(),
		decisionSnapshot.TaskID.Bytes(),
		string(decisionSnapshot.Mode),
		decisionSnapshot.Explanation,
		decisionSnapshot.DecidedAt.UTC().UnixMilli(),
		taskSnapshot.Revision,
	)
	if err != nil {
		if isSQLiteUniqueOrPrimaryKey(err) {
			return fmt.Errorf("completion decision already exists: %w", err)
		}
		return fmt.Errorf("insert Task completion decision: %w", err)
	}

	if err := insertCompletionItemProjections(
		ctx,
		tx,
		decisionSnapshot,
	); err != nil {
		return err
	}

	payload, err := json.Marshal(taskCompletionEventPayload{
		SchemaVersion: 1,
		TaskRevision:  taskSnapshot.Revision,
		Decision:      decisionSnapshot,
	})
	if err != nil {
		return fmt.Errorf("encode Task completion snapshot: %w", err)
	}

	eventID, err := id.NewUUIDv7At(decisionSnapshot.DecidedAt)
	if err != nil {
		return fmt.Errorf("generate Task completion event ID: %w", err)
	}
	_, err = tx.ExecContext(
		ctx,
		`INSERT INTO domain_events (
			id,
			aggregate_type,
			aggregate_id,
			event_type,
			event_version,
			source_revision,
			payload_json,
			occurred_at_ms
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?);`,
		eventID.Bytes(),
		taskCompletionAggregateType,
		taskSnapshot.ID.Bytes(),
		taskCompletedEventType,
		taskCompletionEventVersion,
		taskSnapshot.Revision,
		string(payload),
		decisionSnapshot.DecidedAt.UTC().UnixMilli(),
	)
	if err != nil {
		return fmt.Errorf("persist Task completion history event: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit atomic Task completion: %w", err)
	}
	return nil
}

func (r *CompletionRepository) ListByTaskID(
	ctx context.Context,
	taskID id.UUID,
) ([]*domain.TaskCompletionDecision, error) {
	if err := validateTaskRelationshipContext(ctx); err != nil {
		return nil, err
	}
	if taskID.IsZero() {
		return nil, domain.ErrInvalidTaskID
	}

	decisions, err := r.readCompletionDecisions(ctx, taskID)
	if err != nil {
		return nil, err
	}
	if len(decisions) == 0 {
		return []*domain.TaskCompletionDecision{}, nil
	}

	events, err := r.readCompletionEvents(ctx, taskID)
	if err != nil {
		return nil, err
	}
	if len(events) != len(decisions) {
		return nil, errors.New("Task completion decision and immutable event counts do not match")
	}
	items, err := r.readCompletionItemProjections(ctx, taskID)
	if err != nil {
		return nil, err
	}

	result := make([]*domain.TaskCompletionDecision, 0, len(decisions))
	for _, stored := range decisions {
		event, exists := events[stored.id]
		if !exists {
			return nil, fmt.Errorf(
				"completion decision %s has no immutable snapshot event",
				stored.id.String(),
			)
		}
		if event.eventVersion != taskCompletionEventVersion ||
			event.payload.SchemaVersion != 1 {
			return nil, fmt.Errorf(
				"unsupported Task completion event version for decision %s",
				stored.id.String(),
			)
		}
		if event.sourceRevision != stored.taskRevision ||
			event.payload.TaskRevision != stored.taskRevision {
			return nil, fmt.Errorf(
				"Task completion event revision mismatch for decision %s",
				stored.id.String(),
			)
		}

		snapshot := event.payload.Decision
		if snapshot.ID != stored.id ||
			snapshot.TaskID != taskID ||
			snapshot.Mode != stored.mode ||
			snapshot.Explanation != stored.explanation ||
			snapshot.DecidedAt.UTC().UnixMilli() != stored.decidedAt.UnixMilli() {
			return nil, fmt.Errorf(
				"completion decision metadata does not match its immutable snapshot: %s",
				stored.id.String(),
			)
		}

		if err := verifyCompletionItemProjection(
			taskID,
			snapshot,
			items[stored.id],
		); err != nil {
			return nil, fmt.Errorf(
				"verify completion checklist snapshot %s: %w",
				stored.id.String(),
				err,
			)
		}

		decision, err := domain.ReconstituteTaskCompletionDecision(snapshot)
		if err != nil {
			return nil, fmt.Errorf("reconstitute Task completion decision: %w", err)
		}
		result = append(result, decision)
	}
	return result, nil
}

func (r *CompletionRepository) readCompletionDecisions(
	ctx context.Context,
	taskID id.UUID,
) ([]storedCompletionDecision, error) {
	rows, err := r.db.QueryContext(
		ctx,
		`SELECT id, mode, explanation, decided_at_ms, task_revision
		 FROM task_completion_decisions
		 WHERE task_id = ?
		 ORDER BY decided_at_ms, id;`,
		taskID.Bytes(),
	)
	if err != nil {
		return nil, fmt.Errorf("query Task completion decisions: %w", err)
	}
	defer rows.Close()

	result := make([]storedCompletionDecision, 0)
	for rows.Next() {
		var (
			rawID       []byte
			mode        string
			explanation string
			decidedAt   int64
			revision    int64
		)
		if err := rows.Scan(
			&rawID,
			&mode,
			&explanation,
			&decidedAt,
			&revision,
		); err != nil {
			return nil, fmt.Errorf("scan Task completion decision: %w", err)
		}
		decisionID, err := uuidFromBytes(rawID)
		if err != nil {
			return nil, fmt.Errorf("decode Task completion decision ID: %w", err)
		}
		result = append(result, storedCompletionDecision{
			id:           decisionID,
			mode:         domain.TaskCompletionMode(mode),
			explanation:  explanation,
			decidedAt:    time.UnixMilli(decidedAt).UTC(),
			taskRevision: revision,
		})
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate Task completion decisions: %w", err)
	}
	return result, nil
}

type storedCompletionEvent struct {
	eventVersion   int
	sourceRevision int64
	payload        taskCompletionEventPayload
}

func (r *CompletionRepository) readCompletionEvents(
	ctx context.Context,
	taskID id.UUID,
) (map[id.UUID]storedCompletionEvent, error) {
	rows, err := r.db.QueryContext(
		ctx,
		`SELECT event_version, source_revision, payload_json
		 FROM domain_events
		 WHERE aggregate_type = ?
		   AND aggregate_id = ?
		   AND event_type = ?
		 ORDER BY occurred_at_ms, id;`,
		taskCompletionAggregateType,
		taskID.Bytes(),
		taskCompletedEventType,
	)
	if err != nil {
		return nil, fmt.Errorf("query Task completion snapshot events: %w", err)
	}
	defer rows.Close()

	result := make(map[id.UUID]storedCompletionEvent)
	for rows.Next() {
		var (
			eventVersion   int
			sourceRevision int64
			payloadJSON    string
		)
		if err := rows.Scan(&eventVersion, &sourceRevision, &payloadJSON); err != nil {
			return nil, fmt.Errorf("scan Task completion event: %w", err)
		}

		var payload taskCompletionEventPayload
		if err := json.Unmarshal([]byte(payloadJSON), &payload); err != nil {
			return nil, fmt.Errorf("decode Task completion event payload: %w", err)
		}
		decisionID := payload.Decision.ID
		if decisionID.IsZero() {
			return nil, errors.New("Task completion event contains an invalid decision ID")
		}
		if _, exists := result[decisionID]; exists {
			return nil, fmt.Errorf(
				"duplicate Task completion snapshot event for decision %s",
				decisionID.String(),
			)
		}
		result[decisionID] = storedCompletionEvent{
			eventVersion:   eventVersion,
			sourceRevision: sourceRevision,
			payload:        payload,
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate Task completion events: %w", err)
	}
	return result, nil
}

func (r *CompletionRepository) readCompletionItemProjections(
	ctx context.Context,
	taskID id.UUID,
) (map[id.UUID][]storedCompletionItem, error) {
	rows, err := r.db.QueryContext(
		ctx,
		`SELECT decision_id, item_id, item_revision, disposition
		 FROM task_completion_decision_items
		 WHERE task_id = ?
		 ORDER BY decision_id, item_id;`,
		taskID.Bytes(),
	)
	if err != nil {
		return nil, fmt.Errorf("query completion checklist projections: %w", err)
	}
	defer rows.Close()

	result := make(map[id.UUID][]storedCompletionItem)
	for rows.Next() {
		var (
			rawDecisionID []byte
			rawItemID     []byte
			revision      int64
			disposition   string
		)
		if err := rows.Scan(
			&rawDecisionID,
			&rawItemID,
			&revision,
			&disposition,
		); err != nil {
			return nil, fmt.Errorf("scan completion checklist projection: %w", err)
		}
		decisionID, err := uuidFromBytes(rawDecisionID)
		if err != nil {
			return nil, fmt.Errorf("decode completion decision ID: %w", err)
		}
		itemID, err := uuidFromBytes(rawItemID)
		if err != nil {
			return nil, fmt.Errorf("decode completion item ID: %w", err)
		}
		result[decisionID] = append(result[decisionID], storedCompletionItem{
			id:          itemID,
			revision:    revision,
			disposition: disposition,
		})
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate completion checklist projections: %w", err)
	}
	return result, nil
}

func insertCompletionItemProjections(
	ctx context.Context,
	tx *sql.Tx,
	decision domain.TaskCompletionDecisionSnapshot,
) error {
	outstanding := uuidSet(decision.OutstandingRequiredIDs)
	waived := uuidSet(decision.WaivedRequiredIDs)
	optional := uuidSet(decision.OptionalOutstandingIDs)

	for _, item := range decision.ChecklistItems {
		disposition := "not_outstanding"
		switch {
		case outstanding[item.ID]:
			disposition = "outstanding_required"
		case waived[item.ID]:
			disposition = "waived_required"
		case optional[item.ID]:
			disposition = "optional_outstanding"
		}

		_, err := tx.ExecContext(
			ctx,
			`INSERT INTO task_completion_decision_items (
				decision_id, task_id, item_id, item_revision, disposition
			) VALUES (?, ?, ?, ?, ?);`,
			decision.ID.Bytes(),
			decision.TaskID.Bytes(),
			item.ID.Bytes(),
			item.Revision,
			disposition,
		)
		if err != nil {
			return fmt.Errorf("insert completion checklist snapshot item: %w", err)
		}
	}
	return nil
}

func verifyCompletionItemProjection(
	taskID id.UUID,
	decision domain.TaskCompletionDecisionSnapshot,
	stored []storedCompletionItem,
) error {
	if decision.TaskID != taskID || len(decision.ChecklistItems) != len(stored) {
		return domain.ErrTaskCompletionReviewMismatch
	}

	byID := make(map[id.UUID]storedCompletionItem, len(stored))
	for _, item := range stored {
		if _, exists := byID[item.id]; exists {
			return domain.ErrTaskCompletionReviewMismatch
		}
		byID[item.id] = item
	}

	outstanding := uuidSet(decision.OutstandingRequiredIDs)
	waived := uuidSet(decision.WaivedRequiredIDs)
	optional := uuidSet(decision.OptionalOutstandingIDs)
	for _, snapshot := range decision.ChecklistItems {
		storedItem, exists := byID[snapshot.ID]
		if !exists || storedItem.revision != snapshot.Revision {
			return domain.ErrTaskCompletionReviewMismatch
		}

		expectedDisposition := "not_outstanding"
		switch {
		case outstanding[snapshot.ID]:
			expectedDisposition = "outstanding_required"
		case waived[snapshot.ID]:
			expectedDisposition = "waived_required"
		case optional[snapshot.ID]:
			expectedDisposition = "optional_outstanding"
		}
		if storedItem.disposition != expectedDisposition {
			return domain.ErrTaskCompletionReviewMismatch
		}
	}
	return nil
}

func normalizeDefinitionItemVersions(
	values []ports.DefinitionItemVersion,
) ([]ports.DefinitionItemVersion, error) {
	result := append([]ports.DefinitionItemVersion(nil), values...)
	for _, value := range result {
		if value.ItemID.IsZero() || value.Revision < 1 {
			return nil, domain.ErrTaskCompletionReviewMismatch
		}
	}
	sort.Slice(result, func(i, j int) bool {
		return result[i].ItemID.String() < result[j].ItemID.String()
	})
	for i := 1; i < len(result); i++ {
		if result[i-1].ItemID == result[i].ItemID {
			return nil, domain.ErrTaskCompletionReviewMismatch
		}
	}
	return result, nil
}

func definitionItemSnapshotVersions(
	taskID id.UUID,
	items []domain.DefinitionOfDoneItemSnapshot,
) ([]ports.DefinitionItemVersion, error) {
	result := make([]ports.DefinitionItemVersion, 0, len(items))
	for _, item := range items {
		if item.TaskID != taskID || item.ID.IsZero() || item.Revision < 1 {
			return nil, domain.ErrTaskCompletionReviewMismatch
		}
		if _, err := domain.ReconstituteDefinitionOfDoneItem(item); err != nil {
			return nil, domain.ErrTaskCompletionReviewMismatch
		}
		result = append(result, ports.DefinitionItemVersion{
			ItemID:   item.ID,
			Revision: item.Revision,
		})
	}
	return normalizeDefinitionItemVersions(result)
}

func readDefinitionItemVersions(
	ctx context.Context,
	tx *sql.Tx,
	taskID id.UUID,
) ([]ports.DefinitionItemVersion, error) {
	rows, err := tx.QueryContext(
		ctx,
		`SELECT id, revision
		 FROM task_definition_items
		 WHERE task_id = ?
		 ORDER BY id;`,
		taskID.Bytes(),
	)
	if err != nil {
		return nil, fmt.Errorf("read current checklist versions: %w", err)
	}
	defer rows.Close()

	result := make([]ports.DefinitionItemVersion, 0)
	for rows.Next() {
		var rawID []byte
		var revision int64
		if err := rows.Scan(&rawID, &revision); err != nil {
			return nil, fmt.Errorf("scan current checklist version: %w", err)
		}
		itemID, err := uuidFromBytes(rawID)
		if err != nil {
			return nil, fmt.Errorf("decode current checklist item ID: %w", err)
		}
		result = append(result, ports.DefinitionItemVersion{
			ItemID:   itemID,
			Revision: revision,
		})
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate current checklist versions: %w", err)
	}
	return result, nil
}

func sameDefinitionItemVersions(
	left []ports.DefinitionItemVersion,
	right []ports.DefinitionItemVersion,
) bool {
	if len(left) != len(right) {
		return false
	}
	for i := range left {
		if left[i].ItemID != right[i].ItemID || left[i].Revision != right[i].Revision {
			return false
		}
	}
	return true
}

func uuidSet(values []id.UUID) map[id.UUID]bool {
	result := make(map[id.UUID]bool, len(values))
	for _, value := range values {
		result[value] = true
	}
	return result
}

var _ ports.TaskCompletionRepository = (*CompletionRepository)(nil)
