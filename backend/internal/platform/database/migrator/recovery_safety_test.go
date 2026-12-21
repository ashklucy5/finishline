package migrator

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRecoverySafetyRejectsSecondRecoveryPoint(t *testing.T) {
	database, _, _, ctx := newRecoveryTestDatabase(t)

	recoveryDirectory := filepath.Join(t.TempDir(), ".recovery")

	point, err := Begin(ctx, database, recoveryDirectory)
	if err != nil {
		t.Fatalf("begin first recovery point: %v", err)
	}

	_, err = Begin(ctx, database, recoveryDirectory)
	if err == nil {
		t.Fatal("second recovery point unexpectedly accepted")
	}

	if _, err := os.Stat(point.BackupPath()); err != nil {
		t.Fatalf("original snapshot was not preserved: %v", err)
	}

	markerPath := filepath.Join(
		recoveryDirectory,
		pendingRecoveryMarkerName,
	)

	if _, err := os.Stat(markerPath); err != nil {
		t.Fatalf("original marker was not preserved: %v", err)
	}

	if _, err := point.Commit(ctx); err != nil {
		t.Fatalf("commit original recovery point: %v", err)
	}

	t.Log("SECOND_RECOVERY_POINT_REJECTED=PASS")
	t.Log("ORIGINAL_RECOVERY_POINT_PRESERVED=PASS")
}

func TestRecoverySafetyRejectsInvalidMarkers(t *testing.T) {
	tests := []struct {
		name   string
		marker string
	}{
		{
			name:   "malformed_json",
			marker: `{"version":`,
		},
		{
			name:   "unsupported_version",
			marker: `{"version":99,"snapshot":"migration-before-test.db"}`,
		},
		{
			name:   "path_traversal",
			marker: `{"version":1,"snapshot":"../migration-before-test.db"}`,
		},
		{
			name:   "missing_snapshot",
			marker: `{"version":1,"snapshot":"migration-before-missing.db"}`,
		},
		{
			name:   "unknown_field",
			marker: `{"version":1,"snapshot":"migration-before-test.db","unknown":true}`,
		},
		{
			name:   "trailing_data",
			marker: `{"version":1,"snapshot":"migration-before-test.db"} {}`,
		},
		{
			name:   "empty_snapshot",
			marker: `{"version":1,"snapshot":""}`,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			database, key, databasePath, ctx :=
				newRecoveryTestDatabase(t)

			if err := database.Close(); err != nil {
				t.Fatalf("close test database: %v", err)
			}

			before, err := os.ReadFile(databasePath)
			if err != nil {
				t.Fatalf("read original database: %v", err)
			}

			recoveryDirectory := filepath.Join(
				t.TempDir(),
				".recovery",
			)

			if err := os.MkdirAll(
				recoveryDirectory,
				0700,
			); err != nil {
				t.Fatalf("create recovery directory: %v", err)
			}

			markerPath := filepath.Join(
				recoveryDirectory,
				pendingRecoveryMarkerName,
			)

			if err := os.WriteFile(
				markerPath,
				[]byte(tc.marker),
				0600,
			); err != nil {
				t.Fatalf("create test marker: %v", err)
			}

			recovered, err := RecoverPending(
				ctx,
				databasePath,
				key,
				recoveryDirectory,
			)

			if err == nil {
				t.Fatal("invalid recovery marker was accepted")
			}

			if recovered {
				t.Fatal("invalid recovery reported success")
			}

			after, err := os.ReadFile(databasePath)
			if err != nil {
				t.Fatalf("read database after rejection: %v", err)
			}

			if string(before) != string(after) {
				t.Fatal("database changed during rejected recovery")
			}

			markerAfter, err := os.ReadFile(markerPath)
			if err != nil {
				t.Fatalf("recovery marker was not preserved: %v", err)
			}

			if string(markerAfter) != tc.marker {
				t.Fatal("recovery marker was unexpectedly modified")
			}

			t.Log("INVALID_RECOVERY_REJECTED=PASS")
			t.Log("LIVE_DATABASE_UNCHANGED=PASS")
			t.Log("RECOVERY_EVIDENCE_PRESERVED=PASS")
		})
	}
}

func TestRecoverySafetyNoPendingMarker(t *testing.T) {
	database, key, databasePath, ctx :=
		newRecoveryTestDatabase(t)

	if err := database.Close(); err != nil {
		t.Fatalf("close test database: %v", err)
	}

	recoveryDirectory := filepath.Join(
		t.TempDir(),
		".recovery",
	)

	recovered, err := RecoverPending(
		ctx,
		databasePath,
		key,
		recoveryDirectory,
	)

	if err != nil {
		t.Fatalf("unexpected recovery error: %v", err)
	}

	if recovered {
		t.Fatal("recovery reported without a pending marker")
	}

	t.Log("NO_PENDING_RECOVERY_SAFE=PASS")
}
