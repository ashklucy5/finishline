package security

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestProviderCredentialStoreEncryptedRoundTrip(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(
		root,
		"secrets",
		"provider-credentials.enc",
	)

	key := bytes.Repeat([]byte{0x71}, PurposeKeySize)
	defer clear(key)

	apiKey := []byte("gsk-finishline-synthetic-test-secret")

	store, err := NewProviderCredentialStore(path, key)
	if err != nil {
		t.Fatal(err)
	}

	if err := store.Save(
		context.Background(),
		"groq",
		apiKey,
	); err != nil {
		t.Fatalf("save credential: %v", err)
	}

	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	if bytes.Contains(raw, apiKey) {
		t.Fatal("plaintext API credential was written to disk")
	}

	if bytes.Contains(raw, []byte("gsk-finishline")) {
		t.Fatal("recognizable API credential content found on disk")
	}

	if err := store.Close(); err != nil {
		t.Fatal(err)
	}

	// Reopen using the same vault-derived purpose key.
	reopened, err := NewProviderCredentialStore(path, key)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()

	configured, err := reopened.Has(
		context.Background(),
		"groq",
	)
	if err != nil {
		t.Fatal(err)
	}

	if !configured {
		t.Fatal("saved provider credential was not found")
	}

	loaded, err := reopened.Load(
		context.Background(),
		"groq",
	)
	if err != nil {
		t.Fatalf("load credential: %v", err)
	}
	defer clear(loaded)

	if !bytes.Equal(loaded, apiKey) {
		t.Fatal("loaded API credential does not match saved credential")
	}
}

func TestProviderCredentialStoreRejectsWrongKey(t *testing.T) {
	path := filepath.Join(
		t.TempDir(),
		"provider-credentials.enc",
	)

	correctKey := bytes.Repeat([]byte{0x21}, PurposeKeySize)
	wrongKey := bytes.Repeat([]byte{0x22}, PurposeKeySize)

	defer clear(correctKey)
	defer clear(wrongKey)

	store, err := NewProviderCredentialStore(path, correctKey)
	if err != nil {
		t.Fatal(err)
	}

	if err := store.Save(
		context.Background(),
		"groq",
		[]byte("synthetic-provider-secret"),
	); err != nil {
		t.Fatal(err)
	}

	store.Close()

	wrongStore, err := NewProviderCredentialStore(path, wrongKey)
	if err != nil {
		t.Fatal(err)
	}
	defer wrongStore.Close()

	_, err = wrongStore.Load(
		context.Background(),
		"groq",
	)

	if !errors.Is(err, ErrProviderCredentialCorrupt) {
		t.Fatalf(
			"wrong-key error = %v, want authentication failure",
			err,
		)
	}
}

func TestProviderCredentialStoreRejectsTampering(t *testing.T) {
	path := filepath.Join(
		t.TempDir(),
		"provider-credentials.enc",
	)

	key := bytes.Repeat([]byte{0x31}, PurposeKeySize)
	defer clear(key)

	store, err := NewProviderCredentialStore(path, key)
	if err != nil {
		t.Fatal(err)
	}

	if err := store.Save(
		context.Background(),
		"groq",
		[]byte("synthetic-provider-secret"),
	); err != nil {
		t.Fatal(err)
	}

	if err := store.Close(); err != nil {
		t.Fatal(err)
	}

	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	if len(raw) == 0 {
		t.Fatal("encrypted credential file is empty")
	}

	raw[len(raw)-1] ^= 0xff

	if err := os.WriteFile(path, raw, 0600); err != nil {
		t.Fatal(err)
	}

	reopened, err := NewProviderCredentialStore(path, key)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()

	_, err = reopened.Load(
		context.Background(),
		"groq",
	)

	if !errors.Is(err, ErrProviderCredentialCorrupt) {
		t.Fatalf(
			"tampering error = %v, want authentication failure",
			err,
		)
	}
}

