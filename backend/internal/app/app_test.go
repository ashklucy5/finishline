package app

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"os"
	"testing"

	"github.com/ashklucy5/finishline/backend/internal/config"
	capturemodule "github.com/ashklucy5/finishline/backend/internal/features/capture"
	goalsmodule "github.com/ashklucy5/finishline/backend/internal/features/goals"
	lifeareasmodule "github.com/ashklucy5/finishline/backend/internal/features/lifeareas"
	projectmodule "github.com/ashklucy5/finishline/backend/internal/features/projects"
	"github.com/ashklucy5/finishline/backend/internal/features/projects/ports"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type testCloser struct {
	calls int
	err   error
}

func (c *testCloser) Close() error {
	c.calls++
	return c.err
}

type projectServiceStub struct{}

func (projectServiceStub) CreateProject(
	context.Context,
	projectmodule.CreateProjectCommand,
) (*projectmodule.Project, error) {
	return nil, nil
}

func (projectServiceStub) GetProject(
	context.Context,
	id.UUID,
) (*projectmodule.Project, error) {
	return nil, ports.ErrProjectNotFound
}

func (projectServiceStub) ListProjects(
	context.Context,
	projectmodule.ListProjectsQuery,
) ([]*projectmodule.Project, error) {
	return nil, nil
}

func (projectServiceStub) UpdateProject(
	context.Context,
	projectmodule.UpdateProjectCommand,
) (*projectmodule.Project, error) {
	return nil, nil
}

func (projectServiceStub) ChangeProjectStatus(
	context.Context,
	projectmodule.ChangeProjectStatusCommand,
) (*projectmodule.Project, error) {
	return nil, nil
}

func (projectServiceStub) ArchiveProject(
	context.Context,
	projectmodule.ArchiveProjectCommand,
) (*projectmodule.Project, error) {
	return nil, nil
}

func (projectServiceStub) RestoreProject(
	context.Context,
	projectmodule.RestoreProjectCommand,
) (*projectmodule.Project, error) {
	return nil, nil
}

type captureServiceStub struct{}

func (captureServiceStub) CreateCaptureItem(
	context.Context,
	capturemodule.CreateCaptureItemCommand,
) (*capturemodule.CaptureItem, error) {
	return nil, nil
}

func (captureServiceStub) GetCaptureItem(
	context.Context,
	id.UUID,
) (*capturemodule.CaptureItem, error) {
	return nil, nil
}

func (captureServiceStub) ListCaptureItems(
	context.Context,
	capturemodule.ListCaptureItemsQuery,
) ([]*capturemodule.CaptureItem, error) {
	return nil, nil
}

func (captureServiceStub) ProcessCaptureItem(
	context.Context,
	capturemodule.CaptureItemIDQuery,
) (*capturemodule.CaptureItem, error) {
	return nil, nil
}

func (captureServiceStub) ArchiveCaptureItem(
	context.Context,
	capturemodule.CaptureItemIDQuery,
) (*capturemodule.CaptureItem, error) {
	return nil, nil
}

type lifeAreasServiceStub struct{}

func (lifeAreasServiceStub) CreateLifeArea(
	context.Context,
	lifeareasmodule.CreateLifeAreaCommand,
) (*lifeareasmodule.LifeArea, error) {
	return nil, nil
}

func (lifeAreasServiceStub) GetLifeArea(
	context.Context,
	id.UUID,
) (*lifeareasmodule.LifeArea, error) {
	return nil, nil
}

func (lifeAreasServiceStub) ListLifeAreas(
	context.Context,
	lifeareasmodule.ListLifeAreasQuery,
) ([]*lifeareasmodule.LifeArea, error) {
	return nil, nil
}

func (lifeAreasServiceStub) UpdateLifeArea(
	context.Context,
	lifeareasmodule.UpdateLifeAreaCommand,
) (*lifeareasmodule.LifeArea, error) {
	return nil, nil
}

func (lifeAreasServiceStub) ArchiveLifeArea(
	context.Context,
	lifeareasmodule.ArchiveLifeAreaCommand,
) (*lifeareasmodule.LifeArea, error) {
	return nil, nil
}

func (lifeAreasServiceStub) RestoreLifeArea(
	context.Context,
	lifeareasmodule.RestoreLifeAreaCommand,
) (*lifeareasmodule.LifeArea, error) {
	return nil, nil
}

