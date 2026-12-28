package backup

import (
	"bytes"
	"context"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestPortableExportVerifiedAndDiscarded(t *testing.T) {
	ctx := context.Background()

	service,
		database,
		keys,
		attachmentID,
		payload,
		_ := newPortableServiceFixture(t)

	installBackupReferenceFixture(
		t,
		database,
		attachmentID,
		payload,
	)

	session := openBackupTestSession(t, service, keys)

	automatic, err := NewAutomaticService(
		database,
		service.dataDir,
		session,
		keys.DatabaseKey,
		&automaticBackupClock{
			at: time.Date(
				2026,
				time.December,
				28,
				10,
				0,
				0,
				0,
				time.UTC,
			),
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		if err := automatic.Close(); err != nil {
			t.Error(err)
		}
	})

	password := []byte("finishline-test-password-only")
	defer clear(password)

	exported, err := automatic.ExportPortable(ctx, password)
	if err != nil {
		t.Fatal(err)
	}

	if exported.Path == "" || exported.Size <= 0 {
		t.Fatal("portable export is incomplete")
	}

	file, err := os.Open(exported.Path)
	if err != nil {
		t.Fatal(err)
	}

	header := make([]byte, 8)

	_, readErr := io.ReadFull(file, header)
	closeErr := file.Close()

	if readErr != nil {
		t.Fatal(readErr)
	}

	if closeErr != nil {
		t.Fatal(closeErr)
	}

	if string(header) != "FLBKUP02" {
		t.Fatal("unexpected portable archive format")
	}

	wrongCredential, err := NewPasswordCredential(
		[]byte("incorrect-test-password"),
	)
	if err != nil {
		t.Fatal(err)
	}
	defer wrongCredential.Close()

	wrongTarget := filepath.Join(
		t.TempDir(),
		"wrong-password-profile",
	)

	if restored, err := service.RestorePortable(
		ctx,
		exported.Path,
		wrongTarget,
		wrongCredential,
	); err == nil {
		_ = restored.Close()

		t.Fatal("incorrect recovery password was accepted")
	}

	credential, err := NewPasswordCredential(password)
	if err != nil {
		t.Fatal(err)
	}
	defer credential.Close()

	target := filepath.Join(
		t.TempDir(),
		"restored-profile",
	)

	restored, err := service.RestorePortable(
		ctx,
		exported.Path,
		target,
		credential,
	)
	if err != nil {
		t.Fatal(err)
	}

	defer restored.Close()

	if !bytes.Equal(
		restored.DatabaseKey,
		keys.DatabaseKey,
	) {
		t.Fatal("restored database key does not match")
	}

	if !bytes.Equal(
		restored.MasterKey,
		keys.MasterKey,
	) {
		t.Fatal("restored master key does not match")
	}

	if err := automatic.DiscardPortableExport(
		ctx,
		"../outside",
	); err == nil {
		t.Fatal("unsafe export identifier was accepted")
	}

	if err := automatic.DiscardPortableExport(
		ctx,
		exported.ID,
	); err != nil {
		t.Fatal(err)
	}

	if _, err := os.Stat(exported.Path); !os.IsNotExist(err) {
		t.Fatal("discarded portable export still exists")
	}

	t.Log("PORTABLE_EXPORT_FORMAT=PASS")
	t.Log("PORTABLE_EXPORT_AUTHENTICATION=PASS")
	t.Log("PORTABLE_EXPORT_RESTORE=PASS")
	t.Log("PORTABLE_EXPORT_SAFE_DISCARD=PASS")
}
