package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	approval "github.com/ashklucy5/finishline/backend/internal/intelligence/proposals/approval"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"

	historydomain "github.com/ashklucy5/finishline/backend/internal/features/history/domain"
	historysqlite "github.com/ashklucy5/finishline/backend/internal/features/history/infrastructure/sqlite"
	historyports "github.com/ashklucy5/finishline/backend/internal/features/history/ports"

	projectsqlite "github.com/ashklucy5/finishline/backend/internal/features/projects/infrastructure/sqlite"
	tasksqlite "github.com/ashklucy5/finishline/backend/internal/features/tasks/infrastructure/sqlite"
)

const proposalApprovedEventType = "proposal.approved"

type Repository struct {
	writer *sql.DB
}

func NewRepository(writer *sql.DB) (*Repository, error) {
	if writer == nil {
		return nil, errors.New("proposal approval writer database is required")
	}

	return &Repository{writer: writer}, nil
}

// Commit atomically creates the approved canonical records and the
// corresponding approval event.
//
// The existing History event stream provides the idempotency record.
// Project and Task history triggers execute inside this same transaction.
func (r *Repository) Commit(
	ctx context.Context,
	request approval.CommitRequest,
) (approval.CommitResult, error) {
	if ctx == nil {
		return approval.CommitResult{}, errors.New("approval context cannot be nil")
	}
	if err := ctx.Err(); err != nil {
		return approval.CommitResult{}, err
	}
	if r == nil || r.writer == nil {
		return approval.CommitResult{}, approval.ErrInvalidApproval
	}

	if err := validateCommitRequest(request); err != nil {
		return approval.CommitResult{}, err
	}

	tx, err := r.writer.BeginTx(ctx, nil)
	if err != nil {
		return approval.CommitResult{}, fmt.Errorf(
			"begin atomic proposal approval: %w",
			err,
		)
	}
	defer tx.Rollback()

	// Idempotency lookup comes before source revision validation.
	// A previously committed approval remains retrievable even if
	// its original source records have subsequently changed.
	existing, err := historysqlite.FindByIdempotencyKeyInTransaction(
		ctx,
		tx,
		proposalApprovedEventType,
		request.ProposalID.String(),
	)

	if err == nil {
		result, err := decodeApprovalEvent(
			existing,
			request.ProposalID,
			request.ProposalRevision,
		)
		if err != nil {
			return approval.CommitResult{}, err
		}

		result.AlreadyCommitted = true
		return result, nil
	}

	if !errors.Is(err, historyports.ErrHistoryNotFound) {
		return approval.CommitResult{}, fmt.Errorf(
			"check previous proposal approval: %w",
			err,
		)
	}

	// Validate canonical source revisions inside the write transaction.
	if err := validateSourceRevisions(
		ctx,
		tx,
		request.Proposal.SourceRevisions,
	); err != nil {
		return approval.CommitResult{}, err
	}

	// 1. Create the Project.
	if err := projectsqlite.CreateProjectInTransaction(
		ctx,
		tx,
		request.Project,
	); err != nil {
		return approval.CommitResult{}, fmt.Errorf(
			"persist approved Project: %w",
			err,
		)
	}

	// 2. Create all Milestones.
	for _, item := range request.Milestones {
		if err := projectsqlite.CreateMilestoneInTransaction(
			ctx,
			tx,
			item.Milestone,
		); err != nil {
			return approval.CommitResult{}, fmt.Errorf(
				"persist approved Milestone %s: %w",
				item.LocalID,
				err,
			)
		}
	}

	// 3. Create all Tasks.
	for _, item := range request.Tasks {
		if err := tasksqlite.CreateInTransaction(
			ctx,
			tx,
			item.Task,
		); err != nil {
			return approval.CommitResult{}, fmt.Errorf(
				"persist approved Task %s: %w",
				item.LocalID,
				err,
			)
		}
	}

	// 4. Preserve the complete proposal and its canonical ID mappings.
	payload := makeApprovalEventPayload(request)

	payloadJSON, err := json.Marshal(payload)
	if err != nil {
		return approval.CommitResult{}, fmt.Errorf(
			"serialize proposal approval history: %w",
			err,
		)
	}

	eventID, err := id.NewUUIDv7At(request.CommittedAt)
	if err != nil {
		return approval.CommitResult{}, fmt.Errorf(
			"generate proposal approval event ID: %w",
			err,
		)
	}

	event, err := historydomain.Reconstitute(
		historydomain.Snapshot{
			ID:             eventID,
			AggregateType:  historydomain.AggregateProject,
			AggregateID:    request.Project.ID(),
			EventType:      proposalApprovedEventType,
			EventVersion:   1,
			SourceRevision: request.Project.Revision(),
			Payload:        payloadJSON,
			OccurredAt:     request.CommittedAt,
		},
	)
	if err != nil {
		return approval.CommitResult{}, fmt.Errorf(
			"construct proposal approval event: %w",
			err,
		)
	}

	if err := historysqlite.AppendInTransaction(
		ctx,
		tx,
		event,
	); err != nil {
		return approval.CommitResult{}, fmt.Errorf(
			"persist proposal approval history: %w",
			err,
		)
	}

	// 5. One commit for every canonical record and every history event.
	if err := tx.Commit(); err != nil {
		return approval.CommitResult{}, fmt.Errorf(
			"commit approved proposal transaction: %w",
			err,
		)
	}

	return resultFromPayload(payload, false), nil
}
