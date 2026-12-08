package application

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"

	"github.com/ashklucy5/finishline/backend/internal/features/knowledge/domain"
	"github.com/ashklucy5/finishline/backend/internal/features/knowledge/ports"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

const attachmentRecoveryPageSize = 200

var (
	ErrAttachmentLifecycleUnavailable = errors.New(
		"attachment lifecycle repository is unavailable",
	)

	ErrAttachmentInventoryUnavailable = errors.New(
		"encrypted attachment inventory is unavailable",
	)

	ErrAttachmentStagingCleanupUnavailable = errors.New(
		"encrypted attachment staging cleanup is unavailable",
	)
)

type AttachmentRecoveryResult struct {
	CompletedDeletes   int
	RemovedOrphanFiles int
	RemovedStagedFiles int
	MarkedMissing      int
	RestoredMissing    int
	IntegrityFailures  int
}

func (s *Service) DeleteAttachment(
	ctx context.Context,
	query AttachmentIDQuery,
) error {
	if err := validateContext(ctx); err != nil {
		return err
	}

	if query.AttachmentID.IsZero() {
		return domain.ErrInvalidAttachmentID
	}

	if s.attachmentStore == nil {
		return ErrAttachmentStorageUnavailable
	}

	repository, err := s.attachmentLifecycleRepository()
	if err != nil {
		return err
	}

	deleter, ok := s.attachmentStore.(ports.IdempotentAttachmentDeleter)
	if !ok {
		return ErrAttachmentInventoryUnavailable
	}

	attachment, err := s.repository.FindAttachment(
		ctx,
		query.AttachmentID,
	)
	if err != nil {
		return err
	}

	return s.finishAttachmentDeletion(
		ctx,
		repository,
		deleter,
		attachment,
	)
}

// RecoverAttachments reconciles encrypted files and their SQLite metadata.
//
// It is safe to run repeatedly. Interrupted deletions, abandoned staging
// files, orphaned encrypted files and missing encrypted files are handled
// without deleting canonical Notes or Projects.
//
// The application invokes this during startup before accepting normal work.
func (s *Service) RecoverAttachments(
	ctx context.Context,
) (AttachmentRecoveryResult, error) {
	var result AttachmentRecoveryResult

	if err := validateContext(ctx); err != nil {
		return result, err
	}

	if s.attachmentStore == nil {
		return result, ErrAttachmentStorageUnavailable
	}

	repository, err := s.attachmentLifecycleRepository()
	if err != nil {
		return result, err
	}

	inventory, ok := s.attachmentStore.(ports.AttachmentInventory)
	if !ok {
		return result, ErrAttachmentInventoryUnavailable
	}

	deleter, ok := s.attachmentStore.(ports.IdempotentAttachmentDeleter)
	if !ok {
		return result, ErrAttachmentInventoryUnavailable
	}

	stagingCleaner, ok := s.attachmentStore.(ports.StagedAttachmentCleaner)
	if !ok {
		return result, ErrAttachmentStagingCleanupUnavailable
	}

	// STEP 1: Remove abandoned temporary uploads.
	//
	// CleanupStagedFiles coordinates with active vault writes through
	// the AttachmentStore write lock.
	removed, err := stagingCleaner.CleanupStagedFiles(ctx)
	if err != nil {
		return result, fmt.Errorf(
			"clean abandoned attachment staging files: %w",
			err,
		)
	}
	result.RemovedStagedFiles = removed

	// STEP 2: Finish deletions interrupted by a previous process.
	for {
		if err := ctx.Err(); err != nil {
			return result, err
		}

		pending, err := repository.ListAttachmentsByState(
			ctx,
			domain.AttachmentStateDeleting,
			attachmentRecoveryPageSize,
			0,
		)
		if err != nil {
			return result, fmt.Errorf(
				"list interrupted attachment deletions: %w",
				err,
			)
		}

		if len(pending) == 0 {
			break
		}

		for _, attachment := range pending {
			if err := s.finishAttachmentDeletion(
				ctx,
				repository,
				deleter,
				attachment,
			); err != nil {
				return result, fmt.Errorf(
					"recover attachment deletion %s: %w",
					attachment.ID().String(),
					err,
				)
			}

			result.CompletedDeletes++
		}
	}

	// STEP 3: Read physical vault inventory and metadata inventory.
	storedIDs, err := inventory.ListIDs(ctx)
	if err != nil {
		return result, fmt.Errorf(
			"read encrypted attachment inventory: %w",
			err,
		)
	}

	metadataIDs, err := repository.ListAttachmentIDs(ctx)
	if err != nil {
		return result, fmt.Errorf(
			"read attachment metadata inventory: %w",
			err,
		)
	}

	stored := make(map[id.UUID]struct{}, len(storedIDs))
	for _, attachmentID := range storedIDs {
		stored[attachmentID] = struct{}{}
	}

	metadata := make(map[id.UUID]struct{}, len(metadataIDs))
	for _, attachmentID := range metadataIDs {
		metadata[attachmentID] = struct{}{}
	}

	// STEP 4: Remove encrypted files left behind by interrupted uploads.
	// A file is considered orphaned only when no metadata record exists.
	for _, attachmentID := range storedIDs {
		if err := ctx.Err(); err != nil {
			return result, err
		}

		if _, exists := metadata[attachmentID]; exists {
			continue
		}

		if err := deleter.DeleteIfExists(ctx, attachmentID); err != nil {
			return result, fmt.Errorf(
				"remove orphaned encrypted attachment %s: %w",
				attachmentID.String(),
				err,
			)
		}

		result.RemovedOrphanFiles++
	}

	// STEP 5: Load both states before changing any records.
	// This keeps offset pagination stable while lifecycle states change.
	activeAttachments, err := s.loadAttachmentsByState(
		ctx,
		repository,
		domain.AttachmentStateActive,
	)
	if err != nil {
		return result, err
	}

	missingAttachments, err := s.loadAttachmentsByState(
		ctx,
		repository,
		domain.AttachmentStateMissing,
	)
	if err != nil {
		return result, err
	}

	// STEP 6: Mark metadata whose encrypted file is absent as missing.
	for _, attachment := range activeAttachments {
		if err := ctx.Err(); err != nil {
			return result, err
		}

		if _, exists := stored[attachment.ID()]; exists {
			continue
		}

		expectedRevision := attachment.Revision()

		if err := attachment.MarkMissing(); err != nil {
			return result, err
		}

		if err := repository.SaveAttachment(
			ctx,
			attachment,
			expectedRevision,
		); err != nil {
			return result, fmt.Errorf(
				"mark missing attachment %s: %w",
				attachment.ID().String(),
				err,
			)
		}

		result.MarkedMissing++
	}

	// STEP 7: If a missing file has reappeared, authenticate it and
	// compare its plaintext SHA-256 and size before restoring its state.
	for _, attachment := range missingAttachments {
		if err := ctx.Err(); err != nil {
			return result, err
		}

		if _, exists := stored[attachment.ID()]; !exists {
			continue
		}

		if err := s.verifyStoredAttachment(ctx, attachment); err != nil {
			if ctx.Err() != nil {
				return result, ctx.Err()
			}

			// Keep the metadata in the missing state. Never restore
			// an attachment whose encrypted contents cannot be verified.
			result.IntegrityFailures++
			continue
		}

		expectedRevision := attachment.Revision()

		if err := attachment.MarkActive(); err != nil {
			return result, err
		}

		if err := repository.SaveAttachment(
			ctx,
			attachment,
			expectedRevision,
		); err != nil {
			return result, fmt.Errorf(
				"restore verified attachment %s: %w",
				attachment.ID().String(),
				err,
			)
		}

		result.RestoredMissing++
	}

	return result, nil
}

