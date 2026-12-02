package application

import (
	"context"
	"errors"
	"sort"
	"testing"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/features/projects/domain"
	"github.com/ashklucy5/finishline/backend/internal/features/projects/ports"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type associationKey struct {
	goalID    id.UUID
	projectID id.UUID
}

type memoryProjectRepository struct {
	projects map[id.UUID]*domain.Project
}

func newMemoryProjectRepository() *memoryProjectRepository {
	return &memoryProjectRepository{
		projects: make(map[id.UUID]*domain.Project),
	}
}

func (r *memoryProjectRepository) Create(
	_ context.Context,
	project *domain.Project,
) error {
	r.projects[project.ID()] = project
	return nil
}

func (r *memoryProjectRepository) FindByID(
	_ context.Context,
	projectID id.UUID,
) (*domain.Project, error) {
	project, exists := r.projects[projectID]
	if !exists {
		return nil, ports.ErrProjectNotFound
	}
	return project, nil
}

func (r *memoryProjectRepository) List(
	_ context.Context,
	_ ports.ListOptions,
) ([]*domain.Project, error) {
	return []*domain.Project{}, nil
}

func (r *memoryProjectRepository) Save(
	_ context.Context,
	project *domain.Project,
	_ int64,
) error {
	r.projects[project.ID()] = project
	return nil
}

type memoryGoalReader struct {
	goals map[id.UUID]ports.GoalReference
	err   error
}

func newMemoryGoalReader() *memoryGoalReader {
	return &memoryGoalReader{
		goals: make(map[id.UUID]ports.GoalReference),
	}
}

func (r *memoryGoalReader) FindGoal(
	_ context.Context,
	goalID id.UUID,
) (ports.GoalReference, error) {
	if r.err != nil {
		return ports.GoalReference{}, r.err
	}

	goal, exists := r.goals[goalID]
	if !exists {
		return ports.GoalReference{}, ports.ErrGoalNotFound
	}

	return goal, nil
}

type memoryGoalProjectRepository struct {
	links map[associationKey]*domain.GoalProjectLink
}

func newMemoryGoalProjectRepository() *memoryGoalProjectRepository {
	return &memoryGoalProjectRepository{
		links: make(map[associationKey]*domain.GoalProjectLink),
	}
}

func (r *memoryGoalProjectRepository) Create(
	_ context.Context,
	link *domain.GoalProjectLink,
) error {
	key := associationKey{
		goalID:    link.GoalID(),
		projectID: link.ProjectID(),
	}

	if _, exists := r.links[key]; exists {
		return ports.ErrGoalProjectLinkAlreadyExists
	}

	r.links[key] = link
	return nil
}

func (r *memoryGoalProjectRepository) Find(
	_ context.Context,
	goalID id.UUID,
	projectID id.UUID,
) (*domain.GoalProjectLink, error) {
	link, exists := r.links[associationKey{
		goalID:    goalID,
		projectID: projectID,
	}]
	if !exists {
		return nil, ports.ErrGoalProjectLinkNotFound
	}
	return link, nil
}

func (r *memoryGoalProjectRepository) Delete(
	_ context.Context,
	goalID id.UUID,
	projectID id.UUID,
) error {
	key := associationKey{
		goalID:    goalID,
		projectID: projectID,
	}

	if _, exists := r.links[key]; !exists {
		return ports.ErrGoalProjectLinkNotFound
	}

	delete(r.links, key)
	return nil
}

func (r *memoryGoalProjectRepository) UpdateContributionWeight(
	_ context.Context,
	goalID id.UUID,
	projectID id.UUID,
	expectedWeight float64,
	newWeight float64,
) error {
	key := associationKey{
		goalID:    goalID,
		projectID: projectID,
	}

	current, exists := r.links[key]
	if !exists {
		return ports.ErrGoalProjectLinkNotFound
	}

	if current.ContributionWeight() != expectedWeight {
		return ports.ErrGoalProjectWeightConflict
	}

	updated, err := domain.NewGoalProjectLink(
		goalID,
		projectID,
		newWeight,
	)
	if err != nil {
		return err
	}

	r.links[key] = updated
	return nil
}

func (r *memoryGoalProjectRepository) ListByGoalID(
	_ context.Context,
	goalID id.UUID,
	options ports.AssociationListOptions,
) ([]*domain.GoalProjectLink, error) {
	result := make([]*domain.GoalProjectLink, 0)

	for key, link := range r.links {
		if key.goalID == goalID {
			result = append(result, link)
		}
	}

	sort.Slice(result, func(i, j int) bool {
		return result[i].ProjectID().String() <
			result[j].ProjectID().String()
	})

	return paginateGoalProjectLinks(result, options), nil
}

func (r *memoryGoalProjectRepository) ListByProjectID(
	_ context.Context,
	projectID id.UUID,
	options ports.AssociationListOptions,
) ([]*domain.GoalProjectLink, error) {
	result := make([]*domain.GoalProjectLink, 0)

	for key, link := range r.links {
		if key.projectID == projectID {
			result = append(result, link)
		}
	}

	sort.Slice(result, func(i, j int) bool {
		return result[i].GoalID().String() <
			result[j].GoalID().String()
	})

	return paginateGoalProjectLinks(result, options), nil
}

func paginateGoalProjectLinks(
	links []*domain.GoalProjectLink,
	options ports.AssociationListOptions,
) []*domain.GoalProjectLink {
	if options.Offset >= len(links) {
		return []*domain.GoalProjectLink{}
	}

	end := options.Offset + options.Limit
	if end > len(links) {
		end = len(links)
	}

	return links[options.Offset:end]
}

func newGoalProjectServiceFixture(
	t *testing.T,
) (
	*GoalProjectService,
	*memoryProjectRepository,
	*memoryGoalProjectRepository,
	*memoryGoalReader,
	id.UUID,
	id.UUID,
) {
	t.Helper()

	now := time.Date(
		2026, 12, 2, 12, 0, 0, 0, time.UTC,
	)

	goalID, err := id.NewUUIDv7At(now)
	if err != nil {
		t.Fatalf("generate goal ID: %v", err)
	}

	projectID, err := id.NewUUIDv7At(now.Add(time.Minute))
	if err != nil {
		t.Fatalf("generate project ID: %v", err)
	}

	project, err := domain.NewProject(
		projectID,
		domain.CreateParams{
			Title:    "Goal Project Association Test",
			Priority: domain.DefaultPriority,
			Timezone: "UTC",
		},
		now,
	)
	if err != nil {
		t.Fatalf("create test project: %v", err)
	}

	projects := newMemoryProjectRepository()
	projects.projects[projectID] = project

	goals := newMemoryGoalReader()
	goals.goals[goalID] = ports.GoalReference{
		ID: goalID,
	}

	associations := newMemoryGoalProjectRepository()

	service, err := NewGoalProjectService(
		projects,
		associations,
		goals,
	)
	if err != nil {
		t.Fatalf("construct association service: %v", err)
	}

	return service, projects, associations, goals, goalID, projectID
}

var (
	_ ports.Repository            = (*memoryProjectRepository)(nil)
	_ ports.GoalReader            = (*memoryGoalReader)(nil)
	_ ports.GoalProjectRepository = (*memoryGoalProjectRepository)(nil)
)

func TestNewGoalProjectServiceRequiresDependencies(t *testing.T) {
	projects := newMemoryProjectRepository()
	associations := newMemoryGoalProjectRepository()
	goals := newMemoryGoalReader()

	if _, err := NewGoalProjectService(nil, associations, goals); err == nil {
		t.Fatal("expected project repository validation error")
	}

	if _, err := NewGoalProjectService(projects, nil, goals); err == nil {
		t.Fatal("expected association repository validation error")
	}

	if _, err := NewGoalProjectService(projects, associations, nil); err == nil {
		t.Fatal("expected goal reader validation error")
	}
}

func TestLinkProjectToGoalUsesDefaultWeight(t *testing.T) {
	service, _, associations, _, goalID, projectID :=
		newGoalProjectServiceFixture(t)

	link, err := service.LinkProjectToGoal(
		context.Background(),
		LinkProjectToGoalCommand{
			GoalID:    goalID,
			ProjectID: projectID,
		},
	)
	if err != nil {
		t.Fatalf("link project to goal: %v", err)
	}

	if link.GoalID() != goalID || link.ProjectID() != projectID {
		t.Fatal("association identifiers were not preserved")
	}

	if link.ContributionWeight() != 1.0 {
		t.Fatalf("weight = %v, want 1.0", link.ContributionWeight())
	}

	if len(associations.links) != 1 {
		t.Fatal("association was not persisted")
	}
}

func TestLinkProjectToGoalSupportsCustomAndZeroWeight(t *testing.T) {
	service, _, _, _, goalID, projectID :=
		newGoalProjectServiceFixture(t)

	weight := 2.5
	link, err := service.LinkProjectToGoal(
		context.Background(),
		LinkProjectToGoalCommand{
			GoalID:             goalID,
			ProjectID:          projectID,
			ContributionWeight: &weight,
		},
	)
	if err != nil {
		t.Fatalf("link with custom weight: %v", err)
	}

	if link.ContributionWeight() != 2.5 {
		t.Fatalf("weight = %v, want 2.5", link.ContributionWeight())
	}
}

func TestLinkProjectToGoalRejectsDuplicate(t *testing.T) {
	service, _, _, _, goalID, projectID :=
		newGoalProjectServiceFixture(t)

	command := LinkProjectToGoalCommand{
		GoalID:    goalID,
		ProjectID: projectID,
	}

	if _, err := service.LinkProjectToGoal(context.Background(), command); err != nil {
		t.Fatalf("first link: %v", err)
	}

	_, err := service.LinkProjectToGoal(context.Background(), command)

	if !errors.Is(err, ports.ErrGoalProjectLinkAlreadyExists) {
		t.Fatalf(
			"got %v, want ErrGoalProjectLinkAlreadyExists",
			err,
		)
	}
}

func TestLinkProjectToGoalRejectsMissingGoal(t *testing.T) {
	service, _, _, goals, goalID, projectID :=
		newGoalProjectServiceFixture(t)

	goals.err = ports.ErrGoalNotFound

	_, err := service.LinkProjectToGoal(
		context.Background(),
		LinkProjectToGoalCommand{
			GoalID:    goalID,
			ProjectID: projectID,
		},
	)

	if !errors.Is(err, ErrGoalProjectGoalNotFound) {
		t.Fatalf("got %v, want ErrGoalProjectGoalNotFound", err)
	}
}

func TestLinkProjectToGoalRejectsArchivedGoal(t *testing.T) {
	service, _, _, goals, goalID, projectID :=
		newGoalProjectServiceFixture(t)

	goals.goals[goalID] = ports.GoalReference{
		ID:       goalID,
		Archived: true,
	}

	_, err := service.LinkProjectToGoal(
		context.Background(),
		LinkProjectToGoalCommand{
			GoalID:    goalID,
			ProjectID: projectID,
		},
	)

	if !errors.Is(err, ErrGoalProjectGoalArchived) {
		t.Fatalf("got %v, want ErrGoalProjectGoalArchived", err)
	}
}

func TestLinkProjectToGoalRejectsMissingProject(t *testing.T) {
	service, _, _, _, goalID, _ :=
		newGoalProjectServiceFixture(t)

	missingProjectID, err := id.NewUUIDv7()
	if err != nil {
		t.Fatal(err)
	}

	_, err = service.LinkProjectToGoal(
		context.Background(),
		LinkProjectToGoalCommand{
			GoalID:    goalID,
			ProjectID: missingProjectID,
		},
	)

	if !errors.Is(err, ErrGoalProjectProjectNotFound) {
		t.Fatalf("got %v, want ErrGoalProjectProjectNotFound", err)
	}
}

func TestLinkProjectToGoalRejectsArchivedProject(t *testing.T) {
	service, projects, _, _, goalID, projectID :=
		newGoalProjectServiceFixture(t)

	project := projects.projects[projectID]
	if err := project.Archive(time.Now().UTC()); err != nil {
		t.Fatal(err)
	}

	_, err := service.LinkProjectToGoal(
		context.Background(),
		LinkProjectToGoalCommand{
			GoalID:    goalID,
			ProjectID: projectID,
		},
	)

	if !errors.Is(err, ErrGoalProjectProjectArchived) {
		t.Fatalf("got %v, want ErrGoalProjectProjectArchived", err)
	}
}

func TestUpdateGoalProjectContributionWeight(t *testing.T) {
	service, _, associations, _, goalID, projectID :=
		newGoalProjectServiceFixture(t)

	if _, err := service.LinkProjectToGoal(
		context.Background(),
		LinkProjectToGoalCommand{
			GoalID:    goalID,
			ProjectID: projectID,
		},
	); err != nil {
		t.Fatal(err)
	}

	updated, err := service.UpdateContributionWeight(
		context.Background(),
		UpdateGoalProjectWeightCommand{
			GoalID:                     goalID,
			ProjectID:                  projectID,
			ExpectedContributionWeight: 1.0,
			ContributionWeight:         2.5,
		},
	)
	if err != nil {
		t.Fatalf("update contribution weight: %v", err)
	}

	if updated.ContributionWeight() != 2.5 {
		t.Fatalf("weight = %v, want 2.5", updated.ContributionWeight())
	}

	_, err = service.UpdateContributionWeight(
		context.Background(),
		UpdateGoalProjectWeightCommand{
			GoalID:                     goalID,
			ProjectID:                  projectID,
			ExpectedContributionWeight: 1.0,
			ContributionWeight:         3.0,
		},
	)

	if !errors.Is(err, ports.ErrGoalProjectWeightConflict) {
		t.Fatalf("got %v, want ErrGoalProjectWeightConflict", err)
	}

	if len(associations.links) != 1 {
		t.Fatal("weight update unexpectedly changed association count")
	}
}

func TestUnlinkProjectFromGoal(t *testing.T) {
	service, _, associations, _, goalID, projectID :=
		newGoalProjectServiceFixture(t)

	if _, err := service.LinkProjectToGoal(
		context.Background(),
		LinkProjectToGoalCommand{
			GoalID:    goalID,
			ProjectID: projectID,
		},
	); err != nil {
		t.Fatal(err)
	}

	err := service.UnlinkProjectFromGoal(
		context.Background(),
		UnlinkProjectFromGoalCommand{
			GoalID:    goalID,
			ProjectID: projectID,
		},
	)
	if err != nil {
		t.Fatalf("unlink project: %v", err)
	}

	if len(associations.links) != 0 {
		t.Fatal("association was not deleted")
	}

	err = service.UnlinkProjectFromGoal(
		context.Background(),
		UnlinkProjectFromGoalCommand{
			GoalID:    goalID,
			ProjectID: projectID,
		},
	)
	if !errors.Is(err, ports.ErrGoalProjectLinkNotFound) {
		t.Fatalf("got %v, want ErrGoalProjectLinkNotFound", err)
	}
}

func TestUnlinkAllowsArchivedParents(t *testing.T) {
	service, projects, associations, goals, goalID, projectID :=
		newGoalProjectServiceFixture(t)

	if _, err := service.LinkProjectToGoal(
		context.Background(),
		LinkProjectToGoalCommand{
			GoalID:    goalID,
			ProjectID: projectID,
		},
	); err != nil {
		t.Fatal(err)
	}

	goals.goals[goalID] = ports.GoalReference{
		ID:       goalID,
		Archived: true,
	}

	if err := projects.projects[projectID].Archive(time.Now().UTC()); err != nil {
		t.Fatal(err)
	}

	if err := service.UnlinkProjectFromGoal(
		context.Background(),
		UnlinkProjectFromGoalCommand{
			GoalID:    goalID,
			ProjectID: projectID,
		},
	); err != nil {
		t.Fatalf("unlink archived parents: %v", err)
	}

	if len(associations.links) != 0 {
		t.Fatal("association was not removed")
	}
}

func TestListGoalProjectLinksInBothDirections(t *testing.T) {
	service, projects, associations, goals, goalID, projectID :=
		newGoalProjectServiceFixture(t)

	secondProjectID, err := id.NewUUIDv7()
	if err != nil {
		t.Fatal(err)
	}

	secondProject, err := domain.NewProject(
		secondProjectID,
		domain.CreateParams{
			Title:    "Second associated project",
			Priority: domain.DefaultPriority,
			Timezone: "UTC",
		},
		time.Now().UTC(),
	)
	if err != nil {
		t.Fatal(err)
	}
	projects.projects[secondProjectID] = secondProject

	secondGoalID, err := id.NewUUIDv7()
	if err != nil {
		t.Fatal(err)
	}
	goals.goals[secondGoalID] = ports.GoalReference{
		ID: secondGoalID,
	}

	for _, pair := range []struct {
		goalID    id.UUID
		projectID id.UUID
	}{
		{goalID: goalID, projectID: projectID},
		{goalID: goalID, projectID: secondProjectID},
		{goalID: secondGoalID, projectID: projectID},
	} {
		if _, err := service.LinkProjectToGoal(
			context.Background(),
			LinkProjectToGoalCommand{
				GoalID:    pair.goalID,
				ProjectID: pair.projectID,
			},
		); err != nil {
			t.Fatalf("link association: %v", err)
		}
	}

	byGoal, err := service.ListGoalProjectLinksByGoal(
		context.Background(),
		ListGoalProjectLinksByGoalQuery{
			GoalID: goalID,
		},
	)
	if err != nil {
		t.Fatalf("list by goal: %v", err)
	}
	if len(byGoal) != 2 {
		t.Fatalf("goal links = %d, want 2", len(byGoal))
	}

	byProject, err := service.ListGoalProjectLinksByProject(
		context.Background(),
		ListGoalProjectLinksByProjectQuery{
			ProjectID: projectID,
		},
	)
	if err != nil {
		t.Fatalf("list by project: %v", err)
	}
	if len(byProject) != 2 {
		t.Fatalf("project links = %d, want 2", len(byProject))
	}

	paged, err := service.ListGoalProjectLinksByGoal(
		context.Background(),
		ListGoalProjectLinksByGoalQuery{
			GoalID: goalID,
			Limit:  1,
			Offset: 1,
		},
	)
	if err != nil {
		t.Fatalf("list paginated goal links: %v", err)
	}
	if len(paged) != 1 {
		t.Fatalf("paged links = %d, want 1", len(paged))
	}

	if len(associations.links) != 3 {
		t.Fatal("many-to-many associations were not preserved")
	}
}

func TestGoalProjectServiceValidatesPaginationAndContext(t *testing.T) {
	service, _, _, _, goalID, _ :=
		newGoalProjectServiceFixture(t)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := service.ListGoalProjectLinksByGoal(
		ctx,
		ListGoalProjectLinksByGoalQuery{GoalID: goalID},
	); !errors.Is(err, context.Canceled) {
		t.Fatalf("got %v, want context.Canceled", err)
	}

	if _, err := service.ListGoalProjectLinksByGoal(
		context.Background(),
		ListGoalProjectLinksByGoalQuery{
			GoalID: goalID,
			Limit:  201,
		},
	); !errors.Is(err, ErrGoalProjectPageSize) {
		t.Fatalf("got %v, want ErrGoalProjectPageSize", err)
	}

	if _, err := service.ListGoalProjectLinksByGoal(
		context.Background(),
		ListGoalProjectLinksByGoalQuery{
			GoalID: goalID,
			Offset: -1,
		},
	); !errors.Is(err, ErrGoalProjectOffset) {
		t.Fatalf("got %v, want ErrGoalProjectOffset", err)
	}
}
