package domain

import (
	"fmt"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type RecurrenceSeriesStatus string

const (
	SeriesActive    RecurrenceSeriesStatus = "active"
	SeriesPaused    RecurrenceSeriesStatus = "paused"
	SeriesStopped   RecurrenceSeriesStatus = "stopped"
	SeriesCompleted RecurrenceSeriesStatus = "completed"
)

type SeriesCreateParams struct {
	TemplateTaskID id.UUID
	Rule           RecurrenceRule
	Schedule       RecurrenceSchedule
}

type SeriesSnapshot struct {
	ID                id.UUID
	TemplateTaskID    id.UUID
	Rule              RecurrenceRule
	Schedule          RecurrenceSchedule
	LastOccurrenceKey string
	NextOccurrenceKey string
	NextGenerationAt  *time.Time
	GeneratedCount    int
	Status            RecurrenceSeriesStatus
	Revision          int64
	CreatedAt         time.Time
	UpdatedAt         time.Time
	StoppedAt         *time.Time
}

type RecurrenceSeries struct {
	id                id.UUID
	templateTaskID    id.UUID
	rule              RecurrenceRule
	schedule          RecurrenceSchedule
	lastOccurrenceKey string
	nextOccurrenceKey string
	nextGenerationAt  *time.Time
	generatedCount    int
	status            RecurrenceSeriesStatus
	revision          int64
	createdAt         time.Time
	updatedAt         time.Time
	stoppedAt         *time.Time
}

// Occurrence is an immutable record describing a generated Task.
type Occurrence struct {
	SeriesID    id.UUID
	TaskID      id.UUID
	Key         string
	ScheduledAt time.Time
	GeneratedAt time.Time
	Sequence    int
}

func NewRecurrenceSeries(
	seriesID id.UUID,
	params SeriesCreateParams,
	now time.Time,
) (*RecurrenceSeries, error) {
	if seriesID.IsZero() {
		return nil, ErrInvalidSeriesID
	}
	if params.TemplateTaskID.IsZero() {
		return nil, ErrInvalidTemplateTaskID
	}
	if now.IsZero() {
		return nil, ErrInvalidSeriesTimestamp
	}
	if err := params.Schedule.Validate(params.Rule); err != nil {
		return nil, err
	}

	first, err := params.Schedule.FirstOccurrence(params.Rule)
	if err != nil {
		return nil, err
	}
	if first == nil {
		return nil, ErrNoScheduledOccurrence
	}

	timestamp := now.UTC()

	return &RecurrenceSeries{
		id:                seriesID,
		templateTaskID:    params.TemplateTaskID,
		rule:              params.Rule.Clone(),
		schedule:          params.Schedule.Clone(),
		nextOccurrenceKey: first.Key,
		nextGenerationAt:  cloneTime(&first.ScheduledAt),
		status:            SeriesActive,
		revision:          1,
		createdAt:         timestamp,
		updatedAt:         timestamp,
	}, nil
}

func ReconstituteRecurrenceSeries(
	snapshot SeriesSnapshot,
) (*RecurrenceSeries, error) {
	if snapshot.ID.IsZero() {
		return nil, ErrInvalidSeriesID
	}
	if snapshot.TemplateTaskID.IsZero() {
		return nil, ErrInvalidTemplateTaskID
	}
	if snapshot.CreatedAt.IsZero() ||
		snapshot.UpdatedAt.IsZero() ||
		snapshot.UpdatedAt.Before(snapshot.CreatedAt) {
		return nil, ErrInvalidSeriesTimestamp
	}
	if snapshot.Revision < 1 || snapshot.GeneratedCount < 0 {
		return nil, ErrInvalidSeriesRevision
	}
	if snapshot.Schedule.MaxOccurrences != nil &&
		snapshot.GeneratedCount > *snapshot.Schedule.MaxOccurrences {
		return nil, ErrInvalidOccurrenceLimit
	}
	if err := snapshot.Schedule.Validate(snapshot.Rule); err != nil {
		return nil, err
	}
	if !snapshot.Status.IsValid() {
		return nil, fmt.Errorf(
			"%w: invalid recurrence series status %q",
			ErrInvalidRecurrenceRule,
			snapshot.Status,
		)
	}

	if snapshot.GeneratedCount == 0 {
		if snapshot.LastOccurrenceKey != "" {
			return nil, ErrInvalidOccurrenceKey
		}
	} else {
		if snapshot.LastOccurrenceKey == "" {
			return nil, ErrInvalidOccurrenceKey
		}

		if _, err := snapshot.Schedule.ValidateOccurrenceKey(
			snapshot.Rule,
			snapshot.LastOccurrenceKey,
		); err != nil {
			return nil, err
		}
	}

	var expectedNext *OccurrenceSlot
	var err error

	if snapshot.Schedule.MaxOccurrences == nil ||
		snapshot.GeneratedCount < *snapshot.Schedule.MaxOccurrences {

		if snapshot.GeneratedCount == 0 {
			expectedNext, err = snapshot.Schedule.FirstOccurrence(
				snapshot.Rule,
			)
		} else {
			expectedNext, err = snapshot.Schedule.NextOccurrence(
				snapshot.Rule,
				snapshot.LastOccurrenceKey,
				snapshot.GeneratedCount+1,
			)
		}

		if err != nil {
			return nil, err
		}
	}

	if snapshot.Status == SeriesActive || snapshot.Status == SeriesPaused {
		if expectedNext == nil ||
			snapshot.NextOccurrenceKey == "" ||
			snapshot.NextGenerationAt == nil {
			return nil, ErrInvalidOccurrenceKey
		}

		if snapshot.NextOccurrenceKey != expectedNext.Key ||
			!snapshot.NextGenerationAt.UTC().Equal(expectedNext.ScheduledAt.UTC()) {
			return nil, ErrInvalidOccurrenceKey
		}
	} else if snapshot.NextOccurrenceKey != "" ||
		snapshot.NextGenerationAt != nil {
		return nil, ErrInvalidOccurrenceKey
	}

	if snapshot.Status == SeriesCompleted {
		if snapshot.GeneratedCount == 0 || expectedNext != nil {
			return nil, ErrInvalidOccurrenceKey
		}
	}

	if snapshot.Status == SeriesStopped {
		if snapshot.StoppedAt == nil ||
			snapshot.StoppedAt.Before(snapshot.CreatedAt) ||
			!snapshot.StoppedAt.Equal(snapshot.UpdatedAt) {
			return nil, ErrInvalidSeriesTimestamp
		}
	} else if snapshot.StoppedAt != nil {
		return nil, ErrInvalidSeriesTimestamp
	}

	return &RecurrenceSeries{
		id:                snapshot.ID,
		templateTaskID:    snapshot.TemplateTaskID,
		rule:              snapshot.Rule.Clone(),
		schedule:          snapshot.Schedule.Clone(),
		lastOccurrenceKey: snapshot.LastOccurrenceKey,
		nextOccurrenceKey: snapshot.NextOccurrenceKey,
		nextGenerationAt:  cloneTime(snapshot.NextGenerationAt),
		generatedCount:    snapshot.GeneratedCount,
		status:            snapshot.Status,
		revision:          snapshot.Revision,
		createdAt:         snapshot.CreatedAt.UTC(),
		updatedAt:         snapshot.UpdatedAt.UTC(),
		stoppedAt:         cloneTime(snapshot.StoppedAt),
	}, nil
}

func (s *RecurrenceSeries) Snapshot() SeriesSnapshot {
	return SeriesSnapshot{
		ID:                s.id,
		TemplateTaskID:    s.templateTaskID,
		Rule:              s.rule.Clone(),
		Schedule:          s.schedule.Clone(),
		LastOccurrenceKey: s.lastOccurrenceKey,
		NextOccurrenceKey: s.nextOccurrenceKey,
		NextGenerationAt:  cloneTime(s.nextGenerationAt),
		GeneratedCount:    s.generatedCount,
		Status:            s.status,
		Revision:          s.revision,
		CreatedAt:         s.createdAt,
		UpdatedAt:         s.updatedAt,
		StoppedAt:         cloneTime(s.stoppedAt),
	}
}

func (s *RecurrenceSeries) NextOccurrence() (*OccurrenceSlot, error) {
	if s.status != SeriesActive {
		return nil, ErrSeriesNotActive
	}
	if s.nextOccurrenceKey == "" || s.nextGenerationAt == nil {
		return nil, ErrSeriesExhausted
	}

	return &OccurrenceSlot{
		Key:         s.nextOccurrenceKey,
		ScheduledAt: s.nextGenerationAt.UTC(),
		Sequence:    s.generatedCount + 1,
	}, nil
}

// RecordOccurrence advances the series after the caller has atomically
// persisted the generated Task and its unique occurrence record.
//
// The repository transaction and idempotency constraint are implemented
// in the persistence batch, not by this in-memory aggregate method.
func (s *RecurrenceSeries) RecordOccurrence(
	taskID id.UUID,
	now time.Time,
) (*Occurrence, error) {
	if s.status != SeriesActive {
		return nil, ErrSeriesNotActive
	}
	if taskID.IsZero() {
		return nil, ErrInvalidOccurrenceTaskID
	}
	if now.IsZero() || now.UTC().Before(s.updatedAt) {
		return nil, ErrInvalidSeriesTimestamp
	}

	slot, err := s.NextOccurrence()
	if err != nil {
		return nil, err
	}

	occurrence := &Occurrence{
		SeriesID:    s.id,
		TaskID:      taskID,
		Key:         slot.Key,
		ScheduledAt: slot.ScheduledAt.UTC(),
		GeneratedAt: now.UTC(),
		Sequence:    slot.Sequence,
	}

	if s.revision == int64(^uint64(0)>>1) {
		return nil, ErrInvalidSeriesRevision
	}

	nextCount := s.generatedCount + 1

	var next *OccurrenceSlot

	if s.schedule.MaxOccurrences == nil ||
		nextCount < *s.schedule.MaxOccurrences {

		next, err = s.schedule.NextOccurrence(
			s.rule,
			slot.Key,
			nextCount+1,
		)
		if err != nil {
			return nil, err
		}
	}

	s.generatedCount = nextCount
	s.lastOccurrenceKey = slot.Key
	s.nextOccurrenceKey = ""
	s.nextGenerationAt = nil

	if next == nil {
		s.status = SeriesCompleted
	} else {
		s.nextOccurrenceKey = next.Key
		s.nextGenerationAt = cloneTime(&next.ScheduledAt)
	}

	s.updatedAt = now.UTC()
	s.revision++

	return occurrence, nil
}

func (s *RecurrenceSeries) Pause(now time.Time) error {
	if s.status != SeriesActive {
		return ErrSeriesNotActive
	}
	if err := s.touch(now); err != nil {
		return err
	}

	s.status = SeriesPaused
	return nil
}

func (s *RecurrenceSeries) Resume(now time.Time) error {
	if s.status != SeriesPaused {
		return ErrSeriesNotPaused
	}
	if s.nextOccurrenceKey == "" || s.nextGenerationAt == nil {
		return ErrSeriesExhausted
	}
	if err := s.touch(now); err != nil {
		return err
	}

	s.status = SeriesActive
	return nil
}

func (s *RecurrenceSeries) Stop(now time.Time) error {
	if s.status != SeriesActive && s.status != SeriesPaused {
		return ErrSeriesNotActive
	}
	if err := s.touch(now); err != nil {
		return err
	}

	s.status = SeriesStopped
	s.nextOccurrenceKey = ""
	s.nextGenerationAt = nil

	stoppedAt := now.UTC()
	s.stoppedAt = &stoppedAt

	return nil
}

func (s *RecurrenceSeries) ID() id.UUID {
	return s.id
}

func (s *RecurrenceSeries) TemplateTaskID() id.UUID {
	return s.templateTaskID
}

func (s *RecurrenceSeries) Rule() RecurrenceRule {
	return s.rule.Clone()
}

func (s *RecurrenceSeries) Schedule() RecurrenceSchedule {
	return s.schedule.Clone()
}

func (s *RecurrenceSeries) Status() RecurrenceSeriesStatus {
	return s.status
}

func (s *RecurrenceSeries) Revision() int64 {
	return s.revision
}

func (s *RecurrenceSeries) GeneratedCount() int {
	return s.generatedCount
}

func (s *RecurrenceSeries) LastOccurrenceKey() string {
	return s.lastOccurrenceKey
}

func (s *RecurrenceSeries) NextOccurrenceKey() string {
	return s.nextOccurrenceKey
}

func (s *RecurrenceSeries) NextGenerationAt() *time.Time {
	return cloneTime(s.nextGenerationAt)
}

func (s *RecurrenceSeries) touch(now time.Time) error {
	if now.IsZero() || now.UTC().Before(s.updatedAt) {
		return ErrInvalidSeriesTimestamp
	}
	if s.revision == int64(^uint64(0)>>1) {
		return ErrInvalidSeriesRevision
	}

	s.updatedAt = now.UTC()
	s.revision++

	return nil
}

func (s RecurrenceSeriesStatus) IsValid() bool {
	return s == SeriesActive ||
		s == SeriesPaused ||
		s == SeriesStopped ||
		s == SeriesCompleted
}

func cloneTime(value *time.Time) *time.Time {
	if value == nil {
		return nil
	}

	copied := value.UTC()
	return &copied
}
