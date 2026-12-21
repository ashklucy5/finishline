package sqlite_test

import (
	"context"
	"crypto/rand"
	"errors"
	"io"
	"log/slog"
	"math"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/intelligence/scheduling"
	versionsqlite "github.com/ashklucy5/finishline/backend/internal/intelligence/scheduling/infrastructure/sqlite"
	"github.com/ashklucy5/finishline/backend/internal/platform/database/migrator"
	platformsqlite "github.com/ashklucy5/finishline/backend/internal/platform/database/sqlite"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type fixture struct {
	db   *platformsqlite.Database
	repo *versionsqlite.Repository
	key  scheduling.SchedulePlanKey
	now  time.Time
}

func newFixture(t *testing.T) *fixture {
	t.Helper()

	ctx := context.Background()

	key := make([]byte, 32)

	if _, err := rand.Read(key); err != nil {
		t.Fatal(err)
	}

	db, err := platformsqlite.Open(
		ctx,
		platformsqlite.Config{
			Path: filepath.Join(
				t.TempDir(),
				"versions.db",
			),
			Key:            key,
			ReaderPoolSize: 2,
			BusyTimeout:    5 * time.Second,
		},
	)

	clear(key)

	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Error(err)
		}
	})

	logger := slog.New(
		slog.NewTextHandler(io.Discard, nil),
	)

	if _, err := migrator.Apply(
		ctx,
		db.Writer(),
		logger,
	); err != nil {
		t.Fatal(err)
	}

	repo, err := versionsqlite.NewRepository(
		db.Writer(),
		db.Reader(),
	)
	if err != nil {
		t.Fatal(err)
	}

	now := time.Date(
		2026,
		time.December,
		9,
		0,
		0,
		0,
		123456789,
		time.UTC,
	)

	f := &fixture{
		db:   db,
		repo: repo,
		now:  now,
	}

	f.key = scheduling.SchedulePlanKey{
		ProjectID: f.createProject(t),
		PlanDate:  "2026-12-09",
		TimeZone:  "Asia/Tokyo",
	}

	return f
}

func (f *fixture) createProject(
	t *testing.T,
) id.UUID {
	t.Helper()

	projectID, err := id.NewUUIDv7At(f.now)
	if err != nil {
		t.Fatal(err)
	}

	const query = `
		INSERT INTO projects (
			id,
			title,
			created_at_ms,
			updated_at_ms
		)
		VALUES (?, 'Schedule fixture', ?, ?)
	`

	_, err = f.db.Writer().ExecContext(
		context.Background(),
		query,
		projectID.Bytes(),
		f.now.UnixMilli(),
		f.now.UnixMilli(),
	)
	if err != nil {
		t.Fatal(err)
	}

	return projectID
}

func snapshot(
	t *testing.T,
	key scheduling.SchedulePlanKey,
	revision int64,
) scheduling.ScheduleSnapshot {
	t.Helper()

	loc, err := time.LoadLocation(key.TimeZone)
	if err != nil {
		t.Fatal(err)
	}

	start, err := time.ParseInLocation(
		"2006-01-02",
		key.PlanDate,
		loc,
	)
	if err != nil {
		t.Fatal(err)
	}

	return scheduling.ScheduleSnapshot{
		ProjectID:        key.ProjectID,
		GraphRevision:    revision,
		AlgorithmVersion: scheduling.ScheduleAlgorithmVersion,
		PriorityVersion:  scheduling.PriorityPolicyVersion,
		Horizon: scheduling.Interval{
			Start: start,
			End:   start.AddDate(0, 0, 1),
		},
	}
}

func (f *fixture) append(
	t *testing.T,
	key scheduling.SchedulePlanKey,
	revision int64,
) scheduling.SchedulePlanVersion {
	t.Helper()

	value, err := f.repo.Append(
		context.Background(),
		key,
		f.now,
		snapshot(t, key, revision),
	)
	if err != nil {
		t.Fatal(err)
	}

	return value
}

