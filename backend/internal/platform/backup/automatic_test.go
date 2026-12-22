package backup

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/platform/database/sqlite"
	"github.com/ashklucy5/finishline/backend/internal/platform/security"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type automaticBackupClock struct {
	at time.Time
}

func (c *automaticBackupClock) Now() time.Time {
	return c.at
}

func installBackupReferenceFixture(
	t *testing.T,
	database *sqlite.Database,
	attachmentID id.UUID,
	payload []byte,
) {
	t.Helper()

	ctx := context.Background()

	// Test-only fixture extending the existing disposable
	// portable backup database. This is not a migration.
	_, err := database.Writer().ExecContext(ctx, `
		CREATE TABLE attachment_metadata (
			id BLOB PRIMARY KEY NOT NULL,
			size_bytes INTEGER NOT NULL,
			sha256 TEXT NOT NULL,
			relative_path TEXT NOT NULL,
			lifecycle_state TEXT NOT NULL
		)
	`)
	if err != nil {
		t.Fatal(err)
	}

	hash := sha256.Sum256(payload)

	_, err = database.Writer().ExecContext(ctx, `
		INSERT INTO attachment_metadata (
			id,
			size_bytes,
			sha256,
			relative_path,
			lifecycle_state
		) VALUES (?, ?, ?, ?, 'active')
	`,
		attachmentID.Bytes(),
		len(payload),
		hex.EncodeToString(hash[:]),
		"attachments/"+attachmentID.String()+".flatt",
	)
	if err != nil {
		t.Fatal(err)
	}
}

func openBackupTestSession(
	t *testing.T,
	service *Service,
	keys Keys,
) *security.VaultSession {
	t.Helper()

	metadataStore, err := security.NewFileVaultMetadataStore(
		service.dataDir,
	)
	if err != nil {
		t.Fatal(err)
	}

	session, err := security.OpenVaultWithMasterKey(
		context.Background(),
		keys.MasterKey,
		metadataStore,
	)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		_ = session.Close()
	})

	return session
}

func TestBackupAttachmentReferenceIntegrity(
	t *testing.T,
) {
	ctx := context.Background()

	service,
		database,
		keys,
		attachmentID,
		payload,
		attachmentKey := newPortableServiceFixture(t)

	installBackupReferenceFixture(
		t,
		database,
		attachmentID,
		payload,
	)

	session := openBackupTestSession(
		t,
		service,
		keys,
	)

	backupKey, err := session.DeriveKey(
		security.KeyPurposeBackup,
	)
	if err != nil {
		t.Fatal(err)
	}
	defer clear(backupKey)

	keys.BackupKey = backupKey

	// Simulate an encrypted file that is not referenced by
	// the database snapshot.
	store, err := security.NewAttachmentStore(
		filepath.Join(
			service.dataDir,
			"attachments",
		),
		attachmentKey,
	)
	if err != nil {
		t.Fatal(err)
	}

	orphanID, err := id.NewUUIDv7()
	if err != nil {
		_ = store.Close()
		t.Fatal(err)
	}

	orphan := []byte(
		"unreferenced encrypted content",
	)

	if err := store.Put(
		ctx,
		orphanID,
		bytes.NewReader(orphan),
		int64(len(orphan)),
	); err != nil {
		_ = store.Close()
		t.Fatal(err)
	}

	if err := store.Close(); err != nil {
		t.Fatal(err)
	}

	archive := filepath.Join(
		t.TempDir(),
		"consistent.flbackup",
	)

	manifest, err := service.Create(
		ctx,
		archive,
		keys,
	)
	if err != nil {
		t.Fatal(err)
	}

	attachmentCount := 0

	for _, record := range manifest.Files {
		if record.AttachmentID == "" {
			continue
		}

		attachmentCount++

		if record.AttachmentID != attachmentID.String() {
			t.Fatal(
				"unreferenced attachment entered backup",
			)
		}
	}

	if attachmentCount != 1 {
		t.Fatalf(
			"expected one referenced attachment, got %d",
			attachmentCount,
		)
	}

	t.Log("BACKUP_ORPHAN_EXCLUSION=PASS")

	target := filepath.Join(
		t.TempDir(),
		"restored",
	)

	restored, err := NewRestoreService().Restore(
		ctx,
		archive,
		target,
		backupKey,
	)
	if err != nil {
		t.Fatal(err)
	}
	defer restored.Close()

	t.Log("BACKUP_REFERENCED_ATTACHMENT_RESTORE=PASS")
}

