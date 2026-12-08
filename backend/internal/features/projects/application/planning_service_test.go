package application

import (
	"context"
	"errors"
	"sort"
	"testing"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/features/projects/domain"
	"github.com/ashklucy5/finishline/backend/internal/features/projects/ports"
	sharedclock "github.com/ashklucy5/finishline/backend/internal/shared/clock"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type planningTestClock struct {
	now time.Time
}

func (c planningTestClock) Now() time.Time {
	return c.now
}

type planningProjectRepository struct {
	items map[id.UUID]*domain.Project
}

func newPlanningProjectRepository() *planningProjectRepository {
	return &planningProjectRepository{
		items: make(map[id.UUID]*domain.Project),
	}
}

func (r *planningProjectRepository) Create(
	_ context.Context,
	project *domain.Project,
) error {
	r.items[project.ID()] = project
	return nil
}

func (r *planningProjectRepository) FindByID(
	_ context.Context,
	projectID id.UUID,
) (*domain.Project, error) {
	project, ok := r.items[projectID]
	if !ok {
		return nil, ports.ErrProjectNotFound
	}
	return project, nil
}

func (r *planningProjectRepository) List(
	_ context.Context,
	_ ports.ListOptions,
) ([]*domain.Project, error) {
	return []*domain.Project{}, nil
}

func (r *planningProjectRepository) Save(
	_ context.Context,
	project *domain.Project,
	expectedRevision int64,
) error {
	current, ok := r.items[project.ID()]
	if !ok {
		return ports.ErrProjectNotFound
	}
	if current.Revision() != expectedRevision {
		return ports.ErrRevisionConflict
	}
	r.items[project.ID()] = project
	return nil
}

type planningMilestoneRepository struct {
	items map[id.UUID]domain.MilestoneSnapshot
}

func newPlanningMilestoneRepository() *planningMilestoneRepository {
	return &planningMilestoneRepository{
		items: make(map[id.UUID]domain.MilestoneSnapshot),
	}
}

func (r *planningMilestoneRepository) Create(
	_ context.Context,
	milestone *domain.Milestone,
) error {
	snapshot := milestone.Snapshot()

	for _, current := range r.items {
		if current.ProjectID == snapshot.ProjectID &&
			current.Sequence == snapshot.Sequence {
			return ports.ErrMilestoneSequenceConflict
		}
	}

	r.items[snapshot.ID] = snapshot
	return nil
}

func (r *planningMilestoneRepository) FindByID(
	_ context.Context,
	milestoneID id.UUID,
) (*domain.Milestone, error) {
	snapshot, ok := r.items[milestoneID]
	if !ok {
		return nil, ports.ErrMilestoneNotFound
	}
	return domain.ReconstituteMilestone(snapshot)
}

func (r *planningMilestoneRepository) ListByProjectID(
	_ context.Context,
	projectID id.UUID,
	options ports.ProjectChildListOptions,
) ([]*domain.Milestone, error) {
	result := make([]*domain.Milestone, 0)

	for _, snapshot := range r.items {
		if snapshot.ProjectID != projectID {
			continue
		}
		if snapshot.DeletedAt != nil && !options.IncludeArchived {
			continue
		}

		milestone, err := domain.ReconstituteMilestone(snapshot)
		if err != nil {
			return nil, err
		}
		result = append(result, milestone)
	}

	sort.Slice(result, func(i, j int) bool {
		if result[i].Sequence() != result[j].Sequence() {
			return result[i].Sequence() < result[j].Sequence()
		}
		return result[i].ID().String() < result[j].ID().String()
	})

	if options.Offset >= len(result) {
		return []*domain.Milestone{}, nil
	}

	end := options.Offset + options.Limit
	if end > len(result) {
		end = len(result)
	}

	return result[options.Offset:end], nil
}

func (r *planningMilestoneRepository) Save(
	_ context.Context,
	milestone *domain.Milestone,
	expectedRevision int64,
) error {
	snapshot := milestone.Snapshot()

	current, ok := r.items[snapshot.ID]
	if !ok {
		return ports.ErrMilestoneNotFound
	}
	if current.Revision != expectedRevision {
		return ports.ErrMilestoneRevisionConflict
	}

	for otherID, other := range r.items {
		if otherID == snapshot.ID {
			continue
		}
		if other.ProjectID == snapshot.ProjectID &&
			other.Sequence == snapshot.Sequence {
			return ports.ErrMilestoneSequenceConflict
		}
	}

	r.items[snapshot.ID] = snapshot
	return nil
}

type planningDeliverableRepository struct {
	items map[id.UUID]domain.DeliverableSnapshot
}

func newPlanningDeliverableRepository() *planningDeliverableRepository {
	return &planningDeliverableRepository{
		items: make(map[id.UUID]domain.DeliverableSnapshot),
	}
}

func (r *planningDeliverableRepository) Create(
	_ context.Context,
	deliverable *domain.Deliverable,
) error {
	snapshot := deliverable.Snapshot()
	r.items[snapshot.ID] = snapshot
	return nil
}

func (r *planningDeliverableRepository) FindByID(
	_ context.Context,
	deliverableID id.UUID,
) (*domain.Deliverable, error) {
	snapshot, ok := r.items[deliverableID]
	if !ok {
		return nil, ports.ErrDeliverableNotFound
	}
	return domain.ReconstituteDeliverable(snapshot)
}

func (r *planningDeliverableRepository) ListByProjectID(
	_ context.Context,
	projectID id.UUID,
	options ports.ProjectChildListOptions,
) ([]*domain.Deliverable, error) {
	result := make([]*domain.Deliverable, 0)

	for _, snapshot := range r.items {
		if snapshot.ProjectID != projectID {
			continue
		}
		if snapshot.DeletedAt != nil && !options.IncludeArchived {
			continue
		}

		deliverable, err := domain.ReconstituteDeliverable(snapshot)
		if err != nil {
			return nil, err
		}
		result = append(result, deliverable)
	}

	sort.Slice(result, func(i, j int) bool {
		return result[i].ID().String() < result[j].ID().String()
	})

	return paginatePlanningDeliverables(result, options), nil
}

func (r *planningDeliverableRepository) ListByMilestoneID(
	_ context.Context,
	milestoneID id.UUID,
	options ports.ProjectChildListOptions,
) ([]*domain.Deliverable, error) {
	result := make([]*domain.Deliverable, 0)

	for _, snapshot := range r.items {
		if snapshot.MilestoneID == nil ||
			*snapshot.MilestoneID != milestoneID {
			continue
		}
		if snapshot.DeletedAt != nil && !options.IncludeArchived {
			continue
		}

		deliverable, err := domain.ReconstituteDeliverable(snapshot)
		if err != nil {
			return nil, err
		}
		result = append(result, deliverable)
	}

	sort.Slice(result, func(i, j int) bool {
		return result[i].ID().String() < result[j].ID().String()
	})

	return paginatePlanningDeliverables(result, options), nil
}

func (r *planningDeliverableRepository) Save(
	_ context.Context,
	deliverable *domain.Deliverable,
	expectedRevision int64,
) error {
	snapshot := deliverable.Snapshot()

	current, ok := r.items[snapshot.ID]
	if !ok {
		return ports.ErrDeliverableNotFound
	}
	if current.Revision != expectedRevision {
		return ports.ErrDeliverableRevisionConflict
	}

	r.items[snapshot.ID] = snapshot
	return nil
}

func paginatePlanningDeliverables(
	items []*domain.Deliverable,
	options ports.ProjectChildListOptions,
) []*domain.Deliverable {
	if options.Offset >= len(items) {
		return []*domain.Deliverable{}
	}

	end := options.Offset + options.Limit
	if end > len(items) {
		end = len(items)
	}

	return items[options.Offset:end]
}

func newPlanningFixture(
	t *testing.T,
) (
	*PlanningService,
	*planningProjectRepository,
	*planningMilestoneRepository,
	*planningDeliverableRepository,
	id.UUID,
	time.Time,
) {
	t.Helper()

	now := time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)

	projectID, err := id.NewUUIDv7At(now)
	if err != nil {
		t.Fatal(err)
	}

	project, err := domain.NewProject(
		projectID,
		domain.CreateParams{
			Title:    "Planning service test project",
			Priority: domain.DefaultPriority,
			Timezone: "UTC",
		},
		now,
	)
	if err != nil {
		t.Fatal(err)
	}

	projects := newPlanningProjectRepository()
	projects.items[projectID] = project

	milestones := newPlanningMilestoneRepository()
	deliverables := newPlanningDeliverableRepository()

	service, err := NewPlanningService(
		projects,
		milestones,
		deliverables,
		planningTestClock{now: now},
	)
	if err != nil {
		t.Fatalf("construct planning service: %v", err)
	}

	return service, projects, milestones, deliverables, projectID, now
}

