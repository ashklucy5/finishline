package security

import (
	"bytes"
	"errors"
	"testing"
)

func testVaultMasterKey() []byte {
	return bytes.Repeat(
		[]byte{0xA5},
		VaultMasterKeySize,
	)
}

func testVaultSalt() []byte {
	return bytes.Repeat(
		[]byte{0x5A},
		VaultKDFSaltSize,
	)
}

func TestDerivePurposeKeyDeterministic(t *testing.T) {
	masterKey := testVaultMasterKey()
	salt := testVaultSalt()

	first, err := DerivePurposeKey(
		masterKey,
		salt,
		KeyPurposeDatabase,
	)
	if err != nil {
		t.Fatalf("derive first database key: %v", err)
	}
	defer clear(first)

	second, err := DerivePurposeKey(
		masterKey,
		salt,
		KeyPurposeDatabase,
	)
	if err != nil {
		t.Fatalf("derive second database key: %v", err)
	}
	defer clear(second)

	if !bytes.Equal(first, second) {
		t.Fatal("same inputs produced different database keys")
	}

	if len(first) != PurposeKeySize {
		t.Fatalf(
			"derived key length = %d, want %d",
			len(first),
			PurposeKeySize,
		)
	}

	if bytes.Equal(first, masterKey) {
		t.Fatal("derived key must differ from master key")
	}
}

func TestDerivePurposeKeyDomainSeparation(t *testing.T) {
	masterKey := testVaultMasterKey()
	salt := testVaultSalt()

	purposes := []KeyPurpose{
		KeyPurposeDatabase,
		KeyPurposeAttachment,
		KeyPurposeBackup,
	}

	derived := make(map[KeyPurpose][]byte)

	for _, purpose := range purposes {
		key, err := DerivePurposeKey(
			masterKey,
			salt,
			purpose,
		)
		if err != nil {
			t.Fatalf("derive %s key: %v", purpose, err)
		}

		derived[purpose] = key

		defer clear(key)
	}

	for i, firstPurpose := range purposes {
		for _, secondPurpose := range purposes[i+1:] {
			if bytes.Equal(
				derived[firstPurpose],
				derived[secondPurpose],
			) {
				t.Fatalf(
					"%s and %s keys must be different",
					firstPurpose,
					secondPurpose,
				)
			}
		}
	}
}

func TestDerivePurposeKeyDifferentVaultSalt(t *testing.T) {
	masterKey := testVaultMasterKey()

	firstSalt := testVaultSalt()
	secondSalt := bytes.Repeat(
		[]byte{0x3C},
		VaultKDFSaltSize,
	)

	first, err := DerivePurposeKey(
		masterKey,
		firstSalt,
		KeyPurposeDatabase,
	)
	if err != nil {
		t.Fatalf("derive first vault key: %v", err)
	}
	defer clear(first)

	second, err := DerivePurposeKey(
		masterKey,
		secondSalt,
		KeyPurposeDatabase,
	)
	if err != nil {
		t.Fatalf("derive second vault key: %v", err)
	}
	defer clear(second)

	if bytes.Equal(first, second) {
		t.Fatal("different vault salts produced identical keys")
	}
}

func TestDerivePurposeKeyRejectsInvalidInputs(t *testing.T) {
	validMasterKey := testVaultMasterKey()
	validSalt := testVaultSalt()

	tests := []struct {
		name      string
		masterKey []byte
		salt      []byte
		purpose   KeyPurpose
		wantErr   error
	}{
		{
			name:      "empty master key",
			masterKey: nil,
			salt:      validSalt,
			purpose:   KeyPurposeDatabase,
			wantErr:   ErrInvalidVaultMasterKeyLength,
		},
		{
			name:      "short master key",
			masterKey: make([]byte, 16),
			salt:      validSalt,
			purpose:   KeyPurposeDatabase,
			wantErr:   ErrInvalidVaultMasterKeyLength,
		},
		{
			name:      "long master key",
			masterKey: make([]byte, 64),
			salt:      validSalt,
			purpose:   KeyPurposeDatabase,
			wantErr:   ErrInvalidVaultMasterKeyLength,
		},
		{
			name:      "empty salt",
			masterKey: validMasterKey,
			salt:      nil,
			purpose:   KeyPurposeDatabase,
			wantErr:   ErrInvalidVaultKDFSaltLength,
		},
		{
			name:      "short salt",
			masterKey: validMasterKey,
			salt:      make([]byte, 16),
			purpose:   KeyPurposeDatabase,
			wantErr:   ErrInvalidVaultKDFSaltLength,
		},
		{
			name:      "long salt",
			masterKey: validMasterKey,
			salt:      make([]byte, 64),
			purpose:   KeyPurposeDatabase,
			wantErr:   ErrInvalidVaultKDFSaltLength,
		},
		{
			name:      "unsupported purpose",
			masterKey: validMasterKey,
			salt:      validSalt,
			purpose:   KeyPurpose("unknown"),
			wantErr:   ErrUnsupportedKeyPurpose,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			key, err := DerivePurposeKey(
				test.masterKey,
				test.salt,
				test.purpose,
			)

			if key != nil {
				clear(key)
				t.Fatal("expected nil key for invalid input")
			}

			if !errors.Is(err, test.wantErr) {
				t.Fatalf(
					"error = %v, want %v",
					err,
					test.wantErr,
				)
			}
		})
	}
}
