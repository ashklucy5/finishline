package backup

import (
	"context"
	"errors"
	"os"
	"path/filepath"

	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type PortableExport struct {
	ID   string `json:"id"`
	Path string `json:"path"`
	Size int64  `json:"size_bytes"`
}

func (s *AutomaticService) portableExportDirectory() string {
	return filepath.Join(
		s.service.dataDir,
		"backups",
		"portable-outbound",
	)
}

func (s *AutomaticService) ExportPortable(
	ctx context.Context,
	password []byte,
) (PortableExport, error) {
	if s == nil || ctx == nil {
		return PortableExport{}, errors.New(
			"portable backup service is unavailable",
		)
	}

	credential, err := NewPasswordCredential(password)
	if err != nil {
		return PortableExport{}, err
	}
	defer credential.Close()

	if !s.mu.TryLock() {
		return PortableExport{}, ErrAutomaticBackupBusy
	}
	defer s.mu.Unlock()

	if s.closed {
		return PortableExport{}, ErrAutomaticBackupClosed
	}

	if err := ctx.Err(); err != nil {
		return PortableExport{}, err
	}

	root := s.portableExportDirectory()

	if err := ensureBackupDirectory(filepath.Dir(root)); err != nil {
		return PortableExport{}, err
	}

	if err := ensureBackupDirectory(root); err != nil {
		return PortableExport{}, err
	}

	exportID, err := id.NewUUIDv7At(s.clock.Now())
	if err != nil {
		return PortableExport{}, err
	}

	work := filepath.Join(root, exportID.String())

	if err := os.Mkdir(work, 0700); err != nil {
		return PortableExport{}, err
	}

	published := false

	defer func() {
		if !published {
			_ = os.RemoveAll(work)
		}
	}()

	archivePath := filepath.Join(work, "portable.flbackup")

	err = s.session.WithBackupMaterial(
		ctx,
		func(masterKey, _ []byte) error {
			_, err := s.service.CreatePortable(
				ctx,
				archivePath,
				Keys{
					MasterKey:   masterKey,
					DatabaseKey: s.databaseKey,
				},
				credential,
			)

			return err
		},
	)

	if err != nil {
		return PortableExport{}, err
	}

	// Verify the complete archive using the real restore engine.
	// No recovered keys leave the backup package.
	verificationPath := filepath.Join(work, "verification")

	restored, err := NewRestoreService().RestorePortable(
		ctx,
		archivePath,
		verificationPath,
		credential,
	)

	if err != nil {
		return PortableExport{}, errors.Join(
			ErrAutomaticBackupVerification,
			err,
		)
	}

	if err := restored.Close(); err != nil {
		return PortableExport{}, err
	}

	if err := os.RemoveAll(verificationPath); err != nil {
		return PortableExport{}, err
	}

	if err := ctx.Err(); err != nil {
		return PortableExport{}, err
	}

	info, err := os.Stat(archivePath)
	if err != nil {
		return PortableExport{}, err
	}

	if !info.Mode().IsRegular() || info.Size() <= 0 {
		return PortableExport{}, ErrAutomaticBackupVerification
	}

	published = true

	return PortableExport{
		ID:   exportID.String(),
		Path: archivePath,
		Size: info.Size(),
	}, nil
}

func (s *AutomaticService) DiscardPortableExport(
	ctx context.Context,
	exportID string,
) error {
	if s == nil || ctx == nil {
		return errors.New("portable backup service is unavailable")
	}

	key, err := id.Parse(exportID)

	if err != nil || key.IsZero() || key.String() != exportID {
		return errors.New("invalid portable export identifier")
	}

	if err := ctx.Err(); err != nil {
		return err
	}

	if !s.mu.TryLock() {
		return ErrAutomaticBackupBusy
	}
	defer s.mu.Unlock()

	if s.closed {
		return ErrAutomaticBackupClosed
	}

	root := s.portableExportDirectory()
	work := filepath.Join(root, key.String())

	for _, directory := range []string{
		filepath.Dir(root),
		root,
		work,
	} {
		info, err := os.Lstat(directory)

		if errors.Is(err, os.ErrNotExist) {
			return nil
		}

		if err != nil {
			return err
		}

		if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
			return errors.New("invalid portable export directory")
		}
	}

	return os.RemoveAll(work)
}
