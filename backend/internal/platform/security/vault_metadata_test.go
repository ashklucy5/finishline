package security

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"
)

func metadataTestMasterKey() []byte {
	return []byte(
		"0123456789abcdef0123456789abcdef",
	)
}

func TestVaultMetadataRoundTrip(t *testing.T) {
	masterKey := metadataTestMasterKey()

	createdAt := time.UnixMilli(
		1730000000000,
	).UTC()

	metadata, err := NewVaultMetadata(
		masterKey,
		createdAt,
	)
	if err != nil {
		t.Fatalf("create metadata: %v", err)
	}

	encoded, err := MarshalVaultMetadata(
		metadata,
		masterKey,
	)
	if err != nil {
		t.Fatalf("marshal metadata: %v", err)
	}

	decoded, err := ParseVaultMetadata(
		encoded,
		masterKey,
	)
	if err != nil {
		t.Fatalf("parse metadata: %v", err)
	}

	if decoded != metadata {
		t.Fatal("metadata changed during round trip")
	}

	if decoded.FormatVersion != 1 {
		t.Fatalf("format version = %d, want 1", decoded.FormatVersion)
	}

	if decoded.KDF != VaultKDFName {
		t.Fatalf("KDF = %q, want %q", decoded.KDF, VaultKDFName)
	}

	t.Log("VAULT_METADATA_ROUND_TRIP=PASS")
}

func TestVaultMetadataUsesUniqueSalt(t *testing.T) {
	masterKey := metadataTestMasterKey()
	createdAt := time.Now().UTC()

	first, err := NewVaultMetadata(masterKey, createdAt)
	if err != nil {
		t.Fatalf("create first metadata: %v", err)
	}

	second, err := NewVaultMetadata(masterKey, createdAt)
	if err != nil {
		t.Fatalf("create second metadata: %v", err)
	}

	if first.Salt == second.Salt {
		t.Fatal("independent vaults received identical salts")
	}

	t.Log("VAULT_METADATA_UNIQUE_SALT=PASS")
}

func TestVaultMetadataRejectsWrongMasterKey(t *testing.T) {
	masterKey := metadataTestMasterKey()

	metadata, err := NewVaultMetadata(
		masterKey,
		time.Now().UTC(),
	)
	if err != nil {
		t.Fatalf("create metadata: %v", err)
	}

	encoded, err := MarshalVaultMetadata(metadata, masterKey)
	if err != nil {
		t.Fatalf("marshal metadata: %v", err)
	}

	wrongKey := []byte(
		"abcdef0123456789abcdef0123456789",
	)

	_, err = ParseVaultMetadata(encoded, wrongKey)

	if !errors.Is(err, ErrVaultMetadataAuthentication) {
		t.Fatalf(
			"error = %v, want metadata authentication failure",
			err,
		)
	}

	t.Log("VAULT_METADATA_WRONG_KEY_REJECTED=PASS")
}

func TestVaultMetadataRejectsTampering(t *testing.T) {
	masterKey := metadataTestMasterKey()

	metadata, err := NewVaultMetadata(
		masterKey,
		time.Now().UTC(),
	)
	if err != nil {
		t.Fatalf("create metadata: %v", err)
	}

	metadata.CreatedAtUnixMS++

	// Deliberately bypass MarshalVaultMetadata so that
	// the original MAC remains unchanged.
	tampered, err := json.Marshal(metadata)
	if err != nil {
		t.Fatalf("marshal tampered metadata: %v", err)
	}

	_, err = ParseVaultMetadata(tampered, masterKey)

	if !errors.Is(err, ErrVaultMetadataAuthentication) {
		t.Fatalf(
			"error = %v, want metadata authentication failure",
			err,
		)
	}

	t.Log("VAULT_METADATA_TAMPERING_REJECTED=PASS")
}

func TestVaultMetadataRejectsUnsupportedVersion(t *testing.T) {
	masterKey := metadataTestMasterKey()

	metadata, err := NewVaultMetadata(
		masterKey,
		time.Now().UTC(),
	)
	if err != nil {
		t.Fatalf("create metadata: %v", err)
	}

	metadata.FormatVersion = 99

	encoded, err := json.Marshal(metadata)
	if err != nil {
		t.Fatalf("marshal unsupported metadata: %v", err)
	}

	_, err = ParseVaultMetadata(encoded, masterKey)

	if !errors.Is(err, ErrUnsupportedVaultMetadataVersion) {
		t.Fatalf(
			"error = %v, want unsupported metadata version",
			err,
		)
	}

	t.Log("UNSUPPORTED_METADATA_VERSION_REJECTED=PASS")
}

func TestVaultMetadataRejectsUnknownFields(t *testing.T) {
	masterKey := metadataTestMasterKey()

	metadata, err := NewVaultMetadata(
		masterKey,
		time.Now().UTC(),
	)
	if err != nil {
		t.Fatalf("create metadata: %v", err)
	}

	encoded, err := MarshalVaultMetadata(metadata, masterKey)
	if err != nil {
		t.Fatalf("marshal metadata: %v", err)
	}

	unknownField := strings.TrimSuffix(
		string(encoded),
		"}",
	) + `,"unexpected_field":"value"}`

	_, err = ParseVaultMetadata(
		[]byte(unknownField),
		masterKey,
	)

	if !errors.Is(err, ErrInvalidVaultMetadata) {
		t.Fatalf(
			"error = %v, want invalid metadata",
			err,
		)
	}

	t.Log("UNKNOWN_METADATA_FIELDS_REJECTED=PASS")
}

func TestVaultMetadataRejectsInvalidMasterKey(t *testing.T) {
	invalidKey := make([]byte, 16)

	_, err := NewVaultMetadata(
		invalidKey,
		time.Now().UTC(),
	)

	if !errors.Is(err, ErrInvalidVaultMasterKeyLength) {
		t.Fatalf(
			"error = %v, want invalid master key length",
			err,
		)
	}

	t.Log("INVALID_MASTER_KEY_REJECTED=PASS")
}
