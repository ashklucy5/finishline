package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	goalsdomain "github.com/ashklucy5/finishline/backend/internal/features/goals/domain"
	goalssqlite "github.com/ashklucy5/finishline/backend/internal/features/goals/infrastructure/sqlite"
	"github.com/ashklucy5/finishline/backend/internal/features/projects/domain"
	"github.com/ashklucy5/finishline/backend/internal/features/projects/ports"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type goalProjectRepositoryFixture struct {
	projects     *Repository
	associations *GoalProjectLinkRepository
	db           *sql.DB
	goalID       id.UUID
	projectID    id.UUID
	now          time.Time
}

func newGoalProjectRepositoryFixture(t *testing.T) goalProjectRepositoryFixture {
	t.Helper()

	projects := newContractRepository(t)
	db := projects.db
	now := time.Date(2026, time.December, 2, 12, 0, 0, 0, time.UTC)

	goalID := insertGoalProjectTestGoal(t, db, "Goal Project Association Test", now)

	project := newContractProject(
		t,
		"Goal Project Association Test Project",
		now.Add(time.Minute),
		domain.PriorityP2,
	)
	if err := projects.Create(context.Background(), project); err != nil {
		t.Fatalf("insert test project: %v", err)
	}

	associations, err := NewGoalProjectLinkRepository(db)
	if err != nil {
		t.Fatalf("construct goal-project repository: %v", err)
	}

	return goalProjectRepositoryFixture{
		projects:     projects,
		associations: associations,
		db:           db,
		goalID:       goalID,
		projectID:    project.ID(),
		now:          now,
	}
}

func insertGoalProjectTestGoal(
	t *testing.T,
	db *sql.DB,
	title string,
	now time.Time,
) id.UUID {
	t.Helper()

	areaID, err := id.NewUUIDv7At(now.Add(-time.Hour))
	if err != nil {
		t.Fatalf("generate life area ID: %v", err)
	}

	const insertArea = `
		INSERT INTO life_areas (
			id, name, description, color, sort_order,
			archived_at_ms, created_at_ms, updated_at_ms, revision
		)
		VALUES (?, ?, '', '', 0, NULL, ?, ?, 1);
	`

	if _, err := db.ExecContext(
		context.Background(),
		insertArea,
		areaID.Bytes(),
		"Goal Project Test Area "+title,
		now.Add(-time.Hour).UnixMilli(),
		now.Add(-time.Hour).UnixMilli(),
	); err != nil {
		t.Fatalf("insert test life area: %v", err)
	}

	goalID, err := id.NewUUIDv7At(now)
	if err != nil {
		t.Fatalf("generate goal ID: %v", err)
	}

	goal, err := goalsdomain.NewGoal(
		goalID,
		goalsdomain.CreateParams{
			AreaID:   areaID,
			Title:    title,
			Priority: goalsdomain.PriorityP2,
		},
		now,
	)
	if err != nil {
		t.Fatalf("construct test goal: %v", err)
	}

	goalRepository, err := goalssqlite.NewRepository(db)
	if err != nil {
		t.Fatalf("construct goals repository: %v", err)
	}
	if err := goalRepository.Create(context.Background(), goal); err != nil {
		t.Fatalf("insert test goal: %v", err)
	}

	return goalID
}

func insertGoalProjectTestProject(
	t *testing.T,
	repository *Repository,
	title string,
	now time.Time,
) id.UUID {
	t.Helper()

	project := newContractProject(
		t,
		title,
		now,
		domain.PriorityP2,
	)
	if err := repository.Create(context.Background(), project); err != nil {
		t.Fatalf("insert test project %q: %v", title, err)
	}

	return project.ID()
}

func newTestGoalProjectLink(
	t *testing.T,
	goalID id.UUID,
	projectID id.UUID,
	weight float64,
) *domain.GoalProjectLink {
	t.Helper()

	link, err := domain.NewGoalProjectLink(goalID, projectID, weight)
	if err != nil {
		t.Fatalf("construct goal-project link: %v", err)
	}
	return link
}

var _ ports.GoalProjectRepository = (*GoalProjectLinkRepository)(nil)

func TestNewGoalProjectLinkRepositoryRequiresDatabase(t *testing.T) {
	repository, err := NewGoalProjectLinkRepository(nil)
	if err == nil {
		t.Fatal("expected error for nil database")
	}
	if repository != nil {
		t.Fatal("expected nil repository")
	}
}