func TestProviderCredentialStoreDelete(t *testing.T) {
	path := filepath.Join(
		t.TempDir(),
		"provider-credentials.enc",
	)

	key := bytes.Repeat([]byte{0x41}, PurposeKeySize)
	defer clear(key)

	store, err := NewProviderCredentialStore(path, key)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	ctx := context.Background()

	if err := store.Save(
		ctx,
		"groq",
		[]byte("synthetic-provider-secret"),
	); err != nil {
		t.Fatal(err)
	}

	if err := store.Delete(ctx, "groq"); err != nil {
		t.Fatal(err)
	}

	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("empty credential store file still exists: %v", err)
	}

	configured, err := store.Has(ctx, "groq")
	if err != nil {
		t.Fatal(err)
	}

	if configured {
		t.Fatal("deleted credential is still configured")
	}

	if err := store.Delete(ctx, "groq"); err != nil {
		t.Fatalf("repeated delete should be safe: %v", err)
	}
}

func TestProviderCredentialStoreValidation(t *testing.T) {
	key := bytes.Repeat([]byte{0x51}, PurposeKeySize)
	defer clear(key)

	store, err := NewProviderCredentialStore(
		filepath.Join(t.TempDir(), "credentials.enc"),
		key,
	)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	tests := []struct {
		name     string
		provider string
		key      []byte
	}{
		{
			name:     "empty provider",
			provider: "",
			key:      []byte("synthetic-key"),
		},
		{
			name:     "uppercase provider",
			provider: "Groq",
			key:      []byte("synthetic-key"),
		},
		{
			name:     "invalid provider characters",
			provider: "groq/api",
			key:      []byte("synthetic-key"),
		},
		{
			name:     "empty credential",
			provider: "groq",
			key:      nil,
		},
		{
			name:     "newline credential",
			provider: "groq",
			key:      []byte("synthetic-key\ninjected"),
		},
		{
			name:     "control character credential",
			provider: "groq",
			key:      []byte("synthetic\x00key"),
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := store.Save(
				context.Background(),
				tc.provider,
				tc.key,
			)

			if !errors.Is(err, ErrInvalidProviderCredential) {
				t.Fatalf(
					"error = %v, want invalid credential",
					err,
				)
			}
		})
	}
}

func TestProviderCredentialStoreCloseClearsKey(t *testing.T) {
	key := bytes.Repeat([]byte{0x61}, PurposeKeySize)
	defer clear(key)

	store, err := NewProviderCredentialStore(
		filepath.Join(t.TempDir(), "credentials.enc"),
		key,
	)
	if err != nil {
		t.Fatal(err)
	}

	if err := store.Close(); err != nil {
		t.Fatal(err)
	}

	if err := store.Close(); err != nil {
		t.Fatalf("second close: %v", err)
	}

	if len(store.key) != 0 {
		t.Fatal("store encryption key was not cleared")
	}

	_, err = store.Load(
		context.Background(),
		"groq",
	)

	if !errors.Is(err, ErrProviderCredentialStoreClosed) {
		t.Fatalf("error = %v, want closed store error", err)
	}
}

func TestProviderCredentialPurposeHasDomainSeparation(t *testing.T) {
	masterKey := bytes.Repeat([]byte{0xA5}, VaultMasterKeySize)
	salt := bytes.Repeat([]byte{0x5A}, VaultKDFSaltSize)

	defer clear(masterKey)
	defer clear(salt)

	credentialKey, err := DerivePurposeKey(
		masterKey,
		salt,
		KeyPurposeProviderCredential,
	)
	if err != nil {
		t.Fatal(err)
	}
	defer clear(credentialKey)

	attachmentKey, err := DerivePurposeKey(
		masterKey,
		salt,
		KeyPurposeAttachment,
	)
	if err != nil {
		t.Fatal(err)
	}
	defer clear(attachmentKey)

	if bytes.Equal(credentialKey, attachmentKey) {
		t.Fatal("provider credential key must be domain-separated from attachment key")
	}
}
