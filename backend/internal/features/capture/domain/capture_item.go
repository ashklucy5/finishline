package domain

import (
	"fmt"
	"strings"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

// CaptureItem is an unprocessed piece of input retained by the inbox.
// Its original text is immutable; interpretation and conversion happen later.
type CaptureItem struct {
	id          id.UUID
	rawText     string
	source      Source
	capturedAt  time.Time
	status      Status
	processedAt *time.Time
	createdAt   time.Time
	updatedAt   time.Time
}

type CreateParams struct {
	RawText string
	Source  Source
}

type Snapshot struct {
	ID          id.UUID
	RawText     string
	Source      Source
	CapturedAt  time.Time
	Status      Status
	ProcessedAt *time.Time
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// NewCaptureItem creates an inbox item without interpreting or rewriting it.
func NewCaptureItem(
	captureID id.UUID,
	params CreateParams,
	now time.Time,
) (*CaptureItem, error) {
	if captureID.IsZero() {
		return nil, ErrInvalidCaptureItemID
	}

	if now.IsZero() {
		return nil, ErrInvalidCaptureTimestamp
	}

	// Validate whitespace, but preserve the submitted text exactly.
	if strings.TrimSpace(params.RawText) == "" {
		return nil, ErrCaptureTextRequired
	}

	source := params.Source
	if source == "" {
		source = SourceManual
	}

	if !source.IsValid() {
		return nil, ErrInvalidCaptureSource
	}

	timestamp := now.UTC()

	return &CaptureItem{
		id:         captureID,
		rawText:    params.RawText,
		source:     source,
		capturedAt: timestamp,
		status:     StatusInbox,
		createdAt:  timestamp,
		updatedAt:  timestamp,
	}, nil
}

// ReconstituteCaptureItem restores an item from persisted state.
func ReconstituteCaptureItem(snapshot Snapshot) (*CaptureItem, error) {
	if snapshot.ID.IsZero() {
		return nil, ErrInvalidCaptureItemID
	}

	if strings.TrimSpace(snapshot.RawText) == "" {
		return nil, ErrCaptureTextRequired
	}

	if !snapshot.Source.IsValid() {
		return nil, ErrInvalidCaptureSource
	}

	if !snapshot.Status.IsValid() {
		return nil, ErrInvalidCaptureStatus
	}

	if snapshot.CapturedAt.IsZero() ||
		snapshot.CreatedAt.IsZero() ||
		snapshot.UpdatedAt.IsZero() ||
		snapshot.UpdatedAt.Before(snapshot.CreatedAt) {
		return nil, ErrInvalidCaptureTimestamp
	}

	processedAt := normalizeTimestamp(snapshot.ProcessedAt)

	if snapshot.Status == StatusProcessed && processedAt == nil {
		return nil, fmt.Errorf(
			"%w: processed item has no processed timestamp",
			ErrInvalidCaptureTimestamp,
		)
	}

	if snapshot.Status == StatusInbox && processedAt != nil {
		return nil, fmt.Errorf(
			"%w: inbox item has a processed timestamp",
			ErrInvalidCaptureTimestamp,
		)
	}

	if processedAt != nil && processedAt.Before(snapshot.CapturedAt) {
		return nil, fmt.Errorf(
			"%w: processed timestamp precedes capture timestamp",
			ErrInvalidCaptureTimestamp,
		)
	}

	return &CaptureItem{
		id:          snapshot.ID,
		rawText:     snapshot.RawText,
		source:      snapshot.Source,
		capturedAt:  snapshot.CapturedAt.UTC(),
		status:      snapshot.Status,
		processedAt: processedAt,
		createdAt:   snapshot.CreatedAt.UTC(),
		updatedAt:   snapshot.UpdatedAt.UTC(),
	}, nil
}

// ChangeStatus applies a permitted inbox lifecycle transition.
func (c *CaptureItem) ChangeStatus(next Status, now time.Time) error {
	if !next.IsValid() {
		return ErrInvalidCaptureStatus
	}

	if c.status == next {
		return nil
	}

	if !CanTransition(c.status, next) {
		return fmt.Errorf(
			"%w: %s -> %s",
			ErrInvalidCaptureTransition,
			c.status,
			next,
		)
	}

	if err := c.touch(now); err != nil {
		return err
	}

	if next == StatusProcessed {
		processedAt := c.updatedAt
		c.processedAt = &processedAt
	}

	c.status = next
	return nil
}

// Snapshot returns a safe copy of the persisted state.
func (c *CaptureItem) Snapshot() Snapshot {
	return Snapshot{
		ID:          c.id,
		RawText:     c.rawText,
		Source:      c.source,
		CapturedAt:  c.capturedAt,
		Status:      c.status,
		ProcessedAt: cloneTime(c.processedAt),
		CreatedAt:   c.createdAt,
		UpdatedAt:   c.updatedAt,
	}
}

func (c *CaptureItem) ID() id.UUID           { return c.id }
func (c *CaptureItem) RawText() string       { return c.rawText }
func (c *CaptureItem) Source() Source        { return c.source }
func (c *CaptureItem) Status() Status        { return c.status }
func (c *CaptureItem) CapturedAt() time.Time { return c.capturedAt }
func (c *CaptureItem) CreatedAt() time.Time  { return c.createdAt }
func (c *CaptureItem) UpdatedAt() time.Time  { return c.updatedAt }

func (c *CaptureItem) ProcessedAt() *time.Time {
	return cloneTime(c.processedAt)
}

func (c *CaptureItem) touch(now time.Time) error {
	if now.IsZero() {
		return ErrInvalidCaptureTimestamp
	}

	timestamp := now.UTC()

	// Persistence stores Unix milliseconds. Keep the value strictly
	// increasing at that precision so optimistic updates remain reliable.
	if timestamp.UnixMilli() <= c.updatedAt.UnixMilli() {
		timestamp = time.UnixMilli(c.updatedAt.UnixMilli() + 1).UTC()
	}

	c.updatedAt = timestamp
	return nil
}

func normalizeTimestamp(value *time.Time) *time.Time {
	if value == nil {
		return nil
	}

	normalized := value.UTC()
	return &normalized
}

func cloneTime(value *time.Time) *time.Time {
	if value == nil {
		return nil
	}

	copied := *value
	return &copied
}
