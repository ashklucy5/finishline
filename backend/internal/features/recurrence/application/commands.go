package application

import (
	"github.com/ashklucy5/finishline/backend/internal/features/recurrence/domain"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type CreateSeriesCommand struct {
	TemplateTaskID id.UUID
	Rule           domain.RecurrenceRule
	Schedule       domain.RecurrenceSchedule
}

type SeriesCommand struct {
	SeriesID         id.UUID
	ExpectedRevision int64
}

type RecordOccurrenceCommand struct {
	SeriesID         id.UUID
	TaskID           id.UUID
	OccurrenceKey    string
	ExpectedRevision int64
}
