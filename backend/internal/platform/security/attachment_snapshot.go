package security

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

// AttachmentSnapshot describes one already-encrypted attachment copied into
// a backup staging directory. Size and SHA256 refer to the encrypted blob.
type AttachmentSnapshot struct {
	ID            id.UUID
	EncryptedSize int64
	PlaintextSize int64
	SHA256        string
}

// SnapshotEncrypted verifies and copies every published attachment into
// destinationDir. The exclusive store lock prevents Put, ReadTo, Delete and
// Close calls on this store from changing the source set during the snapshot.
// Incomplete temporary files are deliberately excluded; only published .flatt
// files are part of the attachment store's durable state.
func (s *AttachmentStore) SnapshotEncrypted(
	ctx context.Context,
	destinationDir string,
) ([]AttachmentSnapshot, error) {
	if s == nil {
		return nil, errors.New("attachment store is required")
	}
	if ctx == nil {
		return nil, errors.New("attachment snapshot context cannot be nil")
	}
	if strings.TrimSpace(destinationDir) == "" {
		return nil, errors.New("attachment snapshot destination is required")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if s.closed {
		return nil, ErrAttachmentStoreClosed
	}

	absoluteDestination, err := filepath.Abs(destinationDir)
	if err != nil {
		return nil, fmt.Errorf("resolve attachment snapshot directory: %w", err)
	}
	if err := os.MkdirAll(absoluteDestination, 0700); err != nil {
		return nil, fmt.Errorf("create attachment snapshot directory: %w", err)
	}

	entries, err := os.ReadDir(s.root)
	if err != nil {
		return nil, fmt.Errorf("list attachment store: %w", err)
	}

	// Use a separate lock object to call the normal authenticated reader while
	// this store's exclusive lock freezes its published file set.
	verifier := &AttachmentStore{
		root: s.root,
		key:  s.key,
	}

	snapshots := make([]AttachmentSnapshot, 0, len(entries))

	for _, entry := range entries {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		name := entry.Name()
		if strings.HasPrefix(name, ".attachment-") && strings.HasSuffix(name, ".tmp") {
			continue
		}
		if !strings.HasSuffix(name, ".flatt") {
			return nil, fmt.Errorf("unexpected file in attachment store: %q", name)
		}

		idText := strings.TrimSuffix(name, ".flatt")
		attachmentID, err := id.Parse(idText)
		if err != nil || attachmentID.IsZero() {
			return nil, fmt.Errorf("invalid attachment filename %q", name)
		}

		sourcePath := filepath.Join(s.root, name)
		info, err := os.Lstat(sourcePath)
		if err != nil {
			return nil, fmt.Errorf("inspect attachment %s: %w", attachmentID, err)
		}
		if !info.Mode().IsRegular() {
			return nil, fmt.Errorf("attachment %s is not a regular file", attachmentID)
		}

		plaintextSize, err := verifier.Verify(ctx, attachmentID)
		if err != nil {
			return nil, fmt.Errorf("verify attachment %s before backup: %w", attachmentID, err)
		}

		source, err := os.Open(sourcePath)
		if err != nil {
			return nil, fmt.Errorf("open attachment %s for backup: %w", attachmentID, err)
		}

		destinationPath := filepath.Join(absoluteDestination, name)
		destination, err := os.OpenFile(
			destinationPath,
			os.O_CREATE|os.O_EXCL|os.O_WRONLY,
			0600,
		)
		if err != nil {
			_ = source.Close()
			return nil, fmt.Errorf("create attachment snapshot %s: %w", attachmentID, err)
		}

		hash := sha256.New()
		copied, copyErr := io.Copy(io.MultiWriter(destination, hash), source)
		sourceCloseErr := source.Close()
		syncErr := destination.Sync()
		destinationCloseErr := destination.Close()

		if copyErr != nil {
			return nil, fmt.Errorf("copy encrypted attachment %s: %w", attachmentID, copyErr)
		}
		if sourceCloseErr != nil {
			return nil, fmt.Errorf("close source attachment %s: %w", attachmentID, sourceCloseErr)
		}
		if syncErr != nil {
			return nil, fmt.Errorf("synchronize attachment snapshot %s: %w", attachmentID, syncErr)
		}
		if destinationCloseErr != nil {
			return nil, fmt.Errorf("close attachment snapshot %s: %w", attachmentID, destinationCloseErr)
		}
		if copied != info.Size() {
			return nil, fmt.Errorf("attachment %s changed while being copied", attachmentID)
		}

		snapshotVerifier := &AttachmentStore{
			root: absoluteDestination,
			key:  s.key,
		}
		snapshotPlaintextSize, verifyErr := snapshotVerifier.Verify(ctx, attachmentID)
		if verifyErr != nil {
			return nil, fmt.Errorf("verify copied attachment snapshot %s: %w", attachmentID, verifyErr)
		}
		if snapshotPlaintextSize != plaintextSize {
			return nil, fmt.Errorf("attachment %s changed during snapshot", attachmentID)
		}

		snapshots = append(snapshots, AttachmentSnapshot{
			ID:            attachmentID,
			EncryptedSize: copied,
			PlaintextSize: plaintextSize,
			SHA256:        hex.EncodeToString(hash.Sum(nil)),
		})
	}

	sort.Slice(snapshots, func(i, j int) bool {
		return snapshots[i].ID.String() < snapshots[j].ID.String()
	})

	return snapshots, nil
}
