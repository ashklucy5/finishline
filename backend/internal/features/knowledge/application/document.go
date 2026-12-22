package application

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/features/knowledge/domain"
	"github.com/ashklucy5/finishline/backend/internal/features/knowledge/ports"
	"github.com/ashklucy5/finishline/backend/internal/shared/documenttext"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type documentRepository interface {
	ReadDocumentState(
		context.Context,
		id.UUID,
	) (domain.DocumentIndex, error)

	CommitDocument(
		context.Context,
		domain.AttachmentSnapshot,
		int64,
		documenttext.Result,
		time.Time,
	) (domain.DocumentIndex, error)

	PendingDocumentIDs(
		context.Context,
		int,
	) ([]id.UUID, error)
}

func (s *Service) documentRepository() (documentRepository, error) {
	repo, ok := s.repository.(documentRepository)

	if !ok {
		return nil, domain.ErrDocumentStorageUnavailable
	}

	return repo, nil
}

func (s *Service) DocumentStatus(
	ctx context.Context,
	key id.UUID,
) (domain.DocumentIndex, error) {
	if err := validateContext(ctx); err != nil {
		return domain.DocumentIndex{}, err
	}

	if key.IsZero() {
		return domain.DocumentIndex{}, domain.ErrDocumentInvalid
	}

	repo, err := s.documentRepository()
	if err != nil {
		return domain.DocumentIndex{}, err
	}

	return repo.ReadDocumentState(ctx, key)
}

func (s *Service) IndexDocument(
	ctx context.Context,
	key id.UUID,
	force bool,
) (domain.DocumentIndex, error) {
	return s.indexDocument(ctx, key, force, 0)
}

func (s *Service) IndexDocumentRevision(
	ctx context.Context,
	key id.UUID,
	expectedRevision int64,
) (domain.DocumentIndex, error) {
	if expectedRevision < 1 {
		return domain.DocumentIndex{}, domain.ErrDocumentInvalid
	}

	return s.indexDocument(
		ctx,
		key,
		false,
		expectedRevision,
	)
}

func (s *Service) indexDocument(
	ctx context.Context,
	key id.UUID,
	force bool,
	expectedRevision int64,
) (domain.DocumentIndex, error) {
	if err := validateContext(ctx); err != nil {
		return domain.DocumentIndex{}, err
	}

	if key.IsZero() {
		return domain.DocumentIndex{}, domain.ErrDocumentInvalid
	}

	repo, err := s.documentRepository()
	if err != nil {
		return domain.DocumentIndex{}, err
	}

	before, err := repo.ReadDocumentState(ctx, key)
	if err != nil {
		return domain.DocumentIndex{}, err
	}

	if expectedRevision > 0 &&
		before.AttachmentRevision != expectedRevision {

		return domain.DocumentIndex{}, ports.ErrRevisionConflict
	}

	if !before.Eligible {
		return domain.DocumentIndex{}, domain.ErrDocumentUnavailable
	}

	// Repeated indexing is idempotent unless forced or
	// the previous processing attempt failed.
	if before.Current &&
		before.Status != documenttext.StatusFailed &&
		!force {

		return before, nil
	}

	attachment, err := s.repository.FindAttachment(ctx, key)
	if err != nil {
		return domain.DocumentIndex{}, err
	}

	source := attachment.Snapshot()

	if !attachment.IsActive() ||
		source.NoteID != before.NoteID ||
		source.Revision != before.AttachmentRevision ||
		source.SHA256 != before.AttachmentSHA256 {

		return domain.DocumentIndex{}, ports.ErrRevisionConflict
	}

	result, read := documenttext.Screen(
		source.FileName,
		source.MIMEType,
		source.SizeBytes,
	)

	if read {
		if s.attachmentStore == nil {
			return domain.DocumentIndex{}, ErrAttachmentStorageUnavailable
		}

		buffer := documentBuffer{
			data:  make([]byte, 0, int(source.SizeBytes)),
			limit: int(source.SizeBytes),
		}

		defer func() {
			clear(buffer.data)
		}()

		// ExportAttachment authenticates the encrypted source
		// and verifies its SHA-256 and exact byte count.
		err = s.ExportAttachment(
			ctx,
			AttachmentIDQuery{
				AttachmentID: key,
			},
			&buffer,
		)

		if ctx.Err() != nil {
			return domain.DocumentIndex{}, ctx.Err()
		}

		// Also verify the original metadata snapshot captured
		// before beginning extraction.
		if err == nil {
			hash := sha256.Sum256(buffer.data)

			if int64(len(buffer.data)) != source.SizeBytes ||
				hex.EncodeToString(hash[:]) != source.SHA256 {

				err = ErrAttachmentIntegrityMismatch
			}
		}

		if err != nil {
			reason := "attachment_read"

			if errors.Is(err, ErrAttachmentIntegrityMismatch) {
				reason = "attachment_integrity"
			}

			result = documenttext.Result{
				Status:           documenttext.StatusFailed,
				ReasonCode:       reason,
				Extractor:        "none",
				ExtractorVersion: documenttext.EngineVersion,
				Chunks:           []documenttext.Chunk{},
			}
		} else {
			result, err = documenttext.Extract(
				ctx,
				source.FileName,
				source.MIMEType,
				buffer.data,
			)

			if err != nil {
				return domain.DocumentIndex{}, err
			}
		}
	}

	if err := documenttext.ValidateResult(result); err != nil {
		return domain.DocumentIndex{}, err
	}

	// Revalidate attachment identity and eligibility during
	// the write transaction, after extraction has completed.
	return repo.CommitDocument(
		ctx,
		source,
		before.Revision,
		result,
		s.clock.Now(),
	)
}

type documentBuffer struct {
	data  []byte
	limit int
}

func (b *documentBuffer) Write(p []byte) (int, error) {
	if len(p) > b.limit-len(b.data) {
		return 0, ErrAttachmentIntegrityMismatch
	}

	b.data = append(b.data, p...)

	return len(p), nil
}

func (s *Service) IndexPendingDocuments(
	ctx context.Context,
	limit int,
) (domain.DocumentBatch, error) {
	out := domain.DocumentBatch{
		Results: []domain.DocumentIndex{},
	}

	if err := validateContext(ctx); err != nil {
		return out, err
	}

	if limit == 0 {
		limit = 5
	}

	if limit < 1 || limit > 20 {
		return out, domain.ErrDocumentInvalid
	}

	repo, err := s.documentRepository()
	if err != nil {
		return out, err
	}

	keys, err := repo.PendingDocumentIDs(ctx, limit+1)
	if err != nil {
		return out, err
	}

	if len(keys) > limit {
		out.HasMore = true
		keys = keys[:limit]
	}

	for _, key := range keys {
		value, err := s.IndexDocument(ctx, key, false)

		if errors.Is(err, ports.ErrRevisionConflict) ||
			errors.Is(err, ports.ErrAttachmentNotFound) ||
			errors.Is(err, domain.ErrDocumentUnavailable) {

			out.Conflicts++
			continue
		}

		if err != nil {
			return out, err
		}

		out.Results = append(out.Results, value)
	}

	return out, nil
}
