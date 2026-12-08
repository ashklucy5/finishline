package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	sqlite3 "github.com/0xCarbon/go-sqlite3"

	"github.com/ashklucy5/finishline/backend/internal/features/tags/domain"
	"github.com/ashklucy5/finishline/backend/internal/features/tags/ports"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type TagRepository struct {
	db *sql.DB
}

func NewTagRepository(db *sql.DB) (*TagRepository, error) {
	if db == nil {
		return nil, errors.New("tag database connection is required")
	}

	return &TagRepository{db: db}, nil
}

const tagColumns = `
	id,
	name,
	color,
	created_at_ms
`

func (r *TagRepository) Create(
	ctx context.Context,
	tag *domain.Tag,
) error {
	if err := validateTagRepositoryContext(ctx); err != nil {
		return err
	}
	if tag == nil {
		return errors.New("tag cannot be nil")
	}

	snapshot := tag.Snapshot()

	if _, err := domain.ReconstituteTag(snapshot); err != nil {
		return err
	}

	_, err := r.db.ExecContext(
		ctx,
		`INSERT INTO tags (
			id,
			name,
			color,
			created_at_ms
		) VALUES (?, ?, ?, ?);`,
		snapshot.ID.Bytes(),
		snapshot.Name,
		snapshot.Color,
		snapshot.CreatedAt.UTC().UnixMilli(),
	)
	if err != nil {
		if isTagUniqueConstraint(err) {
			return ports.ErrTagAlreadyExists
		}
		return fmt.Errorf("insert tag %s: %w", snapshot.ID.String(), err)
	}

	return nil
}

func (r *TagRepository) FindByID(
	ctx context.Context,
	tagID id.UUID,
) (*domain.Tag, error) {
	if err := validateTagRepositoryContext(ctx); err != nil {
		return nil, err
	}
	if tagID.IsZero() {
		return nil, domain.ErrInvalidTagID
	}

	tag, err := scanTag(
		r.db.QueryRowContext(
			ctx,
			`SELECT `+tagColumns+` FROM tags WHERE id = ?;`,
			tagID.Bytes(),
		),
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ports.ErrTagNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("read tag %s: %w", tagID.String(), err)
	}

	return tag, nil
}

func (r *TagRepository) List(
	ctx context.Context,
) ([]*domain.Tag, error) {
	if err := validateTagRepositoryContext(ctx); err != nil {
		return nil, err
	}

	rows, err := r.db.QueryContext(
		ctx,
		`SELECT `+tagColumns+`
		 FROM tags
		 ORDER BY name COLLATE NOCASE, id;`,
	)
	if err != nil {
		return nil, fmt.Errorf("query tags: %w", err)
	}
	defer rows.Close()

	result := make([]*domain.Tag, 0)

	for rows.Next() {
		tag, err := scanTag(rows)
		if err != nil {
			return nil, fmt.Errorf("scan tag: %w", err)
		}
		result = append(result, tag)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate tags: %w", err)
	}

	return result, nil
}

type tagRowScanner interface {
	Scan(dest ...any) error
}

func scanTag(row tagRowScanner) (*domain.Tag, error) {
	var (
		rawID     []byte
		name      string
		color     string
		createdAt int64
	)

	if err := row.Scan(
		&rawID,
		&name,
		&color,
		&createdAt,
	); err != nil {
		return nil, err
	}

	tagID, err := tagUUIDFromBytes(rawID)
	if err != nil {
		return nil, fmt.Errorf("decode tag ID: %w", err)
	}

	return domain.ReconstituteTag(domain.TagSnapshot{
		ID:        tagID,
		Name:      name,
		Color:     color,
		CreatedAt: time.UnixMilli(createdAt).UTC(),
	})
}

func validateTagRepositoryContext(ctx context.Context) error {
	if ctx == nil {
		return errors.New("tag context cannot be nil")
	}
	return ctx.Err()
}

func isTagUniqueConstraint(err error) bool {
	var sqliteError sqlite3.Error
	if !errors.As(err, &sqliteError) {
		return false
	}

	return sqliteError.ExtendedCode == sqlite3.ErrConstraintUnique ||
		sqliteError.ExtendedCode == sqlite3.ErrConstraintPrimaryKey
}

func tagUUIDFromBytes(raw []byte) (id.UUID, error) {
	var value id.UUID

	if len(raw) != len(value) {
		return value, fmt.Errorf(
			"invalid UUID binary length: got %d, want %d",
			len(raw),
			len(value),
		)
	}

	copy(value[:], raw)
	return value, nil
}

var _ ports.TagRepository = (*TagRepository)(nil)
