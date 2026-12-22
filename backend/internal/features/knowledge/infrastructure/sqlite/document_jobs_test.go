package sqlite

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/features/knowledge/domain"
	jobstore "github.com/ashklucy5/finishline/backend/internal/platform/localjobs"
	"github.com/ashklucy5/finishline/backend/internal/shared/documenttext"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
	jobs "github.com/ashklucy5/finishline/backend/internal/shared/localjobs"
)

type localJobTestClock struct {
	at time.Time
}

func (c *localJobTestClock) Now() time.Time {
	return c.at
}

func newTestJobAttachment(
	t *testing.T,
	r *Repository,
	project id.UUID,
	at time.Time,
) *domain.Attachment {
	t.Helper()

	noteID, err := id.NewUUIDv7At(at)
	if err != nil {
		t.Fatal(err)
	}

	note, err := domain.NewNote(
		noteID,
		domain.NoteCreateParams{
			ProjectID: &project,
			Title:     "Job test",
			Body:      "Synthetic note",
		},
		at,
	)
	if err != nil {
		t.Fatal(err)
	}

	if err := r.CreateNote(
		context.Background(),
		note,
	); err != nil {
		t.Fatal(err)
	}

	key, err := id.NewUUIDv7At(at)
	if err != nil {
		t.Fatal(err)
	}

	attachment, err := domain.NewAttachment(
		key,
		domain.AttachmentCreateParams{
			NoteID:            noteID,
			FileName:          "sample.txt",
			RelativePath:      "attachments/" + key.String() + ".flatt",
			MIMEType:          "text/plain",
			SizeBytes:         1,
			SHA256:            strings.Repeat("a", 64),
			EncryptionVersion: 1,
		},
		at,
	)
	if err != nil {
		t.Fatal(err)
	}

	return attachment
}

func TestDocumentJobEnqueueIsAtomic(t *testing.T) {
	r, project := newKnowledgeContractRepository(t)

	ctx := context.Background()
	at := time.Now().UTC()

	attachment := newTestJobAttachment(
		t,
		r,
		project,
		at,
	)

	// Test-only failure injection against a disposable database.
	_, err := r.writer.ExecContext(ctx, `
		CREATE TRIGGER reject_job_test
		BEFORE INSERT ON local_jobs
		BEGIN
			SELECT RAISE(ABORT, 'test enqueue failure');
		END
	`)
	if err != nil {
		t.Fatal(err)
	}

	if err := r.CreateAttachment(ctx, attachment); err == nil {
		t.Fatal("expected enqueue failure")
	}

	var count int

	err = r.reader.QueryRowContext(ctx, `
		SELECT count(*)
		FROM attachment_metadata
		WHERE id = ?
	`,
		attachment.ID().Bytes(),
	).Scan(&count)
	if err != nil {
		t.Fatal(err)
	}

	if count != 0 {
		t.Fatal(
			"attachment metadata escaped failed transaction",
		)
	}

	t.Log("ATTACHMENT_AND_JOB_ATOMICITY=PASS")

	if _, err := r.writer.ExecContext(
		ctx,
		"DROP TRIGGER reject_job_test",
	); err != nil {
		t.Fatal(err)
	}

	if err := r.CreateAttachment(ctx, attachment); err != nil {
		t.Fatal(err)
	}

	store, err := jobstore.NewStore(
		r.writer,
		r.reader,
		&localJobTestClock{at: at},
	)
	if err != nil {
		t.Fatal(err)
	}

	list, err := store.List(ctx, 10)
	if err != nil ||
		len(list) != 1 ||
		list[0].SubjectID != attachment.ID() ||
		list[0].Status != jobs.Pending {

		t.Fatalf(
			"unexpected committed job: %v %v",
			list,
			err,
		)
	}

	n, err := r.QueuePendingDocumentJobs(
		ctx,
		10,
		at,
	)
	if err != nil || n != 0 {
		t.Fatalf(
			"duplicate reconciliation: %d %v",
			n,
			err,
		)
	}

	t.Log("JOB_DUPLICATE_PREVENTION=PASS")
}

