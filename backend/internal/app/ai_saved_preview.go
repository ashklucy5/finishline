package app

import (
	"context"
	"errors"
	"fmt"
	"time"

	taskmodule "github.com/ashklucy5/finishline/backend/internal/features/tasks"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/objective"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

var (
	ErrInvalidSavedAIObjective = errors.New(
		"invalid saved AI objective request",
	)

	ErrSavedAIObjectiveUnavailable = errors.New(
		"saved AI objective task is unavailable",
	)
)

// Only read operations are exposed to the preview service.
type SavedAIObjectiveReader interface {
	Load(
		context.Context,
		id.UUID,
	) ([]objective.JournalEntry, error)
}

type SavedAITaskReader interface {
	GetTask(
		context.Context,
		id.UUID,
	) (*taskmodule.Task, error)
}

type SavedAIObjectiveStamp struct {
	TaskID       id.UUID
	TaskRevision int64
	Journal      objective.JournalStamp
}

type SavedAIObjectiveSnapshot struct {
	Source    SavedAIObjectiveStamp
	Objective objective.Snapshot
}

type SavedAIObjectivePreviewRequest struct {
	Expected SavedAIObjectiveStamp
	Provider AIProviderChoice
	Action   AIReviewAction
	At       time.Time
}

type SavedAIObjectivePreviewResult struct {
	Source  SavedAIObjectiveStamp
	Preview AIObjectivePreviewResult
}

type SavedAIObjectivePreviewService struct {
	journals SavedAIObjectiveReader
	tasks    SavedAITaskReader
	preview  *AIObjectivePreviewService
}

func NewSavedAIObjectivePreviewService(
	journals SavedAIObjectiveReader,
	tasks SavedAITaskReader,
	preview *AIObjectivePreviewService,
) (*SavedAIObjectivePreviewService, error) {
	if journals == nil ||
		tasks == nil ||
		preview == nil {

		return nil, ErrInvalidSavedAIObjective
	}

	return &SavedAIObjectivePreviewService{
		journals: journals,
		tasks:    tasks,
		preview:  preview,
	}, nil
}

// Load returns the user's current objective and its source revision.
// It does not invoke AI or modify the journal.
func (s *SavedAIObjectivePreviewService) Load(
	ctx context.Context,
	taskID id.UUID,
) (SavedAIObjectiveSnapshot, error) {
	snapshot, _, err := s.loadCurrent(ctx, taskID)

	return snapshot, err
}

func (s *SavedAIObjectivePreviewService) loadCurrent(
	ctx context.Context,
	taskID id.UUID,
) (
	SavedAIObjectiveSnapshot,
	objective.JournalState,
	error,
) {
	if s == nil ||
		ctx == nil ||
		taskID.IsZero() {

		return SavedAIObjectiveSnapshot{},
			objective.JournalState{},
			ErrInvalidSavedAIObjective
	}

	if err := ctx.Err(); err != nil {
		return SavedAIObjectiveSnapshot{},
			objective.JournalState{},
			err
	}

	task, err := s.tasks.GetTask(ctx, taskID)

	if err != nil {
		return SavedAIObjectiveSnapshot{},
			objective.JournalState{},
			err
	}

	if task == nil ||
		task.ID() != taskID ||
		task.IsArchived() {

		return SavedAIObjectiveSnapshot{},
			objective.JournalState{},
			ErrSavedAIObjectiveUnavailable
	}

	taskRevision := task.Revision()

	entries, err := s.journals.Load(ctx, taskID)

	if err != nil {
		return SavedAIObjectiveSnapshot{},
			objective.JournalState{},
			err
	}

	state, err := objective.RestoreJournal(
		taskID,
		entries,
	)

	if err != nil {
		return SavedAIObjectiveSnapshot{},
			objective.JournalState{},
			err
	}

	draft, exists := state.Draft()

	if !exists || !draft.Complete() {
		return SavedAIObjectiveSnapshot{},
			objective.JournalState{},
			objective.ErrIncompleteObjective
	}

	stamp, err := state.Stamp()

	if err != nil {
		return SavedAIObjectiveSnapshot{},
			objective.JournalState{},
			err
	}

	// Detect a Task change during journal loading.
	currentTask, err := s.tasks.GetTask(
		ctx,
		taskID,
	)

	if err != nil {
		return SavedAIObjectiveSnapshot{},
			objective.JournalState{},
			err
	}

	if currentTask == nil ||
		currentTask.ID() != taskID ||
		currentTask.IsArchived() ||
		currentTask.Revision() != taskRevision {

		return SavedAIObjectiveSnapshot{},
			objective.JournalState{},
			ErrStaleAIObjectivePreview
	}

	if err := ctx.Err(); err != nil {
		return SavedAIObjectiveSnapshot{},
			objective.JournalState{},
			err
	}

	return SavedAIObjectiveSnapshot{
		Source: SavedAIObjectiveStamp{
			TaskID:       taskID,
			TaskRevision: taskRevision,
			Journal:      stamp,
		},
		Objective: draft.Snapshot(),
	}, state, nil
}

// Preview evaluates a previously loaded and explicitly selected
// saved objective.
//
// Neither the Task nor the objective journal is modified.
func (s *SavedAIObjectivePreviewService) Preview(
	ctx context.Context,
	request SavedAIObjectivePreviewRequest,
) (SavedAIObjectivePreviewResult, error) {
	if s == nil ||
		ctx == nil ||
		request.At.IsZero() ||
		request.Expected.TaskID.IsZero() ||
		request.Expected.TaskRevision < 1 ||
		request.Expected.Journal.Sequence < 1 ||
		request.Expected.Journal.Source.Revision < 1 ||
		request.Expected.Journal.Source.TaskID !=
			request.Expected.TaskID {

		return SavedAIObjectivePreviewResult{},
			ErrInvalidSavedAIObjective
	}

	before, state, err := s.loadCurrent(
		ctx,
		request.Expected.TaskID,
	)

	if err != nil {
		return SavedAIObjectivePreviewResult{}, err
	}

	// Reject old input before any provider invocation.
	if before.Source != request.Expected {
		return SavedAIObjectivePreviewResult{},
			ErrStaleAIObjectivePreview
	}

	result, err := s.preview.Preview(
		ctx,
		AIObjectivePreviewRequest{
			State: state,

			ExpectedJournalSequence: before.Source.Journal.Sequence,

			ExpectedDraftRevision: before.Source.Journal.Source.Revision,

			Provider: request.Provider,
			Action:   request.Action,
			At:       request.At,
		},
	)

	if err != nil {
		return SavedAIObjectivePreviewResult{}, err
	}

	// Cancellation never returns a usable late result.
	if err := ctx.Err(); err != nil {
		return SavedAIObjectivePreviewResult{}, err
	}

	// Reload the actual persisted state.
	//
	// Comparing only against the original in-memory state
	// would not detect concurrent user edits.
	after, currentState, err := s.loadCurrent(
		ctx,
		request.Expected.TaskID,
	)

	if err != nil {
		return SavedAIObjectivePreviewResult{},
			fmt.Errorf(
				"recheck saved objective: %w",
				err,
			)
	}

	if after.Source != before.Source {
		return SavedAIObjectivePreviewResult{},
			ErrStaleAIObjectivePreview
	}

	if result.Status == AIReviewStatusReady {
		if err := result.ValidateAgainst(
			currentState,
		); err != nil {

			return SavedAIObjectivePreviewResult{},
				ErrStaleAIObjectivePreview
		}
	}

	if err := ctx.Err(); err != nil {
		return SavedAIObjectivePreviewResult{}, err
	}

	return SavedAIObjectivePreviewResult{
		Source:  after.Source,
		Preview: result,
	}, nil
}

// ValidateLatest checks whether a returned preview still matches
// the current saved Task and objective journal.
//
// This is a read-only freshness check, not approval authorization.
func (s *SavedAIObjectivePreviewService) ValidateLatest(
	ctx context.Context,
	result SavedAIObjectivePreviewResult,
) error {
	if result.Preview.Status != AIReviewStatusReady {
		return ErrStaleAIObjectivePreview
	}

	current, state, err := s.loadCurrent(
		ctx,
		result.Source.TaskID,
	)

	if err != nil {
		return err
	}

	if current.Source != result.Source {
		return ErrStaleAIObjectivePreview
	}

	if err := result.Preview.ValidateAgainst(
		state,
	); err != nil {

		return ErrStaleAIObjectivePreview
	}

	return ctx.Err()
}
