package sqlite

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/features/projects/domain"
	"github.com/ashklucy5/finishline/backend/internal/features/projects/ports"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type planningSQLiteFixture struct {
	projects     *Repository
	milestones   *MilestoneRepository
	deliverables *DeliverableRepository
	projectID    id.UUID
	now          time.Time
}

func newPlanningSQLiteFixture(
	t *testing.T,
) *planningSQLiteFixture {
	t.Helper()

	projects := newContractRepository(t)

	now := time.Date(
		2026, time.December, 3,
		12, 0, 0, 123_000_000,
		time.UTC,
	)

	project := newContractProject(
		t,
		"Planning SQLite Test Project",
		now,
		domain.PriorityP2,
	)

	if err := projects.Create(context.Background(), project); err != nil {
		t.Fatalf("create test project: %v", err)
	}

	milestones, err := NewMilestoneRepository(projects.db)
	if err != nil {
		t.Fatalf("construct milestone repository: %v", err)
	}

	deliverables, err := NewDeliverableRepository(projects.db)
	if err != nil {
		t.Fatalf("construct deliverable repository: %v", err)
	}

	return &planningSQLiteFixture{
		projects:     projects,
		milestones:   milestones,
		deliverables: deliverables,
		projectID:    project.ID(),
		now:          now,
	}
}

func (f *planningSQLiteFixture) newMilestone(
	t *testing.T,
	title string,
	sequence int,
	offset time.Duration,
) *domain.Milestone {
	t.Helper()

	milestoneID, err := id.NewUUIDv7At(f.now.Add(offset))
	if err != nil {
		t.Fatal(err)
	}

	milestone, err := domain.NewMilestone(
		milestoneID,
		domain.MilestoneCreateParams{
			ProjectID: f.projectID,
			Title:     title,
			Sequence:  sequence,
		},
		f.now.Add(offset),
	)
	if err != nil {
		t.Fatalf("construct milestone: %v", err)
	}

	if err := f.milestones.Create(context.Background(), milestone); err != nil {
		t.Fatalf("persist milestone: %v", err)
	}

	return milestone
}

func (f *planningSQLiteFixture) newDeliverable(
	t *testing.T,
	title string,
	milestoneID *id.UUID,
	offset time.Duration,
) *domain.Deliverable {
	t.Helper()

	deliverableID, err := id.NewUUIDv7At(f.now.Add(offset))
	if err != nil {
		t.Fatal(err)
	}

	deliverable, err := domain.NewDeliverable(
		deliverableID,
		domain.DeliverableCreateParams{
			ProjectID:          f.projectID,
			MilestoneID:        milestoneID,
			Title:              title,
			AcceptanceCriteria: "Verified acceptance criteria",
		},
		f.now.Add(offset),
	)
	if err != nil {
		t.Fatalf("construct deliverable: %v", err)
	}

	if err := f.deliverables.Create(context.Background(), deliverable); err != nil {
		t.Fatalf("persist deliverable: %v", err)
	}

	return deliverable
}

var (
	_ ports.MilestoneRepository   = (*MilestoneRepository)(nil)
	_ ports.DeliverableRepository = (*DeliverableRepository)(nil)
)

func TestNewPlanningRepositoriesRequireDatabase(t *testing.T) {
	milestones, err := NewMilestoneRepository(nil)
	if err == nil || milestones != nil {
		t.Fatal("expected milestone repository constructor error")
	}

	deliverables, err := NewDeliverableRepository(nil)
	if err == nil || deliverables != nil {
		t.Fatal("expected deliverable repository constructor error")
	}
}

// ------------------------------------------------------------
// MILESTONE REPOSITORY
// ------------------------------------------------------------