type goalsServiceStub struct{}

func (goalsServiceStub) CreateGoal(
	context.Context,
	goalsmodule.CreateGoalCommand,
) (*goalsmodule.Goal, error) {
	return nil, nil
}

func (goalsServiceStub) GetGoal(
	context.Context,
	id.UUID,
) (*goalsmodule.Goal, error) {
	return nil, nil
}

func (goalsServiceStub) ListGoals(
	context.Context,
	goalsmodule.ListGoalsQuery,
) ([]*goalsmodule.Goal, error) {
	return nil, nil
}

func (goalsServiceStub) UpdateGoal(
	context.Context,
	goalsmodule.UpdateGoalCommand,
) (*goalsmodule.Goal, error) {
	return nil, nil
}

func (goalsServiceStub) ChangeGoalStatus(
	context.Context,
	goalsmodule.ChangeGoalStatusCommand,
) (*goalsmodule.Goal, error) {
	return nil, nil
}

func (goalsServiceStub) ArchiveGoal(
	context.Context,
	goalsmodule.ArchiveGoalCommand,
) (*goalsmodule.Goal, error) {
	return nil, nil
}

func (goalsServiceStub) RestoreGoal(
	context.Context,
	goalsmodule.RestoreGoalCommand,
) (*goalsmodule.Goal, error) {
	return nil, nil
}

var _ io.Closer = (*testCloser)(nil)
var _ projectmodule.Service = projectServiceStub{}
var _ capturemodule.Service = captureServiceStub{}
var _ lifeareasmodule.Service = lifeAreasServiceStub{}
var _ goalsmodule.Service = goalsServiceStub{}

func newTestApplication(
	t *testing.T,
) (*Application, *testCloser, projectmodule.Service) {
	t.Helper()

	database := &testCloser{}
	service := projectServiceStub{}

	logger := slog.New(
		slog.NewTextHandler(io.Discard, nil),
	)

	application, err := New(
		config.Config{
			DataDir: t.TempDir(),
		},
		logger,
		database,
		service,
		captureServiceStub{},
		lifeAreasServiceStub{},
		goalsServiceStub{},
	)
	if err != nil {
		t.Fatalf("construct application: %v", err)
	}

	return application, database, service
}

func TestNewRequiresDataDirectory(t *testing.T) {
	database := &testCloser{}

	_, err := New(
		config.Config{},
		slog.Default(),
		database,
		projectServiceStub{},
		captureServiceStub{},
		lifeAreasServiceStub{},
		goalsServiceStub{},
	)

	if err == nil {
		t.Fatal("expected data directory validation error")
	}
}

func TestNewRequiresLogger(t *testing.T) {
	_, err := New(
		config.Config{
			DataDir: t.TempDir(),
		},
		nil,
		&testCloser{},
		projectServiceStub{},
		captureServiceStub{},
		lifeAreasServiceStub{},
		goalsServiceStub{},
	)

	if err == nil {
		t.Fatal("expected logger validation error")
	}
}

func TestNewRequiresDatabase(t *testing.T) {
	_, err := New(
		config.Config{
			DataDir: t.TempDir(),
		},
		slog.Default(),
		nil,
		projectServiceStub{},
		captureServiceStub{},
		lifeAreasServiceStub{},
		goalsServiceStub{},
	)

	if err == nil {
		t.Fatal("expected database validation error")
	}
}

func TestNewRequiresProjectService(t *testing.T) {
	_, err := New(
		config.Config{
			DataDir: t.TempDir(),
		},
		slog.Default(),
		&testCloser{},
		nil,
		captureServiceStub{},
		lifeAreasServiceStub{},
		goalsServiceStub{},
	)

	if err == nil {
		t.Fatal("expected project service validation error")
	}
}

func TestNewRequiresCaptureService(t *testing.T) {
	_, err := New(
		config.Config{
			DataDir: t.TempDir(),
		},
		slog.Default(),
		&testCloser{},
		projectServiceStub{},
		nil,
		lifeAreasServiceStub{},
		goalsServiceStub{},
	)

	if err == nil {
		t.Fatal("expected capture service validation error")
	}
}

func TestNewRequiresLifeAreasService(t *testing.T) {
	_, err := New(
		config.Config{
			DataDir: t.TempDir(),
		},
		slog.Default(),
		&testCloser{},
		projectServiceStub{},
		captureServiceStub{},
		nil,
		goalsServiceStub{},
	)

	if err == nil {
		t.Fatal("expected life areas service validation error")
	}
}

