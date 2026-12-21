package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/features/availability/domain"
	"github.com/ashklucy5/finishline/backend/internal/features/availability/ports"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

const maximumAvailabilityRulePageSize = 200

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) (*Repository, error) {
	if db == nil {
		return nil, errors.New(
			"availability rule database connection is required",
		)
	}

	return &Repository{db: db}, nil
}

const availabilityRuleColumns = `
    id,
    weekday,
    start_time,
    end_time,
    timezone,
    effective_from,
    effective_until,
    created_at_ms,
    updated_at_ms,
    revision,
    deleted_at_ms
`

func (r *Repository) Create(
	ctx context.Context,
	rule *domain.AvailabilityRule,
) error {
	if err := validateContext(ctx); err != nil {
		return err
	}
	if rule == nil {
		return errors.New("availability rule cannot be nil")
	}
	if rule.ID().IsZero() {
		return domain.ErrInvalidAvailabilityRuleID
	}
	if err := rule.Validate(); err != nil {
		return fmt.Errorf("validate availability rule: %w", err)
	}

	snapshot := rule.Snapshot()

	if snapshot.CreatedAt.IsZero() ||
		snapshot.UpdatedAt.IsZero() ||
		snapshot.UpdatedAt.Before(snapshot.CreatedAt) ||
		snapshot.Revision != 1 ||
		snapshot.DeletedAt != nil {
		return domain.ErrInvalidAvailabilityTimestamp
	}

	const query = `
        INSERT INTO availability_rules (
            id,
            weekday,
            start_time,
            end_time,
            timezone,
            effective_from,
            effective_until,
            created_at_ms,
            updated_at_ms,
            revision,
            deleted_at_ms
        )
        VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?);
    `

	_, err := r.db.ExecContext(
		ctx,
		query,
		snapshot.ID.Bytes(),
		int(snapshot.Weekday),
		snapshot.StartTime,
		snapshot.EndTime,
		snapshot.TimeZone,
		snapshot.EffectiveFrom,
		nullableString(snapshot.EffectiveUntil),
		snapshot.CreatedAt.UnixMilli(),
		snapshot.UpdatedAt.UnixMilli(),
		snapshot.Revision,
		nullableTimeMillis(snapshot.DeletedAt),
	)
	if err != nil {
		return fmt.Errorf(
			"insert availability rule %s: %w",
			snapshot.ID.String(),
			err,
		)
	}

	return nil
}

func (r *Repository) FindByID(
	ctx context.Context,
	ruleID id.UUID,
) (*domain.AvailabilityRule, error) {
	if err := validateContext(ctx); err != nil {
		return nil, err
	}
	if ruleID.IsZero() {
		return nil, domain.ErrInvalidAvailabilityRuleID
	}

	query := `
        SELECT ` + availabilityRuleColumns + `
        FROM availability_rules
        WHERE id = ?;
    `

	rule, err := scanAvailabilityRule(
		r.db.QueryRowContext(ctx, query, ruleID.Bytes()),
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ports.ErrAvailabilityRuleNotFound
	}
	if err != nil {
		return nil, fmt.Errorf(
			"read availability rule %s: %w",
			ruleID.String(),
			err,
		)
	}

	return rule, nil
}

func (r *Repository) List(
	ctx context.Context,
	options ports.ListOptions,
) ([]*domain.AvailabilityRule, error) {
	if err := validateContext(ctx); err != nil {
		return nil, err
	}
	if options.Limit < 1 ||
		options.Limit > maximumAvailabilityRulePageSize {
		return nil, fmt.Errorf(
			"availability rule list limit must be between 1 and %d",
			maximumAvailabilityRulePageSize,
		)
	}
	if options.Offset < 0 {
		return nil, errors.New(
			"availability rule list offset cannot be negative",
		)
	}
	if options.Weekday != nil &&
		(*options.Weekday < time.Sunday ||
			*options.Weekday > time.Saturday) {
		return nil, domain.ErrInvalidAvailabilityWeekday
	}

	includeArchived := 0
	if options.IncludeArchived {
		includeArchived = 1
	}

	var weekday any
	if options.Weekday != nil {
		weekday = int(*options.Weekday)
	}

	query := `
        SELECT ` + availabilityRuleColumns + `
        FROM availability_rules
        WHERE (? = 1 OR deleted_at_ms IS NULL)
          AND (? IS NULL OR weekday = ?)
        ORDER BY weekday ASC, start_time ASC, id ASC
        LIMIT ? OFFSET ?;
    `

	rows, err := r.db.QueryContext(
		ctx,
		query,
		includeArchived,
		weekday,
		weekday,
		options.Limit,
		options.Offset,
	)
	if err != nil {
		return nil, fmt.Errorf(
			"query availability rules: %w",
			err,
		)
	}
	defer rows.Close()

	rules := make([]*domain.AvailabilityRule, 0)

	for rows.Next() {
		rule, err := scanAvailabilityRule(rows)
		if err != nil {
			return nil, fmt.Errorf(
				"scan availability rule: %w",
				err,
			)
		}

		rules = append(rules, rule)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf(
			"iterate availability rules: %w",
			err,
		)
	}

	return rules, nil
}