func TestMilestoneRepositoryCreateAndFindRoundTrip(t *testing.T) {
	f := newPlanningSQLiteFixture(t)

	target := f.now.Add(72 * time.Hour)

	milestone := f.newMilestone(
		t,
		"Research completed",
		1,
		time.Minute,
	)

	if err := milestone.UpdateDetails(
		domain.MilestoneUpdateParams{
			Title:       milestone.Title(),
			Description: "Research and analysis completed",
			TargetAt:    &target,
			Sequence:    1,
		},
		f.now.Add(2*time.Minute),
	); err != nil {
		t.Fatal(err)
	}

	if err := f.milestones.Save(
		context.Background(),
		milestone,
		1,
	); err != nil {
		t.Fatalf("save milestone: %v", err)
	}

	got, err := f.milestones.FindByID(
		context.Background(),
		milestone.ID(),
	)
	if err != nil {
		t.Fatalf("find milestone: %v", err)
	}

	if got.ID() != milestone.ID() ||
		got.ProjectID() != f.projectID {
		t.Fatal("milestone identifiers were not preserved")
	}

	if got.Title() != "Research completed" {
		t.Fatalf("title = %q", got.Title())
	}

	if got.Description() != "Research and analysis completed" {
		t.Fatalf("description = %q", got.Description())
	}

	if got.TargetAt() == nil ||
		!got.TargetAt().Equal(time.UnixMilli(target.UnixMilli()).UTC()) {
		t.Fatal("milestone target timestamp was not preserved")
	}

	if got.Revision() != 2 {
		t.Fatalf("revision = %d, want 2", got.Revision())
	}
}

func TestMilestoneRepositoryRejectsDuplicateSequence(t *testing.T) {
	f := newPlanningSQLiteFixture(t)

	f.newMilestone(t, "First milestone", 1, time.Minute)

	secondID, err := id.NewUUIDv7At(f.now.Add(2 * time.Minute))
	if err != nil {
		t.Fatal(err)
	}

	second, err := domain.NewMilestone(
		secondID,
		domain.MilestoneCreateParams{
			ProjectID: f.projectID,
			Title:     "Duplicate sequence",
			Sequence:  1,
		},
		f.now.Add(2*time.Minute),
	)
	if err != nil {
		t.Fatal(err)
	}

	err = f.milestones.Create(context.Background(), second)

	if !errors.Is(err, ports.ErrMilestoneSequenceConflict) {
		t.Fatalf(
			"got %v, want ErrMilestoneSequenceConflict",
			err,
		)
	}
}

func TestMilestoneRepositorySequenceConflictOnUpdate(t *testing.T) {
	f := newPlanningSQLiteFixture(t)

	first := f.newMilestone(t, "First", 1, time.Minute)
	second := f.newMilestone(t, "Second", 2, 2*time.Minute)

	err := second.UpdateDetails(
		domain.MilestoneUpdateParams{
			Title:    "Second",
			Sequence: 1,
		},
		f.now.Add(3*time.Minute),
	)
	if err != nil {
		t.Fatal(err)
	}

	err = f.milestones.Save(
		context.Background(),
		second,
		1,
	)
	if !errors.Is(err, ports.ErrMilestoneSequenceConflict) {
		t.Fatalf("got %v, want sequence conflict", err)
	}

	stored, err := f.milestones.FindByID(
		context.Background(),
		first.ID(),
	)
	if err != nil {
		t.Fatal(err)
	}
	if stored.Sequence() != 1 {
		t.Fatal("existing milestone sequence was modified")
	}

	storedSecond, err := f.milestones.FindByID(
		context.Background(),
		second.ID(),
	)
	if err != nil {
		t.Fatal(err)
	}
	if storedSecond.Sequence() != 2 {
		t.Fatal("failed update changed stored sequence")
	}
}

