package main

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/app"
	"github.com/ashklucy5/finishline/backend/internal/bootstrap"
	"github.com/ashklucy5/finishline/backend/internal/config"
)

type localJobWorkflow struct {
	dataDir   string
	projectID string
	noteID    string
}

type localJobWorkflowView struct {
	ID             string
	SubjectID      string
	Kind           string
	Status         string
	SourceRevision int64
	Attempts       int
	MaxAttempts    int
	LastErrorCode  string
	FinishedAtMS   *int64
	LeaseUntilMS   *int64
}

type localJobDocumentView struct {
	Status     string
	Current    bool
	Revision   int64
	ChunkCount int
}

func newLocalJobWorkflow(
	t *testing.T,
) localJobWorkflow {
	t.Helper()

	dir := filepath.Join(
		t.TempDir(),
		"finishline-data",
	)

	project := runCLIWorkflow(
		t,
		dir,
		"project",
		"create",
		"--title",
		"Local worker integration",
	)

	projectID := extractCLIValue(
		t,
		project,
		"ID:",
	)

	note := runCLIWorkflow(
		t,
		dir,
		"knowledge",
		"note",
		"create",
		"--project-id",
		projectID,
		"--title",
		"Worker reference",
		"--body",
		"Local document processing acceptance",
	)

	noteID := extractCLIValue(
		t,
		note,
		"Note ID:",
	)

	return localJobWorkflow{
		dataDir:   dir,
		projectID: projectID,
		noteID:    noteID,
	}
}

func (w localJobWorkflow) addAttachment(
	t *testing.T,
	name string,
	body string,
) string {
	t.Helper()

	file := filepath.Join(
		t.TempDir(),
		name,
	)

	if err := os.WriteFile(
		file,
		[]byte(body),
		0600,
	); err != nil {
		t.Fatal(err)
	}

	output := runCLIWorkflow(
		t,
		w.dataDir,
		"knowledge",
		"attachment",
		"add",
		"--note-id",
		w.noteID,
		"--file",
		file,
		"--mime-type",
		"text/plain",
	)

	return extractCLIValue(
		t,
		output,
		"Attachment ID:",
	)
}

func decodeLocalJobWorkflowJSON[T any](
	t *testing.T,
	output string,
) T {
	t.Helper()

	var result T

	if err := json.Unmarshal(
		[]byte(output),
		&result,
	); err != nil {
		t.Fatalf(
			"invalid JSON: %v\n%s",
			err,
			output,
		)
	}

	return result
}

func (w localJobWorkflow) findJob(
	t *testing.T,
	attachmentID string,
) localJobWorkflowView {
	t.Helper()

	output := runCLIWorkflow(
		t,
		w.dataDir,
		"jobs",
		"list",
		"--limit",
		"100",
	)

	list := decodeLocalJobWorkflowJSON[[]localJobWorkflowView](t, output)

	var found *localJobWorkflowView

	for _, entry := range list {
		if entry.SubjectID != attachmentID {
			continue
		}

		if found != nil {
			t.Fatal(
				"duplicate job identity for unchanged attachment",
			)
		}

		value := entry
		found = &value
	}

	if found == nil {
		t.Fatalf(
			"no job found for attachment %s",
			attachmentID,
		)
	}

	return *found
}

func (w localJobWorkflow) tick(
	t *testing.T,
) app.LocalJobReport {
	t.Helper()

	output := runCLIWorkflow(
		t,
		w.dataDir,
		"jobs",
		"tick",
		"--limit",
		"1",
	)

	return decodeLocalJobWorkflowJSON[app.LocalJobReport](t, output)
}

func (w localJobWorkflow) document(
	t *testing.T,
	attachmentID string,
) localJobDocumentView {
	t.Helper()

	output := runCLIWorkflow(
		t,
		w.dataDir,
		"search",
		"documents",
		"status",
		"--id",
		attachmentID,
	)

	return decodeLocalJobWorkflowJSON[localJobDocumentView](t, output)
}

func (w localJobWorkflow) requireSearchMatch(
	t *testing.T,
	attachmentID string,
	term string,
) {
	t.Helper()

	output := runCLIWorkflow(
		t,
		w.dataDir,
		"search",
		"context",
		"--project",
		w.projectID,
		"--text",
		term,
	)

	type searchReport struct {
		NoLexicalMatches bool

		Context struct {
			DocumentMatches struct {
				Items []struct {
					AttachmentID     string
					Body             string
					DocumentRevision int64
				}
			}
		}
	}

	report := decodeLocalJobWorkflowJSON[searchReport](t, output)

	if report.NoLexicalMatches {
		t.Fatal(
			"processed attachment was not searchable",
		)
	}

	for _, match := range report.Context.DocumentMatches.Items {
		if match.AttachmentID == attachmentID &&
			match.DocumentRevision > 0 &&
			match.Body != "" {

			return
		}
	}

	t.Fatalf(
		"expected attachment evidence missing:\n%s",
		output,
	)
}

