package migrator

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"ariga.io/atlas/sql/migrate"
)

const revisionTable = "atlas_schema_revisions"

type SQLRevisionStore struct {
	db *sql.DB
}

func NewRevisionStore(
	db *sql.DB,
) (*SQLRevisionStore, error) {
	if db == nil {
		return nil, errors.New(
			"revision database cannot be nil",
		)
	}

	return &SQLRevisionStore{
		db: db,
	}, nil
}

// EnsureSchema creates Atlas-compatible migration history
// storage inside the encrypted FINISHLINE database.
func (s *SQLRevisionStore) EnsureSchema(
	ctx context.Context,
) error {
	const query = `
        CREATE TABLE IF NOT EXISTS atlas_schema_revisions (
            version TEXT NOT NULL PRIMARY KEY,
            description TEXT NOT NULL,
            type INTEGER NOT NULL DEFAULT 2,
            applied INTEGER NOT NULL DEFAULT 0,
            total INTEGER NOT NULL DEFAULT 0,
            executed_at DATETIME NOT NULL,
            execution_time BIGINT NOT NULL,
            error TEXT,
            error_stmt TEXT,
            hash TEXT NOT NULL,
            partial_hashes JSON,
            operator_version TEXT NOT NULL
        );
    `

	if _, err := s.db.ExecContext(ctx, query); err != nil {
		return fmt.Errorf(
			"create Atlas revision table: %w",
			err,
		)
	}

	return nil
}

func (s *SQLRevisionStore) Ident() *migrate.TableIdent {
	return &migrate.TableIdent{
		Schema: "main",
		Name:   revisionTable,
	}
}

func (s *SQLRevisionStore) ReadRevisions(
	ctx context.Context,
) ([]*migrate.Revision, error) {
	const query = `
        SELECT
            version,
            description,
            type,
            applied,
            total,
            executed_at,
            execution_time,
            error,
            error_stmt,
            hash,
            partial_hashes,
            operator_version
        FROM atlas_schema_revisions
        ORDER BY version ASC;
    `

	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf(
			"read Atlas revisions: %w",
			err,
		)
	}
	defer rows.Close()

	revisions := make([]*migrate.Revision, 0)

	for rows.Next() {
		revision, err := scanRevision(rows)
		if err != nil {
			return nil, err
		}

		revisions = append(revisions, revision)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf(
			"iterate Atlas revisions: %w",
			err,
		)
	}

	return revisions, nil
}

func (s *SQLRevisionStore) ReadRevision(
	ctx context.Context,
	version string,
) (*migrate.Revision, error) {
	const query = `
        SELECT
            version,
            description,
            type,
            applied,
            total,
            executed_at,
            execution_time,
            error,
            error_stmt,
            hash,
            partial_hashes,
            operator_version
        FROM atlas_schema_revisions
        WHERE version = ?;
    `

	revision, err := scanRevision(
		s.db.QueryRowContext(
			ctx,
			query,
			version,
		),
	)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, migrate.ErrRevisionNotExist
	}

	if err != nil {
		return nil, fmt.Errorf(
			"read Atlas revision %q: %w",
			version,
			err,
		)
	}

	return revision, nil
}

