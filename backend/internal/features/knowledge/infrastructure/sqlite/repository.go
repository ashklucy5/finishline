package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/features/knowledge/domain"
	"github.com/ashklucy5/finishline/backend/internal/features/knowledge/ports"
	jobstore "github.com/ashklucy5/finishline/backend/internal/platform/localjobs"
	"github.com/ashklucy5/finishline/backend/internal/shared/documenttext"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type Repository struct {
	writer *sql.DB
	reader *sql.DB
}

func NewRepository(writer, reader *sql.DB) (*Repository, error) {
	if writer == nil {
		return nil, errors.New("knowledge writer database is required")
	}
	if reader == nil {
		return nil, errors.New("knowledge reader database is required")
	}
	return &Repository{writer: writer, reader: reader}, nil
}

const noteColumns = `
    id,
    owner_type,
    project_id,
    task_id,
    title,
    body,
    created_at_ms,
    updated_at_ms,
    revision,
    archived_at_ms
`

const projectDecisionColumns = `
    id,
    project_id,
    title,
    context,
    decision,
    rationale,
    consequences,
    created_at_ms,
    updated_at_ms,
    revision,
    archived_at_ms
`

const attachmentColumns = `
    id,
    note_id,
    file_name,
    relative_path,
    mime_type,
    size_bytes,
    sha256,
    encryption_version,
    lifecycle_state,
    created_at_ms,
    revision
`

func (r *Repository) CreateNote(ctx context.Context, note *domain.Note) error {
	if err := validateContextAndNote(ctx, note); err != nil {
		return err
	}

	snapshot := note.Snapshot()

	_, err := r.writer.ExecContext(ctx, `
        INSERT INTO notes (
            id, owner_type, project_id, task_id, title, body,
            created_at_ms, updated_at_ms, revision, archived_at_ms
        ) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?);`,
		snapshot.ID.Bytes(),
		string(snapshot.OwnerType),
		uuidBytes(snapshot.ProjectID),
		uuidBytes(snapshot.TaskID),
		snapshot.Title,
		snapshot.Body,
		snapshot.CreatedAt.UnixMilli(),
		snapshot.UpdatedAt.UnixMilli(),
		snapshot.Revision,
		timeMillis(snapshot.ArchivedAt),
	)
	if err != nil {
		return fmt.Errorf("insert Note %s: %w", snapshot.ID.String(), err)
	}

	return nil
}

func (r *Repository) FindNote(ctx context.Context, noteID id.UUID) (*domain.Note, error) {
	if err := validateContext(ctx); err != nil {
		return nil, err
	}
	if noteID.IsZero() {
		return nil, domain.ErrInvalidNoteID
	}

	note, err := scanNote(r.reader.QueryRowContext(ctx,
		`SELECT `+noteColumns+` FROM notes WHERE id = ?;`,
		noteID.Bytes(),
	))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ports.ErrNoteNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("read Note %s: %w", noteID.String(), err)
	}

	return note, nil
}

func (r *Repository) ListNotes(
	ctx context.Context,
	options ports.ListNotesOptions,
) ([]*domain.Note, error) {
	if err := validateContext(ctx); err != nil {
		return nil, err
	}
	if (options.OwnerType == nil) != (options.OwnerID == nil) {
		return nil, domain.ErrInvalidOwner
	}

	query := `SELECT ` + noteColumns + ` FROM notes WHERE 1 = 1`
	args := make([]any, 0, 5)

	if !options.IncludeArchived {
		query += ` AND archived_at_ms IS NULL`
	}

	if options.OwnerType != nil {
		switch *options.OwnerType {
		case domain.NoteOwnerProject:
			// A Project knowledge view includes its own Notes and Notes owned
			// by Tasks that currently belong to that Project. Ownership remains
			// singular on each Note; this is only a read projection.
			query += ` AND (
                (owner_type = ? AND project_id = ?)
                OR (owner_type = ? AND task_id IN (
                    SELECT id FROM tasks WHERE project_id = ?
                ))
            )`

			args = append(
				args,
				string(domain.NoteOwnerProject),
				options.OwnerID.Bytes(),
				string(domain.NoteOwnerTask),
				options.OwnerID.Bytes(),
			)

		case domain.NoteOwnerTask:
			query += ` AND owner_type = ? AND task_id = ?`
			args = append(
				args,
				string(domain.NoteOwnerTask),
				options.OwnerID.Bytes(),
			)

		default:
			return nil, domain.ErrInvalidOwner
		}
	}

	query += ` ORDER BY updated_at_ms DESC, id ASC LIMIT ? OFFSET ?;`
	args = append(args, options.Limit, options.Offset)

	rows, err := r.reader.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("query Notes: %w", err)
	}
	defer rows.Close()

	result := make([]*domain.Note, 0)

	for rows.Next() {
		note, err := scanNote(rows)
		if err != nil {
			return nil, fmt.Errorf("scan Note: %w", err)
		}
		result = append(result, note)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate Notes: %w", err)
	}

	return result, nil
}

