package backup

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/ashklucy5/finishline/backend/internal/platform/database/sqlite"
	"github.com/ashklucy5/finishline/backend/internal/platform/security"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

const knowledgeSchemaVersion = "20261206162641"

var ErrBackupAttachmentConsistency = errors.New(
	"backup attachment consistency verification failed",
)

type attachmentReference struct {
	ID     id.UUID
	Size   int64
	SHA256 string
}

func readActiveAttachmentReferences(
	ctx context.Context,
	databasePath string,
	databaseKey []byte,
	schemaVersion string,
) (
	references []attachmentReference,
	hasMetadata bool,
	resultErr error,
) {
	database, err := sqlite.Open(
		ctx,
		sqlite.Config{
			Path:           databasePath,
			Key:            databaseKey,
			ReaderPoolSize: 1,
		},
	)
	if err != nil {
		return nil, false, err
	}

	defer func() {
		resultErr = errors.Join(
			resultErr,
			database.Close(),
		)
	}()

	var count int

	err = database.Reader().QueryRowContext(ctx, `
		SELECT count(*)
		FROM sqlite_schema
		WHERE type = 'table'
			AND name = 'attachment_metadata'
	`).Scan(&count)
	if err != nil {
		return nil, false, err
	}

	if count == 0 {
		if schemaVersion >= knowledgeSchemaVersion {
			return nil, false, fmt.Errorf(
				"%w: attachment metadata table is missing",
				ErrBackupAttachmentConsistency,
			)
		}

		// Preserve compatibility with snapshots created
		// before Knowledge Management was introduced.
		return nil, false, nil
	}

	rows, err := database.Reader().QueryContext(ctx, `
		SELECT
			id,
			size_bytes,
			sha256,
			relative_path
		FROM attachment_metadata
		WHERE lifecycle_state = 'active'
		ORDER BY id
	`)
	if err != nil {
		return nil, true, err
	}
	defer rows.Close()

	for rows.Next() {
		if err := ctx.Err(); err != nil {
			return nil, true, err
		}

		if len(references) >= maxManifestFiles-4 {
			return nil, true, fmt.Errorf(
				"%w: attachment count exceeds archive limit",
				ErrBackupAttachmentConsistency,
			)
		}

		var reference attachmentReference
		var rawID []byte
		var relativePath string

		if err := rows.Scan(
			&rawID,
			&reference.Size,
			&reference.SHA256,
			&relativePath,
		); err != nil {
			return nil, true, err
		}

		if len(rawID) != 16 {
			return nil, true, ErrBackupAttachmentConsistency
		}

		copy(reference.ID[:], rawID)

		if reference.ID.IsZero() ||
			reference.Size < 0 ||
			reference.Size > int64(maxArchivePlaintext) {

			return nil, true, ErrBackupAttachmentConsistency
		}

		hash, err := hex.DecodeString(reference.SHA256)

		if err != nil ||
			len(hash) != sha256.Size ||
			reference.SHA256 != strings.ToLower(reference.SHA256) {

			return nil, true, ErrBackupAttachmentConsistency
		}

		expectedPath := "attachments/" +
			reference.ID.String() +
			".flatt"

		if relativePath != expectedPath {
			return nil, true, ErrBackupAttachmentConsistency
		}

		references = append(
			references,
			reference,
		)
	}

	if err := rows.Err(); err != nil {
		return nil, true, err
	}

	return references, true, nil
}

func verifyReferencedAttachment(
	ctx context.Context,
	store *security.AttachmentStore,
	reference attachmentReference,
) error {
	hash := sha256.New()

	written, err := store.ReadTo(
		ctx,
		reference.ID,
		hash,
	)
	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}

		return fmt.Errorf(
			"%w: referenced encrypted attachment is unavailable or invalid: %v",
			ErrBackupAttachmentConsistency,
			err,
		)
	}

	if written != reference.Size ||
		hex.EncodeToString(hash.Sum(nil)) != reference.SHA256 {

		return fmt.Errorf(
			"%w: attachment plaintext metadata mismatch",
			ErrBackupAttachmentConsistency,
		)
	}

	return nil
}

func snapshotAttachmentSet(
	ctx context.Context,
	databaseSnapshot string,
	databaseKey []byte,
	schemaVersion string,
	sourceDirectory string,
	destinationDirectory string,
	attachmentKey []byte,
) (
	snapshots []security.AttachmentSnapshot,
	resultErr error,
) {
	references, hasMetadata, err := readActiveAttachmentReferences(
		ctx,
		databaseSnapshot,
		databaseKey,
		schemaVersion,
	)
	if err != nil {
		return nil, err
	}

	if !hasMetadata {
		// Compatibility with older backup formats and
		// databases predating attachment metadata.
		store, err := security.NewAttachmentStore(
			sourceDirectory,
			attachmentKey,
		)
		if err != nil {
			return nil, err
		}

		defer func() {
			resultErr = errors.Join(
				resultErr,
				store.Close(),
			)
		}()

		return store.SnapshotEncrypted(
			ctx,
			destinationDirectory,
		)
	}

	stagedStore, err := security.NewAttachmentStore(
		destinationDirectory,
		attachmentKey,
	)
	if err != nil {
		return nil, err
	}

	defer func() {
		resultErr = errors.Join(
			resultErr,
			stagedStore.Close(),
		)
	}()

	snapshots = make(
		[]security.AttachmentSnapshot,
		0,
		len(references),
	)

	for _, reference := range references {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		name := reference.ID.String() + ".flatt"

		source := filepath.Join(
			sourceDirectory,
			name,
		)

		destination := filepath.Join(
			destinationDirectory,
			name,
		)

		// Allow bounded encrypted-container overhead.
		maxSize := reference.Size +
			reference.Size/1024 +
			4096

		size, encryptedHash, err := copyRegularFile(
			ctx,
			source,
			destination,
			maxSize,
		)
		if err != nil {
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}

			return nil, fmt.Errorf(
				"%w: copy referenced attachment: %v",
				ErrBackupAttachmentConsistency,
				err,
			)
		}

		// The copied file, not merely the original source,
		// must authenticate and match the database snapshot.
		if err := verifyReferencedAttachment(
			ctx,
			stagedStore,
			reference,
		); err != nil {
			return nil, err
		}

		snapshots = append(
			snapshots,
			security.AttachmentSnapshot{
				ID:            reference.ID,
				EncryptedSize: size,
				PlaintextSize: reference.Size,
				SHA256:        encryptedHash,
			},
		)
	}

	return snapshots, nil
}

func validateBackupAttachmentReferences(
	ctx context.Context,
	databasePath string,
	databaseKey []byte,
	schemaVersion string,
	attachmentDirectory string,
	attachmentKey []byte,
) (resultErr error) {
	references, hasMetadata, err := readActiveAttachmentReferences(
		ctx,
		databasePath,
		databaseKey,
		schemaVersion,
	)
	if err != nil {
		return err
	}

	if !hasMetadata || len(references) == 0 {
		return nil
	}

	store, err := security.NewAttachmentStore(
		attachmentDirectory,
		attachmentKey,
	)
	if err != nil {
		return err
	}

	defer func() {
		resultErr = errors.Join(
			resultErr,
			store.Close(),
		)
	}()

	for _, reference := range references {
		if err := verifyReferencedAttachment(
			ctx,
			store,
			reference,
		); err != nil {
			return err
		}
	}

	return nil
}
