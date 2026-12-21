package app

import (
	"context"
	"errors"
	"testing"
	"time"

	task "github.com/ashklucy5/finishline/backend/internal/features/tasks/domain"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/scheduling"
)

type versionTestClock struct {
	at time.Time
}

func (c versionTestClock) Now() time.Time {
	return c.at
}

type versionTestRepository struct {
	values    []scheduling.SchedulePlanVersion
	appendErr error
}

func (r *versionTestRepository) Append(
	ctx context.Context,
	key scheduling.SchedulePlanKey,
	at time.Time,
	s scheduling.ScheduleSnapshot,
) (scheduling.SchedulePlanVersion, error) {
	if r.appendErr != nil {
		return scheduling.SchedulePlanVersion{},
			r.appendErr
	}

	v, err := scheduling.NewSchedulePlanVersion(
		key,
		int64(len(r.values)+1),
		at,
		s,
	)

	if err == nil {
		r.values = append(r.values, v)
	}

	return v, err
}

func (r *versionTestRepository) FindByVersion(
	ctx context.Context,
	key scheduling.SchedulePlanKey,
	version int64,
) (scheduling.SchedulePlanVersion, error) {
	for _, v := range r.values {
		if v.Key() == key && v.Version() == version {
			return v, nil
		}
	}

	return scheduling.SchedulePlanVersion{},
		scheduling.ErrScheduleVersionNotFound
}

func (r *versionTestRepository) Latest(
	ctx context.Context,
	key scheduling.SchedulePlanKey,
) (scheduling.SchedulePlanVersion, error) {
	for i := len(r.values) - 1; i >= 0; i-- {
		if r.values[i].Key() == key {
			return r.values[i], nil
		}
	}

	return scheduling.SchedulePlanVersion{},
		scheduling.ErrScheduleVersionNotFound
}

func (r *versionTestRepository) List(
	ctx context.Context,
	key scheduling.SchedulePlanKey,
	before int64,
	limit int,
) ([]scheduling.SchedulePlanVersion, error) {
	values := make(
		[]scheduling.SchedulePlanVersion,
		0,
	)

	for i := len(r.values) - 1; i >= 0 && len(values) < limit; i-- {
		v := r.values[i]

		if v.Key() == key &&
			(before == 0 || v.Version() < before) {
			values = append(values, v)
		}
	}

	return values, nil
}