func (r *Repository) SaveNote(
	ctx context.Context,
	note *domain.Note,
	expectedRevision int64,
) error {
	if err := validateContextAndNote(ctx, note); err != nil {
		return err
	}
	if expectedRevision < 1 {
		return domain.ErrInvalidRevision
	}

	snapshot := note.Snapshot()
	if snapshot.Revision != expectedRevision+1 {
		return errors.New("Note revision must advance by exactly one")
	}

	result, err := r.writer.ExecContext(ctx, `
        UPDATE notes
        SET title = ?, body = ?, updated_at_ms = ?, revision = ?, archived_at_ms = ?
        WHERE id = ? AND revision = ?;`,
		snapshot.Title,
		snapshot.Body,
		snapshot.UpdatedAt.UnixMilli(),
		snapshot.Revision,
		timeMillis(snapshot.ArchivedAt),
		snapshot.ID.Bytes(),
		expectedRevision,
	)
	if err != nil {
		return fmt.Errorf("update Note %s: %w", snapshot.ID.String(), err)
	}

	return r.resolveRowsAffected(
		ctx,
		result,
		snapshot.ID,
		"notes",
		ports.ErrNoteNotFound,
	)
}

func (r *Repository) CreateProjectDecision(
	ctx context.Context,
	decision *domain.ProjectDecision,
) error {
	if err := validateContextAndDecision(ctx, decision); err != nil {
		return err
	}

	snapshot := decision.Snapshot()

	_, err := r.writer.ExecContext(ctx, `
        INSERT INTO project_decisions (
            id, project_id, title, context, decision, rationale, consequences,
            created_at_ms, updated_at_ms, revision, archived_at_ms
        ) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?);`,
		snapshot.ID.Bytes(),
		snapshot.ProjectID.Bytes(),
		snapshot.Title,
		snapshot.Context,
		snapshot.Decision,
		snapshot.Rationale,
		snapshot.Consequences,
		snapshot.CreatedAt.UnixMilli(),
		snapshot.UpdatedAt.UnixMilli(),
		snapshot.Revision,
		timeMillis(snapshot.ArchivedAt),
	)
	if err != nil {
		return fmt.Errorf(
			"insert Project decision %s: %w",
			snapshot.ID.String(),
			err,
		)
	}

	return nil
}

func (r *Repository) FindProjectDecision(
	ctx context.Context,
	decisionID id.UUID,
) (*domain.ProjectDecision, error) {
	if err := validateContext(ctx); err != nil {
		return nil, err
	}
	if decisionID.IsZero() {
		return nil, domain.ErrInvalidDecisionID
	}

	decision, err := scanProjectDecision(r.reader.QueryRowContext(ctx,
		`SELECT `+projectDecisionColumns+` FROM project_decisions WHERE id = ?;`,
		decisionID.Bytes(),
	))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ports.ErrProjectDecisionNotFound
	}
	if err != nil {
		return nil, fmt.Errorf(
			"read Project decision %s: %w",
			decisionID.String(),
			err,
		)
	}

	return decision, nil
}

