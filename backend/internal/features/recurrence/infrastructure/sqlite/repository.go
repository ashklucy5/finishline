package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	sqlite3 "github.com/0xCarbon/go-sqlite3"

	"github.com/ashklucy5/finishline/backend/internal/features/recurrence/domain"
	"github.com/ashklucy5/finishline/backend/internal/features/recurrence/ports"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) (*Repository, error) {
	if db == nil {
		return nil, errors.New("recurrence database connection is required")
	}

	return &Repository{db: db}, nil
}

const seriesColumns = `
	id,
	template_task_id,
	frequency,
	interval,
	weekdays_json,
	day_of_month,
	start_date,
	local_time,
	time_zone,
	end_date,
	max_occurrences,
	last_occurrence_key,
	next_occurrence_key,
	next_generation_at_ms,
	generated_count,
	status,
	revision,
	created_at_ms,
	updated_at_ms,
	stopped_at_ms
`

const occurrenceColumns = `
	series_id,
	occurrence_key,
	task_id,
	scheduled_at_ms,
	generated_at_ms,
	sequence
`

type rowScanner interface {
	Scan(dest ...any) error
}

type rowQueryer interface {
	QueryRowContext(
		context.Context,
		string,
		...any,
	) *sql.Row
}

type sqlExecutor interface {
	rowQueryer
	ExecContext(
		context.Context,
		string,
		...any,
	) (sql.Result, error)
}

func (r *Repository) Create(
	ctx context.Context,
	series *domain.RecurrenceSeries,
) error {
	if err := validateRepositoryContext(ctx); err != nil {
		return err
	}
	if series == nil {
		return errors.New("recurrence series cannot be nil")
	}

	snapshot := series.Snapshot()

	if _, err := domain.ReconstituteRecurrenceSeries(snapshot); err != nil {
		return err
	}

	weekdays, err := json.Marshal(snapshot.Rule.Weekdays)
	if err != nil {
		return fmt.Errorf("encode recurrence weekdays: %w", err)
	}

	_, err = r.db.ExecContext(
		ctx,
		`INSERT INTO recurrence_series (
			id,
			template_task_id,
			frequency,
			interval,
			weekdays_json,
			day_of_month,
			start_date,
			local_time,
			time_zone,
			end_date,
			max_occurrences,
			last_occurrence_key,
			next_occurrence_key,
			next_generation_at_ms,
			generated_count,
			status,
			revision,
			created_at_ms,
			updated_at_ms,
			stopped_at_ms
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?);`,
		snapshot.ID.Bytes(),
		snapshot.TemplateTaskID.Bytes(),
		string(snapshot.Rule.Frequency),
		snapshot.Rule.Interval,
		string(weekdays),
		snapshot.Rule.DayOfMonth,
		snapshot.Schedule.StartDate,
		snapshot.Schedule.LocalTime,
		snapshot.Schedule.TimeZone,
		nullableString(snapshot.Schedule.EndDate),
		nullableInt(snapshot.Schedule.MaxOccurrences),
		nullableKey(snapshot.LastOccurrenceKey),
		nullableKey(snapshot.NextOccurrenceKey),
		nullableTimeMillis(snapshot.NextGenerationAt),
		snapshot.GeneratedCount,
		string(snapshot.Status),
		snapshot.Revision,
		snapshot.CreatedAt.UTC().UnixMilli(),
		snapshot.UpdatedAt.UTC().UnixMilli(),
		nullableTimeMillis(snapshot.StoppedAt),
	)
	if err != nil {
		if isUniqueConstraint(err) {
			return ports.ErrSeriesAlreadyExists
		}

		return fmt.Errorf(
			"insert recurrence series %s: %w",
			snapshot.ID.String(),
			err,
		)
	}

	return nil
}

func (r *Repository) FindByID(
	ctx context.Context,
	seriesID id.UUID,
) (*domain.RecurrenceSeries, error) {
	if err := validateRepositoryContext(ctx); err != nil {
		return nil, err
	}
	if seriesID.IsZero() {
		return nil, domain.ErrInvalidSeriesID
	}

	series, err := scanSeries(
		r.db.QueryRowContext(
			ctx,
			`SELECT `+seriesColumns+`
			 FROM recurrence_series
			 WHERE id = ?;`,
			seriesID.Bytes(),
		),
	)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, ports.ErrSeriesNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("read recurrence series: %w", err)
	}

	return series, nil
}