func TestLocalJobEncryptedWorkflow(t *testing.T) {
	w := newLocalJobWorkflow(t)

	attachmentID := w.addAttachment(
		t,
		"reference.txt",
		"Durablequeueproof: authenticated local document evidence.",
	)

	// Every CLI invocation opens and closes the same
	// isolated encrypted database.
	pending := w.findJob(
		t,
		attachmentID,
	)

	if pending.ID == "" ||
		pending.Kind != "document_index" ||
		pending.Status != "pending" ||
		pending.SourceRevision != 1 ||
		pending.Attempts != 0 ||
		pending.MaxAttempts != 5 {

		t.Fatalf(
			"unexpected initial job: %+v",
			pending,
		)
	}

	before := w.document(
		t,
		attachmentID,
	)

	if before.Status != "not_indexed" ||
		before.Current {

		t.Fatalf(
			"unexpected initial document state: %+v",
			before,
		)
	}

	t.Log("DURABLE_ATTACHMENT_JOB_PERSISTENCE=PASS")

	report := w.tick(t)

	if report.Claimed != 1 ||
		report.Completed != 1 ||
		report.Failed != 0 ||
		report.Retried != 0 ||
		report.Cancelled != 0 {

		t.Fatalf(
			"unexpected worker report: %+v",
			report,
		)
	}

	completed := w.findJob(
		t,
		attachmentID,
	)

	if completed.ID != pending.ID ||
		completed.Status != "completed" ||
		completed.Attempts != 1 ||
		completed.FinishedAtMS == nil ||
		completed.LeaseUntilMS != nil ||
		completed.LastErrorCode != "" {

		t.Fatalf(
			"unexpected completed job: %+v",
			completed,
		)
	}

	indexed := w.document(
		t,
		attachmentID,
	)

	if !indexed.Current ||
		indexed.Status != "indexed" ||
		indexed.Revision != 1 ||
		indexed.ChunkCount != 1 {

		t.Fatalf(
			"unexpected indexed document: %+v",
			indexed,
		)
	}

	t.Log("ENCRYPTED_ATTACHMENT_JOB_PROCESSING=PASS")

	w.requireSearchMatch(
		t,
		attachmentID,
		"durablequeueproof",
	)

	t.Log("BACKGROUND_DOCUMENT_CONTEXT_RETRIEVAL=PASS")

	// Running another cycle must not duplicate processing.
	repeated := w.tick(t)

	if repeated.Enqueued != 0 ||
		repeated.Claimed != 0 ||
		repeated.Completed != 0 {

		t.Fatalf(
			"completed job processed again: %+v",
			repeated,
		)
	}

	unchanged := w.document(
		t,
		attachmentID,
	)

	if unchanged.Revision != indexed.Revision {
		t.Fatal(
			"repeated worker cycle changed document revision",
		)
	}

	t.Log("DOCUMENT_JOB_IDEMPOTENCY=PASS")
}