func (r *Repository) ListProjectDecisions(
	ctx context.Context,
	options ports.ListProjectDecisionsOptions,
) ([]*domain.ProjectDecision, error) {
	if err := validateContext(ctx); err != nil {
		return nil, err
	}
	if options.ProjectID.IsZero() {
		return nil, domain.ErrInvalidProjectID
	}

	query := `SELECT ` + projectDecisionColumns + ` FROM project_decisions WHERE project_id = ?`
	args := []any{options.ProjectID.Bytes()}

	if !options.IncludeArchived {
		query += ` AND archived_at_ms IS NULL`
	}

	query += ` ORDER BY updated_at_ms DESC, id ASC LIMIT ? OFFSET ?;`
	args = append(args, options.Limit, options.Offset)

	rows, err := r.reader.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("query Project decisions: %w", err)
	}
	defer rows.Close()

	result := make([]*domain.ProjectDecision, 0)

	for rows.Next() {
		decision, err := scanProjectDecision(rows)
		if err != nil {
			return nil, fmt.Errorf("scan Project decision: %w", err)
		}
		result = append(result, decision)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate Project decisions: %w", err)
	}

	return result, nil
}

func (r *Repository) SaveProjectDecision(
	ctx context.Context,
	decision *domain.ProjectDecision,
	expectedRevision int64,
) error {
	if err := validateContextAndDecision(ctx, decision); err != nil {
		return err
	}
	if expectedRevision < 1 {
		return domain.ErrInvalidRevision
	}

	snapshot := decision.Snapshot()
	if snapshot.Revision != expectedRevision+1 {
		return errors.New("Project decision revision must advance by exactly one")
	}

	result, err := r.writer.ExecContext(ctx, `
        UPDATE project_decisions
        SET title = ?, context = ?, decision = ?, rationale = ?, consequences = ?,
            updated_at_ms = ?, revision = ?, archived_at_ms = ?
        WHERE id = ? AND revision = ?;`,
		snapshot.Title,
		snapshot.Context,
		snapshot.Decision,
		snapshot.Rationale,
		snapshot.Consequences,
		snapshot.UpdatedAt.UnixMilli(),
		snapshot.Revision,
		timeMillis(snapshot.ArchivedAt),
		snapshot.ID.Bytes(),
		expectedRevision,
	)
	if err != nil {
		return fmt.Errorf(
			"update Project decision %s: %w",
			snapshot.ID.String(),
			err,
		)
	}

	return r.resolveRowsAffected(
		ctx,
		result,
		snapshot.ID,
		"project_decisions",
		ports.ErrProjectDecisionNotFound,
	)
}

func (r *Repository) CreateAttachment(
	ctx context.Context,
	attachment *domain.Attachment,
) error {
	if err := validateContextAndAttachment(
		ctx,
		attachment,
	); err != nil {
		return err
	}

	snapshot := attachment.Snapshot()

	tx, err := r.writer.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	_, err = tx.ExecContext(ctx, `
		INSERT INTO attachment_metadata (
			id,
			note_id,
			file_name,
			relative_path,
			mime_type,
			size_bytes,
			sha256,
			encryption_version,
			lifecycle_state,
			created_at_ms,
			revision
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`,
		snapshot.ID.Bytes(),
		snapshot.NoteID.Bytes(),
		snapshot.FileName,
		snapshot.RelativePath,
		snapshot.MIMEType,
		snapshot.SizeBytes,
		snapshot.SHA256,
		snapshot.EncryptionVersion,
		string(snapshot.LifecycleState),
		snapshot.CreatedAt.UnixMilli(),
		snapshot.Revision,
	)
	if err != nil {
		return fmt.Errorf(
			"insert attachment metadata: %w",
			err,
		)
	}

	if snapshot.LifecycleState == domain.AttachmentStateActive {
		_, err := jobstore.EnqueueDocumentTx(
			ctx,
			tx,
			snapshot.ID,
			snapshot.Revision,
			documenttext.EngineVersion,
			snapshot.CreatedAt,
		)
		if err != nil {
			return fmt.Errorf(
				"enqueue document indexing: %w",
				err,
			)
		}
	}

	return tx.Commit()
}

func (r *Repository) FindAttachment(
	ctx context.Context,
	attachmentID id.UUID,
) (*domain.Attachment, error) {
	if err := validateContext(ctx); err != nil {
		return nil, err
	}
	if attachmentID.IsZero() {
		return nil, domain.ErrInvalidAttachmentID
	}

	attachment, err := scanAttachment(r.reader.QueryRowContext(ctx,
		`SELECT `+attachmentColumns+` FROM attachment_metadata WHERE id = ?;`,
		attachmentID.Bytes(),
	))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ports.ErrAttachmentNotFound
	}
	if err != nil {
		return nil, fmt.Errorf(
			"read attachment metadata %s: %w",
			attachmentID.String(),
			err,
		)
	}

	return attachment, nil
}

