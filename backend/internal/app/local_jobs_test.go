package app

import (
	"context"
	"errors"
	"testing"

	"github.com/ashklucy5/finishline/backend/internal/features/knowledge"
	"github.com/ashklucy5/finishline/backend/internal/features/knowledge/ports"
	"github.com/ashklucy5/finishline/backend/internal/shared/documenttext"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
	jobs "github.com/ashklucy5/finishline/backend/internal/shared/localjobs"
)

type documentJobIndexerStub struct {
	before       knowledge.DocumentIndex
	after        knowledge.DocumentIndex
	statusError  error
	indexError   error
	statusCalls  int
	indexCalls   int
	lastSubject  id.UUID
	lastRevision int64
}

func (s *documentJobIndexerStub) DocumentStatus(
	_ context.Context,
	_ id.UUID,
) (knowledge.DocumentIndex, error) {
	s.statusCalls++

	return s.before, s.statusError
}

func (s *documentJobIndexerStub) IndexDocumentRevision(
	_ context.Context,
	subject id.UUID,
	revision int64,
) (knowledge.DocumentIndex, error) {
	s.indexCalls++
	s.lastSubject = subject
	s.lastRevision = revision

	return s.after, s.indexError
}

func TestLocalJobDocumentHandler(t *testing.T) {
	key, err := id.NewUUIDv7()
	if err != nil {
		t.Fatal(err)
	}

	base := jobs.Job{
		Kind:             jobs.DocumentIndex,
		PayloadVersion:   jobs.DocumentPayloadVersion,
		SubjectID:        key,
		SourceRevision:   2,
		ProcessorVersion: documenttext.EngineVersion,
	}

	pending := knowledge.DocumentIndex{
		AttachmentID:       key,
		AttachmentRevision: 2,
		Eligible:           true,
		Status:             "not_indexed",
	}

	indexed := pending
	indexed.Current = true
	indexed.Status = "indexed"

	changed := pending
	changed.AttachmentRevision = 3

	unavailable := pending
	unavailable.Eligible = false

	failedRead := indexed
	failedRead.Status = documenttext.StatusFailed
	failedRead.ReasonCode = "attachment_read"

	failedIntegrity := indexed
	failedIntegrity.Status = documenttext.StatusFailed
	failedIntegrity.ReasonCode = "attachment_integrity"

	unsupported := base
	unsupported.PayloadVersion++

	tests := []struct {
		name        string
		job         jobs.Job
		before      knowledge.DocumentIndex
		after       knowledge.DocumentIndex
		statusError error
		indexError  error
		wantOutcome string
		wantCode    string
		wantIndex   int
	}{
		{
			name:        "successful_index",
			job:         base,
			before:      pending,
			after:       indexed,
			wantOutcome: jobs.Completed,
			wantIndex:   1,
		},
		{
			name:        "already_current",
			job:         base,
			before:      indexed,
			wantOutcome: jobs.Completed,
		},
		{
			name:        "stale_source",
			job:         base,
			before:      changed,
			wantOutcome: jobs.Cancelled,
			wantCode:    "source_changed",
		},
		{
			name:        "unavailable_source",
			job:         base,
			before:      unavailable,
			wantOutcome: jobs.Cancelled,
			wantCode:    "source_unavailable",
		},
		{
			name:        "missing_attachment",
			job:         base,
			statusError: ports.ErrAttachmentNotFound,
			wantOutcome: jobs.Cancelled,
			wantCode:    "source_unavailable",
		},
		{
			name:        "unsupported_payload",
			job:         unsupported,
			wantOutcome: jobs.Cancelled,
			wantCode:    "unsupported_payload",
		},
		{
			name:        "attachment_read_failure",
			job:         base,
			before:      pending,
			after:       failedRead,
			wantOutcome: jobs.Retry,
			wantCode:    "attachment_read",
			wantIndex:   1,
		},
		{
			name:        "attachment_integrity_failure",
			job:         base,
			before:      pending,
			after:       failedIntegrity,
			wantOutcome: jobs.Retry,
			wantCode:    "attachment_integrity",
			wantIndex:   1,
		},
		{
			name:        "transient_processing_failure",
			job:         base,
			before:      pending,
			indexError:  errors.New("synthetic failure"),
			wantOutcome: jobs.Retry,
			wantCode:    "handler_failed",
			wantIndex:   1,
		},
		{
			name:        "source_changed_during_processing",
			job:         base,
			before:      pending,
			after:       changed,
			wantOutcome: jobs.Cancelled,
			wantCode:    "source_changed",
			wantIndex:   1,
		},
		{
			name:        "previous_processing_failed",
			job:         base,
			before:      failedRead,
			after:       indexed,
			wantOutcome: jobs.Completed,
			wantIndex:   1,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			documents := &documentJobIndexerStub{
				before:      tc.before,
				after:       tc.after,
				statusError: tc.statusError,
				indexError:  tc.indexError,
			}

			service := &localJobService{
				documents: documents,
			}

			outcome, code := service.indexDocument(
				context.Background(),
				tc.job,
			)

			if outcome != tc.wantOutcome ||
				code != tc.wantCode {

				t.Fatalf(
					"outcome=(%q,%q), want=(%q,%q)",
					outcome,
					code,
					tc.wantOutcome,
					tc.wantCode,
				)
			}

			if documents.indexCalls != tc.wantIndex {
				t.Fatalf(
					"index calls=%d, want=%d",
					documents.indexCalls,
					tc.wantIndex,
				)
			}

			if tc.wantIndex > 0 &&
				(documents.lastSubject != tc.job.SubjectID ||
					documents.lastRevision != tc.job.SourceRevision) {

				t.Fatal(
					"document processor received incorrect source identity",
				)
			}

			if tc.job.PayloadVersion != jobs.DocumentPayloadVersion &&
				documents.statusCalls != 0 {

				t.Fatal(
					"unsupported payload reached document storage",
				)
			}
		})
	}
}