func (s *SQLRevisionStore) WriteRevision(
	ctx context.Context,
	revision *migrate.Revision,
) error {
	if revision == nil {
		return errors.New(
			"revision cannot be nil",
		)
	}

	var partialHashes any

	if len(revision.PartialHashes) > 0 {
		encoded, err := json.Marshal(
			revision.PartialHashes,
		)
		if err != nil {
			return fmt.Errorf(
				"encode partial migration hashes: %w",
				err,
			)
		}

		partialHashes = string(encoded)
	}

	var revisionError any

	if revision.Error != "" {
		revisionError = revision.Error
	}

	var errorStatement any

	if revision.ErrorStmt != "" {
		errorStatement = revision.ErrorStmt
	}

	const query = `
        INSERT INTO atlas_schema_revisions (
            version,
            description,
            type,
            applied,
            total,
            executed_at,
            execution_time,
            error,
            error_stmt,
            hash,
            partial_hashes,
            operator_version
        )
        VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)

        ON CONFLICT(version) DO UPDATE SET
            description = excluded.description,
            type = excluded.type,
            applied = excluded.applied,
            total = excluded.total,
            executed_at = excluded.executed_at,
            execution_time = excluded.execution_time,
            error = excluded.error,
            error_stmt = excluded.error_stmt,
            hash = excluded.hash,
            partial_hashes = excluded.partial_hashes,
            operator_version = excluded.operator_version;
    `

	_, err := s.db.ExecContext(
		ctx,
		query,
		revision.Version,
		revision.Description,
		int64(revision.Type),
		revision.Applied,
		revision.Total,
		revision.ExecutedAt.UTC(),
		int64(revision.ExecutionTime),
		revisionError,
		errorStatement,
		revision.Hash,
		partialHashes,
		revision.OperatorVersion,
	)

	if err != nil {
		return fmt.Errorf(
			"write Atlas revision %q: %w",
			revision.Version,
			err,
		)
	}

	return nil
}

func (s *SQLRevisionStore) DeleteRevision(
	ctx context.Context,
	version string,
) error {
	const query = `
        DELETE FROM atlas_schema_revisions
        WHERE version = ?;
    `

	if _, err := s.db.ExecContext(
		ctx,
		query,
		version,
	); err != nil {
		return fmt.Errorf(
			"delete Atlas revision %q: %w",
			version,
			err,
		)
	}

	return nil
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanRevision(
	row rowScanner,
) (*migrate.Revision, error) {
	var revision migrate.Revision

	var revisionType int64
	var executionTime int64
	var executedAt any

	var revisionError sql.NullString
	var errorStatement sql.NullString
	var partialHashes sql.NullString

	err := row.Scan(
		&revision.Version,
		&revision.Description,
		&revisionType,
		&revision.Applied,
		&revision.Total,
		&executedAt,
		&executionTime,
		&revisionError,
		&errorStatement,
		&revision.Hash,
		&partialHashes,
		&revision.OperatorVersion,
	)
	if err != nil {
		return nil, err
	}

	revision.Type = migrate.RevisionType(revisionType)
	revision.ExecutionTime = time.Duration(executionTime)

	revision.ExecutedAt, err = parseExecutedAt(executedAt)
	if err != nil {
		return nil, err
	}

	if revisionError.Valid {
		revision.Error = revisionError.String
	}

	if errorStatement.Valid {
		revision.ErrorStmt = errorStatement.String
	}

	if partialHashes.Valid && partialHashes.String != "" {
		if err := json.Unmarshal(
			[]byte(partialHashes.String),
			&revision.PartialHashes,
		); err != nil {
			return nil, fmt.Errorf(
				"decode partial migration hashes: %w",
				err,
			)
		}
	}

	return &revision, nil
}

func parseExecutedAt(value any) (time.Time, error) {
	switch value := value.(type) {
	case time.Time:
		return value.UTC(), nil

	case string:
		return parseTimeString(value)

	case []byte:
		return parseTimeString(string(value))

	default:
		return time.Time{}, fmt.Errorf(
			"unsupported Atlas revision timestamp type %T",
			value,
		)
	}
}

func parseTimeString(value string) (time.Time, error) {
	layouts := []string{
		time.RFC3339Nano,
		"2006-01-02 15:04:05.999999999-07:00",
		"2006-01-02 15:04:05.999999999",
		"2006-01-02 15:04:05",
	}

	for _, layout := range layouts {
		parsed, err := time.Parse(layout, value)
		if err == nil {
			return parsed.UTC(), nil
		}
	}

	return time.Time{}, fmt.Errorf(
		"parse Atlas revision timestamp %q",
		value,
	)
}