func (r *Repository) ListAttachmentsByNote(
	ctx context.Context,
	noteID id.UUID,
) ([]*domain.Attachment, error) {
	if err := validateContext(ctx); err != nil {
		return nil, err
	}
	if noteID.IsZero() {
		return nil, domain.ErrInvalidNoteID
	}

	rows, err := r.reader.QueryContext(ctx,
		`SELECT `+attachmentColumns+`
         FROM attachment_metadata
         WHERE note_id = ?
         ORDER BY created_at_ms, id;`,
		noteID.Bytes(),
	)
	if err != nil {
		return nil, fmt.Errorf("query Note attachments: %w", err)
	}
	defer rows.Close()

	result := make([]*domain.Attachment, 0)

	for rows.Next() {
		attachment, err := scanAttachment(rows)
		if err != nil {
			return nil, fmt.Errorf("scan attachment metadata: %w", err)
		}
		result = append(result, attachment)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate Note attachments: %w", err)
	}

	return result, nil
}

func (r *Repository) resolveRowsAffected(
	ctx context.Context,
	result sql.Result,
	entityID id.UUID,
	table string,
	notFound error,
) error {
	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("inspect knowledge update result: %w", err)
	}
	if affected != 0 {
		return nil
	}

	var exists int
	err = r.reader.QueryRowContext(
		ctx,
		`SELECT 1 FROM `+table+` WHERE id = ?;`,
		entityID.Bytes(),
	).Scan(&exists)

	if errors.Is(err, sql.ErrNoRows) {
		return notFound
	}
	if err != nil {
		return fmt.Errorf("resolve knowledge revision conflict: %w", err)
	}

	return ports.ErrRevisionConflict
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanNote(row rowScanner) (*domain.Note, error) {
	var (
		rawID      []byte
		ownerType  string
		rawProject []byte
		rawTask    []byte
		title      string
		body       string
		createdAt  int64
		updatedAt  int64
		revision   int64
		archivedAt sql.NullInt64
	)

	if err := row.Scan(
		&rawID,
		&ownerType,
		&rawProject,
		&rawTask,
		&title,
		&body,
		&createdAt,
		&updatedAt,
		&revision,
		&archivedAt,
	); err != nil {
		return nil, err
	}

	noteID, err := uuidFromBytes(rawID)
	if err != nil {
		return nil, fmt.Errorf("decode Note ID: %w", err)
	}

	projectID, err := nullableUUIDFromBytes(rawProject)
	if err != nil {
		return nil, fmt.Errorf("decode Note Project ID: %w", err)
	}

	taskID, err := nullableUUIDFromBytes(rawTask)
	if err != nil {
		return nil, fmt.Errorf("decode Note Task ID: %w", err)
	}

	return domain.ReconstituteNote(domain.NoteSnapshot{
		ID:         noteID,
		OwnerType:  domain.NoteOwnerType(ownerType),
		ProjectID:  projectID,
		TaskID:     taskID,
		Title:      title,
		Body:       body,
		CreatedAt:  time.UnixMilli(createdAt).UTC(),
		UpdatedAt:  time.UnixMilli(updatedAt).UTC(),
		Revision:   revision,
		ArchivedAt: nullableTime(archivedAt),
	})
}