// Save persists a changed rule only when the stored revision matches
// expectedRevision.
func (r *Repository) Save(
	ctx context.Context,
	rule *domain.AvailabilityRule,
	expectedRevision int64,
) error {
	if err := validateContext(ctx); err != nil {
		return err
	}
	if rule == nil {
		return errors.New("availability rule cannot be nil")
	}
	if expectedRevision < 1 {
		return errors.New(
			"expected availability rule revision must be positive",
		)
	}
	if err := rule.Validate(); err != nil {
		return fmt.Errorf(
			"validate availability rule before save: %w",
			err,
		)
	}

	snapshot := rule.Snapshot()

	if snapshot.ID.IsZero() {
		return domain.ErrInvalidAvailabilityRuleID
	}
	if snapshot.CreatedAt.IsZero() || snapshot.UpdatedAt.IsZero() {
		return domain.ErrInvalidAvailabilityTimestamp
	}
	if snapshot.Revision <= expectedRevision {
		return errors.New(
			"updated availability rule revision must exceed expected revision",
		)
	}

	const query = `
        UPDATE availability_rules
        SET
            weekday = ?,
            start_time = ?,
            end_time = ?,
            timezone = ?,
            effective_from = ?,
            effective_until = ?,
            updated_at_ms = ?,
            revision = ?,
            deleted_at_ms = ?
        WHERE id = ?
          AND revision = ?;
    `

	result, err := r.db.ExecContext(
		ctx,
		query,
		int(snapshot.Weekday),
		snapshot.StartTime,
		snapshot.EndTime,
		snapshot.TimeZone,
		snapshot.EffectiveFrom,
		nullableString(snapshot.EffectiveUntil),
		snapshot.UpdatedAt.UnixMilli(),
		snapshot.Revision,
		nullableTimeMillis(snapshot.DeletedAt),
		snapshot.ID.Bytes(),
		expectedRevision,
	)
	if err != nil {
		return fmt.Errorf(
			"update availability rule %s: %w",
			snapshot.ID.String(),
			err,
		)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf(
			"read availability rule update result: %w",
			err,
		)
	}
	if affected == 0 {
		return r.resolveSaveConflict(ctx, snapshot.ID)
	}

	return nil
}

func (r *Repository) resolveSaveConflict(
	ctx context.Context,
	ruleID id.UUID,
) error {
	var exists int

	err := r.db.QueryRowContext(
		ctx,
		`SELECT 1 FROM availability_rules WHERE id = ?;`,
		ruleID.Bytes(),
	).Scan(&exists)

	if errors.Is(err, sql.ErrNoRows) {
		return ports.ErrAvailabilityRuleNotFound
	}
	if err != nil {
		return fmt.Errorf(
			"resolve availability rule update conflict: %w",
			err,
		)
	}

	return ports.ErrAvailabilityRuleRevisionConflict
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanAvailabilityRule(
	row rowScanner,
) (*domain.AvailabilityRule, error) {
	var (
		rawID         []byte
		weekday       int
		startTime     string
		endTime       string
		timeZone      string
		effectiveFrom string
		effectiveTo   sql.NullString
		createdAtMS   int64
		updatedAtMS   int64
		revision      int64
		deletedAtMS   sql.NullInt64
	)

	err := row.Scan(
		&rawID,
		&weekday,
		&startTime,
		&endTime,
		&timeZone,
		&effectiveFrom,
		&effectiveTo,
		&createdAtMS,
		&updatedAtMS,
		&revision,
		&deletedAtMS,
	)
	if err != nil {
		return nil, err
	}

	if len(rawID) != 16 {
		return nil, errors.New(
			"invalid availability rule UUID binary length",
		)
	}

	var ruleID id.UUID
	copy(ruleID[:], rawID)

	var effectiveUntil *string
	if effectiveTo.Valid {
		value := effectiveTo.String
		effectiveUntil = &value
	}

	var deletedAt *time.Time
	if deletedAtMS.Valid {
		value := time.UnixMilli(deletedAtMS.Int64).UTC()
		deletedAt = &value
	}

	return domain.ReconstituteAvailabilityRule(domain.Snapshot{
		ID:             ruleID,
		Weekday:        time.Weekday(weekday),
		StartTime:      startTime,
		EndTime:        endTime,
		TimeZone:       timeZone,
		EffectiveFrom:  effectiveFrom,
		EffectiveUntil: effectiveUntil,
		CreatedAt:      time.UnixMilli(createdAtMS).UTC(),
		UpdatedAt:      time.UnixMilli(updatedAtMS).UTC(),
		Revision:       revision,
		DeletedAt:      deletedAt,
	})
}

func nullableString(value *string) any {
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

func validateContext(ctx context.Context) error {
	if ctx == nil {
		return errors.New(
			"availability repository context cannot be nil",
		)
	}
	return ctx.Err()
}

var _ ports.Repository = (*Repository)(nil)
