package backup

import (
	"bytes"
	"context"
	"errors"
	"testing"
)

func createPortableTestArchive(
	t *testing.T,
	credential RecoveryCredential,
	payload []byte,
) []byte {
	t.Helper()

	var encrypted bytes.Buffer

	writer, archiveContext, err :=
		newPortableArchiveEncryptWriter(
			&encrypted,
			credential,
		)
	if err != nil {
		t.Fatalf("create portable archive writer: %v", err)
	}

	if _, err := writer.Write(payload); err != nil {
		archiveContext.Close()
		t.Fatalf("encrypt archive payload: %v", err)
	}

	if err := writer.Close(); err != nil {
		archiveContext.Close()
		t.Fatalf("finish encrypted archive: %v", err)
	}

	archiveContext.Close()

	return append([]byte(nil), encrypted.Bytes()...)
}

func TestGenerateAndParseRecoveryKey(t *testing.T) {
	encoded, err := GenerateRecoveryKey()
	if err != nil {
		t.Fatal(err)
	}

	if len(encoded) < 50 || encoded[:5] != "FLR1-" {
		t.Fatalf("unexpected recovery key format: %q", encoded)
	}

	credential, err := NewRecoveryKeyCredential(encoded)
	if err != nil {
		t.Fatalf("parse generated recovery key: %v", err)
	}
	defer credential.Close()

	if len(credential.Secret) != 32 {
		t.Fatalf(
			"recovery key size = %d, want 32",
			len(credential.Secret),
		)
	}

	// Formatting differences must not change the decoded key.
	credentialAgain, err := NewRecoveryKeyCredential(
		"  " + encoded + "  ",
	)
	if err != nil {
		t.Fatal(err)
	}
	defer credentialAgain.Close()

	if !bytes.Equal(
		credential.Secret,
		credentialAgain.Secret,
	) {
		t.Fatal("recovery key formatting changed its value")
	}

	// Two independently generated recovery keys must differ.
	second, err := GenerateRecoveryKey()
	if err != nil {
		t.Fatal(err)
	}

	if encoded == second {
		t.Fatal("two generated recovery keys unexpectedly match")
	}
}

func TestRecoveryKeyRejectsInvalidChecksum(t *testing.T) {
	encoded, err := GenerateRecoveryKey()
	if err != nil {
		t.Fatal(err)
	}

	// The first Base32 character after FLR1- contains meaningful
	// payload bits. Changing it guarantees that the decoded payload
	// changes while the original checksum remains unchanged.
	const payloadStart = len("FLR1-")

	tamperedBytes := []byte(encoded)

	if len(tamperedBytes) <= payloadStart {
		t.Fatalf("unexpected recovery key format: %q", encoded)
	}

	if tamperedBytes[payloadStart] == 'A' {
		tamperedBytes[payloadStart] = 'B'
	} else {
		tamperedBytes[payloadStart] = 'A'
	}

	tampered := string(tamperedBytes)

	_, err = ParseRecoveryKey(tampered)

	if !errors.Is(err, ErrInvalidRecoveryCredential) {
		t.Fatalf(
			"error = %v, want ErrInvalidRecoveryCredential",
			err,
		)
	}
}

func TestPortablePasswordArchiveRoundTrip(t *testing.T) {
	password := []byte(
		"FINISHLINE-Portable-Recovery-Password-2026",
	)

	credential, err := NewPasswordCredential(password)
	if err != nil {
		t.Fatal(err)
	}
	defer credential.Close()

	payload := bytes.Repeat(
		[]byte("FINISHLINE PORTABLE BACKUP DATA "),
		100_000,
	)

	archive := createPortableTestArchive(
		t,
		credential,
		payload,
	)

	var restored bytes.Buffer

	restoredContext, err := decryptPortableArchive(
		context.Background(),
		bytes.NewReader(archive),
		&restored,
		credential,
	)
	if err != nil {
		t.Fatalf("decrypt portable archive: %v", err)
	}
	defer restoredContext.Close()

	if !bytes.Equal(restored.Bytes(), payload) {
		t.Fatal("portable archive payload mismatch")
	}
}

func TestPortableArchiveRejectsWrongPassword(t *testing.T) {
	original, err := NewPasswordCredential(
		[]byte("Original-FINISHLINE-Recovery-Password"),
	)
	if err != nil {
		t.Fatal(err)
	}
	defer original.Close()

	wrong, err := NewPasswordCredential(
		[]byte("Wrong-FINISHLINE-Recovery-Password"),
	)
	if err != nil {
		t.Fatal(err)
	}
	defer wrong.Close()

	archive := createPortableTestArchive(
		t,
		original,
		[]byte("CONFIDENTIAL FINISHLINE BACKUP"),
	)

	var restored bytes.Buffer

	_, err = decryptPortableArchive(
		context.Background(),
		bytes.NewReader(archive),
		&restored,
		wrong,
	)

	if !errors.Is(err, ErrArchiveAuthentication) {
		t.Fatalf(
			"error = %v, want ErrArchiveAuthentication",
			err,
		)
	}
}

