package main

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/config"
	"github.com/ashklucy5/finishline/backend/internal/platform/database/sqlite"
	"github.com/ashklucy5/finishline/backend/internal/platform/security"
)

var aiTables = []string{
	"ai_objective_drafts",
	"ai_objective_draft_revisions",
	"ai_objective_draft_approvals",
	"ai_operations",
	"ai_operation_attempts",
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "DIAGNOSTIC ERROR:", err)
		os.Exit(1)
	}
}

func run() error {
	ctx, cancel := context.WithTimeout(
		context.Background(),
		30*time.Second,
	)
	defer cancel()

	cfg, err := config.Load(config.Options{})
	if err != nil {
		return fmt.Errorf("load configuration: %w", err)
	}

	databasePath := filepath.Join(
		cfg.DataDir,
		"finishline.db",
	)

	if _, err := os.Stat(databasePath); err != nil {
		return fmt.Errorf("inspect existing database: %w", err)
	}

	provider, err := security.NewKeyProvider(cfg.DataDir)
	if err != nil {
		return fmt.Errorf("initialize key provider: %w", err)
	}

	key, err := provider.LoadOrCreate(ctx, databasePath)
	if err != nil {
		return fmt.Errorf("load existing database key: %w", err)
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

	reader := db.Reader()

	fmt.Println("===== FINISHLINE MIGRATION DIAGNOSTIC =====")
	fmt.Println("DATABASE:", db.Path())
	fmt.Println("MODE: inspection only")

	printRevisions(ctx, reader)
	printAIObjects(ctx, reader)
	printColumns(ctx, reader)
	printIndexes(ctx, reader)
	printForeignKeys(ctx, reader)

	fmt.Println("===== DIAGNOSTIC COMPLETE =====")

	return nil
}

func printRevisions(ctx context.Context, db *sql.DB) {
	fmt.Println("\n===== ATLAS MIGRATION HISTORY =====")

	var exists int

	err := db.QueryRowContext(ctx, `
		SELECT COUNT(*)
		FROM sqlite_master
		WHERE type = 'table'
		AND name = 'atlas_schema_revisions'
	`).Scan(&exists)

	if err != nil || exists == 0 {
		fmt.Println("ATLAS_HISTORY_TABLE=MISSING")
		return
	}

	rows, err := db.QueryContext(ctx, `
		SELECT
			version,
			applied,
			total,
			COALESCE(error, ''),
			COALESCE(error_stmt, ''),
			hash
		FROM atlas_schema_revisions
		ORDER BY version DESC
		LIMIT 8
	`)
	if err != nil {
		fmt.Println("REVISION_READ_ERROR:", err)
		return
	}
	defer rows.Close()

	for rows.Next() {
		var version, hash, migrationError, errorStatement string
		var applied, total int

		if err := rows.Scan(
			&version,
			&applied,
			&total,
			&migrationError,
			&errorStatement,
			&hash,
		); err != nil {
			fmt.Println("REVISION_SCAN_ERROR:", err)
			return
		}

		fmt.Printf(
			"VERSION=%s APPLIED=%d TOTAL=%d HASH=%s\n",
			version, applied, total, hash,
		)

		if migrationError != "" {
			fmt.Println("ERROR:", compact(migrationError, 300))
		}

		if errorStatement != "" {
			fmt.Println(
				"ERROR_STATEMENT:",
				compact(errorStatement, 200),
			)
		}
	}

	if err := rows.Err(); err != nil {
		fmt.Println("REVISION_ITERATION_ERROR:", err)
	}
}

func printAIObjects(ctx context.Context, db *sql.DB) {
	fmt.Println("\n===== AI TABLES AND OBJECTS =====")

	rows, err := db.QueryContext(ctx, `
		SELECT type, name, tbl_name, COALESCE(sql, '')
		FROM sqlite_master
		WHERE name IN (
			'ai_objective_drafts',
			'ai_objective_draft_revisions',
			'ai_objective_draft_approvals',
			'ai_operations',
			'ai_operation_attempts'
		)
		ORDER BY type, name
	`)
	if err != nil {
		fmt.Println("OBJECT_READ_ERROR:", err)
		return
	}
	defer rows.Close()

	found := make(map[string]bool)

	for rows.Next() {
		var objectType, name, tableName, ddl string

		if err := rows.Scan(
			&objectType,
			&name,
			&tableName,
			&ddl,
		); err != nil {
			fmt.Println("OBJECT_SCAN_ERROR:", err)
			return
		}

		if objectType == "table" {
			found[name] = true
		}

		sum := sha256.Sum256([]byte(ddl))

		fmt.Printf(
			"OBJECT=%s NAME=%s TABLE=%s DDL_SHA256=%x\n",
			objectType, name, tableName, sum,
		)
	}

	for _, name := range aiTables {
		fmt.Printf(
			"TABLE_PRESENT name=%s present=%t\n",
			name,
			found[name],
		)
	}
}

func printColumns(ctx context.Context, db *sql.DB) {
	fmt.Println("\n===== AI TABLE COLUMNS =====")

	for _, table := range aiTables {
		rows, err := db.QueryContext(
			ctx,
			"PRAGMA table_info('"+table+"')",
		)
		if err != nil {
			fmt.Printf("TABLE=%s ERROR=%v\n", table, err)
			continue
		}

		for rows.Next() {
			var cid, notNull, primaryKey int
			var name, columnType string
			var defaultValue sql.NullString

			if err := rows.Scan(
				&cid,
				&name,
				&columnType,
				&notNull,
				&defaultValue,
				&primaryKey,
			); err != nil {
				fmt.Println("COLUMN_SCAN_ERROR:", err)
				break
			}

			fmt.Printf(
				"COLUMN table=%s name=%s type=%s notnull=%d pk=%d\n",
				table, name, columnType, notNull, primaryKey,
			)
		}

		if err := rows.Err(); err != nil {
			fmt.Println("COLUMN_ITERATION_ERROR:", err)
		}

		rows.Close()
	}
}

func printIndexes(ctx context.Context, db *sql.DB) {
	fmt.Println("\n===== AI TABLE INDEXES =====")

	for _, table := range aiTables {
		rows, err := db.QueryContext(ctx, `
			SELECT name
			FROM sqlite_master
			WHERE type = 'index' AND tbl_name = ?
			ORDER BY name
		`, table)

		if err != nil {
			fmt.Printf("INDEX_ERROR table=%s error=%v\n", table, err)
			continue
		}

		for rows.Next() {
			var name string
			if err := rows.Scan(&name); err != nil {
				fmt.Println("INDEX_SCAN_ERROR:", err)
				break
			}

			fmt.Printf("INDEX table=%s name=%s\n", table, name)
		}

		rows.Close()
	}
}

func printForeignKeys(ctx context.Context, db *sql.DB) {
	fmt.Println("\n===== FOREIGN KEY CHECK =====")

	rows, err := db.QueryContext(ctx, "PRAGMA foreign_key_check")
	if err != nil {
		fmt.Println("FOREIGN_KEY_CHECK_ERROR:", err)
		return
	}
	defer rows.Close()

	count := 0

	for rows.Next() {
		var table, parent string
		var rowID any
		var fkID int

		if err := rows.Scan(&table, &rowID, &parent, &fkID); err != nil {
			fmt.Println("FOREIGN_KEY_SCAN_ERROR:", err)
			return
		}

		count++
		fmt.Printf(
			"FK_VIOLATION table=%s parent=%s fk=%d\n",
			table, parent, fkID,
		)
	}

	fmt.Println("FOREIGN_KEY_VIOLATIONS:", count)
}

func compact(value string, limit int) string {
	value = strings.Join(strings.Fields(value), " ")
	if len(value) > limit {
		return value[:limit] + "..."
	}
	return value
}