func TestMilestoneRepositoryOptimisticConcurrency(t *testing.T) {
	f := newPlanningSQLiteFixture(t)

	original := f.newMilestone(t, "Initial", 1, time.Minute)

	stale, err := domain.ReconstituteMilestone(original.Snapshot())
	if err != nil {
		t.Fatal(err)
	}

	if err := original.UpdateDetails(
		domain.MilestoneUpdateParams{
			Title:    "Updated",
			Sequence: 1,
		},
		f.now.Add(2*time.Minute),
	); err != nil {
		t.Fatal(err)
	}

	if err := f.milestones.Save(
		context.Background(),
		original,
		1,
	); err != nil {
		t.Fatal(err)
	}

	if err := stale.UpdateDetails(
		domain.MilestoneUpdateParams{
			Title:    "Stale update",
			Sequence: 1,
		},
		f.now.Add(3*time.Minute),
	); err != nil {
		t.Fatal(err)
	}

	err = f.milestones.Save(
		context.Background(),
		stale,
		1,
	)
	if !errors.Is(err, ports.ErrMilestoneRevisionConflict) {
		t.Fatalf("got %v, want revision conflict", err)
	}

	stored, err := f.milestones.FindByID(
		context.Background(),
		original.ID(),
	)
	if err != nil {
		t.Fatal(err)
	}
	if stored.Title() != "Updated" || stored.Revision() != 2 {
		t.Fatal("stale update changed persisted milestone")
	}
}

func TestMilestoneRepositoryNotFound(t *testing.T) {
	f := newPlanningSQLiteFixture(t)

	missingID, err := id.NewUUIDv7()
	if err != nil {
		t.Fatal(err)
	}

	_, err = f.milestones.FindByID(
		context.Background(),
		missingID,
	)
	if !errors.Is(err, ports.ErrMilestoneNotFound) {
		t.Fatalf("got %v, want ErrMilestoneNotFound", err)
	}
}