func TestPortableRecoveryKeyArchiveRoundTrip(t *testing.T) {
	encoded, err := GenerateRecoveryKey()
	if err != nil {
		t.Fatal(err)
	}

	credential, err := NewRecoveryKeyCredential(encoded)
	if err != nil {
		t.Fatal(err)
	}
	defer credential.Close()

	payload := []byte(
		"RESTORE THIS FINISHLINE PROFILE ON ANOTHER DEVICE",
	)

	archive := createPortableTestArchive(
		t,
		credential,
		payload,
	)

	// Parse the same recovery key again, as a second device would.
	secondDeviceCredential, err :=
		NewRecoveryKeyCredential(encoded)
	if err != nil {
		t.Fatal(err)
	}
	defer secondDeviceCredential.Close()

	var restored bytes.Buffer

	restoredContext, err := decryptPortableArchive(
		context.Background(),
		bytes.NewReader(archive),
		&restored,
		secondDeviceCredential,
	)
	if err != nil {
		t.Fatalf("cross-device recovery-key decryption: %v", err)
	}
	defer restoredContext.Close()

	if !bytes.Equal(restored.Bytes(), payload) {
		t.Fatal("recovery-key archive payload mismatch")
	}
}

func TestPortableArchiveRejectsDifferentCredentialType(t *testing.T) {
	password, err := NewPasswordCredential(
		[]byte("FINISHLINE-Recovery-Password-2026"),
	)
	if err != nil {
		t.Fatal(err)
	}
	defer password.Close()

	recoveryKeyText, err := GenerateRecoveryKey()
	if err != nil {
		t.Fatal(err)
	}

	recoveryKey, err := NewRecoveryKeyCredential(
		recoveryKeyText,
	)
	if err != nil {
		t.Fatal(err)
	}
	defer recoveryKey.Close()

	archive := createPortableTestArchive(
		t,
		password,
		[]byte("FINISHLINE DATA"),
	)

	var restored bytes.Buffer

	_, err = decryptPortableArchive(
		context.Background(),
		bytes.NewReader(archive),
		&restored,
		recoveryKey,
	)

	if !errors.Is(err, ErrRecoveryCredentialMismatch) {
		t.Fatalf(
			"error = %v, want ErrRecoveryCredentialMismatch",
			err,
		)
	}
}

func TestPortableArchiveRejectsModifiedKDFParameters(t *testing.T) {
	credential, err := NewPasswordCredential(
		[]byte("FINISHLINE-Recovery-Password-2026"),
	)
	if err != nil {
		t.Fatal(err)
	}
	defer credential.Close()

	archive := createPortableTestArchive(
		t,
		credential,
		[]byte("FINISHLINE DATA"),
	)

	// Alter the Argon2id memory parameter in the public header.
	archive[14] ^= 0x01

	var restored bytes.Buffer

	_, err = decryptPortableArchive(
		context.Background(),
		bytes.NewReader(archive),
		&restored,
		credential,
	)

	if !errors.Is(err, ErrInvalidArchive) {
		t.Fatalf(
			"error = %v, want ErrInvalidArchive",
			err,
		)
	}
}

func TestPortableKeyWrappingRoundTrip(t *testing.T) {
	credential, err := NewPasswordCredential(
		[]byte("FINISHLINE-Recovery-Password-2026"),
	)
	if err != nil {
		t.Fatal(err)
	}
	defer credential.Close()

	archiveContext, err := newPortableArchiveContext(credential)
	if err != nil {
		t.Fatal(err)
	}
	defer archiveContext.Close()

	key := bytes.Repeat([]byte{0x42}, 32)

	wrapped, err := archiveContext.wrapKey(
		key,
		databaseKeyWrapTag,
	)
	if err != nil {
		t.Fatal(err)
	}

	unwrapped, err := archiveContext.unwrapKey(
		wrapped,
		databaseKeyWrapTag,
	)
	if err != nil {
		t.Fatal(err)
	}
	defer clear(unwrapped)

	if !bytes.Equal(unwrapped, key) {
		t.Fatal("portable wrapped key mismatch")
	}

	_, err = archiveContext.unwrapKey(
		wrapped,
		vaultMasterKeyWrapTag,
	)

	if !errors.Is(err, ErrInvalidArchive) {
		t.Fatalf(
			"wrong-purpose error = %v, want ErrInvalidArchive",
			err,
		)
	}
}
