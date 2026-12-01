package security

import (
	"bytes"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"time"
)

const (
	VaultMetadataFormatVersion uint32 = 1
	VaultKeyHierarchyVersion   uint32 = 1
	VaultKDFVersion            uint32 = 1

	VaultKDFName = "HKDF-SHA256"
)

var (
	ErrInvalidVaultMetadata = errors.New(
		"invalid vault metadata",
	)

	ErrUnsupportedVaultMetadataVersion = errors.New(
		"unsupported vault metadata version",
	)

	ErrVaultMetadataAuthentication = errors.New(
		"vault metadata authentication failed",
	)
)

// VaultMetadata contains non-secret vault configuration.
//
// The salt and metadata MAC are not encryption keys.
// The master key must remain in protected platform storage.
type VaultMetadata struct {
	FormatVersion       uint32 `json:"format_version"`
	KeyHierarchyVersion uint32 `json:"key_hierarchy_version"`
	KDF                 string `json:"kdf"`
	KDFVersion          uint32 `json:"kdf_version"`
	Salt                string `json:"salt"`
	CreatedAtUnixMS     int64  `json:"created_at_unix_ms"`
	MAC                 string `json:"mac"`
}

// vaultMetadataPayload defines the exact fields authenticated
// by the metadata MAC. MAC itself is deliberately excluded.
type vaultMetadataPayload struct {
	FormatVersion       uint32 `json:"format_version"`
	KeyHierarchyVersion uint32 `json:"key_hierarchy_version"`
	KDF                 string `json:"kdf"`
	KDFVersion          uint32 `json:"kdf_version"`
	Salt                string `json:"salt"`
	CreatedAtUnixMS     int64  `json:"created_at_unix_ms"`
}

// NewVaultMetadata creates authenticated metadata for a new vault.
//
// createdAt must be a valid non-zero timestamp.
// The salt is generated using crypto/rand.
func NewVaultMetadata(
	masterKey []byte,
	createdAt time.Time,
) (VaultMetadata, error) {
	if len(masterKey) != VaultMasterKeySize {
		return VaultMetadata{}, fmt.Errorf(
			"%w: got %d",
			ErrInvalidVaultMasterKeyLength,
			len(masterKey),
		)
	}

	if createdAt.IsZero() || createdAt.UnixMilli() <= 0 {
		return VaultMetadata{}, fmt.Errorf(
			"%w: creation timestamp is invalid",
			ErrInvalidVaultMetadata,
		)
	}

	salt := make([]byte, VaultKDFSaltSize)

	if _, err := rand.Read(salt); err != nil {
		return VaultMetadata{}, fmt.Errorf(
			"generate vault KDF salt: %w",
			err,
		)
	}
	defer clear(salt)

	metadata := VaultMetadata{
		FormatVersion:       VaultMetadataFormatVersion,
		KeyHierarchyVersion: VaultKeyHierarchyVersion,
		KDF:                 VaultKDFName,
		KDFVersion:          VaultKDFVersion,
		Salt: base64.RawStdEncoding.EncodeToString(
			salt,
		),
		CreatedAtUnixMS: createdAt.UnixMilli(),
	}

	mac, err := calculateVaultMetadataMAC(
		metadata,
		masterKey,
	)
	if err != nil {
		return VaultMetadata{}, err
	}

	metadata.MAC = base64.RawStdEncoding.EncodeToString(mac)
	clear(mac)

	return metadata, nil
}

// MarshalVaultMetadata validates authentication before serialization.
func MarshalVaultMetadata(
	metadata VaultMetadata,
	masterKey []byte,
) ([]byte, error) {
	if err := VerifyVaultMetadata(metadata, masterKey); err != nil {
		return nil, err
	}

	encoded, err := json.Marshal(metadata)
	if err != nil {
		return nil, fmt.Errorf(
			"marshal vault metadata: %w",
			err,
		)
	}

	return encoded, nil
}