func TestDocumentJobLeaseRecoveryAndRetry(t *testing.T) {
	r, project := newKnowledgeContractRepository(t)

	ctx := context.Background()

	c := &localJobTestClock{
		at: time.Now().UTC(),
	}

	attachment := newTestJobAttachment(
		t,
		r,
		project,
		c.at,
	)

	if err := r.CreateAttachment(ctx, attachment); err != nil {
		t.Fatal(err)
	}

	store, err := jobstore.NewStore(
		r.writer,
		r.reader,
		c,
	)
	if err != nil {
		t.Fatal(err)
	}

	type claimResult struct {
		lease *jobs.Lease
		err   error
	}

	results := make(chan claimResult, 8)

	var wg sync.WaitGroup

	for range 8 {
		wg.Add(1)

		go func() {
			defer wg.Done()

			lease, err := store.ClaimDocument(ctx)

			results <- claimResult{
				lease: lease,
				err:   err,
			}
		}()
	}

	wg.Wait()
	close(results)

	var first *jobs.Lease

	for result := range results {
		if result.err != nil {
			t.Fatal(result.err)
		}

		if result.lease != nil {
			if first != nil {
				t.Fatal("job leased more than once")
			}

			first = result.lease
		}
	}

	if first == nil || first.Job.Attempts != 1 {
		t.Fatal("first claim missing")
	}

	t.Log("CONCURRENT_JOB_CLAIM=PASS")

	c.at = c.at.Add(2 * time.Minute)

	reopened, err := jobstore.NewStore(
		r.writer,
		r.reader,
		c,
	)
	if err != nil {
		t.Fatal(err)
	}

	_, err = reopened.Finish(
		ctx,
		*first,
		jobs.Completed,
		"",
	)
	if !errors.Is(err, jobs.ErrLeaseLost) {
		t.Fatalf("expired lease accepted: %v", err)
	}

	second, err := reopened.ClaimDocument(ctx)
	if err != nil ||
		second == nil ||
		second.Job.ID != first.Job.ID ||
		second.Token == first.Token ||
		second.Job.Attempts != 2 {

		t.Fatalf("lease not recovered: %v", err)
	}

	t.Log("EXPIRED_JOB_LEASE_RECOVERY=PASS")

	_, err = reopened.Finish(
		ctx,
		*first,
		jobs.Completed,
		"",
	)
	if !errors.Is(err, jobs.ErrLeaseLost) {
		t.Fatalf("old token accepted: %v", err)
	}

	t.Log("STALE_LEASE_TOKEN_REJECTED=PASS")

	status, err := reopened.Finish(
		ctx,
		*second,
		jobs.Retry,
		"attachment_read",
	)
	if err != nil || status != jobs.Pending {
		t.Fatalf("retry: %s %v", status, err)
	}

	lease, err := reopened.ClaimDocument(ctx)
	if err != nil || lease != nil {
		t.Fatal("retry ignored backoff")
	}

	c.at = c.at.Add(time.Minute)

	third, err := reopened.ClaimDocument(ctx)
	if err != nil ||
		third == nil ||
		third.Job.Attempts != 3 {

		t.Fatalf("retry missing: %v", err)
	}

	t.Log("JOB_RETRY_BACKOFF=PASS")

	status, err = reopened.Finish(
		ctx,
		*third,
		jobs.Completed,
		"",
	)
	if err != nil || status != jobs.Completed {
		t.Fatalf("complete: %s %v", status, err)
	}

	list, err := reopened.List(ctx, 10)
	if err != nil ||
		len(list) != 1 ||
		list[0].Status != jobs.Completed ||
		list[0].FinishedAtMS == nil ||
		list[0].LeaseUntilMS != nil {

		t.Fatalf(
			"terminal state: %v %v",
			list,
			err,
		)
	}

	t.Log("JOB_COMPLETION_INTEGRITY=PASS")
}

func TestDocumentJobReconciliationAndExhaustion(
	t *testing.T,
) {
	r, project := newKnowledgeContractRepository(t)

	ctx := context.Background()

	c := &localJobTestClock{
		at: time.Now().UTC(),
	}

	attachment := newTestJobAttachment(
		t,
		r,
		project,
		c.at,
	)

	if err := r.CreateAttachment(ctx, attachment); err != nil {
		t.Fatal(err)
	}

	// Simulate a legacy attachment in a disposable fixture.
	if _, err := r.writer.ExecContext(
		ctx,
		`DELETE FROM local_jobs`,
	); err != nil {
		t.Fatal(err)
	}

	n, err := r.QueuePendingDocumentJobs(
		ctx,
		10,
		c.at,
	)
	if err != nil || n != 1 {
		t.Fatalf("backfill: %d %v", n, err)
	}

	t.Log("LEGACY_ATTACHMENT_RECONCILIATION=PASS")

	store, err := jobstore.NewStore(
		r.writer,
		r.reader,
		c,
	)
	if err != nil {
		t.Fatal(err)
	}

	for attempt := 1; attempt <= 5; attempt++ {
		lease, err := store.ClaimDocument(ctx)
		if err != nil ||
			lease == nil ||
			lease.Job.Attempts != attempt ||
			lease.Job.ProcessorVersion != documenttext.EngineVersion {

			t.Fatalf(
				"attempt %d: %v",
				attempt,
				err,
			)
		}

		c.at = c.at.Add(2 * time.Minute)
	}

	lease, err := store.ClaimDocument(ctx)
	if err != nil || lease != nil {
		t.Fatal("exhausted lease claimed again")
	}

	list, err := store.List(ctx, 10)
	if err != nil ||
		len(list) != 1 ||
		list[0].Status != jobs.Failed ||
		list[0].LastErrorCode != "lease_expired" {

		t.Fatalf(
			"exhausted state: %v %v",
			list,
			err,
		)
	}

	t.Log("JOB_ATTEMPT_EXHAUSTION=PASS")

	n, err = r.QueuePendingDocumentJobs(
		ctx,
		10,
		c.at,
	)
	if err != nil || n != 0 {
		t.Fatal("failed job was silently reset")
	}

	t.Log("TERMINAL_FAILURE_PRESERVED=PASS")
}
