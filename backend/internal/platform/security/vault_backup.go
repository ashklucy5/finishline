package security

import (
	"context"
	"encoding/base64"
	"errors"
)

// CloneForBackup creates an independently owned vault session
// for the local backup service.
//
// The caller must close the returned session during shutdown.
// No raw master key is returned.
func (s *VaultSession) CloneForBackup() (
	*VaultSession,
	error,
) {
	if s == nil {
		return nil, errors.New(
			"vault session is required",
		)
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	if s.closed {
		return nil, ErrVaultSessionClosed
	}

	return newVaultSession(
		s.masterKey,
		s.metadata,
	), nil
}

// WithBackupMaterial provides temporary key copies to trusted
// internal backup code.
//
// The callback must not retain, log, serialize or otherwise
// expose the supplied keys. The copies are cleared upon return.
func (s *VaultSession) WithBackupMaterial(
	ctx context.Context,
	use func(masterKey, backupKey []byte) error,
) error {
	if s == nil ||
		ctx == nil ||
		use == nil {

		return errors.New(
			"vault session, context and backup callback are required",
		)
	}

	if err := ctx.Err(); err != nil {
		return err
	}

	s.mu.RLock()

	if s.closed {
		s.mu.RUnlock()
		return ErrVaultSessionClosed
	}

	masterKey := append(
		[]byte(nil),
		s.masterKey...,
	)

	encodedSalt := s.metadata.Salt

	s.mu.RUnlock()

	defer clear(masterKey)

	salt, err := base64.RawStdEncoding.
		Strict().
		DecodeString(encodedSalt)

	if err != nil {
		return err
	}
	defer clear(salt)

	backupKey, err := DerivePurposeKey(
		masterKey,
		salt,
		KeyPurposeBackup,
	)
	if err != nil {
		return err
	}
	defer clear(backupKey)

	if err := ctx.Err(); err != nil {
		return err
	}

	return use(
		masterKey,
		backupKey,
	)
}
