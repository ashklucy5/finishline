package application

import "github.com/ashklucy5/finishline/backend/internal/shared/id"

// GenerateOccurrenceCommand uses the intended local occurrence key
// as the idempotency key.
type GenerateOccurrenceCommand struct {
	SeriesID         id.UUID
	OccurrenceKey    string
	ExpectedRevision int64
}