func TestBackupRejectsInconsistentAttachment(
	t *testing.T,
) {
	for _, mismatch := range []string{
		"missing_file",
		"incorrect_plaintext_hash",
	} {
		t.Run(mismatch, func(t *testing.T) {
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

			session := openBackupTestSession(
				t,
				service,
				keys,
			)

			backupKey, err := session.DeriveKey(
				security.KeyPurposeBackup,
			)
			if err != nil {
				t.Fatal(err)
			}
			defer clear(backupKey)

			keys.BackupKey = backupKey

			switch mismatch {
			case "missing_file":
				path := filepath.Join(
					service.dataDir,
					"attachments",
					attachmentID.String()+".flatt",
				)

				if err := os.Remove(path); err != nil {
					t.Fatal(err)
				}

			case "incorrect_plaintext_hash":
				wrongHash := sha256.Sum256(
					[]byte("different content"),
				)

				_, err := database.Writer().ExecContext(
					ctx,
					`UPDATE attachment_metadata SET sha256=?`,
					hex.EncodeToString(wrongHash[:]),
				)
				if err != nil {
					t.Fatal(err)
				}
			}

			archive := filepath.Join(
				t.TempDir(),
				"invalid.flbackup",
			)

			_, err = service.Create(
				ctx,
				archive,
				keys,
			)

			if !errors.Is(
				err,
				ErrBackupAttachmentConsistency,
			) {
				t.Fatalf(
					"expected consistency rejection: %v",
					err,
				)
			}

			if _, err := os.Stat(archive); !errors.Is(
				err,
				os.ErrNotExist,
			) {
				t.Fatal(
					"inconsistent local backup was published",
				)
			}

			recoveryKey, err := GenerateRecoveryKey()
			if err != nil {
				t.Fatal(err)
			}

			credential, err := NewRecoveryKeyCredential(
				recoveryKey,
			)
			if err != nil {
				t.Fatal(err)
			}
			defer credential.Close()

			portable := filepath.Join(
				t.TempDir(),
				"invalid-portable.flbackup",
			)

			_, err = service.CreatePortable(
				ctx,
				portable,
				keys,
				credential,
			)

			if !errors.Is(
				err,
				ErrBackupAttachmentConsistency,
			) {
				t.Fatalf(
					"portable consistency rejection: %v",
					err,
				)
			}

			if _, err := os.Stat(portable); !errors.Is(
				err,
				os.ErrNotExist,
			) {
				t.Fatal(
					"inconsistent portable backup was published",
				)
			}

			t.Log("INCONSISTENT_BACKUP_REJECTED=PASS")
		})
	}
}