func (s *Service) finishAttachmentDeletion(
	ctx context.Context,
	repository ports.AttachmentLifecycleRepository,
	deleter ports.IdempotentAttachmentDeleter,
	attachment *domain.Attachment,
) error {
	if attachment == nil {
		return errors.New("attachment is required")
	}

	// Persist the deletion intent before touching the encrypted file.
	if !attachment.IsDeleting() {
		expectedRevision := attachment.Revision()

		if err := attachment.MarkDeleting(); err != nil {
			return err
		}

		if err := repository.SaveAttachment(
			ctx,
			attachment,
			expectedRevision,
		); err != nil {
			return fmt.Errorf(
				"persist attachment deletion intent: %w",
				err,
			)
		}
	}

	// Deleting an already absent encrypted file is safe.
	if err := deleter.DeleteIfExists(
		ctx,
		attachment.ID(),
	); err != nil {
		return fmt.Errorf(
			"delete encrypted attachment file: %w",
			err,
		)
	}

	// Remove metadata only after the encrypted file is absent.
	if err := repository.DeleteAttachment(
		ctx,
		attachment.ID(),
		attachment.Revision(),
	); err != nil {
		return fmt.Errorf(
			"delete attachment metadata: %w",
			err,
		)
	}

	return nil
}

func (s *Service) loadAttachmentsByState(
	ctx context.Context,
	repository ports.AttachmentLifecycleRepository,
	state domain.AttachmentLifecycleState,
) ([]*domain.Attachment, error) {
	result := make([]*domain.Attachment, 0)
	offset := 0

	for {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		page, err := repository.ListAttachmentsByState(
			ctx,
			state,
			attachmentRecoveryPageSize,
			offset,
		)
		if err != nil {
			return nil, fmt.Errorf(
				"list attachments in state %s: %w",
				state,
				err,
			)
		}

		result = append(result, page...)

		if len(page) < attachmentRecoveryPageSize {
			break
		}

		offset += len(page)
	}

	return result, nil
}

func (s *Service) attachmentLifecycleRepository() (
	ports.AttachmentLifecycleRepository,
	error,
) {
	repository, ok := s.repository.(ports.AttachmentLifecycleRepository)
	if !ok {
		return nil, ErrAttachmentLifecycleUnavailable
	}

	return repository, nil
}

func (s *Service) verifyStoredAttachment(
	ctx context.Context,
	attachment *domain.Attachment,
) error {
	checksum := sha256.New()

	writer := &checksumWriter{
		destination: io.Discard,
		checksum:    checksum,
	}

	written, err := s.attachmentStore.ReadTo(
		ctx,
		attachment.ID(),
		writer,
	)
	if err != nil {
		return err
	}

	if written != attachment.SizeBytes() ||
		writer.size != attachment.SizeBytes() ||
		hex.EncodeToString(checksum.Sum(nil)) != attachment.SHA256() {
		return ErrAttachmentIntegrityMismatch
	}

	return nil
}
