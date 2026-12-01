package security

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

func TestAttachmentStoreRoundTrip(t *testing.T) {
	key := bytes.Repeat([]byte{0x42}, 32)

	store, err := NewAttachmentStore(t.TempDir(), key)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	payloads := [][]byte{
		[]byte("FINISHLINE attachment"),
		bytes.Repeat([]byte("large-file-data"), 100_000),
		{},
	}

	for _, payload := range payloads {
		attachmentID, err := id.NewUUIDv7()
		if err != nil {
			t.Fatal(err)
		}

		if err := store.Put(
			context.Background(),
			attachmentID,
			bytes.NewReader(payload),
			int64(len(payload)),
		); err != nil {
			t.Fatalf("store attachment: %v", err)
		}

		var output bytes.Buffer

		size, err := store.ReadTo(
			context.Background(),
			attachmentID,
			&output,
		)
		if err != nil {
			t.Fatalf("read attachment: %v", err)
		}

		if size != int64(len(payload)) {
			t.Fatalf("size = %d, want %d", size, len(payload))
		}

		if !bytes.Equal(output.Bytes(), payload) {
			t.Fatal("attachment content mismatch")
		}
	}
}

func TestAttachmentStoreRejectsTampering(t *testing.T) {
	root := t.TempDir()
	key := bytes.Repeat([]byte{0x11}, 32)

	store, err := NewAttachmentStore(root, key)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	attachmentID, err := id.NewUUIDv7()
	if err != nil {
		t.Fatal(err)
	}

	payload := []byte("confidential attachment")

	if err := store.Put(
		context.Background(),
		attachmentID,
		bytes.NewReader(payload),
		int64(len(payload)),
	); err != nil {
		t.Fatal(err)
	}

	path := filepath.Join(
		root,
		attachmentID.String()+".flatt",
	)

	file, err := os.OpenFile(path, os.O_RDWR, 0600)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := file.Seek(attachmentHeaderSize, 0); err != nil {
		file.Close()
		t.Fatal(err)
	}

	value := []byte{0}
	if _, err := file.Read(value); err != nil {
		file.Close()
		t.Fatal(err)
	}

	value[0] ^= 0xff

	if _, err := file.Seek(attachmentHeaderSize, 0); err != nil {
		file.Close()
		t.Fatal(err)
	}

	if _, err := file.Write(value); err != nil {
		file.Close()
		t.Fatal(err)
	}

	if err := file.Close(); err != nil {
		t.Fatal(err)
	}

	_, err = store.Verify(
		context.Background(),
		attachmentID,
	)

	if !errors.Is(err, ErrAttachmentAuthentication) {
		t.Fatalf(
			"error = %v, want authentication failure",
			err,
		)
	}
}

func TestAttachmentStoreRejectsWrongKey(t *testing.T) {
	root := t.TempDir()

	key := bytes.Repeat([]byte{0x31}, 32)

	store, err := NewAttachmentStore(root, key)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	attachmentID, err := id.NewUUIDv7()
	if err != nil {
		t.Fatal(err)
	}

	payload := []byte("confidential attachment")

	if err := store.Put(
		context.Background(),
		attachmentID,
		bytes.NewReader(payload),
		int64(len(payload)),
	); err != nil {
		t.Fatal(err)
	}

	wrongKey := bytes.Repeat([]byte{0x32}, 32)

	wrongStore, err := NewAttachmentStore(root, wrongKey)
	if err != nil {
		t.Fatal(err)
	}
	defer wrongStore.Close()

	_, err = wrongStore.Verify(
		context.Background(),
		attachmentID,
	)

	if !errors.Is(err, ErrAttachmentAuthentication) {
		t.Fatalf("wrong-key error = %v", err)
	}
}

func TestAttachmentStoreDoesNotOverwrite(t *testing.T) {
	key := bytes.Repeat([]byte{0x21}, 32)

	store, err := NewAttachmentStore(t.TempDir(), key)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	attachmentID, err := id.NewUUIDv7()
	if err != nil {
		t.Fatal(err)
	}

	first := []byte("original attachment")

	if err := store.Put(
		context.Background(),
		attachmentID,
		bytes.NewReader(first),
		int64(len(first)),
	); err != nil {
		t.Fatal(err)
	}

	err = store.Put(
		context.Background(),
		attachmentID,
		bytes.NewReader([]byte("replacement")),
		11,
	)

	if !errors.Is(err, ErrAttachmentAlreadyExists) {
		t.Fatalf(
			"error = %v, want ErrAttachmentAlreadyExists",
			err,
		)
	}
}