func TestMilestoneRepositoryListArchiveAndPagination(t *testing.T) {
	f := newPlanningSQLiteFixture(t)

	first := f.newMilestone(t, "First", 1, time.Minute)
	second := f.newMilestone(t, "Second", 2, 2*time.Minute)
	f.newMilestone(t, "Third", 3, 3*time.Minute)

	if err := second.Archive(f.now.Add(4 * time.Minute)); err != nil {
		t.Fatal(err)
	}
	if err := f.milestones.Save(
		context.Background(),
		second,
		1,
	); err != nil {
		t.Fatal(err)
	}

	active, err := f.milestones.ListByProjectID(
		context.Background(),
		f.projectID,
		ports.ProjectChildListOptions{Limit: 10},
	)
	if err != nil {
		t.Fatal(err)
	}
	if len(active) != 2 {
		t.Fatalf("active milestones = %d, want 2", len(active))
	}
	if active[0].ID() != first.ID() {
		t.Fatal("milestone ordering is incorrect")
	}

	all, err := f.milestones.ListByProjectID(
		context.Background(),
		f.projectID,
		ports.ProjectChildListOptions{
			IncludeArchived: true,
			Limit:           10,
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 3 {
		t.Fatalf("all milestones = %d, want 3", len(all))
	}

	page, err := f.milestones.ListByProjectID(
		context.Background(),
		f.projectID,
		ports.ProjectChildListOptions{
			IncludeArchived: true,
			Limit:           1,
			Offset:          1,
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	if len(page) != 1 || page[0].ID() != second.ID() {
		t.Fatal("milestone pagination returned incorrect result")
	}
}

func TestMilestoneRepositoryRejectsInvalidPaginationAndContext(t *testing.T) {
	f := newPlanningSQLiteFixture(t)

	if _, err := f.milestones.ListByProjectID(
		context.Background(),
		f.projectID,
		ports.ProjectChildListOptions{Limit: 0},
	); err == nil {
		t.Fatal("expected invalid limit error")
	}

	if _, err := f.milestones.ListByProjectID(
		context.Background(),
		f.projectID,
		ports.ProjectChildListOptions{Limit: 10, Offset: -1},
	); err == nil {
		t.Fatal("expected invalid offset error")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := f.milestones.ListByProjectID(
		ctx,
		f.projectID,
		ports.ProjectChildListOptions{Limit: 10},
	); !errors.Is(err, context.Canceled) {
		t.Fatalf("got %v, want context.Canceled", err)
	}
}

// ------------------------------------------------------------
// DELIVERABLE REPOSITORY
// ------------------------------------------------------------

func TestDeliverableRepositoryCreateAndFindRoundTrip(t *testing.T) {
	f := newPlanningSQLiteFixture(t)

	milestone := f.newMilestone(t, "Research milestone", 1, time.Minute)
	milestoneID := milestone.ID()

	deliverable := f.newDeliverable(
		t,
		"Final research report",
		&milestoneID,
		2*time.Minute,
	)

	got, err := f.deliverables.FindByID(
		context.Background(),
		deliverable.ID(),
	)
	if err != nil {
		t.Fatalf("find deliverable: %v", err)
	}

	if got.ID() != deliverable.ID() ||
		got.ProjectID() != f.projectID {
		t.Fatal("deliverable identifiers were not preserved")
	}

	if got.MilestoneID() == nil ||
		*got.MilestoneID() != milestoneID {
		t.Fatal("deliverable milestone association was not preserved")
	}

	if got.Title() != "Final research report" {
		t.Fatalf("title = %q", got.Title())
	}

	if got.AcceptanceCriteria() != "Verified acceptance criteria" {
		t.Fatalf("acceptance criteria = %q", got.AcceptanceCriteria())
	}

	if got.Status() != domain.DeliverableStatusPlanned ||
		got.Revision() != 1 {
		t.Fatal("deliverable initial state is incorrect")
	}
}

func TestDeliverableRepositorySupportsNoMilestone(t *testing.T) {
	f := newPlanningSQLiteFixture(t)

	deliverable := f.newDeliverable(
		t,
		"Independent deliverable",
		nil,
		time.Minute,
	)

	got, err := f.deliverables.FindByID(
		context.Background(),
		deliverable.ID(),
	)
	if err != nil {
		t.Fatal(err)
	}
	if got.MilestoneID() != nil {
		t.Fatal("standalone deliverable unexpectedly has a milestone")
	}
}

func TestDeliverableRepositoryRejectsCrossProjectMilestone(t *testing.T) {
	f := newPlanningSQLiteFixture(t)

	otherProject := newContractProject(
		t,
		"Second project",
		f.now.Add(time.Hour),
		domain.PriorityP2,
	)
	if err := f.projects.Create(context.Background(), otherProject); err != nil {
		t.Fatal(err)
	}

	milestoneID, err := id.NewUUIDv7At(f.now.Add(2 * time.Hour))
	if err != nil {
		t.Fatal(err)
	}

	otherMilestone, err := domain.NewMilestone(
		milestoneID,
		domain.MilestoneCreateParams{
			ProjectID: otherProject.ID(),
			Title:     "Other project milestone",
			Sequence:  1,
		},
		f.now.Add(2*time.Hour),
	)
	if err != nil {
		t.Fatal(err)
	}
	if err := f.milestones.Create(context.Background(), otherMilestone); err != nil {
		t.Fatal(err)
	}

	deliverableID, err := id.NewUUIDv7At(f.now.Add(3 * time.Hour))
	if err != nil {
		t.Fatal(err)
	}

	deliverable, err := domain.NewDeliverable(
		deliverableID,
		domain.DeliverableCreateParams{
			ProjectID:   f.projectID,
			MilestoneID: &milestoneID,
			Title:       "Cross-project deliverable",
		},
		f.now.Add(3*time.Hour),
	)
	if err != nil {
		t.Fatal(err)
	}

	err = f.deliverables.Create(context.Background(), deliverable)
	if !errors.Is(err, ports.ErrDeliverableMilestoneProjectMismatch) {
		t.Fatalf(
			"got %v, want ErrDeliverableMilestoneProjectMismatch",
			err,
		)
	}
}

func TestDeliverableRepositoryRejectsMissingMilestone(t *testing.T) {
	f := newPlanningSQLiteFixture(t)

	missingMilestoneID, err := id.NewUUIDv7()
	if err != nil {
		t.Fatal(err)
	}

	deliverableID, err := id.NewUUIDv7()
	if err != nil {
		t.Fatal(err)
	}

	deliverable, err := domain.NewDeliverable(
		deliverableID,
		domain.DeliverableCreateParams{
			ProjectID:   f.projectID,
			MilestoneID: &missingMilestoneID,
			Title:       "Missing milestone test",
		},
		f.now,
	)
	if err != nil {
		t.Fatal(err)
	}

	err = f.deliverables.Create(context.Background(), deliverable)
	if !errors.Is(err, ports.ErrMilestoneNotFound) {
		t.Fatalf("got %v, want ErrMilestoneNotFound", err)
	}
}

func TestDeliverableRepositoryUpdateAndRevisionConflict(t *testing.T) {
	f := newPlanningSQLiteFixture(t)

	firstMilestone := f.newMilestone(t, "First milestone", 1, time.Minute)
	secondMilestone := f.newMilestone(t, "Second milestone", 2, 2*time.Minute)

	firstMilestoneID := firstMilestone.ID()
	deliverable := f.newDeliverable(
		t,
		"Initial deliverable",
		&firstMilestoneID,
		3*time.Minute,
	)

	stale, err := domain.ReconstituteDeliverable(deliverable.Snapshot())
	if err != nil {
		t.Fatal(err)
	}

	secondMilestoneID := secondMilestone.ID()

	if err := deliverable.UpdateDetails(
		domain.DeliverableUpdateParams{
			MilestoneID:        &secondMilestoneID,
			Title:              "Updated deliverable",
			AcceptanceCriteria: "Updated acceptance criteria",
		},
		f.now.Add(4*time.Minute),
	); err != nil {
		t.Fatal(err)
	}

	if err := f.deliverables.Save(
		context.Background(),
		deliverable,
		1,
	); err != nil {
		t.Fatalf("save deliverable: %v", err)
	}

	got, err := f.deliverables.FindByID(
		context.Background(),
		deliverable.ID(),
	)
	if err != nil {
		t.Fatal(err)
	}
	if got.MilestoneID() == nil ||
		*got.MilestoneID() != secondMilestoneID {
		t.Fatal("milestone reassignment was not persisted")
	}
	if got.Revision() != 2 {
		t.Fatalf("revision = %d, want 2", got.Revision())
	}

	if err := stale.UpdateDetails(
		domain.DeliverableUpdateParams{
			Title:              "Stale deliverable",
			AcceptanceCriteria: "Stale criteria",
		},
		f.now.Add(5*time.Minute),
	); err != nil {
		t.Fatal(err)
	}

	err = f.deliverables.Save(
		context.Background(),
		stale,
		1,
	)
	if !errors.Is(err, ports.ErrDeliverableRevisionConflict) {
		t.Fatalf("got %v, want revision conflict", err)
	}

	got, err = f.deliverables.FindByID(
		context.Background(),
		deliverable.ID(),
	)
	if err != nil {
		t.Fatal(err)
	}
	if got.Title() != "Updated deliverable" || got.Revision() != 2 {
		t.Fatal("stale update changed persisted deliverable")
	}
}

func TestDeliverableRepositoryCanRemoveMilestone(t *testing.T) {
	f := newPlanningSQLiteFixture(t)

	milestone := f.newMilestone(t, "Milestone", 1, time.Minute)
	milestoneID := milestone.ID()

	deliverable := f.newDeliverable(
		t,
		"Deliverable",
		&milestoneID,
		2*time.Minute,
	)

	if err := deliverable.UpdateDetails(
		domain.DeliverableUpdateParams{
			Title:              deliverable.Title(),
			AcceptanceCriteria: deliverable.AcceptanceCriteria(),
			MilestoneID:        nil,
		},
		f.now.Add(3*time.Minute),
	); err != nil {
		t.Fatal(err)
	}

	if err := f.deliverables.Save(
		context.Background(),
		deliverable,
		1,
	); err != nil {
		t.Fatal(err)
	}

	got, err := f.deliverables.FindByID(
		context.Background(),
		deliverable.ID(),
	)
	if err != nil {
		t.Fatal(err)
	}
	if got.MilestoneID() != nil {
		t.Fatal("milestone assignment was not removed")
	}
}

func TestDeliverableRepositoryListByProjectAndMilestone(t *testing.T) {
	f := newPlanningSQLiteFixture(t)

	milestone := f.newMilestone(t, "Milestone", 1, time.Minute)
	milestoneID := milestone.ID()

	first := f.newDeliverable(
		t,
		"First deliverable",
		&milestoneID,
		2*time.Minute,
	)
	second := f.newDeliverable(
		t,
		"Second deliverable",
		&milestoneID,
		3*time.Minute,
	)

	projectList, err := f.deliverables.ListByProjectID(
		context.Background(),
		f.projectID,
		ports.ProjectChildListOptions{Limit: 10},
	)
	if err != nil {
		t.Fatal(err)
	}
	if len(projectList) != 2 {
		t.Fatalf("project deliverables = %d, want 2", len(projectList))
	}
	if projectList[0].ID() != first.ID() ||
		projectList[1].ID() != second.ID() {
		t.Fatal("project deliverable ordering is incorrect")
	}

	milestoneList, err := f.deliverables.ListByMilestoneID(
		context.Background(),
		milestoneID,
		ports.ProjectChildListOptions{Limit: 10},
	)
	if err != nil {
		t.Fatal(err)
	}
	if len(milestoneList) != 2 {
		t.Fatalf("milestone deliverables = %d, want 2", len(milestoneList))
	}

	page, err := f.deliverables.ListByProjectID(
		context.Background(),
		f.projectID,
		ports.ProjectChildListOptions{
			Limit:  1,
			Offset: 1,
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	if len(page) != 1 || page[0].ID() != second.ID() {
		t.Fatal("deliverable pagination returned incorrect result")
	}
}

func TestDeliverableRepositoryArchiveFiltering(t *testing.T) {
	f := newPlanningSQLiteFixture(t)

	deliverable := f.newDeliverable(
		t,
		"Archive test",
		nil,
		time.Minute,
	)

	if err := deliverable.Archive(f.now.Add(2 * time.Minute)); err != nil {
		t.Fatal(err)
	}

	if err := f.deliverables.Save(
		context.Background(),
		deliverable,
		1,
	); err != nil {
		t.Fatal(err)
	}

	active, err := f.deliverables.ListByProjectID(
		context.Background(),
		f.projectID,
		ports.ProjectChildListOptions{Limit: 10},
	)
	if err != nil {
		t.Fatal(err)
	}
	if len(active) != 0 {
		t.Fatal("archived deliverable appeared in default listing")
	}

	all, err := f.deliverables.ListByProjectID(
		context.Background(),
		f.projectID,
		ports.ProjectChildListOptions{
			IncludeArchived: true,
			Limit:           10,
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 1 || !all[0].IsArchived() {
		t.Fatal("archived deliverable was not included when requested")
	}
}

func TestDeliverableRepositoryNotFoundAndInvalidPagination(t *testing.T) {
	f := newPlanningSQLiteFixture(t)

	missingID, err := id.NewUUIDv7()
	if err != nil {
		t.Fatal(err)
	}

	_, err = f.deliverables.FindByID(
		context.Background(),
		missingID,
	)
	if !errors.Is(err, ports.ErrDeliverableNotFound) {
		t.Fatalf("got %v, want ErrDeliverableNotFound", err)
	}

	if _, err := f.deliverables.ListByProjectID(
		context.Background(),
		f.projectID,
		ports.ProjectChildListOptions{Limit: 0},
	); err == nil {
		t.Fatal("expected invalid limit error")
	}

	if _, err := f.deliverables.ListByProjectID(
		context.Background(),
		f.projectID,
		ports.ProjectChildListOptions{Limit: 10, Offset: -1},
	); err == nil {
		t.Fatal("expected invalid offset error")
	}
}

func TestDeliverableRepositoryRejectsCancelledContext(t *testing.T) {
	f := newPlanningSQLiteFixture(t)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := f.deliverables.ListByProjectID(
		ctx,
		f.projectID,
		ports.ProjectChildListOptions{Limit: 10},
	)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got %v, want context.Canceled", err)
	}
}