func TestProjectScheduleVersionUseCases(t *testing.T) {
	a, graphRepo, _ := newApplicationWithGraphReadModel(t)
	defer a.Close()

	ctx := context.Background()

	key := scheduling.SchedulePlanKey{
		ProjectID: graphRepo.snapshot.ProjectID,
		PlanDate:  "2026-12-09",
		TimeZone:  "Asia/Tokyo",
	}

	at := time.Date(
		2026,
		12,
		9,
		0,
		0,
		0,
		0,
		time.UTC,
	)

	options := SlotPreviewOptions{
		Horizon: scheduling.Interval{
			Start: at,
			End:   at.Add(time.Hour),
		},
		TimeZone: key.TimeZone,
	}

	current, err := task.NewTask(
		graphRepo.snapshot.Tasks[0].ID,
		task.TaskCreateParams{
			ProjectID: &key.ProjectID,
			Title:     graphRepo.snapshot.Tasks[0].Title,
		},
		at,
	)
	if err != nil {
		t.Fatal(err)
	}

	a.taskService = nextActionTaskReader{
		task: current,
	}

	a.taskRelationships = nextActionRelationships{}
	a.availabilityService = snapshotAvailability{}
	a.calendarService = snapshotCalendar{}

	r := &versionTestRepository{}

	c := versionTestClock{
		at: at,
	}

	if err := a.SetScheduleVersions(r, c); err != nil {
		t.Fatal(err)
	}

	if err := a.SetScheduleVersions(r, c); err == nil {
		t.Fatal("duplicate installation accepted")
	}

	for i := int64(1); i <= 2; i++ {
		v, err := a.CreateProjectScheduleVersion(
			ctx,
			key,
			options,
		)

		if err != nil ||
			v.Version() != i ||
			!v.CreatedAt().Equal(at) {
			t.Fatal(
				"create failed",
				v.Version(),
				err,
			)
		}
	}

	v, err := a.GetProjectScheduleVersion(
		ctx,
		key,
		1,
	)
	if err != nil || v.Version() != 1 {
		t.Fatal("get failed", err)
	}

	v, err = a.LatestProjectScheduleVersion(
		ctx,
		key,
	)
	if err != nil || v.Version() != 2 {
		t.Fatal("latest failed", err)
	}

	page, err := a.ListProjectScheduleVersions(
		ctx,
		key,
		2,
		1,
	)
	if err != nil ||
		len(page) != 1 ||
		page[0].Version() != 1 {
		t.Fatal("list failed", err)
	}

	// Simulate a persistence failure after a valid preview.
	r.appendErr = errors.New(
		"injected persistence failure",
	)

	if _, err := a.CreateProjectScheduleVersion(
		ctx,
		key,
		options,
	); !errors.Is(err, r.appendErr) {
		t.Fatal("expected repository failure", err)
	}

	if len(r.values) != 2 {
		t.Fatal("failed append changed history")
	}

	// Remove live scheduling dependencies.
	// Historical reads and comparisons must still work.
	a.graphReadModel = nil
	a.taskService = nil
	a.availabilityService = nil
	a.calendarService = nil

	compared, err := a.CompareProjectScheduleVersions(
		ctx,
		key,
		1,
		2,
	)
	if err != nil ||
		len(compared.Tasks) != 0 ||
		compared.BaselineVersion != 1 ||
		compared.TargetVersion != 2 {
		t.Fatal("compare failed", err)
	}

	if _, err := a.CompareProjectScheduleVersions(
		ctx,
		key,
		1,
		99,
	); !errors.Is(
		err,
		scheduling.ErrScheduleVersionNotFound,
	) {
		t.Fatal(err)
	}

	if len(r.values) != 2 {
		t.Fatal("historical reads changed repository")
	}
}

func TestScheduleVersionUseCaseErrors(t *testing.T) {
	a, graphRepo, _ := newApplicationWithGraphReadModel(t)
	defer a.Close()

	ctx := context.Background()

	key := scheduling.SchedulePlanKey{
		ProjectID: graphRepo.snapshot.ProjectID,
		PlanDate:  "2026-12-09",
		TimeZone:  "Asia/Tokyo",
	}

	if _, err := a.LatestProjectScheduleVersion(
		ctx,
		key,
	); !errors.Is(
		err,
		ErrScheduleVersionsUnavailable,
	) {
		t.Fatal(err)
	}

	r := &versionTestRepository{}

	c := versionTestClock{
		at: time.Now(),
	}

	if err := a.SetScheduleVersions(nil, c); err == nil {
		t.Fatal("nil repo accepted")
	}

	if err := a.SetScheduleVersions(r, nil); err == nil {
		t.Fatal("nil clock accepted")
	}

	if err := a.SetScheduleVersions(r, c); err != nil {
		t.Fatal(err)
	}

	if _, err := a.CreateProjectScheduleVersion(
		ctx,
		key,
		SlotPreviewOptions{},
	); err == nil {
		t.Fatal("invalid preview accepted")
	}

	if len(r.values) != 0 {
		t.Fatal("failed preview appended a version")
	}

	if _, err := a.GetProjectScheduleVersion(
		ctx,
		key,
		0,
	); !errors.Is(
		err,
		scheduling.ErrInvalidScheduleVersion,
	) {
		t.Fatal(err)
	}

	if _, err := a.ListProjectScheduleVersions(
		ctx,
		key,
		0,
		0,
	); !errors.Is(
		err,
		scheduling.ErrInvalidScheduleVersionPage,
	) {
		t.Fatal(err)
	}

	cancelled, cancel := context.WithCancel(ctx)
	cancel()

	if _, err := a.LatestProjectScheduleVersion(
		cancelled,
		key,
	); !errors.Is(
		err,
		context.Canceled,
	) {
		t.Fatal(err)
	}

	if _, err := a.LatestProjectScheduleVersion(
		ctx,
		scheduling.SchedulePlanKey{},
	); !errors.Is(
		err,
		scheduling.ErrInvalidSchedulePlanKey,
	) {
		t.Fatal(err)
	}
}
