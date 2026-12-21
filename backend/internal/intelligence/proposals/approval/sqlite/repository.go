package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	capturedomain "github.com/ashklucy5/finishline/backend/internal/features/capture/domain"
	capturesqlite "github.com/ashklucy5/finishline/backend/internal/features/capture/infrastructure/sqlite"
	historydomain "github.com/ashklucy5/finishline/backend/internal/features/history/domain"
	historysqlite "github.com/ashklucy5/finishline/backend/internal/features/history/infrastructure/sqlite"
	historyports "github.com/ashklucy5/finishline/backend/internal/features/history/ports"
	lifeareassqlite "github.com/ashklucy5/finishline/backend/internal/features/lifeareas/infrastructure/sqlite"
	projectsqlite "github.com/ashklucy5/finishline/backend/internal/features/projects/infrastructure/sqlite"
	tasksqlite "github.com/ashklucy5/finishline/backend/internal/features/tasks/infrastructure/sqlite"
	approval "github.com/ashklucy5/finishline/backend/internal/intelligence/proposals/approval"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

const proposalApprovedEventType = "proposal.approved"

type Repository struct {
	writer *sql.DB
}

func NewRepository(writer *sql.DB) (*Repository, error) {
	if writer == nil {
		return nil, errors.New(
			"proposal approval writer database is required",
		)
	}

	return &Repository{writer: writer}, nil
}

