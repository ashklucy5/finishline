package security

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"io"

	"golang.org/x/crypto/hkdf"
)

const (
	VaultMasterKeySize = 32
	VaultKDFSaltSize   = 32
	PurposeKeySize     = 32

	keyDerivationVersion = "v1"
)

type KeyPurpose string

const (
	KeyPurposeDatabase           KeyPurpose = "database"
	KeyPurposeAttachment         KeyPurpose = "attachment"
	KeyPurposeBackup             KeyPurpose = "backup"
	KeyPurposeMetadata           KeyPurpose = "metadata"
	KeyPurposeProviderCredential KeyPurpose = "provider_credential"
)

var (
	ErrInvalidVaultMasterKeyLength = errors.New(
		"vault master key must be exactly 32 bytes",
	)

	ErrInvalidVaultKDFSaltLength = errors.New(
		"vault KDF salt must be exactly 32 bytes",
	)

	ErrUnsupportedKeyPurpose = errors.New(
		"unsupported vault key purpose",
	)
)

func DerivePurposeKey(
	masterKey []byte,
	salt []byte,
	purpose KeyPurpose,
) ([]byte, error) {
	if len(masterKey) != VaultMasterKeySize {
		return nil, fmt.Errorf(
			"%w: got %d",
			ErrInvalidVaultMasterKeyLength,
			len(masterKey),
		)
	}

	if len(salt) != VaultKDFSaltSize {
		return nil, fmt.Errorf(
			"%w: got %d",
			ErrInvalidVaultKDFSaltLength,
			len(salt),
		)
	}

	switch purpose {
	case KeyPurposeDatabase,
		KeyPurposeAttachment,
		KeyPurposeBackup,
		KeyPurposeMetadata,
		KeyPurposeProviderCredential:
	default:
		return nil, fmt.Errorf(
			"%w: %q",
			ErrUnsupportedKeyPurpose,
			purpose,
		)
	}

	info := "com.finishline.vault.key/" +
		keyDerivationVersion + "/" +
		string(purpose)

	reader := hkdf.New(
		sha256.New,
		masterKey,
		salt,
		[]byte(info),
	)

	derivedKey := make([]byte, PurposeKeySize)

	if _, err := io.ReadFull(reader, derivedKey); err != nil {
		clear(derivedKey)

		return nil, fmt.Errorf(
			"derive %s key: %w",
			purpose,
			err,
		)
	}

	return derivedKey, nil
}
