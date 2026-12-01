package security

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
)

const maxVaultMetadataSize = 64 * 1024

type FileVaultMetadataStore struct {
	path string
	mu   sync.Mutex
}

func NewFileVaultMetadataStore(
	dataDir string,
) (*FileVaultMetadataStore, error) {
	dataDir = strings.TrimSpace(dataDir)

	if dataDir == "" {
		return nil, errors.New(
			"vault data directory is required",
		)
	}

	absoluteDir, err := filepath.Abs(dataDir)
	if err != nil {
		return nil, fmt.Errorf(
			"resolve vault data directory: %w",
			err,
		)
	}

	return &FileVaultMetadataStore{
		path: filepath.Join(
			absoluteDir,
			"vault",
			"vault.metadata.json",
		),
	}, nil
}

func (s *FileVaultMetadataStore) LoadMetadata(
	ctx context.Context,
) ([]byte, error) {
	if ctx == nil {
		return nil, errors.New(
			"metadata context cannot be nil",
		)
	}

	if err := ctx.Err(); err != nil {
		return nil, err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	file, err := os.Open(s.path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, ErrVaultStoreNotFound
		}

		return nil, fmt.Errorf(
			"open vault metadata: %w",
			err,
		)
	}
	defer file.Close()

	contents, err := io.ReadAll(
		io.LimitReader(
			file,
			maxVaultMetadataSize+1,
		),
	)
	if err != nil {
		return nil, fmt.Errorf(
			"read vault metadata: %w",
			err,
		)
	}

	if len(contents) == 0 ||
		len(contents) > maxVaultMetadataSize {
		return nil, fmt.Errorf(
			"%w: invalid metadata file size",
			ErrInvalidVaultMetadata,
		)
	}

	if err := ctx.Err(); err != nil {
		clear(contents)
		return nil, err
	}

	return contents, nil
}

// CreateMetadata atomically publishes metadata without replacing
// an existing metadata file.
//
// The temporary file is completely written and synchronized
// before its hard link is installed at the final path.
func (s *FileVaultMetadataStore) CreateMetadata(
	ctx context.Context,
	metadata []byte,
) error {
	if ctx == nil {
		return errors.New(
			"metadata context cannot be nil",
		)
	}

	if err := ctx.Err(); err != nil {
		return err
	}

	if len(metadata) == 0 ||
		len(metadata) > maxVaultMetadataSize {
		return fmt.Errorf(
			"%w: invalid metadata file size",
			ErrInvalidVaultMetadata,
		)
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	directory := filepath.Dir(s.path)

	if err := os.MkdirAll(directory, 0700); err != nil {
		return fmt.Errorf(
			"create vault metadata directory: %w",
			err,
		)
	}

	file, err := os.CreateTemp(
		directory,
		".vault-metadata-*",
	)
	if err != nil {
		return fmt.Errorf(
			"create temporary vault metadata: %w",
			err,
		)
	}

	temporaryPath := file.Name()
	defer os.Remove(temporaryPath)

	closed := false

	defer func() {
		if !closed {
			_ = file.Close()
		}
	}()

	if err := file.Chmod(0600); err != nil {
		return fmt.Errorf(
			"set metadata file permissions: %w",
			err,
		)
	}

	if _, err := file.Write(metadata); err != nil {
		return fmt.Errorf(
			"write temporary vault metadata: %w",
			err,
		)
	}

	if err := file.Sync(); err != nil {
		return fmt.Errorf(
			"synchronize temporary vault metadata: %w",
			err,
		)
	}

	if err := file.Close(); err != nil {
		return fmt.Errorf(
			"close temporary vault metadata: %w",
			err,
		)
	}

	closed = true

	if err := ctx.Err(); err != nil {
		return err
	}

	// os.Link creates the destination only if it does not
	// already exist. Both paths are on the same filesystem.

	if runtime.GOOS == "android" {
		// Android may deny hard-link creation.
		// Reserve the destination with O_EXCL, then atomically
		// replace our own placeholder using same-directory rename.
		placeholder, err := os.OpenFile(
			s.path,
			os.O_CREATE|os.O_EXCL|os.O_WRONLY,
			0600,
		)
		if err != nil {
			if errors.Is(err, os.ErrExist) {
				return ErrVaultStoreAlreadyExists
			}

			return fmt.Errorf(
				"reserve vault metadata destination: %w",
				err,
			)
		}

		if err := placeholder.Close(); err != nil {
			return fmt.Errorf(
				"close vault metadata reservation: %w",
				err,
			)
		}

		if err := os.Rename(temporaryPath, s.path); err != nil {
			return fmt.Errorf(
				"atomically install vault metadata: %w",
				err,
			)
		}
	} else {
		if err := os.Link(temporaryPath, s.path); err != nil {
			if errors.Is(err, os.ErrExist) {
				return ErrVaultStoreAlreadyExists
			}

			return fmt.Errorf(
				"atomically install vault metadata: %w",
				err,
			)
		}
	}

	// Synchronize the directory entry on platforms that support
	// directory synchronization. Windows does not expose the
	// same directory-sync behavior through this implementation.
	if runtime.GOOS != "windows" {
		directoryFile, err := os.Open(directory)
		if err != nil {
			return fmt.Errorf(
				"open vault metadata directory for synchronization: %w",
				err,
			)
		}

		syncErr := directoryFile.Sync()
		closeErr := directoryFile.Close()

		if syncErr != nil {
			return fmt.Errorf(
				"synchronize vault metadata directory: %w",
				syncErr,
			)
		}

		if closeErr != nil {
			return fmt.Errorf(
				"close vault metadata directory: %w",
				closeErr,
			)
		}
	}

	return nil
}