func TestLocalJobSourceEligibility(t *testing.T) {
	w := newLocalJobWorkflow(t)

	attachmentID := w.addAttachment(
		t,
		"restorable.txt",
		"Restorablequeueproof: recoverable local document evidence.",
	)

	original := w.findJob(
		t,
		attachmentID,
	)

	// Archive the owner before the worker processes its source.
	runCLIWorkflow(
		t,
		w.dataDir,
		"knowledge",
		"note",
		"archive",
		w.noteID,
	)

	report := w.tick(t)

	if report.Claimed != 1 ||
		report.Cancelled != 1 ||
		report.Completed != 0 {

		t.Fatalf(
			"archived source was not rejected: %+v",
			report,
		)
	}

	cancelled := w.findJob(
		t,
		attachmentID,
	)

	if cancelled.ID != original.ID ||
		cancelled.Status != "cancelled" ||
		cancelled.LastErrorCode != "source_unavailable" {

		t.Fatalf(
			"unexpected cancelled job: %+v",
			cancelled,
		)
	}

	archived := w.document(
		t,
		attachmentID,
	)

	if archived.Current ||
		archived.Status == "indexed" {

		t.Fatal(
			"archived document was indexed",
		)
	}

	t.Log("ARCHIVED_DOCUMENT_PROCESSING_REJECTED=PASS")

	// Restore the owner and reconcile the original job.
	runCLIWorkflow(
		t,
		w.dataDir,
		"knowledge",
		"note",
		"restore",
		w.noteID,
	)

	recovered := w.tick(t)

	if recovered.Enqueued != 1 ||
		recovered.Claimed != 1 ||
		recovered.Completed != 1 {

		t.Fatalf(
			"restored attachment was not reconciled: %+v",
			recovered,
		)
	}

	restored := w.findJob(
		t,
		attachmentID,
	)

	if restored.ID != original.ID ||
		restored.Status != "completed" ||
		restored.LastErrorCode != "" {

		t.Fatalf(
			"restored job identity changed: %+v",
			restored,
		)
	}

	w.requireSearchMatch(
		t,
		attachmentID,
		"restorablequeueproof",
	)

	t.Log("RESTORED_DOCUMENT_JOB_REACTIVATION=PASS")

	// A deleted attachment must never be resurrected
	// by an abandoned indexing request.
	deletedID := w.addAttachment(
		t,
		"deleted.txt",
		"Deletedqueueproof: this source must not be indexed.",
	)

	runCLIWorkflow(
		t,
		w.dataDir,
		"knowledge",
		"attachment",
		"delete",
		deletedID,
	)

	deletedReport := w.tick(t)

	if deletedReport.Claimed != 1 ||
		deletedReport.Cancelled != 1 ||
		deletedReport.Completed != 0 {

		t.Fatalf(
			"deleted source was processed: %+v",
			deletedReport,
		)
	}

	deletedJob := w.findJob(
		t,
		deletedID,
	)

	if deletedJob.Status != "cancelled" ||
		deletedJob.LastErrorCode != "source_unavailable" {

		t.Fatalf(
			"unexpected deleted source job: %+v",
			deletedJob,
		)
	}

	runCLIWorkflowExpectError(
		t,
		w.dataDir,
		"search",
		"documents",
		"status",
		"--id",
		deletedID,
	)

	t.Log("DELETED_DOCUMENT_RESURRECTION_PREVENTED=PASS")
}

func TestLocalJobBackgroundLifecycle(t *testing.T) {
	w := newLocalJobWorkflow(t)

	attachmentID := w.addAttachment(
		t,
		"background.txt",
		"Lifecyclequeueproof: processed by the managed background service.",
	)

	pending := w.findJob(
		t,
		attachmentID,
	)

	if pending.Status != "pending" {
		t.Fatalf(
			"expected pending background job: %+v",
			pending,
		)
	}

	ctx, cancel := context.WithTimeout(
		context.Background(),
		45*time.Second,
	)
	defer cancel()

	application, err := bootstrap.NewWithOptions(
		ctx,
		config.Options{
			DataDir:  w.dataDir,
			LogLevel: "error",
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		if err := application.Close(); err != nil {
			t.Errorf(
				"application close: %v",
				err,
			)
		}
	})

	if err := application.StartBackgroundServices(
		ctx,
	); err != nil {
		t.Fatal(err)
	}

	ticker := time.NewTicker(
		50 * time.Millisecond,
	)
	defer ticker.Stop()

waitForCompletion:
	for {
		list, err := application.ListLocalJobs(
			ctx,
			20,
		)
		if err != nil {
			t.Fatal(err)
		}

		for _, job := range list {
			if job.SubjectID.String() != attachmentID {
				continue
			}

			switch job.Status {
			case "completed":
				break waitForCompletion

			case "failed", "cancelled":
				t.Fatalf(
					"background job terminated unexpectedly: %+v",
					job,
				)
			}
		}

		select {
		case <-ctx.Done():
			t.Fatal(
				"background job did not finish within acceptance timeout",
			)

		case <-ticker.C:
		}
	}

	t.Log("AUTOMATIC_BACKGROUND_DOCUMENT_INDEXING=PASS")

	if err := application.Close(); err != nil {
		t.Fatal(err)
	}

	t.Log("LOCAL_JOB_BACKGROUND_SHUTDOWN=PASS")

	// Reopen only after the previous application has shut down.
	completed := w.findJob(
		t,
		attachmentID,
	)

	if completed.ID != pending.ID ||
		completed.Status != "completed" ||
		completed.Attempts != 1 {

		t.Fatalf(
			"background completion was not persisted: %+v",
			completed,
		)
	}

	w.requireSearchMatch(
		t,
		attachmentID,
		"lifecyclequeueproof",
	)

	t.Log("BACKGROUND_JOB_REOPEN_PERSISTENCE=PASS")
}