func (r *Repository) List(
	ctx context.Context,
) ([]*domain.RecurrenceSeries, error) {
	if err := validateRepositoryContext(ctx); err != nil {
		return nil, err
	}

	rows, err := r.db.QueryContext(
		ctx,
		`SELECT `+seriesColumns+`
		 FROM recurrence_series
		 ORDER BY created_at_ms, id;`,
	)
	if err != nil {
		return nil, fmt.Errorf("query recurrence series: %w", err)
	}
	defer rows.Close()

	result := make([]*domain.RecurrenceSeries, 0)

	for rows.Next() {
		series, err := scanSeries(rows)
		if err != nil {
			return nil, fmt.Errorf("scan recurrence series: %w", err)
		}
		result = append(result, series)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate recurrence series: %w", err)
	}

	return result, nil
}

func (r *Repository) Save(
	ctx context.Context,
	series *domain.RecurrenceSeries,
	expectedRevision int64,
) error {
	if err := validateRepositoryContext(ctx); err != nil {
		return err
	}
	if series == nil {
		return errors.New("recurrence series cannot be nil")
	}
	if expectedRevision < 1 {
		return domain.ErrInvalidSeriesRevision
	}

	snapshot := series.Snapshot()

	if _, err := domain.ReconstituteRecurrenceSeries(snapshot); err != nil {
		return err
	}

	if snapshot.Revision == expectedRevision {
		return nil
	}
	if snapshot.Revision != expectedRevision+1 {
		return domain.ErrInvalidSeriesRevision
	}

	return updateSeries(
		ctx,
		r.db,
		snapshot,
		expectedRevision,
	)
}

// RecordOccurrence atomically inserts an occurrence and advances
// the corresponding recurrence cursor.
//
// Repeating an already committed occurrence with the same Task ID
// is idempotent. Reusing its key for another Task is rejected.
func (r *Repository) RecordOccurrence(
	ctx context.Context,
	series *domain.RecurrenceSeries,
	occurrence *domain.Occurrence,
	expectedRevision int64,
) (*domain.Occurrence, bool, error) {
	if err := validateRepositoryContext(ctx); err != nil {
		return nil, false, err
	}
	if series == nil || occurrence == nil {
		return nil, false, errors.New(
			"recurrence series and occurrence are required",
		)
	}
	if expectedRevision < 1 {
		return nil, false, domain.ErrInvalidSeriesRevision
	}

	snapshot := series.Snapshot()

	if err := validateOccurrenceForSeries(snapshot, occurrence, expectedRevision); err != nil {
		return nil, false, err
	}

	// Fast idempotency check.
	existing, err := findOccurrence(
		ctx,
		r.db,
		occurrence.SeriesID,
		occurrence.Key,
	)
	if err == nil {
		if !sameOccurrence(existing, occurrence) {
			return nil, false, ports.ErrOccurrenceAlreadyExists
		}
		return existing, false, nil
	}
	if !errors.Is(err, ports.ErrOccurrenceNotFound) {
		return nil, false, err
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, false, fmt.Errorf(
			"begin occurrence transaction: %w",
			err,
		)
	}
	defer tx.Rollback()

	// Recheck inside the transaction.
	existing, err = findOccurrence(
		ctx,
		tx,
		occurrence.SeriesID,
		occurrence.Key,
	)
	if err == nil {
		if !sameOccurrence(existing, occurrence) {
			return nil, false, ports.ErrOccurrenceAlreadyExists
		}
		return existing, false, nil
	}
	if !errors.Is(err, ports.ErrOccurrenceNotFound) {
		return nil, false, err
	}

	if err := updateSeries(
		ctx,
		tx,
		snapshot,
		expectedRevision,
	); err != nil {
		return nil, false, err
	}

	if err := insertOccurrence(ctx, tx, occurrence); err != nil {
		if isUniqueConstraint(err) {
			return nil, false, ports.ErrOccurrenceAlreadyExists
		}

		return nil, false, fmt.Errorf(
			"insert recurrence occurrence: %w",
			err,
		)
	}

	if err := tx.Commit(); err != nil {
		return nil, false, fmt.Errorf(
			"commit recurrence occurrence: %w",
			err,
		)
	}

	return occurrence, true, nil
}

