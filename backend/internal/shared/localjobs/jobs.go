package localjobs

import (
	"context"
	"errors"

	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

const (
	DocumentIndex          = "document_index"
	DocumentPayloadVersion = 1

	Pending   = "pending"
	Leased    = "leased"
	Completed = "completed"
	Failed    = "failed"
	Cancelled = "cancelled"
	Retry     = "retry"
)

var ErrLeaseLost = errors.New(
	"local job lease expired or replaced",
)

type Job struct {
	ID               id.UUID
	Kind             string
	PayloadVersion   int
	SubjectID        id.UUID
	SourceRevision   int64
	ProcessorVersion int
	Status           string
	AvailableAtMS    int64
	LeaseUntilMS     *int64
	Attempts         int
	MaxAttempts      int
	LastErrorCode    string
	CreatedAtMS      int64
	UpdatedAtMS      int64
	FinishedAtMS     *int64
}

type Lease struct {
	Job   Job
	Token id.UUID `json:"-"`
}

type Store interface {
	ClaimDocument(context.Context) (*Lease, error)

	Finish(
		context.Context,
		Lease,
		string,
		string,
	) (string, error)

	List(context.Context, int) ([]Job, error)
}
