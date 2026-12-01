package security

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestFileVaultMetadataStoreCreateAndLoad(t *testing.T) {
	dataDir := t.TempDir()

	store, err := NewFileVaultMetadataStore(dataDir)
	if err != nil {
		t.Fatalf("create metadata store: %v", err)
	}

	expected := []byte(`{"format_version":1,"test":"FINISHLINE"}`)

	if err := store.CreateMetadata(
		context.Background(),
		expected,
	); err != nil {
		t.Fatalf("create metadata: %v", err)
	}

	loaded, err := store.LoadMetadata(context.Background())
	if err != nil {
		t.Fatalf("load metadata: %v", err)
	}

	if string(loaded) != string(expected) {
		t.Fatalf("loaded metadata = %q, want %q", loaded, expected)
	}

	expectedPath := filepath.Join(
		dataDir,
		"vault",
		"vault.metadata.json",
	)

	if _, err := os.Stat(expectedPath); err != nil {
		t.Fatalf("metadata file does not exist at expected path: %v", err)
	}

	t.Log("FILE_METADATA_CREATE=PASS")
	t.Log("FILE_METADATA_LOAD=PASS")
}

func TestFileVaultMetadataStoreDoesNotOverwrite(t *testing.T) {
	store, err := NewFileVaultMetadataStore(t.TempDir())
	if err != nil {
		t.Fatalf("create metadata store: %v", err)
	}

	ctx := context.Background()

	original := []byte(`{"format_version":1,"value":"original"}`)
	replacement := []byte(`{"format_version":1,"value":"replacement"}`)

	if err := store.CreateMetadata(ctx, original); err != nil {
		t.Fatalf("create original metadata: %v", err)
	}

	err = store.CreateMetadata(ctx, replacement)

	if !errors.Is(err, ErrVaultStoreAlreadyExists) {
		t.Fatalf(
			"error = %v, want ErrVaultStoreAlreadyExists",
			err,
		)
	}

	loaded, err := store.LoadMetadata(ctx)
	if err != nil {
		t.Fatalf("load original metadata: %v", err)
	}

	if string(loaded) != string(original) {
		t.Fatal("existing metadata was unexpectedly overwritten")
	}

	t.Log("METADATA_NO_OVERWRITE=PASS")
}

func TestFileVaultMetadataStoreMissing(t *testing.T) {
	store, err := NewFileVaultMetadataStore(t.TempDir())
	if err != nil {
		t.Fatalf("create metadata store: %v", err)
	}

	_, err = store.LoadMetadata(context.Background())

	if !errors.Is(err, ErrVaultStoreNotFound) {
		t.Fatalf(
			"error = %v, want ErrVaultStoreNotFound",
			err,
		)
	}
}

func TestFileVaultMetadataStoreRejectsInvalidSize(t *testing.T) {
	store, err := NewFileVaultMetadataStore(t.TempDir())
	if err != nil {
		t.Fatalf("create metadata store: %v", err)
	}

	err = store.CreateMetadata(
		context.Background(),
		nil,
	)

	if !errors.Is(err, ErrInvalidVaultMetadata) {
		t.Fatalf(
			"error = %v, want ErrInvalidVaultMetadata",
			err,
		)
	}
}

func TestFileVaultMetadataStoreRejectsCanceledContext(t *testing.T) {
	store, err := NewFileVaultMetadataStore(t.TempDir())
	if err != nil {
		t.Fatalf("create metadata store: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	err = store.CreateMetadata(
		ctx,
		[]byte(`{"format_version":1}`),
	)

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("error = %v, want context.Canceled", err)
	}

	_, err = store.LoadMetadata(ctx)

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("load error = %v, want context.Canceled", err)
	}

	t.Log("METADATA_CANCELLATION=PASS")
}