func (r *Repository) FindOccurrence(
	ctx context.Context,
	seriesID id.UUID,
	key string,
) (*domain.Occurrence, error) {
	if err := validateRepositoryContext(ctx); err != nil {
		return nil, err
	}
	if seriesID.IsZero() {
		return nil, domain.ErrInvalidSeriesID
	}
	if !validOccurrenceKey(key) {
		return nil, domain.ErrInvalidOccurrenceKey
	}

	return findOccurrence(ctx, r.db, seriesID, key)
}

func (r *Repository) ListOccurrences(
	ctx context.Context,
	seriesID id.UUID,
) ([]*domain.Occurrence, error) {
	if err := validateRepositoryContext(ctx); err != nil {
		return nil, err
	}
	if seriesID.IsZero() {
		return nil, domain.ErrInvalidSeriesID
	}

	rows, err := r.db.QueryContext(
		ctx,
		`SELECT `+occurrenceColumns+`
		 FROM task_occurrences
		 WHERE series_id = ?
		 ORDER BY sequence;`,
		seriesID.Bytes(),
	)
	if err != nil {
		return nil, fmt.Errorf("query recurrence occurrences: %w", err)
	}
	defer rows.Close()

	result := make([]*domain.Occurrence, 0)

	for rows.Next() {
		occurrence, err := scanOccurrence(rows)
		if err != nil {
			return nil, fmt.Errorf("scan recurrence occurrence: %w", err)
		}
		result = append(result, occurrence)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate recurrence occurrences: %w", err)
	}

	return result, nil
}