func TestAutomaticBackupDailyReliability(
	t *testing.T,
) {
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

	session := openBackupTestSession(
		t,
		service,
		keys,
	)

	c := &automaticBackupClock{
		at: time.Date(
			2026,
			12,
			21,
			12,
			0,
			0,
			0,
			time.UTC,
		),
	}

	worker, err := NewAutomaticService(
		database,
		service.dataDir,
		session,
		keys.DatabaseKey,
		c,
	)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		_ = worker.Close()
	})

	created, err := worker.RunIfDue(ctx)
	if err != nil || !created {
		t.Fatalf(
			"first automatic backup: %t %v",
			created,
			err,
		)
	}

	archives, err := listManagedBackups(
		worker.directory,
	)
	if err != nil || len(archives) != 1 {
		t.Fatalf(
			"expected one archive: %v %v",
			archives,
			err,
		)
	}

	original := archives[0].Path

	t.Log("AUTOMATIC_BACKUP_VERIFIED_PUBLICATION=PASS")

	created, err = worker.RunIfDue(ctx)
	if err != nil || created {
		t.Fatalf(
			"duplicate daily backup: %t %v",
			created,
			err,
		)
	}

	if err := worker.Close(); err != nil {
		t.Fatal(err)
	}

	reopened, err := NewAutomaticService(
		database,
		service.dataDir,
		session,
		keys.DatabaseKey,
		c,
	)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()

	created, err = reopened.RunIfDue(ctx)
	if err != nil || created {
		t.Fatalf(
			"daily backup duplicated after restart: %t %v",
			created,
			err,
		)
	}

	t.Log("AUTOMATIC_BACKUP_DAILY_IDEMPOTENCY=PASS")

	// Move to the following day and simulate attachment
	// loss before the next backup.
	c.at = c.at.Add(
		24 * time.Hour,
	)

	path := filepath.Join(
		service.dataDir,
		"attachments",
		attachmentID.String()+".flatt",
	)

	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}

	created, err = reopened.RunIfDue(ctx)

	if created ||
		!errors.Is(
			err,
			ErrBackupAttachmentConsistency,
		) {

		t.Fatalf(
			"invalid automatic backup result: %t %v",
			created,
			err,
		)
	}

	if _, err := os.Stat(original); err != nil {
		t.Fatal(
			"previous verified recovery point was lost",
		)
	}

	archives, err = listManagedBackups(
		reopened.directory,
	)
	if err != nil || len(archives) != 1 {
		t.Fatalf(
			"failed backup published or removed archive: %v %v",
			archives,
			err,
		)
	}

	t.Log("PREVIOUS_VERIFIED_BACKUP_PRESERVED=PASS")
}

func TestAutomaticBackupRetentionPolicy(
	t *testing.T,
) {
	dates := []string{
		"2026-12-22",
		"2026-12-21",
		"2026-12-20",
		"2026-12-19",
		"2026-12-18",
		"2026-12-17",
		"2026-12-16",
		"2026-12-15",
		"2026-12-14",
		"2026-12-07",
		"2026-11-30",
		"2026-11-23",
		"2026-11-16",
		"2026-11-09",
	}

	var archives []managedBackup

	for _, date := range dates {
		at, err := time.Parse(
			automaticLayout,
			date,
		)
		if err != nil {
			t.Fatal(err)
		}

		key, err := id.NewUUIDv7At(at)
		if err != nil {
			t.Fatal(err)
		}

		name := automaticPrefix +
			date +
			"-" +
			key.String() +
			automaticSuffix

		parsed, ok := parseManagedBackupName(name)
		if !ok || !parsed.Equal(at) {
			t.Fatal(
				"automatic backup name rejected",
			)
		}

		archives = append(
			archives,
			managedBackup{
				Name: name,
				Date: at,
			},
		)
	}

	victims := retentionVictims(
		archives,
		"2026-12-21",
	)

	if len(victims) != 2 {
		t.Fatalf(
			"unexpected retention victims: %+v",
			victims,
		)
	}

	want := map[string]bool{
		"2026-12-14": true,
		"2026-11-09": true,
	}

	for _, archive := range victims {
		date := archive.Date.Format(
			automaticLayout,
		)

		if !want[date] {
			t.Fatalf(
				"unexpected retention deletion: %s",
				date,
			)
		}
	}

	if _, ok := parseManagedBackupName(
		"manual-export.flbackup",
	); ok {
		t.Fatal(
			"manual export entered managed backup policy",
		)
	}

	t.Log("AUTOMATIC_DAILY_WEEKLY_RETENTION=PASS")
	t.Log("FUTURE_DATED_RECOVERY_POINT_PRESERVED=PASS")
	t.Log("MANUAL_BACKUP_RETENTION_EXCLUSION=PASS")
}