// Commit preserves the existing generic proposal approval workflow.
//
// Capture-linked proposals must use CommitReviewedCapture so their
// source and reviewed planning inputs are regenerated transactionally.
func (r *Repository) Commit(
	ctx context.Context,
	request approval.CommitRequest,
) (approval.CommitResult, error) {
	if ctx == nil || r == nil || r.writer == nil {
		return approval.CommitResult{}, approval.ErrInvalidApproval
	}

	if err := ctx.Err(); err != nil {
		return approval.CommitResult{}, err
	}

	if request.CaptureReview != nil ||
		len(request.Dependencies) != 0 {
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

	result, found, err := findApprovalResult(
		ctx,
		tx,
		request.ProposalID,
		request.ProposalRevision,
		nil,
	)
	if err != nil {
		return approval.CommitResult{}, err
	}

	if found {
		return result, nil
	}

	if err := validateSourceRevisions(
		ctx,
		tx,
		request.Proposal.SourceRevisions,
	); err != nil {
		return approval.CommitResult{}, err
	}

	return persistApproval(
		ctx,
		tx,
		request,
		nil,
	)
}

// CommitReviewedCapture owns the transaction from source retrieval
// until the approved project and capture lifecycle are committed.
func (r *Repository) CommitReviewedCapture(
	ctx context.Context,
	command approval.CaptureApprovalCommand,
) (approval.CommitResult, error) {
	if ctx == nil || r == nil || r.writer == nil {
		return approval.CommitResult{}, approval.ErrInvalidApproval
	}

	if err := ctx.Err(); err != nil {
		return approval.CommitResult{}, err
	}

	command, err := approval.NormalizeCaptureApprovalCommand(
		command,
	)
	if err != nil {
		return approval.CommitResult{}, err
	}

	tx, err := r.writer.BeginTx(ctx, nil)
	if err != nil {
		return approval.CommitResult{}, fmt.Errorf(
			"begin reviewed capture approval: %w",
			err,
		)
	}
	defer tx.Rollback()

	// Retries remain retrievable after the original capture
	// has been processed or archived.
	result, found, err := findApprovalResult(
		ctx,
		tx,
		command.ProposalID,
		command.ExpectedRevision,
		&command,
	)
	if err != nil {
		return approval.CommitResult{}, err
	}

	if found {
		return result, nil
	}

	item, err := capturesqlite.FindCaptureInTransaction(
		ctx,
		tx,
		command.CaptureID,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return approval.CommitResult{},
			approval.ErrSourceRevisionConflict
	}

	if err != nil {
		return approval.CommitResult{}, err
	}

	// Regeneration occurs inside the writer transaction.
	// The source state and digest cannot become stale between
	// regeneration and canonical writes.
	request, err := approval.PrepareReviewedCaptureCommit(
		item,
		command,
	)
	if err != nil {
		return approval.CommitResult{}, err
	}

	if err := validateCommitRequest(request); err != nil {
		return approval.CommitResult{}, err
	}

	if request.CaptureReview == nil ||
		request.CaptureReview.CaptureID != item.ID().String() ||
		request.CaptureReview.SourceRevision != item.UpdatedAt().UnixMilli() {
		return approval.CommitResult{},
			approval.ErrSourceRevisionConflict
	}

	// This approval type is intentionally restricted to the
	// single canonical capture source established above.
	if len(request.Proposal.SourceRevisions) != 1 {
		return approval.CommitResult{},
			approval.ErrInvalidApprovalPlan
	}

	source := request.Proposal.SourceRevisions[0]

	if source.EntityType != "capture_item" ||
		source.EntityID != item.ID().String() ||
		source.Revision != item.UpdatedAt().UnixMilli() {
		return approval.CommitResult{},
			approval.ErrSourceRevisionConflict
	}

	checkedAreas := make(map[id.UUID]bool)

	for _, committed := range request.Tasks {
		area := committed.Task.LifeAreaID()

		if area == nil || checkedAreas[*area] {
			continue
		}

		_, err := lifeareassqlite.LifeAreaRevisionInTransaction(
			ctx,
			tx,
			*area,
		)

		if errors.Is(err, sql.ErrNoRows) {
			return approval.CommitResult{}, fmt.Errorf(
				"%w: selected life area no longer exists or is archived",
				approval.ErrSourceRevisionConflict,
			)
		}

		if err != nil {
			return approval.CommitResult{}, err
		}

		checkedAreas[*area] = true
	}

	return persistApproval(
		ctx,
		tx,
		request,
		item,
	)
}

func findApprovalResult(
	ctx context.Context,
	tx *sql.Tx,
	proposalID id.UUID,
	revision int64,
	captureCommand *approval.CaptureApprovalCommand,
) (approval.CommitResult, bool, error) {
	event, err := historysqlite.FindByIdempotencyKeyInTransaction(
		ctx,
		tx,
		proposalApprovedEventType,
		proposalID.String(),
	)

	if errors.Is(err, historyports.ErrHistoryNotFound) {
		return approval.CommitResult{}, false, nil
	}

	if err != nil {
		return approval.CommitResult{}, false, fmt.Errorf(
			"check previous proposal approval: %w",
			err,
		)
	}

	result, err := decodeApprovalEvent(
		event,
		proposalID,
		revision,
		captureCommand,
	)
	if err != nil {
		return approval.CommitResult{}, false, err
	}

	result.AlreadyCommitted = true

	return result, true, nil
}

// persistApproval is the shared canonical write path.
//
// Both ordinary proposal approvals and reviewed capture approvals
// use this function. The caller owns rollback on any error.
func persistApproval(
	ctx context.Context,
	tx *sql.Tx,
	request approval.CommitRequest,
	captureItem *capturedomain.CaptureItem,
) (approval.CommitResult, error) {
	if (request.CaptureReview == nil) != (captureItem == nil) {
		return approval.CommitResult{}, approval.ErrInvalidApproval
	}

	// Create the canonical Project.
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

	// Create the canonical Milestones.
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

	// Create the canonical Tasks, including reviewed estimates.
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

	// All dependency endpoints belong to the newly created,
	// previously validated project graph.
	for index := range request.Dependencies {
		if err := tasksqlite.CreateDependencyInTransaction(
			ctx,
			tx,
			&request.Dependencies[index],
		); err != nil {
			return approval.CommitResult{}, err
		}
	}

	// Mark the original capture processed only within the
	// transaction that creates the approved canonical records.
	if captureItem != nil {
		if err := capturesqlite.ProcessCaptureInTransaction(
			ctx,
			tx,
			captureItem,
			request.CommittedAt,
		); err != nil {
			return approval.CommitResult{}, err
		}
	}

	// Preserve the proposal, review evidence, approval history
	// and proposal-local to canonical ID mappings.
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

	if err := tx.Commit(); err != nil {
		return approval.CommitResult{}, fmt.Errorf(
			"commit approved proposal transaction: %w",
			err,
		)
	}

	return resultFromPayload(payload, false), nil
}