func updateSeries(
	ctx context.Context,
	executor sqlExecutor,
	snapshot domain.SeriesSnapshot,
	expectedRevision int64,
) error {
	weekdays, err := json.Marshal(snapshot.Rule.Weekdays)
	if err != nil {
		return fmt.Errorf("encode recurrence weekdays: %w", err)
	}

	result, err := executor.ExecContext(
		ctx,
		`UPDATE recurrence_series SET
			template_task_id = ?,
			frequency = ?,
			interval = ?,
			weekdays_json = ?,
			day_of_month = ?,
			start_date = ?,
			local_time = ?,
			time_zone = ?,
			end_date = ?,
			max_occurrences = ?,
			last_occurrence_key = ?,
			next_occurrence_key = ?,
			next_generation_at_ms = ?,
			generated_count = ?,
			status = ?,
			revision = ?,
			updated_at_ms = ?,
			stopped_at_ms = ?
		 WHERE id = ? AND revision = ?;`,
		snapshot.TemplateTaskID.Bytes(),
		string(snapshot.Rule.Frequency),
		snapshot.Rule.Interval,
		string(weekdays),
		snapshot.Rule.DayOfMonth,
		snapshot.Schedule.StartDate,
		snapshot.Schedule.LocalTime,
		snapshot.Schedule.TimeZone,
		nullableString(snapshot.Schedule.EndDate),
		nullableInt(snapshot.Schedule.MaxOccurrences),
		nullableKey(snapshot.LastOccurrenceKey),
		nullableKey(snapshot.NextOccurrenceKey),
		nullableTimeMillis(snapshot.NextGenerationAt),
		snapshot.GeneratedCount,
		string(snapshot.Status),
		snapshot.Revision,
		snapshot.UpdatedAt.UTC().UnixMilli(),
		nullableTimeMillis(snapshot.StoppedAt),
		snapshot.ID.Bytes(),
		expectedRevision,
	)
	if err != nil {
		return fmt.Errorf("update recurrence series: %w", err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("inspect recurrence update: %w", err)
	}
	if affected > 0 {
		return nil
	}

	var exists int

	err = executor.QueryRowContext(
		ctx,
		`SELECT 1 FROM recurrence_series WHERE id = ?;`,
		snapshot.ID.Bytes(),
	).Scan(&exists)

	if errors.Is(err, sql.ErrNoRows) {
		return ports.ErrSeriesNotFound
	}
	if err != nil {
		return fmt.Errorf("resolve recurrence revision conflict: %w", err)
	}

	return ports.ErrSeriesRevisionConflict
}

func insertOccurrence(
	ctx context.Context,
	executor sqlExecutor,
	occurrence *domain.Occurrence,
) error {
	_, err := executor.ExecContext(
		ctx,
		`INSERT INTO task_occurrences (
			series_id,
			occurrence_key,
			task_id,
			scheduled_at_ms,
			generated_at_ms,
			sequence
		) VALUES (?, ?, ?, ?, ?, ?);`,
		occurrence.SeriesID.Bytes(),
		occurrence.Key,
		occurrence.TaskID.Bytes(),
		occurrence.ScheduledAt.UTC().UnixMilli(),
		occurrence.GeneratedAt.UTC().UnixMilli(),
		occurrence.Sequence,
	)

	return err
}

func findOccurrence(
	ctx context.Context,
	queryer rowQueryer,
	seriesID id.UUID,
	key string,
) (*domain.Occurrence, error) {
	occurrence, err := scanOccurrence(
		queryer.QueryRowContext(
			ctx,
			`SELECT `+occurrenceColumns+`
			 FROM task_occurrences
			 WHERE series_id = ? AND occurrence_key = ?;`,
			seriesID.Bytes(),
			key,
		),
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ports.ErrOccurrenceNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("read recurrence occurrence: %w", err)
	}

	return occurrence, nil
}

func scanSeries(row rowScanner) (*domain.RecurrenceSeries, error) {
	var (
		rawID             []byte
		rawTemplateTaskID []byte

		frequency string
		interval  int64
		weekdays  string
		day       int64

		startDate string
		localTime string
		timeZone  string

		endDate        sql.NullString
		maxOccurrences sql.NullInt64
		lastKey        sql.NullString
		nextKey        sql.NullString
		nextGeneration sql.NullInt64

		generatedCount int64
		status         string
		revision       int64
		createdAt      int64
		updatedAt      int64
		stoppedAt      sql.NullInt64
	)

	if err := row.Scan(
		&rawID,
		&rawTemplateTaskID,
		&frequency,
		&interval,
		&weekdays,
		&day,
		&startDate,
		&localTime,
		&timeZone,
		&endDate,
		&maxOccurrences,
		&lastKey,
		&nextKey,
		&nextGeneration,
		&generatedCount,
		&status,
		&revision,
		&createdAt,
		&updatedAt,
		&stoppedAt,
	); err != nil {
		return nil, err
	}

	seriesID, err := recurrenceUUIDFromBytes(rawID)
	if err != nil {
		return nil, err
	}

	templateTaskID, err := recurrenceUUIDFromBytes(rawTemplateTaskID)
	if err != nil {
		return nil, err
	}

	var parsedWeekdays []time.Weekday

	if err := json.Unmarshal([]byte(weekdays), &parsedWeekdays); err != nil {
		return nil, fmt.Errorf("decode recurrence weekdays: %w", err)
	}

	snapshot := domain.SeriesSnapshot{
		ID:             seriesID,
		TemplateTaskID: templateTaskID,
		Rule: domain.RecurrenceRule{
			Frequency:  domain.RecurrenceFrequency(frequency),
			Interval:   int(interval),
			Weekdays:   parsedWeekdays,
			DayOfMonth: int(day),
		},
		Schedule: domain.RecurrenceSchedule{
			StartDate: startDate,
			LocalTime: localTime,
			TimeZone:  timeZone,
			EndDate:   nullStringPointer(endDate),
			MaxOccurrences: nullIntPointer(
				maxOccurrences,
			),
		},
		LastOccurrenceKey: nullStringValue(lastKey),
		NextOccurrenceKey: nullStringValue(nextKey),
		NextGenerationAt:  nullTimePointer(nextGeneration),
		GeneratedCount:    int(generatedCount),
		Status:            domain.RecurrenceSeriesStatus(status),
		Revision:          revision,
		CreatedAt:         time.UnixMilli(createdAt).UTC(),
		UpdatedAt:         time.UnixMilli(updatedAt).UTC(),
		StoppedAt:         nullTimePointer(stoppedAt),
	}

	return domain.ReconstituteRecurrenceSeries(snapshot)
}

func scanOccurrence(row rowScanner) (*domain.Occurrence, error) {
	var (
		rawSeriesID []byte
		rawTaskID   []byte

		key         string
		scheduledAt int64
		generatedAt int64
		sequence    int64
	)

	if err := row.Scan(
		&rawSeriesID,
		&key,
		&rawTaskID,
		&scheduledAt,
		&generatedAt,
		&sequence,
	); err != nil {
		return nil, err
	}

	seriesID, err := recurrenceUUIDFromBytes(rawSeriesID)
	if err != nil {
		return nil, err
	}

	taskID, err := recurrenceUUIDFromBytes(rawTaskID)
	if err != nil {
		return nil, err
	}

	return domain.NewOccurrence(
		seriesID,
		taskID,
		key,
		time.UnixMilli(scheduledAt).UTC(),
		time.UnixMilli(generatedAt).UTC(),
		int(sequence),
	)
}

func validateOccurrenceForSeries(
	snapshot domain.SeriesSnapshot,
	occurrence *domain.Occurrence,
	expectedRevision int64,
) error {
	if _, err := domain.ReconstituteRecurrenceSeries(snapshot); err != nil {
		return err
	}

	if _, err := domain.ReconstituteOccurrence(*occurrence); err != nil {
		return err
	}

	if occurrence.SeriesID != snapshot.ID {
		return domain.ErrInvalidSeriesID
	}

	if snapshot.Revision != expectedRevision+1 {
		return domain.ErrInvalidSeriesRevision
	}

	if snapshot.GeneratedCount != occurrence.Sequence ||
		snapshot.LastOccurrenceKey != occurrence.Key {
		return domain.ErrInvalidOccurrenceKey
	}

	if !snapshot.UpdatedAt.Equal(occurrence.GeneratedAt) {
		return domain.ErrInvalidSeriesTimestamp
	}

	expectedScheduledAt, err := snapshot.Schedule.ValidateOccurrenceKey(
		snapshot.Rule,
		occurrence.Key,
	)
	if err != nil {
		return err
	}

	if !expectedScheduledAt.Equal(occurrence.ScheduledAt) {
		return domain.ErrInvalidOccurrenceKey
	}

	return nil
}

func sameOccurrence(
	a *domain.Occurrence,
	b *domain.Occurrence,
) bool {
	return a != nil &&
		b != nil &&
		a.SeriesID == b.SeriesID &&
		a.TaskID == b.TaskID &&
		a.Key == b.Key &&
		a.ScheduledAt.Equal(b.ScheduledAt) &&
		a.GeneratedAt.Equal(b.GeneratedAt) &&
		a.Sequence == b.Sequence
}

func recurrenceUUIDFromBytes(raw []byte) (id.UUID, error) {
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

func nullableString(value *string) any {
	if value == nil {
		return nil
	}
	return *value
}

func nullableKey(value string) any {
	if strings.TrimSpace(value) == "" {
		return nil
	}
	return value
}

func nullableInt(value *int) any {
	if value == nil {
		return nil
	}
	return *value
}

func nullableTimeMillis(value *time.Time) any {
	if value == nil {
		return nil
	}
	return value.UTC().UnixMilli()
}

func nullStringPointer(value sql.NullString) *string {
	if !value.Valid {
		return nil
	}
	result := value.String
	return &result
}

func nullStringValue(value sql.NullString) string {
	if !value.Valid {
		return ""
	}
	return value.String
}

func nullIntPointer(value sql.NullInt64) *int {
	if !value.Valid {
		return nil
	}
	result := int(value.Int64)
	return &result
}

func nullTimePointer(value sql.NullInt64) *time.Time {
	if !value.Valid {
		return nil
	}
	result := time.UnixMilli(value.Int64).UTC()
	return &result
}

func validOccurrenceKey(value string) bool {
	parsed, err := time.Parse("2006-01-02T15:04", value)
	return err == nil && parsed.Format("2006-01-02T15:04") == value
}

func validateRepositoryContext(ctx context.Context) error {
	if ctx == nil {
		return errors.New("recurrence context cannot be nil")
	}
	return ctx.Err()
}

func isUniqueConstraint(err error) bool {
	var sqliteError sqlite3.Error
	if !errors.As(err, &sqliteError) {
		return false
	}

	return sqliteError.ExtendedCode == sqlite3.ErrConstraintUnique ||
		sqliteError.ExtendedCode == sqlite3.ErrConstraintPrimaryKey
}

var _ ports.Repository = (*Repository)(nil)