func TestNewRequiresGoalsService(t *testing.T) {
	_, err := New(
		config.Config{
			DataDir: t.TempDir(),
		},
		slog.Default(),
		&testCloser{},
		projectServiceStub{},
		captureServiceStub{},
		lifeAreasServiceStub{},
		nil,
	)

	if err == nil {
		t.Fatal("expected goals service validation error")
	}
}

func TestCaptureReturnsInjectedService(t *testing.T) {
	application, _, _ := newTestApplication(t)

	if application.Capture() == nil {
		t.Fatal("application did not expose capture service")
	}
}

func TestProjectsReturnsInjectedService(t *testing.T) {
	application, _, service := newTestApplication(t)

	if application.Projects() != service {
		t.Fatal("application did not return injected project service")
	}
}

func TestLifeAreasReturnsInjectedService(t *testing.T) {
	application, _, _ := newTestApplication(t)

	if application.LifeAreas() == nil {
		t.Fatal("application did not expose life areas service")
	}
}

func TestGoalsReturnsInjectedService(t *testing.T) {
	application, _, _ := newTestApplication(t)

	if application.Goals() == nil {
		t.Fatal("application did not expose goals service")
	}
}

func TestCloseIsIdempotent(t *testing.T) {
	application, database, _ := newTestApplication(t)

	if err := application.Close(); err != nil {
		t.Fatalf("first close: %v", err)
	}

	if err := application.Close(); err != nil {
		t.Fatalf("second close: %v", err)
	}

	if database.calls != 1 {
		t.Fatalf(
			"database close calls = %d, want 1",
			database.calls,
		)
	}
}

func TestClosePreservesUnderlyingError(t *testing.T) {
	expected := errors.New("database close failure")

	database := &testCloser{
		err: expected,
	}

	application, err := New(
		config.Config{
			DataDir: t.TempDir(),
		},
		slog.Default(),
		database,
		projectServiceStub{},
		captureServiceStub{},
		lifeAreasServiceStub{},
		goalsServiceStub{},
	)
	if err != nil {
		t.Fatal(err)
	}

	if err := application.Close(); !errors.Is(err, expected) {
		t.Fatalf(
			"got %v, want underlying close error",
			err,
		)
	}

	if err := application.Close(); !errors.Is(err, expected) {
		t.Fatalf(
			"second close did not preserve original error: %v",
			err,
		)
	}

	if database.calls != 1 {
		t.Fatalf(
			"database close calls = %d, want 1",
			database.calls,
		)
	}
}

func TestRunClosesDatabaseOnCancellation(t *testing.T) {
	application, database, _ := newTestApplication(t)

	ctx, cancel := context.WithCancel(
		context.Background(),
	)
	cancel()

	err := application.Run(ctx)

	if !errors.Is(err, context.Canceled) {
		t.Fatalf(
			"got %v, want context.Canceled",
			err,
		)
	}

	if database.calls != 1 {
		t.Fatalf(
			"database close calls = %d, want 1",
			database.calls,
		)
	}
}

func TestInitializeCreatesDataDirectory(t *testing.T) {
	root := t.TempDir()

	dataDir := root + string(os.PathSeparator) + "nested" +
		string(os.PathSeparator) + "finishline"

	application, err := New(
		config.Config{
			DataDir: dataDir,
		},
		slog.Default(),
		&testCloser{},
		projectServiceStub{},
		captureServiceStub{},
		lifeAreasServiceStub{},
		goalsServiceStub{},
	)
	if err != nil {
		t.Fatal(err)
	}

	if err := application.initialize(
		context.Background(),
	); err != nil {
		t.Fatalf("initialize application: %v", err)
	}

	info, err := os.Stat(dataDir)
	if err != nil {
		t.Fatalf("data directory was not created: %v", err)
	}

	if !info.IsDir() {
		t.Fatal("application data path is not a directory")
	}
}

func TestApplicationExposesPublicProjectServiceContract(t *testing.T) {
	application, _, _ := newTestApplication(t)

	service := application.Projects()

	_, err := service.GetProject(
		context.Background(),
		id.UUID{},
	)

	if !errors.Is(err, ports.ErrProjectNotFound) {
		t.Fatalf(
			"got %v, want ErrProjectNotFound",
			err,
		)
	}
}