func TestGoalProjectRepositoryCreateAndFindRoundTrip(t *testing.T) {
	fixture := newGoalProjectRepositoryFixture(t)
	ctx := context.Background()
	want := newTestGoalProjectLink(t, fixture.goalID, fixture.projectID, 1.75)

	if err := fixture.associations.Create(ctx, want); err != nil {
		t.Fatalf("create association: %v", err)
	}

	got, err := fixture.associations.Find(ctx, fixture.goalID, fixture.projectID)
	if err != nil {
		t.Fatalf("find association: %v", err)
	}
	if got.GoalID() != want.GoalID() {
		t.Fatal("goal ID was not preserved")
	}
	if got.ProjectID() != want.ProjectID() {
		t.Fatal("project ID was not preserved")
	}
	if got.ContributionWeight() != 1.75 {
		t.Fatalf("weight = %v, want 1.75", got.ContributionWeight())
	}
}

func TestGoalProjectRepositoryAcceptsZeroWeight(t *testing.T) {
	fixture := newGoalProjectRepositoryFixture(t)
	link := newTestGoalProjectLink(t, fixture.goalID, fixture.projectID, 0)

	if err := fixture.associations.Create(context.Background(), link); err != nil {
		t.Fatalf("create zero-weight association: %v", err)
	}

	got, err := fixture.associations.Find(
		context.Background(),
		fixture.goalID,
		fixture.projectID,
	)
	if err != nil {
		t.Fatal(err)
	}
	if got.ContributionWeight() != 0 {
		t.Fatalf("weight = %v, want 0", got.ContributionWeight())
	}
}

func TestGoalProjectRepositoryRejectsDuplicateAssociation(t *testing.T) {
	fixture := newGoalProjectRepositoryFixture(t)
	link := newTestGoalProjectLink(t, fixture.goalID, fixture.projectID, 1)

	if err := fixture.associations.Create(context.Background(), link); err != nil {
		t.Fatalf("first create: %v", err)
	}
	if err := fixture.associations.Create(context.Background(), link); !errors.Is(
		err,
		ports.ErrGoalProjectLinkAlreadyExists,
	) {
		t.Fatalf("got %v, want ErrGoalProjectLinkAlreadyExists", err)
	}
}

