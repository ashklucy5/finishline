package domain

import (
	"fmt"
	"strings"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type DefinitionItemStatus string

const (
	DefinitionItemOpen      DefinitionItemStatus = "open"
	DefinitionItemCompleted DefinitionItemStatus = "completed"
	DefinitionItemWaived    DefinitionItemStatus = "waived"
)

func (s DefinitionItemStatus) IsValid() bool {
	switch s {
	case DefinitionItemOpen,
		DefinitionItemCompleted,
		DefinitionItemWaived:
		return true
	default:
		return false
	}
}

// DefinitionOfDoneItem represents one completion criterion for a Task.
type DefinitionOfDoneItem struct {
	id           id.UUID
	taskID       id.UUID
	title        string
	description  string
	required     bool
	position     int
	status       DefinitionItemStatus
	evidence     string
	waiverReason string

	createdAt   time.Time
	updatedAt   time.Time
	completedAt *time.Time
	waivedAt    *time.Time
	revision    int64
}

type DefinitionItemCreateParams struct {
	TaskID      id.UUID
	Title       string
	Description string
	Required    bool
	Position    int
}

type DefinitionItemUpdateParams struct {
	Title       string
	Description string
	Required    bool
	Position    int
}

type DefinitionOfDoneItemSnapshot struct {
	ID           id.UUID
	TaskID       id.UUID
	Title        string
	Description  string
	Required     bool
	Position     int
	Status       DefinitionItemStatus
	Evidence     string
	WaiverReason string

	CreatedAt   time.Time
	UpdatedAt   time.Time
	CompletedAt *time.Time
	WaivedAt    *time.Time
	Revision    int64
}

func NewDefinitionOfDoneItem(
	itemID id.UUID,
	params DefinitionItemCreateParams,
	now time.Time,
) (*DefinitionOfDoneItem, error) {
	if itemID.IsZero() {
		return nil, ErrInvalidDefinitionItemID
	}

	if params.TaskID.IsZero() {
		return nil, ErrInvalidDefinitionTaskID
	}

	if now.IsZero() {
		return nil, ErrInvalidTaskTimestamp
	}

	title := strings.TrimSpace(params.Title)
	if title == "" {
		return nil, ErrDefinitionItemTitleRequired
	}

	if params.Position < 0 {
		return nil, ErrInvalidDefinitionItemPosition
	}

	timestamp := now.UTC()

	return &DefinitionOfDoneItem{
		id:          itemID,
		taskID:      params.TaskID,
		title:       title,
		description: strings.TrimSpace(params.Description),
		required:    params.Required,
		position:    params.Position,
		status:      DefinitionItemOpen,
		createdAt:   timestamp,
		updatedAt:   timestamp,
		revision:    1,
	}, nil
}

func ReconstituteDefinitionOfDoneItem(
	snapshot DefinitionOfDoneItemSnapshot,
) (*DefinitionOfDoneItem, error) {
	if snapshot.ID.IsZero() {
		return nil, ErrInvalidDefinitionItemID
	}

	if snapshot.TaskID.IsZero() {
		return nil, ErrInvalidDefinitionTaskID
	}

	if snapshot.CreatedAt.IsZero() ||
		snapshot.UpdatedAt.IsZero() ||
		snapshot.UpdatedAt.Before(snapshot.CreatedAt) {
		return nil, ErrInvalidTaskTimestamp
	}

	if snapshot.Revision < 1 {
		return nil, fmt.Errorf(
			"invalid definition item revision: %d",
			snapshot.Revision,
		)
	}

	if strings.TrimSpace(snapshot.Title) == "" {
		return nil, ErrDefinitionItemTitleRequired
	}

	if snapshot.Position < 0 {
		return nil, ErrInvalidDefinitionItemPosition
	}

	if !snapshot.Status.IsValid() {
		return nil, ErrInvalidDefinitionItemStatus
	}

	if err := validateDefinitionItemState(snapshot); err != nil {
		return nil, err
	}

	return &DefinitionOfDoneItem{
		id:           snapshot.ID,
		taskID:       snapshot.TaskID,
		title:        strings.TrimSpace(snapshot.Title),
		description:  strings.TrimSpace(snapshot.Description),
		required:     snapshot.Required,
		position:     snapshot.Position,
		status:       snapshot.Status,
		evidence:     strings.TrimSpace(snapshot.Evidence),
		waiverReason: strings.TrimSpace(snapshot.WaiverReason),
		createdAt:    snapshot.CreatedAt.UTC(),
		updatedAt:    snapshot.UpdatedAt.UTC(),
		completedAt:  cloneTime(snapshot.CompletedAt),
		waivedAt:     cloneTime(snapshot.WaivedAt),
		revision:     snapshot.Revision,
	}, nil
}

func validateDefinitionItemState(
	snapshot DefinitionOfDoneItemSnapshot,
) error {
	switch snapshot.Status {
	case DefinitionItemOpen:
		if snapshot.CompletedAt != nil ||
			snapshot.WaivedAt != nil ||
			snapshot.Evidence != "" ||
			snapshot.WaiverReason != "" {
			return ErrInvalidDefinitionItemStatus
		}

	case DefinitionItemCompleted:
		if snapshot.CompletedAt == nil ||
			snapshot.WaivedAt != nil ||
			snapshot.WaiverReason != "" {
			return ErrInvalidDefinitionItemStatus
		}

	case DefinitionItemWaived:
		if snapshot.WaivedAt == nil ||
			snapshot.CompletedAt != nil ||
			strings.TrimSpace(snapshot.WaiverReason) == "" {
			return ErrInvalidDefinitionItemStatus
		}
	}

	if snapshot.CompletedAt != nil &&
		(snapshot.CompletedAt.Before(snapshot.CreatedAt) ||
			snapshot.CompletedAt.After(snapshot.UpdatedAt)) {
		return ErrInvalidTaskTimestamp
	}

	if snapshot.WaivedAt != nil &&
		(snapshot.WaivedAt.Before(snapshot.CreatedAt) ||
			snapshot.WaivedAt.After(snapshot.UpdatedAt)) {
		return ErrInvalidTaskTimestamp
	}

	return nil
}

// UpdateDetails changes an open criterion.
// Completed or waived criteria must first be reopened.
func (i *DefinitionOfDoneItem) UpdateDetails(
	params DefinitionItemUpdateParams,
	now time.Time,
) error {
	if i.status != DefinitionItemOpen {
		return ErrDefinitionItemNotOpen
	}

	title := strings.TrimSpace(params.Title)
	if title == "" {
		return ErrDefinitionItemTitleRequired
	}

	if params.Position < 0 {
		return ErrInvalidDefinitionItemPosition
	}

	description := strings.TrimSpace(params.Description)

	if i.title == title &&
		i.description == description &&
		i.required == params.Required &&
		i.position == params.Position {
		return nil
	}

	if err := i.touch(now); err != nil {
		return err
	}

	i.title = title
	i.description = description
	i.required = params.Required
	i.position = params.Position

	return nil
}

// Complete records explicit completion and optional supporting evidence.
func (i *DefinitionOfDoneItem) Complete(
	evidence string,
	now time.Time,
) error {
	if i.status == DefinitionItemCompleted {
		if i.evidence == strings.TrimSpace(evidence) {
			return nil
		}
		return ErrDefinitionItemNotOpen
	}

	if i.status != DefinitionItemOpen {
		return ErrDefinitionItemNotOpen
	}

	if err := i.touch(now); err != nil {
		return err
	}

	timestamp := i.updatedAt
	i.status = DefinitionItemCompleted
	i.evidence = strings.TrimSpace(evidence)
	i.completedAt = &timestamp

	return nil
}

// Waive records an explicit decision not to require this criterion.
// A reason is mandatory, including for optional criteria.
func (i *DefinitionOfDoneItem) Waive(
	reason string,
	now time.Time,
) error {
	reason = strings.TrimSpace(reason)

	if reason == "" {
		return ErrDefinitionItemWaiverReasonRequired
	}

	if i.status == DefinitionItemWaived {
		if i.waiverReason == reason {
			return nil
		}
		return ErrDefinitionItemNotOpen
	}

	if i.status != DefinitionItemOpen {
		return ErrDefinitionItemNotOpen
	}

	if err := i.touch(now); err != nil {
		return err
	}

	timestamp := i.updatedAt
	i.status = DefinitionItemWaived
	i.waiverReason = reason
	i.waivedAt = &timestamp

	return nil
}

// Reopen returns a completed or waived criterion to its open state.
func (i *DefinitionOfDoneItem) Reopen(
	now time.Time,
) error {
	if i.status == DefinitionItemOpen {
		return nil
	}

	if err := i.touch(now); err != nil {
		return err
	}

	i.status = DefinitionItemOpen
	i.evidence = ""
	i.waiverReason = ""
	i.completedAt = nil
	i.waivedAt = nil

	return nil
}

func (i *DefinitionOfDoneItem) Snapshot() DefinitionOfDoneItemSnapshot {
	return DefinitionOfDoneItemSnapshot{
		ID:           i.id,
		TaskID:       i.taskID,
		Title:        i.title,
		Description:  i.description,
		Required:     i.required,
		Position:     i.position,
		Status:       i.status,
		Evidence:     i.evidence,
		WaiverReason: i.waiverReason,
		CreatedAt:    i.createdAt,
		UpdatedAt:    i.updatedAt,
		CompletedAt:  cloneTime(i.completedAt),
		WaivedAt:     cloneTime(i.waivedAt),
		Revision:     i.revision,
	}
}

func (i *DefinitionOfDoneItem) ID() id.UUID {
	return i.id
}

func (i *DefinitionOfDoneItem) TaskID() id.UUID {
	return i.taskID
}

func (i *DefinitionOfDoneItem) Title() string {
	return i.title
}

func (i *DefinitionOfDoneItem) Description() string {
	return i.description
}

func (i *DefinitionOfDoneItem) Required() bool {
	return i.required
}

func (i *DefinitionOfDoneItem) Position() int {
	return i.position
}

func (i *DefinitionOfDoneItem) Status() DefinitionItemStatus {
	return i.status
}

func (i *DefinitionOfDoneItem) Evidence() string {
	return i.evidence
}

func (i *DefinitionOfDoneItem) WaiverReason() string {
	return i.waiverReason
}

func (i *DefinitionOfDoneItem) CreatedAt() time.Time {
	return i.createdAt
}

func (i *DefinitionOfDoneItem) UpdatedAt() time.Time {
	return i.updatedAt
}

func (i *DefinitionOfDoneItem) CompletedAt() *time.Time {
	return cloneTime(i.completedAt)
}

func (i *DefinitionOfDoneItem) WaivedAt() *time.Time {
	return cloneTime(i.waivedAt)
}

func (i *DefinitionOfDoneItem) Revision() int64 {
	return i.revision
}

func (i *DefinitionOfDoneItem) touch(now time.Time) error {
	if now.IsZero() {
		return ErrInvalidTaskTimestamp
	}

	timestamp := now.UTC()
	if timestamp.Before(i.updatedAt) {
		timestamp = i.updatedAt
	}

	i.updatedAt = timestamp
	i.revision++

	return nil
}
