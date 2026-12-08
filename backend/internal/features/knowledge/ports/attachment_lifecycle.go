package ports

import (
	"context"

	"github.com/ashklucy5/finishline/backend/internal/features/knowledge/domain"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

// AttachmentLifecycleRepository provides revision-controlled
// attachment lifecycle operations in SQLite.
type AttachmentLifecycleRepository interface {
	SaveAttachment(
		context.Context,
		*domain.Attachment,
		int64,
	) error

	DeleteAttachment(
		context.Context,
		id.UUID,
		int64,
	) error

	ListAttachmentsByState(
		context.Context,
		domain.AttachmentLifecycleState,
		int,
		int,
	) ([]*domain.Attachment, error)

	ListAttachmentIDs(context.Context) ([]id.UUID, error)
}

// AttachmentInventory lists encrypted files physically present in the vault.
type AttachmentInventory interface {
	ListIDs(context.Context) ([]id.UUID, error)
}

// IdempotentAttachmentDeleter supports safe recovery after interrupted deletion.
type IdempotentAttachmentDeleter interface {
	DeleteIfExists(context.Context, id.UUID) error
}

// StagedAttachmentCleaner removes temporary encrypted files left by
// interrupted uploads. It must coordinate with active vault writes.
type StagedAttachmentCleaner interface {
	CleanupStagedFiles(context.Context) (int, error)
}
