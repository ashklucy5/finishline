package security

import (
	"context"
	"errors"
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

// ListIDs returns the UUIDs of encrypted attachment files in the vault.
// Temporary upload files are intentionally excluded.
func (s *AttachmentStore) ListIDs(
	ctx context.Context,
) ([]id.UUID, error) {
	if ctx == nil {
		return nil, errors.New("attachment inventory context cannot be nil")
	}

	if err := ctx.Err(); err != nil {
		return nil, err
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	if s.closed {
		return nil, ErrAttachmentStoreClosed
	}

	s.writeMu.Lock()
	defer s.writeMu.Unlock()

	entries, err := os.ReadDir(s.root)
	if err != nil {
		return nil, fmt.Errorf(
			"read attachment inventory: %w",
			err,
		)
	}

	result := make([]id.UUID, 0)

	for _, entry := range entries {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		if entry.IsDir() {
			continue
		}

		name := entry.Name()

		if !strings.HasSuffix(name, ".flatt") {
			continue
		}

		idText := strings.TrimSuffix(name, ".flatt")

		attachmentID, err := id.Parse(idText)
		if err != nil {
			return nil, fmt.Errorf(
				"invalid encrypted attachment filename %q: %w",
				name,
				err,
			)
		}

		if attachmentID.String()+".flatt" != name {
			return nil, fmt.Errorf(
				"non-canonical encrypted attachment filename %q",
				name,
			)
		}

		result = append(result, attachmentID)
	}

	sort.Slice(result, func(i, j int) bool {
		return result[i].String() < result[j].String()
	})

	return result, nil
}

// CleanupStagedFiles removes abandoned temporary upload files.
//
// AttachmentStore.Put holds writeMu for its entire staging and publication
// operation. Acquiring writeMu here ensures that an active upload is not
// mistaken for an abandoned upload.
//
// This operation is safe during startup recovery.
func (s *AttachmentStore) CleanupStagedFiles(
	ctx context.Context,
) (int, error) {
	if ctx == nil {
		return 0, errors.New("staging cleanup context cannot be nil")
	}

	if err := ctx.Err(); err != nil {
		return 0, err
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	if s.closed {
		return 0, ErrAttachmentStoreClosed
	}

	s.writeMu.Lock()
	defer s.writeMu.Unlock()

	entries, err := os.ReadDir(s.root)
	if err != nil {
		return 0, fmt.Errorf(
			"read attachment staging directory: %w",
			err,
		)
	}

	removed := 0

	for _, entry := range entries {
		if err := ctx.Err(); err != nil {
			return removed, err
		}

		name := entry.Name()

		if !strings.HasPrefix(name, ".attachment-") ||
			!strings.HasSuffix(name, ".tmp") {
			continue
		}

		if entry.IsDir() {
			continue
		}

		info, err := entry.Info()
		if err != nil {
			return removed, fmt.Errorf(
				"inspect staged attachment %q: %w",
				name,
				err,
			)
		}

		// Do not follow or remove symbolic links or special files.
		if !info.Mode().IsRegular() {
			continue
		}

		path := s.root + string(os.PathSeparator) + name

		if err := os.Remove(path); err != nil {
			if errors.Is(err, os.ErrNotExist) {
				continue
			}

			return removed, fmt.Errorf(
				"remove abandoned staged attachment %q: %w",
				name,
				err,
			)
		}

		removed++
	}

	return removed, nil
}

// DeleteIfExists is safe to repeat after an interrupted deletion.
func (s *AttachmentStore) DeleteIfExists(
	ctx context.Context,
	attachmentID id.UUID,
) error {
	err := s.Delete(ctx, attachmentID)

	if errors.Is(err, ErrAttachmentNotFound) {
		return nil
	}

	return err
}
