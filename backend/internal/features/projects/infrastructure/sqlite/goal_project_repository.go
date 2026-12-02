package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/ashklucy5/finishline/backend/internal/features/projects/domain"
	"github.com/ashklucy5/finishline/backend/internal/features/projects/ports"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

const maxGoalProjectAssociationPageSize = 200

// GoalProjectLinkRepository persists the many-to-many goal_projects relation.
type GoalProjectLinkRepository struct {
	db *sql.DB
}

// NewGoalProjectLinkRepository constructs the association repository.
func NewGoalProjectLinkRepository(db *sql.DB) (*GoalProjectLinkRepository, error) {
	if db == nil {
		return nil, errors.New("goal-project database connection is required")
	}

	return &GoalProjectLinkRepository{db: db}, nil
}

// Create inserts an association using the composite primary key as
// the final duplicate guard.
func (r *GoalProjectLinkRepository) Create(
	ctx context.Context,
	link *domain.GoalProjectLink,
) error {
	if err := validateGoalProjectRepositoryContext(ctx); err != nil {
		return err
	}
	if link == nil {
		return errors.New("goal-project link cannot be nil")
	}

	validated, err := domain.NewGoalProjectLink(
		link.GoalID(),
		link.ProjectID(),
		link.ContributionWeight(),
	)
	if err != nil {
		return fmt.Errorf("validate goal-project link: %w", err)
	}

	const query = `
		INSERT INTO goal_projects (
			goal_id,
			project_id,
			contribution_weight
		)
		VALUES (?, ?, ?)
		ON CONFLICT(goal_id, project_id) DO NOTHING;
	`

	result, err := r.db.ExecContext(
		ctx,
		query,
		validated.GoalID().Bytes(),
		validated.ProjectID().Bytes(),
		validated.ContributionWeight(),
	)
	if err != nil {
		return fmt.Errorf("insert goal-project association: %w", err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("read goal-project insert result: %w", err)
	}
	if affected == 0 {
		return ports.ErrGoalProjectLinkAlreadyExists
	}

	return nil
}

// Find retrieves one association by its composite primary key.
func (r *GoalProjectLinkRepository) Find(
	ctx context.Context,
	goalID id.UUID,
	projectID id.UUID,
) (*domain.GoalProjectLink, error) {
	if err := validateGoalProjectRepositoryContext(ctx); err != nil {
		return nil, err
	}
	if goalID.IsZero() {
		return nil, domain.ErrInvalidGoalProjectGoalID
	}
	if projectID.IsZero() {
		return nil, domain.ErrInvalidProjectID
	}

	const query = `
		SELECT goal_id, project_id, contribution_weight
		FROM goal_projects
		WHERE goal_id = ? AND project_id = ?;
	`

	link, err := scanGoalProjectLink(
		r.db.QueryRowContext(ctx, query, goalID.Bytes(), projectID.Bytes()),
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ports.ErrGoalProjectLinkNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("read goal-project association: %w", err)
	}

	return link, nil
}

// Delete removes one association.
func (r *GoalProjectLinkRepository) Delete(
	ctx context.Context,
	goalID id.UUID,
	projectID id.UUID,
) error {
	if err := validateGoalProjectRepositoryContext(ctx); err != nil {
		return err
	}
	if goalID.IsZero() {
		return domain.ErrInvalidGoalProjectGoalID
	}
	if projectID.IsZero() {
		return domain.ErrInvalidProjectID
	}

	result, err := r.db.ExecContext(
		ctx,
		`DELETE FROM goal_projects WHERE goal_id = ? AND project_id = ?;`,
		goalID.Bytes(),
		projectID.Bytes(),
	)
	if err != nil {
		return fmt.Errorf("delete goal-project association: %w", err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("read goal-project delete result: %w", err)
	}
	if affected == 0 {
		return ports.ErrGoalProjectLinkNotFound
	}

	return nil
}

// UpdateContributionWeight uses compare-and-set because the existing
// goal_projects schema does not contain an association revision column.
func (r *GoalProjectLinkRepository) UpdateContributionWeight(
	ctx context.Context,
	goalID id.UUID,
	projectID id.UUID,
	expectedWeight float64,
	newWeight float64,
) error {
	if err := validateGoalProjectRepositoryContext(ctx); err != nil {
		return err
	}
	if goalID.IsZero() {
		return domain.ErrInvalidGoalProjectGoalID
	}
	if projectID.IsZero() {
		return domain.ErrInvalidProjectID
	}

	if _, err := domain.NewGoalProjectLink(
		goalID, projectID, expectedWeight,
	); err != nil {
		return fmt.Errorf("validate expected contribution weight: %w", err)
	}

	if _, err := domain.NewGoalProjectLink(
		goalID, projectID, newWeight,
	); err != nil {
		return fmt.Errorf("validate new contribution weight: %w", err)
	}

	const query = `
		UPDATE goal_projects
		SET contribution_weight = ?
		WHERE goal_id = ?
		  AND project_id = ?
		  AND contribution_weight = ?;
	`

	result, err := r.db.ExecContext(
		ctx,
		query,
		newWeight,
		goalID.Bytes(),
		projectID.Bytes(),
		expectedWeight,
	)
	if err != nil {
		return fmt.Errorf("update goal-project contribution weight: %w", err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("read goal-project weight update result: %w", err)
	}
	if affected == 0 {
		return r.resolveWeightUpdateConflict(
			ctx,
			goalID,
			projectID,
			expectedWeight,
			newWeight,
		)
	}

	return nil
}

func (r *GoalProjectLinkRepository) resolveWeightUpdateConflict(
	ctx context.Context,
	goalID id.UUID,
	projectID id.UUID,
	expectedWeight float64,
	newWeight float64,
) error {
	var currentWeight float64

	err := r.db.QueryRowContext(
		ctx,
		`SELECT contribution_weight FROM goal_projects WHERE goal_id = ? AND project_id = ?;`,
		goalID.Bytes(),
		projectID.Bytes(),
	).Scan(&currentWeight)

	if errors.Is(err, sql.ErrNoRows) {
		return ports.ErrGoalProjectLinkNotFound
	}
	if err != nil {
		return fmt.Errorf("resolve goal-project weight conflict: %w", err)
	}

	if currentWeight == newWeight && currentWeight == expectedWeight {
		return nil
	}

	return ports.ErrGoalProjectWeightConflict
}

// ListByGoalID returns Projects linked to a Goal in stable project-ID order.
func (r *GoalProjectLinkRepository) ListByGoalID(
	ctx context.Context,
	goalID id.UUID,
	options ports.AssociationListOptions,
) ([]*domain.GoalProjectLink, error) {
	if err := validateGoalProjectRepositoryContext(ctx); err != nil {
		return nil, err
	}
	if goalID.IsZero() {
		return nil, domain.ErrInvalidGoalProjectGoalID
	}
	if err := validateGoalProjectRepositoryPagination(options); err != nil {
		return nil, err
	}

	const query = `
		SELECT goal_id, project_id, contribution_weight
		FROM goal_projects
		WHERE goal_id = ?
		ORDER BY project_id ASC
		LIMIT ? OFFSET ?;
	`

	return r.list(ctx, query, goalID.Bytes(), options)
}

// ListByProjectID returns Goals linked to a Project in stable goal-ID order.
func (r *GoalProjectLinkRepository) ListByProjectID(
	ctx context.Context,
	projectID id.UUID,
	options ports.AssociationListOptions,
) ([]*domain.GoalProjectLink, error) {
	if err := validateGoalProjectRepositoryContext(ctx); err != nil {
		return nil, err
	}
	if projectID.IsZero() {
		return nil, domain.ErrInvalidProjectID
	}
	if err := validateGoalProjectRepositoryPagination(options); err != nil {
		return nil, err
	}

	const query = `
		SELECT goal_id, project_id, contribution_weight
		FROM goal_projects
		WHERE project_id = ?
		ORDER BY goal_id ASC
		LIMIT ? OFFSET ?;
	`

	return r.list(ctx, query, projectID.Bytes(), options)
}

func (r *GoalProjectLinkRepository) list(
	ctx context.Context,
	query string,
	parentID []byte,
	options ports.AssociationListOptions,
) ([]*domain.GoalProjectLink, error) {
	rows, err := r.db.QueryContext(
		ctx,
		query,
		parentID,
		options.Limit,
		options.Offset,
	)
	if err != nil {
		return nil, fmt.Errorf("query goal-project associations: %w", err)
	}
	defer rows.Close()

	links := make([]*domain.GoalProjectLink, 0)

	for rows.Next() {
		link, err := scanGoalProjectLink(rows)
		if err != nil {
			return nil, fmt.Errorf("scan goal-project association: %w", err)
		}
		links = append(links, link)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate goal-project associations: %w", err)
	}

	return links, nil
}

type goalProjectRowScanner interface {
	Scan(dest ...any) error
}

func scanGoalProjectLink(row goalProjectRowScanner) (*domain.GoalProjectLink, error) {
	var (
		rawGoalID    []byte
		rawProjectID []byte
		weight       float64
	)

	if err := row.Scan(&rawGoalID, &rawProjectID, &weight); err != nil {
		return nil, err
	}
	if len(rawGoalID) != 16 {
		return nil, errors.New("invalid goal-project goal UUID binary length")
	}
	if len(rawProjectID) != 16 {
		return nil, errors.New("invalid goal-project project UUID binary length")
	}

	var goalID id.UUID
	copy(goalID[:], rawGoalID)

	var projectID id.UUID
	copy(projectID[:], rawProjectID)

	link, err := domain.NewGoalProjectLink(goalID, projectID, weight)
	if err != nil {
		return nil, fmt.Errorf("reconstitute goal-project association: %w", err)
	}

	return link, nil
}

func validateGoalProjectRepositoryContext(ctx context.Context) error {
	if ctx == nil {
		return errors.New("goal-project context cannot be nil")
	}
	return ctx.Err()
}

func validateGoalProjectRepositoryPagination(
	options ports.AssociationListOptions,
) error {
	if options.Limit < 1 || options.Limit > maxGoalProjectAssociationPageSize {
		return fmt.Errorf(
			"goal-project list limit must be between 1 and %d",
			maxGoalProjectAssociationPageSize,
		)
	}
	if options.Offset < 0 {
		return errors.New("goal-project list offset cannot be negative")
	}
	return nil
}

var _ ports.GoalProjectRepository = (*GoalProjectLinkRepository)(nil)
