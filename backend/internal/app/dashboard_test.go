package app

import (
	"context"
	"errors"
	"testing"
	"time"

	execution "github.com/ashklucy5/finishline/backend/internal/features/execution/domain"
	execsqlite "github.com/ashklucy5/finishline/backend/internal/features/execution/infrastructure/sqlite"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/graph/readmodel"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

func TestPhase8BDashboardSource(t *testing.T) {
	ctx := context.Background()

	_, db, now := durableFixture(t)

	*now = time.Now().UTC().
		Truncate(time.Millisecond).
		Add(-time.Hour)

	p, other, task, outside :=
		id.UUID{51}, id.UUID{52}, id.UUID{53}, id.UUID{54}

	exec := func(query string, args ...any) {
		t.Helper()

		if _, err := db.Writer().ExecContext(
			ctx,
			query,
			args...,
		); err != nil {
			t.Fatal(err)
		}
	}

	for _, key := range []id.UUID{p, other} {
		exec(
			`INSERT INTO projects(
				id,title,created_at_ms,updated_at_ms
			) VALUES(?,?,?,?)`,
			key.Bytes(),
			"Project",
			now.UnixMilli(),
			now.UnixMilli(),
		)
	}

	for _, pair := range [][2]id.UUID{
		{task, p},
		{outside, other},
	} {
		exec(
			`INSERT INTO tasks(
				id,project_id,title,status,estimate_minutes,
				created_at_ms,updated_at_ms
			) VALUES(?,?,?,'in_progress',120,?,?)`,
			pair[0].Bytes(),
			pair[1].Bytes(),
			"Task",
			now.UnixMilli(),
			now.UnixMilli(),
		)
	}

	repo, err := execsqlite.NewRepository(
		db.Writer(),
		db.Reader(),
		executionTestClock{now},
	)
	if err != nil {
		t.Fatal(err)
	}

	session, err := repo.StartFocus(
		ctx,
		execution.StartFocusCommand{
			TaskID:       task,
			TaskRevision: 1,
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	*now = now.Add(30 * time.Second)

	session, err = repo.ChangeFocus(
		ctx,
		execution.FocusCommand{
			ID:       session.ID,
			Token:    *session.LeaseToken,
			Revision: session.Revision,
			Action:   "end",
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	remaining := 45

	if _, err := repo.ReviewFocus(
		ctx,
		execution.ReviewCommand{
			SessionID:        session.ID,
			Outcome:          "progressed",
			ConfirmedMillis:  30000,
			RemainingMinutes: &remaining,
		},
	); err != nil {
		t.Fatal(err)
	}

	graphRepo, err := readmodel.NewSQLiteRepository(db.Reader())
	if err != nil {
		t.Fatal(err)
	}

	graphService, err := readmodel.NewService(
		graphRepo,
		nil,
		nil,
	)
	if err != nil {
		t.Fatal(err)
	}

	a := &Application{
		graphReadModel: graphService,
	}

	query := readmodel.DashboardQuery{
		ProjectID: &p,
	}

	source, err := graphRepo.LoadDashboardSource(ctx, query)
	if err != nil {
		t.Fatal(err)
	}

	if source.TotalProjects != 1 ||
		len(source.Projects) != 1 ||
		len(source.Projects[0].Tasks) != 1 ||
		source.Tasks.InProgress != 2 ||
		source.Projects[0].Tasks[0].RemainingMinutes == nil ||
		*source.Projects[0].Tasks[0].RemainingMinutes != 45 {
		t.Fatalf("initial dashboard source: %+v", source)
	}

	report, err := a.Dashboard(ctx, query)
	if err != nil ||
		len(report.Projects) != 1 ||
		report.Projects[0].KnownLeafMinutes != 45 ||
		!report.Projects[0].WorkloadComplete {
		t.Fatalf("known effort: %+v %v", report, err)
	}

	// A new unreviewed focus session must invalidate older evidence.
	*now = now.Add(time.Second)

	session, err = repo.StartFocus(
		ctx,
		execution.StartFocusCommand{
			TaskID:       task,
			TaskRevision: 1,
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	*now = now.Add(30 * time.Second)

	session, err = repo.ChangeFocus(
		ctx,
		execution.FocusCommand{
			ID:       session.ID,
			Token:    *session.LeaseToken,
			Revision: session.Revision,
			Action:   "end",
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	after, err := a.Dashboard(ctx, query)

	if err != nil ||
		len(after.Projects) != 1 ||
		after.Projects[0].UnknownEffortTasks != 1 ||
		after.Projects[0].KnownLeafMinutes != 0 ||
		after.Projects[0].WorkloadComplete ||
		after.Projects[0].RemainingCriticalPathMinutes != nil {
		t.Fatalf(
			"new unreviewed session must invalidate prior estimate: %+v %v",
			after,
			err,
		)
	}

	stored, err := repo.GetFocus(ctx, session.ID)

	if err != nil ||
		stored.Status != "ended" ||
		stored.Revision != session.Revision {
		t.Fatalf("dashboard changed source: %+v %v", stored, err)
	}

	all, err := a.Dashboard(
		ctx,
		readmodel.DashboardQuery{
			Limit: 1,
		},
	)

	if err != nil ||
		all.TotalProjects != 2 ||
		all.OmittedProjects != 1 ||
		len(all.Projects) != 1 {
		t.Fatalf("bounded portfolio: %+v %v", all, err)
	}

	unknown := id.UUID{99}

	if _, err := a.Dashboard(
		ctx,
		readmodel.DashboardQuery{
			ProjectID: &unknown,
		},
	); !errors.Is(err, readmodel.ErrProjectNotFound) {
		t.Fatalf("unknown project: %v", err)
	}

	if _, err := a.Dashboard(
		ctx,
		readmodel.DashboardQuery{
			Limit: 51,
		},
	); !errors.Is(err, readmodel.ErrInvalidDashboardQuery) {
		t.Fatalf("invalid limit: %v", err)
	}

	t.Log("PHASE8B_DASHBOARD_SNAPSHOT_SCOPE_REMAINING_EFFORT_READ_ONLY=PASS")
}