func createPlanningTestMilestone(
	t *testing.T,
	service *PlanningService,
	projectID id.UUID,
	_ time.Time,
	sequence int,
) *domain.Milestone {
	t.Helper()

	milestone, err := service.CreateMilestone(
		context.Background(),
		CreateMilestoneCommand{
			ProjectID: projectID,
			Title:     "Milestone",
			Sequence:  sequence,
		},
	)
	if err != nil {
		t.Fatalf("create test milestone: %v", err)
	}

	return milestone
}

var (
	_ ports.Repository            = (*planningProjectRepository)(nil)
	_ ports.MilestoneRepository   = (*planningMilestoneRepository)(nil)
	_ ports.DeliverableRepository = (*planningDeliverableRepository)(nil)
	_ sharedclock.Clock           = planningTestClock{}
)

func TestNewPlanningServiceRequiresDependencies(t *testing.T) {
	projects := newPlanningProjectRepository()
	milestones := newPlanningMilestoneRepository()
	deliverables := newPlanningDeliverableRepository()
	clock := planningTestClock{
		now: time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC),
	}

	if _, err := NewPlanningService(nil, milestones, deliverables, clock); err == nil {
		t.Fatal("expected project repository validation error")
	}
	if _, err := NewPlanningService(projects, nil, deliverables, clock); err == nil {
		t.Fatal("expected milestone repository validation error")
	}
	if _, err := NewPlanningService(projects, milestones, nil, clock); err == nil {
		t.Fatal("expected deliverable repository validation error")
	}
	if _, err := NewPlanningService(projects, milestones, deliverables, nil); err == nil {
		t.Fatal("expected clock validation error")
	}
}