func TestScheduleVersionRepositoryHistory(
	t *testing.T,
) {
	f := newFixture(t)
	ctx := context.Background()

	if _, err := f.repo.Latest(
		ctx,
		f.key,
	); !errors.Is(
		err,
		scheduling.ErrScheduleVersionNotFound,
	) {
		t.Fatal(err)
	}

	first := f.append(t, f.key, 1)
	second := f.append(t, f.key, 2)
	third := f.append(t, f.key, 3)

	if first.Version() != 1 ||
		second.Version() != 2 ||
		third.Version() != 3 {
		t.Fatal("incorrect sequence")
	}

	stored, err := f.repo.FindByVersion(
		ctx,
		f.key,
		1,
	)
	if err != nil {
		t.Fatal(err)
	}

	if stored.Key() != f.key ||
		stored.SnapshotJSON() != first.SnapshotJSON() ||
		stored.SnapshotFormat() != first.SnapshotFormat() ||
		!stored.CreatedAt().Equal(
			f.now.Truncate(time.Millisecond),
		) {
		t.Fatal("historical version changed")
	}

	latest, err := f.repo.Latest(
		ctx,
		f.key,
	)
	if err != nil || latest.Version() != 3 {
		t.Fatal("incorrect latest version", err)
	}

	page, err := f.repo.List(
		ctx,
		f.key,
		0,
		2,
	)
	if err != nil ||
		len(page) != 2 ||
		page[0].Version() != 3 ||
		page[1].Version() != 2 {
		t.Fatal("incorrect first page", err)
	}

	// New versions must not shift the next page.
	f.append(t, f.key, 4)

	page, err = f.repo.List(
		ctx,
		f.key,
		2,
		2,
	)
	if err != nil ||
		len(page) != 1 ||
		page[0].Version() != 1 {
		t.Fatal("incorrect cursor page", err)
	}

	page, err = f.repo.List(
		ctx,
		f.key,
		1,
		2,
	)
	if err != nil || len(page) != 0 {
		t.Fatal("expected empty page", err)
	}

	// Each project/date/timezone combination owns
	// an independent version sequence.
	otherKeys := []scheduling.SchedulePlanKey{
		{
			ProjectID: f.key.ProjectID,
			PlanDate:  "2026-12-10",
			TimeZone:  f.key.TimeZone,
		},
		{
			ProjectID: f.key.ProjectID,
			PlanDate:  f.key.PlanDate,
			TimeZone:  "UTC",
		},
		{
			ProjectID: f.createProject(t),
			PlanDate:  f.key.PlanDate,
			TimeZone:  f.key.TimeZone,
		},
	}

	for _, other := range otherKeys {
		value := f.append(t, other, 1)

		if value.Version() != 1 {
			t.Fatal("sequence not independent")
		}
	}
}

func TestScheduleVersionRepositoryConcurrentAppend(
	t *testing.T,
) {
	f := newFixture(t)

	const count = 12

	ctx := context.Background()

	s := snapshot(t, f.key, 1)

	var wg sync.WaitGroup

	errs := make(chan error, count)

	for i := 0; i < count; i++ {
		wg.Add(1)

		go func() {
			defer wg.Done()

			_, err := f.repo.Append(
				ctx,
				f.key,
				f.now,
				s,
			)

			errs <- err
		}()
	}

	wg.Wait()
	close(errs)

	for err := range errs {
		if err != nil {
			t.Fatal(err)
		}
	}

	page, err := f.repo.List(
		ctx,
		f.key,
		0,
		count,
	)

	if err != nil || len(page) != count {
		t.Fatal("missing versions", err)
	}

	for i, value := range page {
		expected := int64(count - i)

		if value.Version() != expected {
			t.Fatal(
				"non-contiguous sequence",
				value.Version(),
			)
		}
	}
}

func TestScheduleVersionRepositoryRollback(
	t *testing.T,
) {
	f := newFixture(t)
	ctx := context.Background()

	f.append(t, f.key, 1)

	// Test-only failure injection.
	// Never add this trigger to the real schema.
	const createTrigger = `
		CREATE TRIGGER reject_schedule_test
		BEFORE INSERT ON schedule_plan_versions
		BEGIN
			SELECT RAISE(ABORT, 'injected failure');
		END;
	`

	_, err := f.db.Writer().ExecContext(
		ctx,
		createTrigger,
	)
	if err != nil {
		t.Fatal(err)
	}

	_, err = f.repo.Append(
		ctx,
		f.key,
		f.now,
		snapshot(t, f.key, 2),
	)
	if err == nil {
		t.Fatal("expected insert failure")
	}

	latest, err := f.repo.Latest(
		ctx,
		f.key,
	)

	if err != nil || latest.Version() != 1 {
		t.Fatal("failed append changed history", err)
	}

	_, err = f.db.Writer().ExecContext(
		ctx,
		`DROP TRIGGER reject_schedule_test`,
	)
	if err != nil {
		t.Fatal(err)
	}

	value := f.append(t, f.key, 2)

	if value.Version() != 2 {
		t.Fatal("failed append consumed version")
	}

	// A snapshot cannot reference a nonexistent project.
	missing := f.key
	missing.ProjectID = id.UUID{99}

	_, err = f.repo.Append(
		ctx,
		missing,
		f.now,
		snapshot(t, missing, 1),
	)

	if err == nil {
		t.Fatal("expected foreign key failure")
	}

	if _, err = f.repo.Latest(
		ctx,
		missing,
	); !errors.Is(
		err,
		scheduling.ErrScheduleVersionNotFound,
	) {
		t.Fatal(err)
	}
}