func scanProjectDecision(row rowScanner) (*domain.ProjectDecision, error) {
	var (
		rawID        []byte
		rawProject   []byte
		title        string
		contextText  string
		decision     string
		rationale    string
		consequences string
		createdAt    int64
		updatedAt    int64
		revision     int64
		archivedAt   sql.NullInt64
	)

	if err := row.Scan(
		&rawID,
		&rawProject,
		&title,
		&contextText,
		&decision,
		&rationale,
		&consequences,
		&createdAt,
		&updatedAt,
		&revision,
		&archivedAt,
	); err != nil {
		return nil, err
	}

	decisionID, err := uuidFromBytes(rawID)
	if err != nil {
		return nil, fmt.Errorf("decode Project decision ID: %w", err)
	}

	projectID, err := uuidFromBytes(rawProject)
	if err != nil {
		return nil, fmt.Errorf("decode Project decision Project ID: %w", err)
	}

	return domain.ReconstituteProjectDecision(domain.ProjectDecisionSnapshot{
		ID:           decisionID,
		ProjectID:    projectID,
		Title:        title,
		Context:      contextText,
		Decision:     decision,
		Rationale:    rationale,
		Consequences: consequences,
		CreatedAt:    time.UnixMilli(createdAt).UTC(),
		UpdatedAt:    time.UnixMilli(updatedAt).UTC(),
		Revision:     revision,
		ArchivedAt:   nullableTime(archivedAt),
	})
}

func scanAttachment(row rowScanner) (*domain.Attachment, error) {
	var (
		rawID             []byte
		rawNoteID         []byte
		fileName          string
		relativePath      string
		mimeType          string
		sizeBytes         int64
		checksum          string
		encryptionVersion int
		lifecycleState    string
		createdAt         int64
		revision          int64
	)

	if err := row.Scan(
		&rawID,
		&rawNoteID,
		&fileName,
		&relativePath,
		&mimeType,
		&sizeBytes,
		&checksum,
		&encryptionVersion,
		&lifecycleState,
		&createdAt,
		&revision,
	); err != nil {
		return nil, err
	}

	attachmentID, err := uuidFromBytes(rawID)
	if err != nil {
		return nil, fmt.Errorf("decode attachment ID: %w", err)
	}

	noteID, err := uuidFromBytes(rawNoteID)
	if err != nil {
		return nil, fmt.Errorf("decode attachment Note ID: %w", err)
	}

	return domain.ReconstituteAttachment(domain.AttachmentSnapshot{
		ID:                attachmentID,
		NoteID:            noteID,
		FileName:          fileName,
		RelativePath:      relativePath,
		MIMEType:          mimeType,
		SizeBytes:         sizeBytes,
		SHA256:            checksum,
		EncryptionVersion: encryptionVersion,
		LifecycleState:    domain.AttachmentLifecycleState(lifecycleState),
		CreatedAt:         time.UnixMilli(createdAt).UTC(),
		Revision:          revision,
	})
}

func validateContext(ctx context.Context) error {
	if ctx == nil {
		return errors.New("knowledge repository context cannot be nil")
	}
	return ctx.Err()
}

func validateContextAndNote(ctx context.Context, note *domain.Note) error {
	if err := validateContext(ctx); err != nil {
		return err
	}
	if note == nil {
		return errors.New("Note cannot be nil")
	}
	return nil
}

func validateContextAndDecision(ctx context.Context, decision *domain.ProjectDecision) error {
	if err := validateContext(ctx); err != nil {
		return err
	}
	if decision == nil {
		return errors.New("Project decision cannot be nil")
	}
	return nil
}

func validateContextAndAttachment(ctx context.Context, attachment *domain.Attachment) error {
	if err := validateContext(ctx); err != nil {
		return err
	}
	if attachment == nil {
		return errors.New("attachment cannot be nil")
	}
	return nil
}

func uuidFromBytes(raw []byte) (id.UUID, error) {
	if len(raw) != 16 {
		return id.UUID{}, fmt.Errorf(
			"UUID binary value must contain 16 bytes, got %d",
			len(raw),
		)
	}

	var value id.UUID
	copy(value[:], raw)
	return value, nil
}

func nullableUUIDFromBytes(raw []byte) (*id.UUID, error) {
	if len(raw) == 0 {
		return nil, nil
	}

	value, err := uuidFromBytes(raw)
	if err != nil {
		return nil, err
	}

	return &value, nil
}

func uuidBytes(value *id.UUID) any {
	if value == nil {
		return nil
	}
	return value.Bytes()
}

func timeMillis(value *time.Time) any {
	if value == nil {
		return nil
	}
	return value.UTC().UnixMilli()
}

func nullableTime(value sql.NullInt64) *time.Time {
	if !value.Valid {
		return nil
	}

	timestamp := time.UnixMilli(value.Int64).UTC()
	return &timestamp
}