func TestPlanningServiceCreatesAndListsMilestones(t *testing.T) {
	service, _, _, _, projectID, _ := newPlanningFixture(t)

	first := createPlanningTestMilestone(t, service, projectID, time.Time{}, 1)
	second := createPlanningTestMilestone(t, service, projectID, time.Time{}, 2)

	if first.Status() != domain.MilestoneStatusPlanned || first.Revision() != 1 {
		t.Fatal("new milestone has incorrect initial state")
	}
	if second.Sequence() != 2 {
		t.Fatalf("second sequence = %d, want 2", second.Sequence())
	}

	list, err := service.ListMilestones(
		context.Background(),
		ListMilestonesQuery{
			ProjectID: projectID,
		},
	)
	if err != nil {
		t.Fatalf("list milestones: %v", err)
	}
	if len(list) != 2 {
		t.Fatalf("milestone count = %d, want 2", len(list))
	}
	if list[0].Sequence() != 1 || list[1].Sequence() != 2 {
		t.Fatal("milestones are not ordered by sequence")
	}
}

func TestPlanningServiceMilestoneRevisionAndReader(t *testing.T) {
	service, _, _, _, projectID, _ := newPlanningFixture(t)

	milestone := createPlanningTestMilestone(t, service, projectID, time.Time{}, 1)

	reference, err := service.FindMilestone(
		context.Background(),
		milestone.ID(),
	)
	if err != nil {
		t.Fatalf("find milestone reference: %v", err)
	}
	if reference.ID != milestone.ID() || reference.ProjectID != projectID || reference.Archived {
		t.Fatal("milestone reference is incorrect")
	}

	updated, err := service.UpdateMilestone(
		context.Background(),
		UpdateMilestoneCommand{
			MilestoneID:      milestone.ID(),
			ExpectedRevision: 1,
			Title:            "Updated milestone",
			Description:      "Updated description",
			Sequence:         1,
		},
	)
	if err != nil {
		t.Fatalf("update milestone: %v", err)
	}
	if updated.Revision() != 2 || updated.Title() != "Updated milestone" {
		t.Fatal("milestone update was not persisted")
	}

	_, err = service.UpdateMilestone(
		context.Background(),
		UpdateMilestoneCommand{
			MilestoneID:      milestone.ID(),
			ExpectedRevision: 1,
			Title:            "Stale update",
			Sequence:         1,
		},
	)
	if !errors.Is(err, ports.ErrMilestoneRevisionConflict) {
		t.Fatalf("got %v, want ErrMilestoneRevisionConflict", err)
	}
}

