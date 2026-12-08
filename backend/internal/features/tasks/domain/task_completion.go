package domain

import (
	"sort"
	"strings"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type TaskCompletionMode string

const (
	TaskCompletionNormal         TaskCompletionMode = "normal"
	TaskCompletionWithExceptions TaskCompletionMode = "with_exceptions"
)

// TaskCompletionReview describes the state of all completion criteria.
type TaskCompletionReview struct {
	TaskID                    id.UUID
	TotalItems                int
	RequiredItems             int
	CompletedRequiredItems    int
	OutstandingRequiredIDs    []id.UUID
	WaivedRequiredIDs         []id.UUID
	OptionalOutstandingIDs    []id.UUID
	CanCompleteNormally       bool
	CanCompleteWithExceptions bool
}

// ReviewTaskCompletion evaluates all Definition of Done items.
//
// Optional outstanding criteria never prevent normal completion. Required
// outstanding or waived criteria require an explicit exception decision.
func ReviewTaskCompletion(
	taskID id.UUID,
	items []*DefinitionOfDoneItem,
) (TaskCompletionReview, error) {
	if taskID.IsZero() {
		return TaskCompletionReview{}, ErrInvalidTaskID
	}

	review := TaskCompletionReview{TaskID: taskID}
	seen := make(map[id.UUID]struct{}, len(items))

	for _, item := range items {
		if item == nil || item.TaskID() != taskID {
			return TaskCompletionReview{}, ErrTaskCompletionReviewMismatch
		}

		if _, exists := seen[item.ID()]; exists {
			return TaskCompletionReview{}, ErrTaskCompletionReviewMismatch
		}
		seen[item.ID()] = struct{}{}
		review.TotalItems++

		if item.Required() {
			review.RequiredItems++
			switch item.Status() {
			case DefinitionItemCompleted:
				review.CompletedRequiredItems++
			case DefinitionItemOpen:
				review.OutstandingRequiredIDs = append(
					review.OutstandingRequiredIDs,
					item.ID(),
				)
			case DefinitionItemWaived:
				review.WaivedRequiredIDs = append(
					review.WaivedRequiredIDs,
					item.ID(),
				)
			default:
				return TaskCompletionReview{}, ErrInvalidDefinitionItemStatus
			}
		} else if item.Status() == DefinitionItemOpen {
			review.OptionalOutstandingIDs = append(
				review.OptionalOutstandingIDs,
				item.ID(),
			)
		}
	}

	sort.Slice(review.OutstandingRequiredIDs, func(i, j int) bool {
		return review.OutstandingRequiredIDs[i].String() <
			review.OutstandingRequiredIDs[j].String()
	})
	sort.Slice(review.WaivedRequiredIDs, func(i, j int) bool {
		return review.WaivedRequiredIDs[i].String() <
			review.WaivedRequiredIDs[j].String()
	})
	sort.Slice(review.OptionalOutstandingIDs, func(i, j int) bool {
		return review.OptionalOutstandingIDs[i].String() <
			review.OptionalOutstandingIDs[j].String()
	})

	review.CanCompleteNormally =
		len(review.OutstandingRequiredIDs) == 0 &&
			len(review.WaivedRequiredIDs) == 0
	review.CanCompleteWithExceptions = !review.CanCompleteNormally

	return review, nil
}

type TaskCompletionDecision struct {
	id          id.UUID
	taskID      id.UUID
	mode        TaskCompletionMode
	explanation string
	decidedAt   time.Time

	outstandingRequiredIDs []id.UUID
	waivedRequiredIDs      []id.UUID
	optionalOutstandingIDs []id.UUID
	checklistItems         []DefinitionOfDoneItemSnapshot
}

type TaskCompletionDecisionSnapshot struct {
	ID          id.UUID
	TaskID      id.UUID
	Mode        TaskCompletionMode
	Explanation string
	DecidedAt   time.Time

	OutstandingRequiredIDs []id.UUID
	WaivedRequiredIDs      []id.UUID
	OptionalOutstandingIDs []id.UUID
	ChecklistItems         []DefinitionOfDoneItemSnapshot
}

// NewTaskCompletionDecision creates an explicit completion decision and
// captures the complete checklist state used by the review.
func NewTaskCompletionDecision(
	decisionID id.UUID,
	taskID id.UUID,
	items []*DefinitionOfDoneItem,
	mode TaskCompletionMode,
	explanation string,
	now time.Time,
) (*TaskCompletionDecision, error) {
	if decisionID.IsZero() {
		return nil, ErrInvalidTaskCompletionDecisionID
	}
	if now.IsZero() {
		return nil, ErrInvalidTaskTimestamp
	}

	review, err := ReviewTaskCompletion(taskID, items)
	if err != nil {
		return nil, err
	}

	explanation = strings.TrimSpace(explanation)
	switch mode {
	case TaskCompletionNormal:
		if !review.CanCompleteNormally {
			return nil, ErrTaskCompletionCriteriaOutstanding
		}
	case TaskCompletionWithExceptions:
		if !review.CanCompleteWithExceptions {
			return nil, ErrTaskCompletionExceptionNotRequired
		}
		if explanation == "" {
			return nil, ErrTaskCompletionExceptionReasonRequired
		}
	default:
		return nil, ErrInvalidTaskCompletionMode
	}

	checklistItems := make([]DefinitionOfDoneItemSnapshot, 0, len(items))
	for _, item := range items {
		checklistItems = append(
			checklistItems,
			cloneDefinitionItemSnapshot(item.Snapshot()),
		)
	}
	sortDefinitionItemSnapshots(checklistItems)

	return &TaskCompletionDecision{
		id:          decisionID,
		taskID:      taskID,
		mode:        mode,
		explanation: explanation,
		decidedAt:   now.UTC(),

		outstandingRequiredIDs: cloneUUIDSlice(review.OutstandingRequiredIDs),
		waivedRequiredIDs:      cloneUUIDSlice(review.WaivedRequiredIDs),
		optionalOutstandingIDs: cloneUUIDSlice(review.OptionalOutstandingIDs),
		checklistItems:         checklistItems,
	}, nil
}

// ReconstituteTaskCompletionDecision restores an immutable decision.
func ReconstituteTaskCompletionDecision(
	snapshot TaskCompletionDecisionSnapshot,
) (*TaskCompletionDecision, error) {
	if snapshot.ID.IsZero() {
		return nil, ErrInvalidTaskCompletionDecisionID
	}
	if snapshot.TaskID.IsZero() {
		return nil, ErrInvalidTaskID
	}
	if snapshot.DecidedAt.IsZero() {
		return nil, ErrInvalidTaskTimestamp
	}

	switch snapshot.Mode {
	case TaskCompletionNormal:
		if len(snapshot.OutstandingRequiredIDs) != 0 ||
			len(snapshot.WaivedRequiredIDs) != 0 {
			return nil, ErrTaskCompletionReviewMismatch
		}
	case TaskCompletionWithExceptions:
		if strings.TrimSpace(snapshot.Explanation) == "" {
			return nil, ErrTaskCompletionExceptionReasonRequired
		}
		if len(snapshot.OutstandingRequiredIDs) == 0 &&
			len(snapshot.WaivedRequiredIDs) == 0 {
			return nil, ErrTaskCompletionExceptionNotRequired
		}
	default:
		return nil, ErrInvalidTaskCompletionMode
	}

	if err := validateCompletionDecisionIDs(snapshot); err != nil {
		return nil, err
	}

	checklistItems := make(
		[]DefinitionOfDoneItemSnapshot,
		0,
		len(snapshot.ChecklistItems),
	)
	for _, itemSnapshot := range snapshot.ChecklistItems {
		if itemSnapshot.TaskID != snapshot.TaskID {
			return nil, ErrTaskCompletionReviewMismatch
		}
		if _, err := ReconstituteDefinitionOfDoneItem(itemSnapshot); err != nil {
			return nil, ErrTaskCompletionReviewMismatch
		}
		checklistItems = append(
			checklistItems,
			cloneDefinitionItemSnapshot(itemSnapshot),
		)
	}
	sortDefinitionItemSnapshots(checklistItems)

	if err := validateChecklistSnapshotMembership(snapshot, checklistItems); err != nil {
		return nil, err
	}

	return &TaskCompletionDecision{
		id:          snapshot.ID,
		taskID:      snapshot.TaskID,
		mode:        snapshot.Mode,
		explanation: strings.TrimSpace(snapshot.Explanation),
		decidedAt:   snapshot.DecidedAt.UTC(),

		outstandingRequiredIDs: cloneUUIDSlice(snapshot.OutstandingRequiredIDs),
		waivedRequiredIDs:      cloneUUIDSlice(snapshot.WaivedRequiredIDs),
		optionalOutstandingIDs: cloneUUIDSlice(snapshot.OptionalOutstandingIDs),
		checklistItems:         checklistItems,
	}, nil
}

func validateCompletionDecisionIDs(
	snapshot TaskCompletionDecisionSnapshot,
) error {
	seen := make(map[id.UUID]struct{})
	groups := [][]id.UUID{
		snapshot.OutstandingRequiredIDs,
		snapshot.WaivedRequiredIDs,
		snapshot.OptionalOutstandingIDs,
	}

	for _, group := range groups {
		for _, value := range group {
			if value.IsZero() {
				return ErrTaskCompletionReviewMismatch
			}
			if _, exists := seen[value]; exists {
				return ErrTaskCompletionReviewMismatch
			}
			seen[value] = struct{}{}
		}
	}
	return nil
}

func validateChecklistSnapshotMembership(
	decision TaskCompletionDecisionSnapshot,
	items []DefinitionOfDoneItemSnapshot,
) error {
	if len(items) == 0 {
		if len(decision.OutstandingRequiredIDs) != 0 ||
			len(decision.WaivedRequiredIDs) != 0 ||
			len(decision.OptionalOutstandingIDs) != 0 {
			return ErrTaskCompletionReviewMismatch
		}
		return nil
	}

	byID := make(map[id.UUID]DefinitionOfDoneItemSnapshot, len(items))
	for _, item := range items {
		if _, exists := byID[item.ID]; exists {
			return ErrTaskCompletionReviewMismatch
		}
		byID[item.ID] = item
	}

	groups := []struct {
		ids      []id.UUID
		required bool
		status   DefinitionItemStatus
	}{
		{decision.OutstandingRequiredIDs, true, DefinitionItemOpen},
		{decision.WaivedRequiredIDs, true, DefinitionItemWaived},
		{decision.OptionalOutstandingIDs, false, DefinitionItemOpen},
	}

	for _, group := range groups {
		for _, itemID := range group.ids {
			item, exists := byID[itemID]
			if !exists || item.Required != group.required || item.Status != group.status {
				return ErrTaskCompletionReviewMismatch
			}
		}
	}

	return nil
}

func (d *TaskCompletionDecision) Snapshot() TaskCompletionDecisionSnapshot {
	checklistItems := make(
		[]DefinitionOfDoneItemSnapshot,
		0,
		len(d.checklistItems),
	)
	for _, item := range d.checklistItems {
		checklistItems = append(
			checklistItems,
			cloneDefinitionItemSnapshot(item),
		)
	}

	return TaskCompletionDecisionSnapshot{
		ID:          d.id,
		TaskID:      d.taskID,
		Mode:        d.mode,
		Explanation: d.explanation,
		DecidedAt:   d.decidedAt,

		OutstandingRequiredIDs: cloneUUIDSlice(d.outstandingRequiredIDs),
		WaivedRequiredIDs:      cloneUUIDSlice(d.waivedRequiredIDs),
		OptionalOutstandingIDs: cloneUUIDSlice(d.optionalOutstandingIDs),
		ChecklistItems:         checklistItems,
	}
}

func (d *TaskCompletionDecision) ID() id.UUID {
	return d.id
}

func (d *TaskCompletionDecision) TaskID() id.UUID {
	return d.taskID
}

func (d *TaskCompletionDecision) Mode() TaskCompletionMode {
	return d.mode
}

func (d *TaskCompletionDecision) Explanation() string {
	return d.explanation
}

func (d *TaskCompletionDecision) DecidedAt() time.Time {
	return d.decidedAt
}

func (d *TaskCompletionDecision) OutstandingRequiredIDs() []id.UUID {
	return cloneUUIDSlice(d.outstandingRequiredIDs)
}

func (d *TaskCompletionDecision) WaivedRequiredIDs() []id.UUID {
	return cloneUUIDSlice(d.waivedRequiredIDs)
}

func (d *TaskCompletionDecision) OptionalOutstandingIDs() []id.UUID {
	return cloneUUIDSlice(d.optionalOutstandingIDs)
}

// ChecklistItems returns deep copies of the exact checklist state reviewed
// when the completion decision was created.
func (d *TaskCompletionDecision) ChecklistItems() []DefinitionOfDoneItemSnapshot {
	result := make([]DefinitionOfDoneItemSnapshot, 0, len(d.checklistItems))
	for _, item := range d.checklistItems {
		result = append(result, cloneDefinitionItemSnapshot(item))
	}
	return result
}

func cloneDefinitionItemSnapshot(
	value DefinitionOfDoneItemSnapshot,
) DefinitionOfDoneItemSnapshot {
	return DefinitionOfDoneItemSnapshot{
		ID:           value.ID,
		TaskID:       value.TaskID,
		Title:        value.Title,
		Description:  value.Description,
		Required:     value.Required,
		Position:     value.Position,
		Status:       value.Status,
		Evidence:     value.Evidence,
		WaiverReason: value.WaiverReason,
		CreatedAt:    value.CreatedAt,
		UpdatedAt:    value.UpdatedAt,
		CompletedAt:  cloneTime(value.CompletedAt),
		WaivedAt:     cloneTime(value.WaivedAt),
		Revision:     value.Revision,
	}
}

func sortDefinitionItemSnapshots(items []DefinitionOfDoneItemSnapshot) {
	sort.Slice(items, func(i, j int) bool {
		if items[i].Position != items[j].Position {
			return items[i].Position < items[j].Position
		}
		if !items[i].CreatedAt.Equal(items[j].CreatedAt) {
			return items[i].CreatedAt.Before(items[j].CreatedAt)
		}
		return items[i].ID.String() < items[j].ID.String()
	})
}

func cloneUUIDSlice(values []id.UUID) []id.UUID {
	if values == nil {
		return nil
	}
	result := make([]id.UUID, len(values))
	copy(result, values)
	return result
}
