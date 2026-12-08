package domain

import (
	"time"

	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

func NewOccurrence(
	seriesID id.UUID,
	taskID id.UUID,
	key string,
	scheduledAt time.Time,
	generatedAt time.Time,
	sequence int,
) (*Occurrence, error) {
	if seriesID.IsZero() {
		return nil, ErrInvalidSeriesID
	}

	if taskID.IsZero() {
		return nil, ErrInvalidOccurrenceTaskID
	}

	if _, err := parseOccurrenceKeyDate(key); err != nil {
		return nil, err
	}

	if scheduledAt.IsZero() || generatedAt.IsZero() {
		return nil, ErrInvalidSeriesTimestamp
	}

	if sequence < 1 {
		return nil, ErrInvalidOccurrenceKey
	}

	return &Occurrence{
		SeriesID:    seriesID,
		TaskID:      taskID,
		Key:         key,
		ScheduledAt: scheduledAt.UTC(),
		GeneratedAt: generatedAt.UTC(),
		Sequence:    sequence,
	}, nil
}

func ReconstituteOccurrence(
	value Occurrence,
) (*Occurrence, error) {
	return NewOccurrence(
		value.SeriesID,
		value.TaskID,
		value.Key,
		value.ScheduledAt,
		value.GeneratedAt,
		value.Sequence,
	)
}