func TestPlanningServiceRejectsArchivedProjectForCreation(t *testing.T) {
	service, projects, _, _, projectID, now := newPlanningFixture(t)

	project := projects.items[projectID]
	if err := project.Archive(now.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}

	_, err := service.CreateMilestone(
		context.Background(),
		CreateMilestoneCommand{
			ProjectID: projectID,
			Title:     "Should not be created",
		},
	)
	if !errors.Is(err, ErrPlanningProjectArchived) {
		t.Fatalf("got %v, want ErrPlanningProjectArchived", err)
	}

	_, err = service.CreateDeliverable(
		context.Background(),
		CreateDeliverableCommand{
			ProjectID: projectID,
			Title:     "Should not be created",
		},
	)
	if !errors.Is(err, ErrPlanningProjectArchived) {
		t.Fatalf("got %v, want ErrPlanningProjectArchived", err)
	}
}

func TestPlanningServiceCreatesDeliverablesWithAndWithoutMilestone(t *testing.T) {
	service, _, _, _, projectID, _ := newPlanningFixture(t)

	milestone := createPlanningTestMilestone(
		t,
		service,
		projectID,
		time.Time{},
		1,
	)

	milestoneID := milestone.ID()

	withMilestone, err := service.CreateDeliverable(
		context.Background(),
		CreateDeliverableCommand{
			ProjectID:          projectID,
			MilestoneID:        &milestoneID,
			Title:              "Research report",
			AcceptanceCriteria: "Contains methodology and results",
		},
	)
	if err != nil {
		t.Fatalf("create milestone deliverable: %v", err)
	}

	if withMilestone.MilestoneID() == nil ||
		*withMilestone.MilestoneID() != milestoneID {
		t.Fatal("deliverable milestone association is incorrect")
	}

	withoutMilestone, err := service.CreateDeliverable(
		context.Background(),
		CreateDeliverableCommand{
			ProjectID:          projectID,
			Title:              "Independent output",
			AcceptanceCriteria: "Reviewed and approved",
		},
	)
	if err != nil {
		t.Fatalf("create standalone deliverable: %v", err)
	}

	if withoutMilestone.MilestoneID() != nil {
		t.Fatal("standalone deliverable unexpectedly has a milestone")
	}
}