// ParseVaultMetadata strictly decodes and authenticates metadata.
func ParseVaultMetadata(
	data []byte,
	masterKey []byte,
) (VaultMetadata, error) {
	if len(data) == 0 {
		return VaultMetadata{}, fmt.Errorf(
			"%w: empty input",
			ErrInvalidVaultMetadata,
		)
	}

	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()

	var metadata VaultMetadata

	if err := decoder.Decode(&metadata); err != nil {
		return VaultMetadata{}, fmt.Errorf(
			"%w: decode: %v",
			ErrInvalidVaultMetadata,
			err,
		)
	}

	var trailing any

	if err := decoder.Decode(&trailing); err != io.EOF {
		return VaultMetadata{}, fmt.Errorf(
			"%w: unexpected trailing content",
			ErrInvalidVaultMetadata,
		)
	}

	if err := VerifyVaultMetadata(metadata, masterKey); err != nil {
		return VaultMetadata{}, err
	}

	return metadata, nil
}

// VerifyVaultMetadata validates the metadata format and its MAC.
func VerifyVaultMetadata(
	metadata VaultMetadata,
	masterKey []byte,
) error {
	if len(masterKey) != VaultMasterKeySize {
		return fmt.Errorf(
			"%w: got %d",
			ErrInvalidVaultMasterKeyLength,
			len(masterKey),
		)
	}

	if err := validateVaultMetadataFields(metadata); err != nil {
		return err
	}

	providedMAC, err := base64.RawStdEncoding.Strict().
		DecodeString(metadata.MAC)
	if err != nil || len(providedMAC) != sha256.Size {
		return fmt.Errorf(
			"%w: invalid MAC encoding",
			ErrVaultMetadataAuthentication,
		)
	}

	expectedMAC, err := calculateVaultMetadataMAC(
		metadata,
		masterKey,
	)
	if err != nil {
		return err
	}
	defer clear(expectedMAC)

	if !hmac.Equal(providedMAC, expectedMAC) {
		return ErrVaultMetadataAuthentication
	}

	return nil
}

func validateVaultMetadataFields(
	metadata VaultMetadata,
) error {
	if metadata.FormatVersion != VaultMetadataFormatVersion {
		return fmt.Errorf(
			"%w: format version %d",
			ErrUnsupportedVaultMetadataVersion,
			metadata.FormatVersion,
		)
	}

	if metadata.KeyHierarchyVersion != VaultKeyHierarchyVersion {
		return fmt.Errorf(
			"%w: key hierarchy version %d",
			ErrUnsupportedVaultMetadataVersion,
			metadata.KeyHierarchyVersion,
		)
	}

	if metadata.KDF != VaultKDFName ||
		metadata.KDFVersion != VaultKDFVersion {
		return fmt.Errorf(
			"%w: unsupported KDF configuration",
			ErrInvalidVaultMetadata,
		)
	}

	salt, err := base64.RawStdEncoding.Strict().
		DecodeString(metadata.Salt)
	if err != nil || len(salt) != VaultKDFSaltSize {
		return fmt.Errorf(
			"%w: invalid KDF salt",
			ErrInvalidVaultMetadata,
		)
	}
	clear(salt)

	if metadata.CreatedAtUnixMS <= 0 {
		return fmt.Errorf(
			"%w: invalid creation timestamp",
			ErrInvalidVaultMetadata,
		)
	}

	return nil
}

func calculateVaultMetadataMAC(
	metadata VaultMetadata,
	masterKey []byte,
) ([]byte, error) {
	if err := validateVaultMetadataFields(metadata); err != nil {
		return nil, err
	}

	salt, err := base64.RawStdEncoding.Strict().
		DecodeString(metadata.Salt)
	if err != nil {
		return nil, fmt.Errorf(
			"decode metadata salt: %w",
			err,
		)
	}
	defer clear(salt)

	metadataKey, err := DerivePurposeKey(
		masterKey,
		salt,
		KeyPurposeMetadata,
	)
	if err != nil {
		return nil, err
	}
	defer clear(metadataKey)

	payload := vaultMetadataPayload{
		FormatVersion:       metadata.FormatVersion,
		KeyHierarchyVersion: metadata.KeyHierarchyVersion,
		KDF:                 metadata.KDF,
		KDFVersion:          metadata.KDFVersion,
		Salt:                metadata.Salt,
		CreatedAtUnixMS:     metadata.CreatedAtUnixMS,
	}

	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf(
			"marshal metadata authentication payload: %w",
			err,
		)
	}

	mac := hmac.New(sha256.New, metadataKey)

	if _, err := mac.Write(payloadBytes); err != nil {
		return nil, fmt.Errorf(
			"calculate metadata authentication MAC: %w",
			err,
		)
	}

	return mac.Sum(nil), nil
}