func TestScheduleVersionRepositoryValidation(
	t *testing.T,
) {
	f := newFixture(t)
	ctx := context.Background()

	s := snapshot(t, f.key, 1)

	if _, err := versionsqlite.NewRepository(
		nil,
		f.db.Reader(),
	); err == nil {
		t.Fatal("nil writer accepted")
	}

	if _, err := versionsqlite.NewRepository(
		f.db.Writer(),
		nil,
	); err == nil {
		t.Fatal("nil reader accepted")
	}

	if _, err := f.repo.FindByVersion(
		ctx,
		f.key,
		0,
	); !errors.Is(
		err,
		scheduling.ErrInvalidScheduleVersion,
	) {
		t.Fatal(err)
	}

	if _, err := f.repo.List(
		ctx,
		f.key,
		-1,
		1,
	); !errors.Is(
		err,
		scheduling.ErrInvalidScheduleVersionPage,
	) {
		t.Fatal(err)
	}

	for _, limit := range []int{0, 201} {
		if _, err := f.repo.List(
			ctx,
			f.key,
			0,
			limit,
		); !errors.Is(
			err,
			scheduling.ErrInvalidScheduleVersionPage,
		) {
			t.Fatal(err)
		}
	}

	cancelled, cancel := context.WithCancel(ctx)
	cancel()

	if _, err := f.repo.Append(
		cancelled,
		f.key,
		f.now,
		s,
	); !errors.Is(
		err,
		context.Canceled,
	) {
		t.Fatal(err)
	}

	s.GraphRevision = 0

	if _, err := f.repo.Append(
		ctx,
		f.key,
		f.now,
		s,
	); !errors.Is(
		err,
		scheduling.ErrInvalidScheduleSnapshot,
	) {
		t.Fatal(err)
	}

	value := f.append(t, f.key, 1)

	if value.Version() != 1 {
		t.Fatal("invalid append consumed version")
	}

	// Test-only corruption of stored data.
	// The repository must reject the corrupted snapshot.
	const corruptSnapshot = `
		UPDATE schedule_plan_versions
		SET snapshot_json = '{}'
		WHERE project_id = ?
	`

	_, err := f.db.Writer().ExecContext(
		ctx,
		corruptSnapshot,
		f.key.ProjectID.Bytes(),
	)
	if err != nil {
		t.Fatal(err)
	}

	if _, err = f.repo.Latest(
		ctx,
		f.key,
	); !errors.Is(
		err,
		scheduling.ErrInvalidScheduleSnapshot,
	) {
		t.Fatal(err)
	}

	if _, err = f.repo.List(
		ctx,
		f.key,
		0,
		10,
	); !errors.Is(
		err,
		scheduling.ErrInvalidScheduleSnapshot,
	) {
		t.Fatal(err)
	}

	const unsupportedFormat = `
		UPDATE schedule_plan_versions
		SET snapshot_format = 2
		WHERE project_id = ?
	`

	_, err = f.db.Writer().ExecContext(
		ctx,
		unsupportedFormat,
		f.key.ProjectID.Bytes(),
	)
	if err != nil {
		t.Fatal(err)
	}

	if _, err = f.repo.FindByVersion(
		ctx,
		f.key,
		1,
	); !errors.Is(
		err,
		scheduling.ErrUnsupportedScheduleFormat,
	) {
		t.Fatal(err)
	}
}

func TestScheduleVersionRepositoryOverflow(
	t *testing.T,
) {
	f := newFixture(t)
	ctx := context.Background()

	f.append(t, f.key, 1)

	const exhaustSequence = `
		UPDATE schedule_plan_versions
		SET version = ?
		WHERE project_id = ?
	`

	_, err := f.db.Writer().ExecContext(
		ctx,
		exhaustSequence,
		int64(math.MaxInt64),
		f.key.ProjectID.Bytes(),
	)
	if err != nil {
		t.Fatal(err)
	}

	_, err = f.repo.Append(
		ctx,
		f.key,
		f.now,
		snapshot(t, f.key, 1),
	)

	if !errors.Is(
		err,
		scheduling.ErrScheduleVersionExhausted,
	) {
		t.Fatal(err)
	}
}