func TestPlanningServiceRejectsCrossProjectMilestone(t *testing.T) {
	service, projects, _, _, projectID, now := newPlanningFixture(t)

	secondProjectID, err := id.NewUUIDv7At(now.Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	secondProject, err := domain.NewProject(
		secondProjectID,
		domain.CreateParams{
			Title:    "Second planning project",
			Priority: domain.DefaultPriority,
			Timezone: "UTC",
		},
		now,
	)
	if err != nil {
		t.Fatal(err)
	}
	projects.items[secondProjectID] = secondProject

	otherMilestone := createPlanningTestMilestone(
		t,
		service,
		secondProjectID,
		time.Time{},
		1,
	)

	_, err = service.CreateDeliverable(
		context.Background(),
		CreateDeliverableCommand{
			ProjectID:   projectID,
			MilestoneID: pointerPlanningID(otherMilestone.ID()),
			Title:       "Invalid cross-project deliverable",
		},
	)
	if !errors.Is(err, ErrPlanningMilestoneProjectMismatch) {
		t.Fatalf("got %v, want ErrPlanningMilestoneProjectMismatch", err)
	}
}

func TestPlanningServiceDeliverableStatusAndListing(t *testing.T) {
	service, _, _, _, projectID, _ := newPlanningFixture(t)

	milestone := createPlanningTestMilestone(t, service, projectID, time.Time{}, 1)

	deliverable, err := service.CreateDeliverable(
		context.Background(),
		CreateDeliverableCommand{
			ProjectID:   projectID,
			MilestoneID: pointerPlanningID(milestone.ID()),
			Title:       "Final report",
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	updated, err := service.ChangeDeliverableStatus(
		context.Background(),
		ChangeDeliverableStatusCommand{
			DeliverableID:    deliverable.ID(),
			ExpectedRevision: 1,
			Status:           domain.DeliverableStatusInProgress,
		},
	)
	if err != nil {
		t.Fatalf("start deliverable: %v", err)
	}
	if updated.Revision() != 2 {
		t.Fatal("deliverable revision did not advance")
	}

	accepted, err := service.ChangeDeliverableStatus(
		context.Background(),
		ChangeDeliverableStatusCommand{
			DeliverableID:    deliverable.ID(),
			ExpectedRevision: 2,
			Status:           domain.DeliverableStatusAccepted,
		},
	)
	if err != nil {
		t.Fatalf("accept deliverable: %v", err)
	}
	if accepted.Status() != domain.DeliverableStatusAccepted {
		t.Fatal("deliverable was not accepted")
	}

	byProject, err := service.ListDeliverablesByProject(
		context.Background(),
		ListDeliverablesByProjectQuery{
			ProjectID: projectID,
		},
	)
	if err != nil || len(byProject) != 1 {
		t.Fatalf("project deliverables: count=%d, err=%v", len(byProject), err)
	}

	byMilestone, err := service.ListDeliverablesByMilestone(
		context.Background(),
		ListDeliverablesByMilestoneQuery{
			MilestoneID: milestone.ID(),
		},
	)
	if err != nil || len(byMilestone) != 1 {
		t.Fatalf("milestone deliverables: count=%d, err=%v", len(byMilestone), err)
	}
}

func TestPlanningServiceDeliverableUpdateAndRevisionConflict(t *testing.T) {
	service, _, _, _, projectID, _ := newPlanningFixture(t)

	deliverable, err := service.CreateDeliverable(
		context.Background(),
		CreateDeliverableCommand{
			ProjectID: projectID,
			Title:     "Initial deliverable",
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	updated, err := service.UpdateDeliverable(
		context.Background(),
		UpdateDeliverableCommand{
			DeliverableID:      deliverable.ID(),
			ExpectedRevision:   1,
			Title:              "Updated deliverable",
			AcceptanceCriteria: "Verified",
		},
	)
	if err != nil {
		t.Fatalf("update deliverable: %v", err)
	}
	if updated.Revision() != 2 {
		t.Fatal("deliverable revision did not advance")
	}

	_, err = service.UpdateDeliverable(
		context.Background(),
		UpdateDeliverableCommand{
			DeliverableID:      deliverable.ID(),
			ExpectedRevision:   1,
			Title:              "Stale update",
			AcceptanceCriteria: "Stale",
		},
	)
	if !errors.Is(err, ports.ErrDeliverableRevisionConflict) {
		t.Fatalf("got %v, want ErrDeliverableRevisionConflict", err)
	}
}

func TestPlanningServiceArchiveAndRestoreMilestone(t *testing.T) {
	service, _, _, _, projectID, _ := newPlanningFixture(t)

	milestone := createPlanningTestMilestone(t, service, projectID, time.Time{}, 1)

	archived, err := service.ArchiveMilestone(
		context.Background(),
		ArchiveMilestoneCommand{
			MilestoneID:      milestone.ID(),
			ExpectedRevision: 1,
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	if !archived.IsArchived() || archived.Revision() != 2 {
		t.Fatal("milestone archive was not persisted")
	}

	reference, err := service.FindMilestone(context.Background(), milestone.ID())
	if err != nil || !reference.Archived {
		t.Fatal("milestone reader did not expose archived state")
	}

	restored, err := service.RestoreMilestone(
		context.Background(),
		RestoreMilestoneCommand{
			MilestoneID:      milestone.ID(),
			ExpectedRevision: 2,
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	if restored.IsArchived() || restored.Revision() != 3 {
		t.Fatal("milestone restoration was not persisted")
	}
}

func TestPlanningServiceRejectsInvalidPagination(t *testing.T) {
	service, _, _, _, projectID, _ := newPlanningFixture(t)

	_, err := service.ListMilestones(
		context.Background(),
		ListMilestonesQuery{
			ProjectID: projectID,
			Limit:     201,
		},
	)
	if !errors.Is(err, ErrPlanningPageSize) {
		t.Fatalf("got %v, want ErrPlanningPageSize", err)
	}

	_, err = service.ListDeliverablesByProject(
		context.Background(),
		ListDeliverablesByProjectQuery{
			ProjectID: projectID,
			Offset:    -1,
		},
	)
	if !errors.Is(err, ErrPlanningOffset) {
		t.Fatalf("got %v, want ErrPlanningOffset", err)
	}
}

func pointerPlanningID(value id.UUID) *id.UUID {
	return &value
}
