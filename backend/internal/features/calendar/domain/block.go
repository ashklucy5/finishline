package domain

import (
	"fmt"
	"strings"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

// CalendarBlockType describes why a period is unavailable for task allocation.
type CalendarBlockType string

const (
	CalendarBlockTypeExternalCommitment CalendarBlockType = "external_commitment"
	CalendarBlockTypeProtectedTime      CalendarBlockType = "protected_time"
	CalendarBlockTypeBreak              CalendarBlockType = "break"
	CalendarBlockTypeUnavailable        CalendarBlockType = "unavailable"
)

func (t CalendarBlockType) IsValid() bool {
	switch t {
	case CalendarBlockTypeExternalCommitment,
		CalendarBlockTypeProtectedTime,
		CalendarBlockTypeBreak,
		CalendarBlockTypeUnavailable:
		return true
	default:
		return false
	}
}

// CalendarBlockSource records how a block entered FINISHLINE.
// External calendar integrations are deliberately not implemented in this phase.
type CalendarBlockSource string

const (
	CalendarBlockSourceManual CalendarBlockSource = "manual"
	CalendarBlockSourceSystem CalendarBlockSource = "system"
)

func (s CalendarBlockSource) IsValid() bool {
	switch s {
	case CalendarBlockSourceManual, CalendarBlockSourceSystem:
		return true
	default:
		return false
	}
}

// CalendarBlock represents a time interval that is unavailable for ordinary
// task allocation. It is intentionally independent of Tasks and Projects.
//
// StartAt and EndAt are absolute instants normalized to UTC milliseconds.
// TimeZone is the IANA zone used to interpret and display the interval locally.
// Intervals use half-open semantics: [StartAt, EndAt).
type CalendarBlock struct {
	id          id.UUID
	title       string
	description string
	blockType   CalendarBlockType
	source      CalendarBlockSource
	startAt     time.Time
	endAt       time.Time
	timeZone    string
	createdAt   time.Time
	updatedAt   time.Time
	revision    int64
	deletedAt   *time.Time
}

// CreateParams contains the user-supplied details for a calendar block.
type CreateParams struct {
	Title       string
	Description string
	BlockType   CalendarBlockType
	Source      CalendarBlockSource
	StartAt     time.Time
	EndAt       time.Time
	TimeZone    string
}

// UpdateParams contains mutable calendar block details.
type UpdateParams struct {
	Title       string
	Description string
	BlockType   CalendarBlockType
	Source      CalendarBlockSource
	StartAt     time.Time
	EndAt       time.Time
	TimeZone    string
}

// Snapshot is the complete persistence-neutral calendar block state.
type Snapshot struct {
	ID          id.UUID
	Title       string
	Description string
	BlockType   CalendarBlockType
	Source      CalendarBlockSource
	StartAt     time.Time
	EndAt       time.Time
	TimeZone    string
	CreatedAt   time.Time
	UpdatedAt   time.Time
	Revision    int64
	DeletedAt   *time.Time
}

type normalizedDetails struct {
	title       string
	description string
	blockType   CalendarBlockType
	source      CalendarBlockSource
	startAt     time.Time
	endAt       time.Time
	timeZone    string
}

// NewCalendarBlock creates a new independent calendar block.
func NewCalendarBlock(
	blockID id.UUID,
	params CreateParams,
	now time.Time,
) (*CalendarBlock, error) {
	if blockID.IsZero() {
		return nil, ErrInvalidCalendarBlockID
	}
	if now.IsZero() {
		return nil, ErrInvalidCalendarBlockTimestamp
	}

	details, err := normalizeDetails(params)
	if err != nil {
		return nil, err
	}

	timestamp := normalizeTimestamp(now)

	return &CalendarBlock{
		id:          blockID,
		title:       details.title,
		description: details.description,
		blockType:   details.blockType,
		source:      details.source,
		startAt:     details.startAt,
		endAt:       details.endAt,
		timeZone:    details.timeZone,
		createdAt:   timestamp,
		updatedAt:   timestamp,
		revision:    1,
	}, nil
}

// ReconstituteCalendarBlock restores a block from persisted state.
func ReconstituteCalendarBlock(snapshot Snapshot) (*CalendarBlock, error) {
	if snapshot.ID.IsZero() {
		return nil, ErrInvalidCalendarBlockID
	}
	if snapshot.Revision < 1 {
		return nil, fmt.Errorf(
			"%w: %d",
			ErrInvalidCalendarBlockRevision,
			snapshot.Revision,
		)
	}
	if snapshot.CreatedAt.IsZero() || snapshot.UpdatedAt.IsZero() {
		return nil, ErrInvalidCalendarBlockTimestamp
	}

	createdAt := normalizeTimestamp(snapshot.CreatedAt)
	updatedAt := normalizeTimestamp(snapshot.UpdatedAt)
	if updatedAt.Before(createdAt) {
		return nil, ErrInvalidCalendarBlockTimestamp
	}

	details, err := normalizeDetails(CreateParams{
		Title:       snapshot.Title,
		Description: snapshot.Description,
		BlockType:   snapshot.BlockType,
		Source:      snapshot.Source,
		StartAt:     snapshot.StartAt,
		EndAt:       snapshot.EndAt,
		TimeZone:    snapshot.TimeZone,
	})
	if err != nil {
		return nil, err
	}

	deletedAt := normalizeOptionalTimestamp(snapshot.DeletedAt)
	if deletedAt != nil &&
		(deletedAt.Before(createdAt) || deletedAt.After(updatedAt)) {
		return nil, ErrInvalidCalendarBlockTimestamp
	}

	return &CalendarBlock{
		id:          snapshot.ID,
		title:       details.title,
		description: details.description,
		blockType:   details.blockType,
		source:      details.source,
		startAt:     details.startAt,
		endAt:       details.endAt,
		timeZone:    details.timeZone,
		createdAt:   createdAt,
		updatedAt:   updatedAt,
		revision:    snapshot.Revision,
		deletedAt:   deletedAt,
	}, nil
}

// Validate checks both the business details and persistence metadata.
func (b *CalendarBlock) Validate() error {
	if b == nil {
		return ErrCalendarBlockRequired
	}
	if b.id.IsZero() {
		return ErrInvalidCalendarBlockID
	}
	if b.revision < 1 {
		return ErrInvalidCalendarBlockRevision
	}
	if b.createdAt.IsZero() || b.updatedAt.IsZero() ||
		b.updatedAt.Before(b.createdAt) {
		return ErrInvalidCalendarBlockTimestamp
	}

	if _, err := normalizeDetails(CreateParams{
		Title:       b.title,
		Description: b.description,
		BlockType:   b.blockType,
		Source:      b.source,
		StartAt:     b.startAt,
		EndAt:       b.endAt,
		TimeZone:    b.timeZone,
	}); err != nil {
		return err
	}

	if b.deletedAt != nil &&
		(b.deletedAt.Before(b.createdAt) || b.deletedAt.After(b.updatedAt)) {
		return ErrInvalidCalendarBlockTimestamp
	}

	return nil
}

// UpdateDetails changes the block's descriptive and temporal attributes.
// A no-op update does not increment the revision.
func (b *CalendarBlock) UpdateDetails(
	params UpdateParams,
	now time.Time,
) error {
	if b == nil {
		return ErrCalendarBlockRequired
	}
	if b.IsArchived() {
		return ErrCalendarBlockArchived
	}

	details, err := normalizeDetails(CreateParams(params))
	if err != nil {
		return err
	}

	if b.title == details.title &&
		b.description == details.description &&
		b.blockType == details.blockType &&
		b.source == details.source &&
		b.startAt.Equal(details.startAt) &&
		b.endAt.Equal(details.endAt) &&
		b.timeZone == details.timeZone {
		return nil
	}

	if err := b.touch(now); err != nil {
		return err
	}

	b.title = details.title
	b.description = details.description
	b.blockType = details.blockType
	b.source = details.source
	b.startAt = details.startAt
	b.endAt = details.endAt
	b.timeZone = details.timeZone

	return nil
}

// Archive soft-deletes the block while preserving its history.
func (b *CalendarBlock) Archive(now time.Time) error {
	if b == nil {
		return ErrCalendarBlockRequired
	}
	if b.IsArchived() {
		return nil
	}
	if err := b.touch(now); err != nil {
		return err
	}

	timestamp := b.updatedAt
	b.deletedAt = &timestamp
	return nil
}

// Restore reactivates an archived calendar block.
func (b *CalendarBlock) Restore(now time.Time) error {
	if b == nil {
		return ErrCalendarBlockRequired
	}
	if !b.IsArchived() {
		return ErrCalendarBlockNotArchived
	}
	if err := b.touch(now); err != nil {
		return err
	}

	b.deletedAt = nil
	return nil
}

// Snapshot returns an independent copy of the complete block state.
func (b *CalendarBlock) Snapshot() Snapshot {
	if b == nil {
		return Snapshot{}
	}

	return Snapshot{
		ID:          b.id,
		Title:       b.title,
		Description: b.description,
		BlockType:   b.blockType,
		Source:      b.source,
		StartAt:     b.startAt,
		EndAt:       b.endAt,
		TimeZone:    b.timeZone,
		CreatedAt:   b.createdAt,
		UpdatedAt:   b.updatedAt,
		Revision:    b.revision,
		DeletedAt:   cloneTimestamp(b.deletedAt),
	}
}

func (b *CalendarBlock) Clone() *CalendarBlock {
	if b == nil {
		return nil
	}

	return &CalendarBlock{
		id:          b.id,
		title:       b.title,
		description: b.description,
		blockType:   b.blockType,
		source:      b.source,
		startAt:     b.startAt,
		endAt:       b.endAt,
		timeZone:    b.timeZone,
		createdAt:   b.createdAt,
		updatedAt:   b.updatedAt,
		revision:    b.revision,
		deletedAt:   cloneTimestamp(b.deletedAt),
	}
}

func (b *CalendarBlock) ID() id.UUID {
	if b == nil {
		return id.UUID{}
	}
	return b.id
}

func (b *CalendarBlock) Title() string {
	if b == nil {
		return ""
	}
	return b.title
}

func (b *CalendarBlock) Description() string {
	if b == nil {
		return ""
	}
	return b.description
}

func (b *CalendarBlock) BlockType() CalendarBlockType {
	if b == nil {
		return ""
	}
	return b.blockType
}

func (b *CalendarBlock) Source() CalendarBlockSource {
	if b == nil {
		return ""
	}
	return b.source
}

func (b *CalendarBlock) StartAt() time.Time {
	if b == nil {
		return time.Time{}
	}
	return b.startAt
}

func (b *CalendarBlock) EndAt() time.Time {
	if b == nil {
		return time.Time{}
	}
	return b.endAt
}

func (b *CalendarBlock) TimeZone() string {
	if b == nil {
		return ""
	}
	return b.timeZone
}

func (b *CalendarBlock) CreatedAt() time.Time {
	if b == nil {
		return time.Time{}
	}
	return b.createdAt
}

func (b *CalendarBlock) UpdatedAt() time.Time {
	if b == nil {
		return time.Time{}
	}
	return b.updatedAt
}

func (b *CalendarBlock) Revision() int64 {
	if b == nil {
		return 0
	}
	return b.revision
}

func (b *CalendarBlock) DeletedAt() *time.Time {
	if b == nil {
		return nil
	}
	return cloneTimestamp(b.deletedAt)
}

func (b *CalendarBlock) IsArchived() bool {
	return b != nil && b.deletedAt != nil
}

func (b *CalendarBlock) Duration() time.Duration {
	if b == nil {
		return 0
	}
	return b.endAt.Sub(b.startAt)
}

// Overlaps reports whether this active block overlaps another active block.
// Adjacent intervals do not overlap because intervals are half-open.
func (b *CalendarBlock) Overlaps(other *CalendarBlock) bool {
	if b == nil || other == nil || b.IsArchived() || other.IsArchived() {
		return false
	}

	return IntervalsOverlap(
		b.startAt,
		b.endAt,
		other.startAt,
		other.endAt,
	)
}

// OverlapsInterval reports whether this active block overlaps [startAt, endAt).
func (b *CalendarBlock) OverlapsInterval(
	startAt time.Time,
	endAt time.Time,
) bool {
	if b == nil || b.IsArchived() {
		return false
	}

	return IntervalsOverlap(b.startAt, b.endAt, startAt, endAt)
}

// IntervalsOverlap compares two half-open time intervals [start, end).
// Invalid or zero-length intervals never overlap.
func IntervalsOverlap(
	startA time.Time,
	endA time.Time,
	startB time.Time,
	endB time.Time,
) bool {
	if startA.IsZero() || endA.IsZero() ||
		startB.IsZero() || endB.IsZero() ||
		!endA.After(startA) || !endB.After(startB) {
		return false
	}

	return startA.Before(endB) && startB.Before(endA)
}

func normalizeDetails(params CreateParams) (normalizedDetails, error) {
	details := normalizedDetails{
		title:       strings.TrimSpace(params.Title),
		description: strings.TrimSpace(params.Description),
		blockType:   params.BlockType,
		source:      params.Source,
		startAt:     normalizeTimestamp(params.StartAt),
		endAt:       normalizeTimestamp(params.EndAt),
		timeZone:    strings.TrimSpace(params.TimeZone),
	}

	if details.title == "" {
		return normalizedDetails{}, ErrCalendarBlockTitleRequired
	}
	if !details.blockType.IsValid() {
		return normalizedDetails{}, ErrInvalidCalendarBlockType
	}
	if !details.source.IsValid() {
		return normalizedDetails{}, ErrInvalidCalendarBlockSource
	}
	if params.StartAt.IsZero() || params.EndAt.IsZero() ||
		!details.endAt.After(details.startAt) {
		return normalizedDetails{}, ErrInvalidCalendarBlockWindow
	}
	if details.timeZone == "" || details.timeZone == "Local" {
		return normalizedDetails{}, ErrInvalidCalendarBlockTimeZone
	}
	if _, err := time.LoadLocation(details.timeZone); err != nil {
		return normalizedDetails{}, fmt.Errorf(
			"%w: %s",
			ErrInvalidCalendarBlockTimeZone,
			details.timeZone,
		)
	}

	return details, nil
}

func (b *CalendarBlock) touch(now time.Time) error {
	if now.IsZero() {
		return ErrInvalidCalendarBlockTimestamp
	}

	timestamp := normalizeTimestamp(now)
	if timestamp.Before(b.updatedAt) {
		timestamp = b.updatedAt
	}

	b.updatedAt = timestamp
	b.revision++
	return nil
}

func normalizeTimestamp(value time.Time) time.Time {
	if value.IsZero() {
		return time.Time{}
	}
	return time.UnixMilli(value.UnixMilli()).UTC()
}

func normalizeOptionalTimestamp(value *time.Time) *time.Time {
	if value == nil {
		return nil
	}
	normalized := normalizeTimestamp(*value)
	return &normalized
}

func cloneTimestamp(value *time.Time) *time.Time {
	if value == nil {
		return nil
	}
	copied := *value
	return &copied
}
