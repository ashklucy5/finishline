package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/config"
	"github.com/ashklucy5/finishline/backend/internal/platform/database/sqlite"
	"github.com/ashklucy5/finishline/backend/internal/platform/security"
)

const (
	originalVersion = "20261218042924"
	originalHash    = "gv+3rSIUvKDr7b3GT0pkHKBqYD21jv2htrAiBfizbqE="

	failedVersion = "20261218054023"
	failedHash    = "uMt2mxYRSP9bo7FPqO6CSegVbnRPVt69RPLWbkXD+7Y="

	failedMessage = "table `ai_objective_drafts` already exists"
	failedSQL     = "CREATE TABLE `ai_objective_drafts`"
)

var requiredTables = []string{
	"ai_objective_drafts",
	"ai_objective_draft_revisions",
	"ai_objective_draft_approvals",
	"ai_operations",
	"ai_operation_attempts",
}

type revision struct {
	applied   int
	total     int
	hash      string
	err       string
	errorStmt string
}

type queryer interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "RECOVERY ERROR:", err)
		os.Exit(1)
	}
}

func readRevision(
	ctx context.Context,
	q queryer,
	version string,
) (revision, error) {
	var r revision

	err := q.QueryRowContext(ctx, `
		SELECT
			applied,
			total,
			hash,
			COALESCE(error, ''),
			COALESCE(error_stmt, '')
		FROM atlas_schema_revisions
		WHERE version = ?
	`, version).Scan(
		&r.applied,
		&r.total,
		&r.hash,
		&r.err,
		&r.errorStmt,
	)

	return r, err
}

func validateState(ctx context.Context, q queryer) error {
	original, err := readRevision(ctx, q, originalVersion)
	if err != nil {
		return fmt.Errorf("read original migration: %w", err)
	}

	if original.applied != 24 ||
		original.total != 24 ||
		original.hash != originalHash {
		return errors.New("original migration does not match expected applied state")
	}

	failed, err := readRevision(ctx, q, failedVersion)
	if err != nil {
		return fmt.Errorf("read failed migration: %w", err)
	}

	if failed.applied != 0 ||
		failed.total != 24 ||
		failed.hash != failedHash ||
		!strings.Contains(failed.err, failedMessage) ||
		!strings.Contains(failed.errorStmt, failedSQL) {
		return errors.New("failed migration does not match the verified zero-applied failure")
	}

	var later int
	if err := q.QueryRowContext(ctx, `
		SELECT COUNT(*)
		FROM atlas_schema_revisions
		WHERE version > ?
	`, failedVersion).Scan(&later); err != nil {
		return fmt.Errorf("check later revisions: %w", err)
	}

	if later != 0 {
		return errors.New("unexpected later migration revisions exist")
	}

	placeholders := "?, ?, ?, ?, ?"

	args := make([]any, len(requiredTables))
	for i, name := range requiredTables {
		args[i] = name
	}

	var tableCount int
	if err := q.QueryRowContext(ctx, `
		SELECT COUNT(*)
		FROM sqlite_master
		WHERE type = 'table'
		AND name IN (`+placeholders+`)
	`, args...).Scan(&tableCount); err != nil {
		return fmt.Errorf("verify AI tables: %w", err)
	}

	if tableCount != len(requiredTables) {
		return fmt.Errorf(
			"expected five AI tables, found %d",
			tableCount,
		)
	}

	rows, err := q.QueryContext(ctx, "PRAGMA foreign_key_check")
	if err != nil {
		return fmt.Errorf("check foreign keys: %w", err)
	}

	defer rows.Close()

	if rows.Next() {
		return errors.New("foreign-key violations detected; refusing repair")
	}

	if err := rows.Err(); err != nil {
		return err
	}

	return nil
}

func run() error {
	ctx, cancel := context.WithTimeout(
		context.Background(),
		60*time.Second,
	)
	defer cancel()

	cfg, err := config.Load(config.Options{})
	if err != nil {
		return fmt.Errorf("load configuration: %w", err)
	}

	databasePath := filepath.Join(cfg.DataDir, "finishline.db")

	provider, err := security.NewKeyProvider(cfg.DataDir)
	if err != nil {
		return fmt.Errorf("initialize key provider: %w", err)
	}

	key, err := provider.LoadOrCreate(ctx, databasePath)
	if err != nil {
		return fmt.Errorf("load database key: %w", err)
	}
	defer clear(key)

	db, err := sqlite.Open(ctx, sqlite.Config{
		Path:           databasePath,
		Key:            key,
		ReaderPoolSize: 1,
		BusyTimeout:    5 * time.Second,
	})
	if err != nil {
		return fmt.Errorf("open encrypted database: %w", err)
	}
	defer db.Close()

	fmt.Println("===== ATLAS REVISION RECOVERY =====")

	if err := validateState(ctx, db.Writer()); err != nil {
		return err
	}

	fmt.Println("Original migration: VERIFIED 24/24")
	fmt.Println("Replacement migration: VERIFIED 0/24")
	fmt.Println("Five AI tables: VERIFIED")
	fmt.Println("Foreign keys: VERIFIED")
	fmt.Println("Application tables: WILL NOT BE MODIFIED")

	cwd, err := os.Getwd()
	if err != nil {
		return err
	}

	backupPath := filepath.Join(
		cwd,
		".recovery",
		"finishline-before-atlas-revision-repair-"+
			time.Now().UTC().Format("20060102T150405Z")+".db",
	)

	fmt.Println("\nEncrypted backup:", backupPath)
	fmt.Print("\nType REPAIR to continue: ")

	var confirmation string
	if _, err := fmt.Scanln(&confirmation); err != nil {
		return err
	}

	if confirmation != "REPAIR" {
		return errors.New("repair cancelled")
	}

	if err := db.BackupTo(ctx, backupPath); err != nil {
		return fmt.Errorf("create encrypted backup: %w", err)
	}

	fmt.Println("Encrypted backup: CREATED")

	tx, err := db.Writer().BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// Revalidate inside the write transaction.
	if err := validateState(ctx, tx); err != nil {
		return err
	}

	result, err := tx.ExecContext(ctx, `
		DELETE FROM atlas_schema_revisions
		WHERE version = ?
		  AND applied = 0
		  AND total = 24
		  AND hash = ?
		  AND instr(COALESCE(error, ''), ?) > 0
		  AND instr(COALESCE(error_stmt, ''), ?) > 0
	`,
		failedVersion,
		failedHash,
		failedMessage,
		failedSQL,
	)
	if err != nil {
		return fmt.Errorf("remove failed revision: %w", err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if affected != 1 {
		return fmt.Errorf(
			"expected one deleted revision, received %d",
			affected,
		)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit revision recovery: %w", err)
	}

	var remaining int
	if err := db.Reader().QueryRowContext(ctx, `
		SELECT COUNT(*)
		FROM atlas_schema_revisions
		WHERE version = ?
	`, failedVersion).Scan(&remaining); err != nil {
		return err
	}

	if remaining != 0 {
		return errors.New("failed revision still exists")
	}

	fmt.Println("\nFAILED REVISION: REMOVED")
	fmt.Println("ORIGINAL REVISION: PRESERVED")
	fmt.Println("AI TABLES: PRESERVED")
	fmt.Println("DATABASE BACKUP:", backupPath)
	fmt.Println("\nNext: restore the original migration file.")

	return nil
}