func TestGoalProjectRepositoryEnforcesForeignKeys(t *testing.T) {
	fixture := newGoalProjectRepositoryFixture(t)
	ctx := context.Background()

	missingGoalID, err := id.NewUUIDv7At(fixture.now.Add(2 * time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	missingGoalLink := newTestGoalProjectLink(t, missingGoalID, fixture.projectID, 1)
	if err := fixture.associations.Create(ctx, missingGoalLink); err == nil {
		t.Fatal("expected goal foreign-key violation")
	}

	missingProjectID, err := id.NewUUIDv7At(fixture.now.Add(3 * time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	missingProjectLink := newTestGoalProjectLink(t, fixture.goalID, missingProjectID, 1)
	if err := fixture.associations.Create(ctx, missingProjectLink); err == nil {
		t.Fatal("expected project foreign-key violation")
	}
}

func TestGoalProjectRepositoryFindReturnsNotFound(t *testing.T) {
	fixture := newGoalProjectRepositoryFixture(t)
	_, err := fixture.associations.Find(
		context.Background(),
		fixture.goalID,
		fixture.projectID,
	)
	if !errors.Is(err, ports.ErrGoalProjectLinkNotFound) {
		t.Fatalf("got %v, want ErrGoalProjectLinkNotFound", err)
	}
}

func TestGoalProjectRepositoryDelete(t *testing.T) {
	fixture := newGoalProjectRepositoryFixture(t)
	ctx := context.Background()
	link := newTestGoalProjectLink(t, fixture.goalID, fixture.projectID, 1)

	if err := fixture.associations.Create(ctx, link); err != nil {
		t.Fatal(err)
	}
	if err := fixture.associations.Delete(ctx, fixture.goalID, fixture.projectID); err != nil {
		t.Fatalf("delete association: %v", err)
	}
	if _, err := fixture.associations.Find(ctx, fixture.goalID, fixture.projectID); !errors.Is(
		err,
		ports.ErrGoalProjectLinkNotFound,
	) {
		t.Fatalf("got %v after delete, want not found", err)
	}
	if err := fixture.associations.Delete(ctx, fixture.goalID, fixture.projectID); !errors.Is(
		err,
		ports.ErrGoalProjectLinkNotFound,
	) {
		t.Fatalf("got %v for repeated delete, want not found", err)
	}
}

func TestGoalProjectRepositoryUpdateWeightUsesCompareAndSet(t *testing.T) {
	fixture := newGoalProjectRepositoryFixture(t)
	ctx := context.Background()
	link := newTestGoalProjectLink(t, fixture.goalID, fixture.projectID, 1)

	if err := fixture.associations.Create(ctx, link); err != nil {
		t.Fatal(err)
	}
	if err := fixture.associations.UpdateContributionWeight(
		ctx,
		fixture.goalID,
		fixture.projectID,
		1,
		2.5,
	); err != nil {
		t.Fatalf("update contribution weight: %v", err)
	}

	got, err := fixture.associations.Find(ctx, fixture.goalID, fixture.projectID)
	if err != nil {
		t.Fatal(err)
	}
	if got.ContributionWeight() != 2.5 {
		t.Fatalf("weight = %v, want 2.5", got.ContributionWeight())
	}

	if err := fixture.associations.UpdateContributionWeight(
		ctx,
		fixture.goalID,
		fixture.projectID,
		1,
		3,
	); !errors.Is(err, ports.ErrGoalProjectWeightConflict) {
		t.Fatalf("got %v, want ErrGoalProjectWeightConflict", err)
	}

	if err := fixture.associations.UpdateContributionWeight(
		ctx,
		fixture.goalID,
		fixture.projectID,
		2.5,
		2.5,
	); err != nil {
		t.Fatalf("idempotent same-weight update: %v", err)
	}
}

func TestGoalProjectRepositoryUpdateMissingAssociation(t *testing.T) {
	fixture := newGoalProjectRepositoryFixture(t)
	err := fixture.associations.UpdateContributionWeight(
		context.Background(),
		fixture.goalID,
		fixture.projectID,
		1,
		2,
	)
	if !errors.Is(err, ports.ErrGoalProjectLinkNotFound) {
		t.Fatalf("got %v, want ErrGoalProjectLinkNotFound", err)
	}
}

func TestGoalProjectRepositoryListsBothDirectionsWithPagination(t *testing.T) {
	fixture := newGoalProjectRepositoryFixture(t)
	ctx := context.Background()

	secondProjectID := insertGoalProjectTestProject(
		t,
		fixture.projects,
		"Second association project",
		fixture.now.Add(2*time.Minute),
	)
	secondGoalID := insertGoalProjectTestGoal(
		t,
		fixture.db,
		"Second association goal",
		fixture.now.Add(3*time.Minute),
	)

	links := []*domain.GoalProjectLink{
		newTestGoalProjectLink(t, fixture.goalID, fixture.projectID, 1),
		newTestGoalProjectLink(t, fixture.goalID, secondProjectID, 2),
		newTestGoalProjectLink(t, secondGoalID, fixture.projectID, 3),
	}
	for _, link := range links {
		if err := fixture.associations.Create(ctx, link); err != nil {
			t.Fatalf("create association: %v", err)
		}
	}

	byGoal, err := fixture.associations.ListByGoalID(
		ctx,
		fixture.goalID,
		ports.AssociationListOptions{Limit: 10},
	)
	if err != nil {
		t.Fatalf("list by goal: %v", err)
	}
	if len(byGoal) != 2 {
		t.Fatalf("goal association count = %d, want 2", len(byGoal))
	}
	if byGoal[0].ProjectID().String() >= byGoal[1].ProjectID().String() {
		t.Fatal("goal associations are not ordered by project ID")
	}

	byProject, err := fixture.associations.ListByProjectID(
		ctx,
		fixture.projectID,
		ports.AssociationListOptions{Limit: 10},
	)
	if err != nil {
		t.Fatalf("list by project: %v", err)
	}
	if len(byProject) != 2 {
		t.Fatalf("project association count = %d, want 2", len(byProject))
	}
	if byProject[0].GoalID().String() >= byProject[1].GoalID().String() {
		t.Fatal("project associations are not ordered by goal ID")
	}

	page, err := fixture.associations.ListByGoalID(
		ctx,
		fixture.goalID,
		ports.AssociationListOptions{Limit: 1, Offset: 1},
	)
	if err != nil {
		t.Fatalf("list association page: %v", err)
	}
	if len(page) != 1 || page[0].ProjectID() != secondProjectID {
		t.Fatal("association pagination returned the wrong row")
	}

	empty, err := fixture.associations.ListByGoalID(
		ctx,
		fixture.goalID,
		ports.AssociationListOptions{Limit: 10, Offset: 10},
	)
	if err != nil {
		t.Fatalf("list empty page: %v", err)
	}
	if empty == nil || len(empty) != 0 {
		t.Fatal("empty result must be a non-nil empty slice")
	}
}

func TestGoalProjectRepositoryValidatesInputsAndContext(t *testing.T) {
	fixture := newGoalProjectRepositoryFixture(t)
	ctx := context.Background()

	if err := fixture.associations.Create(ctx, nil); err == nil {
		t.Fatal("expected error for nil association")
	}
	if _, err := fixture.associations.Find(ctx, id.UUID{}, fixture.projectID); !errors.Is(
		err,
		domain.ErrInvalidGoalProjectGoalID,
	) {
		t.Fatalf("got %v, want invalid goal ID", err)
	}
	if _, err := fixture.associations.Find(ctx, fixture.goalID, id.UUID{}); !errors.Is(
		err,
		domain.ErrInvalidProjectID,
	) {
		t.Fatalf("got %v, want invalid project ID", err)
	}
	if _, err := fixture.associations.ListByGoalID(
		ctx,
		fixture.goalID,
		ports.AssociationListOptions{Limit: 0},
	); err == nil {
		t.Fatal("expected invalid limit error")
	}
	if _, err := fixture.associations.ListByProjectID(
		ctx,
		fixture.projectID,
		ports.AssociationListOptions{Limit: 10, Offset: -1},
	); err == nil {
		t.Fatal("expected negative offset error")
	}

	cancelledCtx, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := fixture.associations.ListByGoalID(
		cancelledCtx,
		fixture.goalID,
		ports.AssociationListOptions{Limit: 10},
	); !errors.Is(err, context.Canceled) {
		t.Fatalf("got %v, want context.Canceled", err)
	}
}

func TestGoalProjectRepositoryForeignKeyDeleteRestriction(t *testing.T) {
	fixture := newGoalProjectRepositoryFixture(t)
	ctx := context.Background()
	link := newTestGoalProjectLink(t, fixture.goalID, fixture.projectID, 1)
	if err := fixture.associations.Create(ctx, link); err != nil {
		t.Fatal(err)
	}

	if _, err := fixture.db.ExecContext(
		ctx,
		`DELETE FROM goals WHERE id = ?;`,
		fixture.goalID.Bytes(),
	); err == nil {
		t.Fatal("expected goal-project foreign key to restrict goal deletion")
	}
	if _, err := fixture.db.ExecContext(
		ctx,
		`DELETE FROM projects WHERE id = ?;`,
		fixture.projectID.Bytes(),
	); err == nil {
		t.Fatal("expected goal-project foreign key to restrict project deletion")
	}
}

func TestGoalProjectRepositoryListRejectsCancelledContext(t *testing.T) {
	fixture := newGoalProjectRepositoryFixture(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fixture.associations.ListByProjectID(
		ctx,
		fixture.projectID,
		ports.AssociationListOptions{Limit: 10},
	)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got %v, want context.Canceled", err)
	}
}

func TestGoalProjectRepositoryDuplicateKeyDoesNotChangeExistingWeight(t *testing.T) {
	fixture := newGoalProjectRepositoryFixture(t)
	ctx := context.Background()

	if err := fixture.associations.Create(
		ctx,
		newTestGoalProjectLink(t, fixture.goalID, fixture.projectID, 1.25),
	); err != nil {
		t.Fatal(err)
	}
	if err := fixture.associations.Create(
		ctx,
		newTestGoalProjectLink(t, fixture.goalID, fixture.projectID, 9),
	); !errors.Is(err, ports.ErrGoalProjectLinkAlreadyExists) {
		t.Fatalf("got %v, want duplicate association error", err)
	}

	stored, err := fixture.associations.Find(ctx, fixture.goalID, fixture.projectID)
	if err != nil {
		t.Fatal(err)
	}
	if stored.ContributionWeight() != 1.25 {
		t.Fatalf("duplicate insert changed weight to %v", stored.ContributionWeight())
	}
}

func TestGoalProjectRepositoryListEmptyAndInvalidIDs(t *testing.T) {
	fixture := newGoalProjectRepositoryFixture(t)
	ctx := context.Background()

	if _, err := fixture.associations.ListByGoalID(
		ctx,
		id.UUID{},
		ports.AssociationListOptions{Limit: 10},
	); !errors.Is(err, domain.ErrInvalidGoalProjectGoalID) {
		t.Fatalf("got %v, want invalid goal ID", err)
	}
	if _, err := fixture.associations.ListByProjectID(
		ctx,
		id.UUID{},
		ports.AssociationListOptions{Limit: 10},
	); !errors.Is(err, domain.ErrInvalidProjectID) {
		t.Fatalf("got %v, want invalid project ID", err)
	}

	links, err := fixture.associations.ListByProjectID(
		ctx,
		fixture.projectID,
		ports.AssociationListOptions{Limit: 10},
	)
	if err != nil {
		t.Fatal(err)
	}
	if links == nil || len(links) != 0 {
		t.Fatal("empty association list must be a non-nil empty slice")
	}
}
