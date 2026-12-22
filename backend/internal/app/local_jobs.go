package app

import (
	"context"
	"errors"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/features/knowledge"
	"github.com/ashklucy5/finishline/backend/internal/features/knowledge/domain"
	"github.com/ashklucy5/finishline/backend/internal/features/knowledge/ports"
	"github.com/ashklucy5/finishline/backend/internal/shared/documenttext"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
	jobs "github.com/ashklucy5/finishline/backend/internal/shared/localjobs"
)

type DocumentJobReconciler interface {
	QueuePendingDocumentJobs(
		context.Context,
		int,
		time.Time,
	) (int, error)
}

type revisionDocumentIndexer interface {
	DocumentStatus(
		context.Context,
		id.UUID,
	) (knowledge.DocumentIndex, error)

	IndexDocumentRevision(
		context.Context,
		id.UUID,
		int64,
	) (knowledge.DocumentIndex, error)
}

type localJobService struct {
	store      jobs.Store
	reconciler DocumentJobReconciler
	documents  revisionDocumentIndexer
}

type LocalJobReport struct {
	Enqueued  int
	Claimed   int
	Completed int
	Retried   int
	Failed    int
	Cancelled int
	LeaseLost int
}

func (a *Application) SetLocalJobs(
	store jobs.Store,
	reconciler DocumentJobReconciler,
) error {
	if a == nil || store == nil || reconciler == nil {
		return errors.New(
			"local job dependencies are required",
		)
	}

	a.backgroundMu.Lock()
	defer a.backgroundMu.Unlock()

	if a.backgroundStarted ||
		a.backgroundClosed ||
		a.localJobs != nil {

		return errors.New(
			"local job service cannot be installed",
		)
	}

	documents, ok := a.knowledgeService.(revisionDocumentIndexer)
	if !ok {
		return errors.New(
			"revision-aware document indexing is required",
		)
	}

	a.localJobs = &localJobService{
		store:      store,
		reconciler: reconciler,
		documents:  documents,
	}

	return nil
}

func (a *Application) localJobWorker() (
	*localJobService,
	error,
) {
	if a == nil {
		return nil, errors.New("application is required")
	}

	a.backgroundMu.Lock()
	defer a.backgroundMu.Unlock()

	if a.backgroundClosed || a.localJobs == nil {
		return nil, errors.New(
			"local job service unavailable",
		)
	}

	return a.localJobs, nil
}

func (a *Application) ListLocalJobs(
	ctx context.Context,
	limit int,
) ([]jobs.Job, error) {
	s, err := a.localJobWorker()
	if err != nil {
		return nil, err
	}

	return s.store.List(ctx, limit)
}

// RunLocalJobsOnce executes one bounded processing cycle.
// It can also be called by a future mobile worker without
// keeping a permanent Go background goroutine alive.
func (a *Application) RunLocalJobsOnce(
	ctx context.Context,
	limit int,
) (LocalJobReport, error) {
	var report LocalJobReport

	if ctx == nil || limit < 1 || limit > 10 {
		return report, errors.New(
			"local job limit must be 1..10",
		)
	}

	s, err := a.localJobWorker()
	if err != nil {
		return report, err
	}

	report.Enqueued, err = s.reconciler.QueuePendingDocumentJobs(
		ctx,
		limit*4,
		time.Now().UTC(),
	)
	if err != nil {
		return report, err
	}

	for range limit {
		if err := ctx.Err(); err != nil {
			return report, err
		}

		lease, err := s.store.ClaimDocument(ctx)
		if err != nil {
			return report, err
		}

		if lease == nil {
			break
		}

		report.Claimed++

		// Processing occurs outside the database write transaction.
		// Parent cancellation leaves the lease recoverable.
		work, cancel := context.WithTimeout(
			ctx,
			20*time.Second,
		)

		outcome, code := s.indexDocument(work, lease.Job)

		cancel()

		if err := ctx.Err(); err != nil {
			return report, err
		}

		status, err := s.store.Finish(
			ctx,
			*lease,
			outcome,
			code,
		)

		if errors.Is(err, jobs.ErrLeaseLost) {
			report.LeaseLost++
			continue
		}

		if err != nil {
			return report, err
		}

		switch status {
		case jobs.Completed:
			report.Completed++

		case jobs.Pending:
			report.Retried++

		case jobs.Failed:
			report.Failed++

		case jobs.Cancelled:
			report.Cancelled++
		}
	}

	return report, nil
}

func (s *localJobService) indexDocument(
	ctx context.Context,
	j jobs.Job,
) (outcome, code string) {
	if j.Kind != jobs.DocumentIndex ||
		j.PayloadVersion != jobs.DocumentPayloadVersion ||
		j.ProcessorVersion != documenttext.EngineVersion {

		return jobs.Cancelled, "unsupported_payload"
	}

	before, err := s.documents.DocumentStatus(
		ctx,
		j.SubjectID,
	)
	if err != nil {
		return documentJobError(ctx, err)
	}

	if before.AttachmentRevision != j.SourceRevision {
		return jobs.Cancelled, "source_changed"
	}

	if !before.Eligible {
		return jobs.Cancelled, "source_unavailable"
	}

	// A previous worker may have successfully indexed the
	// source before the process stopped or its lease expired.
	if before.Current &&
		before.Status != documenttext.StatusFailed {

		return jobs.Completed, ""
	}

	after, err := s.documents.IndexDocumentRevision(
		ctx,
		j.SubjectID,
		j.SourceRevision,
	)
	if err != nil {
		return documentJobError(ctx, err)
	}

	if after.AttachmentRevision != j.SourceRevision {
		return jobs.Cancelled, "source_changed"
	}

	if !after.Eligible {
		return jobs.Cancelled, "source_unavailable"
	}

	if !after.Current {
		return jobs.Retry, "handler_failed"
	}

	if after.Status == documenttext.StatusFailed {
		if after.ReasonCode == "attachment_integrity" {
			return jobs.Retry, "attachment_integrity"
		}

		return jobs.Retry, "attachment_read"
	}

	return jobs.Completed, ""
}

func documentJobError(
	ctx context.Context,
	err error,
) (string, string) {
	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return jobs.Retry, "handler_timeout"
	}

	if errors.Is(err, ports.ErrAttachmentNotFound) ||
		errors.Is(err, domain.ErrDocumentUnavailable) {

		return jobs.Cancelled, "source_unavailable"
	}

	return jobs.Retry, "handler_failed"
}

func (a *Application) runLocalJobs(ctx context.Context) {
	a.backgroundMu.Lock()
	configured := a.localJobs != nil
	a.backgroundMu.Unlock()

	if !configured {
		return
	}

	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		if ctx.Err() != nil {
			return
		}

		batch, cancel := context.WithTimeout(
			ctx,
			65*time.Second,
		)

		_, err := a.RunLocalJobsOnce(batch, 3)

		cancel()

		if err != nil &&
			ctx.Err() == nil &&
			!errors.Is(err, context.DeadlineExceeded) {

			a.logger.Warn(
				"Local job cycle failed",
				"error",
				err,
			)
		}

		select {
		case <-ctx.Done():
			return

		case <-ticker.C:
		}
	}
}
