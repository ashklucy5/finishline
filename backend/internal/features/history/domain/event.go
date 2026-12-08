package domain

import (
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type AggregateType string

const (
	AggregateProject AggregateType = "project"
	AggregateTask    AggregateType = "task"
)

var (
	ErrInvalidEventID        = errors.New("invalid history event ID")
	ErrInvalidAggregate      = errors.New("invalid history aggregate")
	ErrInvalidEventType      = errors.New("invalid history event type")
	ErrInvalidEventVersion   = errors.New("invalid history event version")
	ErrInvalidSourceRevision = errors.New("invalid history source revision")
	ErrInvalidEventPayload   = errors.New("invalid history event payload")
	ErrInvalidEventTimestamp = errors.New("invalid history event timestamp")
)

type Event struct {
	id             id.UUID
	aggregateType  AggregateType
	aggregateID    id.UUID
	eventType      string
	eventVersion   int
	sourceRevision int64
	payload        json.RawMessage
	occurredAt     time.Time
}

type Snapshot struct {
	ID             id.UUID
	AggregateType  AggregateType
	AggregateID    id.UUID
	EventType      string
	EventVersion   int
	SourceRevision int64
	Payload        json.RawMessage
	OccurredAt     time.Time
}

func Reconstitute(snapshot Snapshot) (*Event, error) {
	if snapshot.ID.IsZero() {
		return nil, ErrInvalidEventID
	}

	if snapshot.AggregateType != AggregateProject &&
		snapshot.AggregateType != AggregateTask {
		return nil, ErrInvalidAggregate
	}

	if snapshot.AggregateID.IsZero() {
		return nil, ErrInvalidAggregate
	}

	if strings.TrimSpace(snapshot.EventType) == "" {
		return nil, ErrInvalidEventType
	}

	if snapshot.EventVersion < 1 {
		return nil, ErrInvalidEventVersion
	}

	if snapshot.SourceRevision < 1 {
		return nil, ErrInvalidSourceRevision
	}

	if len(snapshot.Payload) == 0 || !json.Valid(snapshot.Payload) {
		return nil, ErrInvalidEventPayload
	}

	if snapshot.OccurredAt.IsZero() {
		return nil, ErrInvalidEventTimestamp
	}

	return &Event{
		id:             snapshot.ID,
		aggregateType:  snapshot.AggregateType,
		aggregateID:    snapshot.AggregateID,
		eventType:      snapshot.EventType,
		eventVersion:   snapshot.EventVersion,
		sourceRevision: snapshot.SourceRevision,
		payload:        append(json.RawMessage(nil), snapshot.Payload...),
		occurredAt:     snapshot.OccurredAt.UTC(),
	}, nil
}

func (e *Event) Snapshot() Snapshot {
	return Snapshot{
		ID:             e.id,
		AggregateType:  e.aggregateType,
		AggregateID:    e.aggregateID,
		EventType:      e.eventType,
		EventVersion:   e.eventVersion,
		SourceRevision: e.sourceRevision,
		Payload:        append(json.RawMessage(nil), e.payload...),
		OccurredAt:     e.occurredAt,
	}
}

func (e *Event) ID() id.UUID {
	return e.id
}

func (e *Event) AggregateType() AggregateType {
	return e.aggregateType
}

func (e *Event) AggregateID() id.UUID {
	return e.aggregateID
}

func (e *Event) EventType() string {
	return e.eventType
}

func (e *Event) EventVersion() int {
	return e.eventVersion
}

func (e *Event) SourceRevision() int64 {
	return e.sourceRevision
}

func (e *Event) Payload() json.RawMessage {
	return append(json.RawMessage(nil), e.payload...)
}

func (e *Event) OccurredAt() time.Time {
	return e.occurredAt
}
