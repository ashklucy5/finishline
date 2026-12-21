package sqlite

import (
	"context"
	"crypto/rand"
	"errors"
	"io"
	"log/slog"
	"path/filepath"
	"sync"
	"testing"
	"time"

	task "github.com/ashklucy5/finishline/backend/internal/features/tasks/domain"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/graph"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/graph/readmodel"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/rescheduling"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/scheduling"
	"github.com/ashklucy5/finishline/backend/internal/platform/database/migrator"
	platformsqlite "github.com/ashklucy5/finishline/backend/internal/platform/database/sqlite"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type fixture struct {
	db   *platformsqlite.Database
	repo *Repository

	baseline scheduling.SchedulePlanVersion

	in rescheduling.ReplanInput
}

func newFixture(t *testing.T) *fixture {
	t.Helper()

	ctx := context.Background()

	secret := make([]byte, 32)

	if _, err := rand.Read(secret); err != nil {
		t.Fatal(err)
	}

	db, err := platformsqlite.Open(
		ctx,
		platformsqlite.Config{
			Path: filepath.Join(
				t.TempDir(),
				"replan.db",
			),
			Key:            secret,
			ReaderPoolSize: 2,
			BusyTimeout:    5 * time.Second,
		},
	)

	clear(secret)

	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Error(err)
		}
	})

	if _, err := migrator.Apply(
		ctx,
		db.Writer(),
		slog.New(
			slog.NewTextHandler(
				io.Discard,
				nil,
			),
		),
	); err != nil {
		t.Fatal(err)
	}

	repo, err := NewRepository(
		db.Writer(),
	)
	if err != nil {
		t.Fatal(err)
	}

	f := &fixture{
		db:   db,
		repo: repo,
	}

	start := time.Date(
		2026,
		12,
		14,
		0,
		0,
		0,
		0,
		time.UTC,
	)

	at := func(n int) time.Time {
		return start.Add(
			time.Duration(n) * time.Minute,
		)
	}

	window := func(a, b int) scheduling.Interval {
		return scheduling.Interval{
			Start: at(a),
			End:   at(b),
		}
	}

	project := id.UUID{1}
	taskID := id.UUID{2}
	ruleID := id.UUID{3}

	key := scheduling.SchedulePlanKey{
		ProjectID: project,
		PlanDate:  "2026-12-14",
		TimeZone:  "Asia/Tokyo",
	}

	f.exec(
		t,
		`
		INSERT INTO projects (
			id,
			title,
			created_at_ms,
			updated_at_ms
		)
		VALUES (?, 'Fixture', ?, ?)
		`,
		project.Bytes(),
		start.UnixMilli(),
		start.UnixMilli(),
	)

	f.exec(
		t,
		`
		INSERT INTO tasks (
			id,
			project_id,
			title,
			estimate_minutes,
			created_at_ms,
			updated_at_ms
		)
		VALUES (?, ?, 'Draft', 20, ?, ?)
		`,
		taskID.Bytes(),
		project.Bytes(),
		start.UnixMilli(),
		start.UnixMilli(),
	)

	f.exec(
		t,
		`
		INSERT INTO availability_rules (
			id,
			weekday,
			start_time,
			end_time,
			timezone,
			effective_from,
			created_at_ms,
			updated_at_ms
		)
		VALUES (
			?,
			1,
			'09:00',
			'11:00',
			'Asia/Tokyo',
			'2026-12-14',
			?,
			?
		)
		`,
		ruleID.Bytes(),
		start.UnixMilli(),
		start.UnixMilli(),
	)

	entity, err := task.NewTask(
		taskID,
		task.TaskCreateParams{
			ProjectID: &project,
			Title:     "Draft",
		},
		start,
	)
	if err != nil {
		t.Fatal(err)
	}

	estimate, err := task.NewLikelyDurationEstimate(
		20,
	)
	if err != nil {
		t.Fatal(err)
	}

	work := []scheduling.SlotTask{
		{
			Candidate: scheduling.PriorityCandidate{
				Task: entity,
			},
			Estimate: estimate,
		},
	}

	horizon := window(0, 120)

	decisions, err := scheduling.PlanSlots(
		ctx,
		horizon,
		[]scheduling.Interval{
			horizon,
		},
		work,
		nil,
	)
	if err != nil {
		t.Fatal(err)
	}

	report, err := scheduling.BuildFeasibilityReport(
		[]scheduling.Interval{horizon},
		[]scheduling.Interval{horizon},
		work,
		nil,
		decisions,
		scheduling.FocusPolicy{},
	)
	if err != nil {
		t.Fatal(err)
	}

	snapshot, err := scheduling.BuildScheduleSnapshot(
		key,
		1,
		horizon,
		scheduling.FocusPolicy{},
		[]scheduling.Interval{horizon},
		[]scheduling.Interval{horizon},
		work,
		decisions,
		report,
	)
	if err != nil {
		t.Fatal(err)
	}

	f.baseline, err = scheduling.NewSchedulePlanVersion(
		key,
		1,
		start,
		snapshot,
	)
	if err != nil {
		t.Fatal(err)
	}

	f.exec(
		t,
		`
		INSERT INTO schedule_plan_versions (
			project_id,
			plan_date,
			time_zone,
			version,
			created_at_ms,
			snapshot_format,
			snapshot_json
		)
		VALUES (?, ?, ?, 1, ?, 1, ?)
		`,
		project.Bytes(),
		key.PlanDate,
		key.TimeZone,
		start.UnixMilli(),
		f.baseline.SnapshotJSON(),
	)

	g, err := graph.NewGraph(
		[]graph.Node{
			{ID: taskID},
		},
		nil,
	)
	if err != nil {
		t.Fatal(err)
	}

	f.in = rescheduling.ReplanInput{
		Current: &readmodel.Snapshot{
			ReadModelVersion: readmodel.ReadModelVersion,
			ProjectID:        project,
			GraphRevision:    1,

			Project: readmodel.ProjectNode{
				ID:       project,
				Revision: 1,
			},

			Graph: g,

			Tasks: []readmodel.TaskNode{
				{
					ID:         taskID,
					Title:      "Draft",
					GraphState: graph.NodePending,
					Revision:   1,
				},
			},
		},

		Observation: rescheduling.MissedWork{
			TaskID:        taskID,
			ObservedAt:    at(30),
			RemainingWork: 20 * time.Minute,
		},

		Horizon: window(40, 120),

		Working: []scheduling.Interval{
			window(40, 120),
		},

		Free: []scheduling.Interval{
			window(40, 120),
		},

		Work: work,
	}

	return f
}

func (f *fixture) exec(
	t *testing.T,
	query string,
	args ...any,
) {
	t.Helper()

	if _, err := f.db.Writer().ExecContext(
		context.Background(),
		query,
		args...,
	); err != nil {
		t.Fatal(err)
	}
}

func (f *fixture) draft(
	t *testing.T,
) (
	rescheduling.Proposal,
	rescheduling.ApprovalCommand,
) {
	t.Helper()

	ctx := context.Background()

	source, err := f.repo.CaptureSource(
		ctx,
		f.baseline.Key(),
	)
	if err != nil {
		t.Fatal(err)
	}

	p, err := rescheduling.BuildProposal(
		ctx,
		f.baseline,
		source,
		f.in,
		f.in.Observation.ObservedAt,
	)
	if err != nil {
		t.Fatal(err)
	}

	d, err := p.Document()

	if err != nil ||
		d.DeadlineRisk == nil {

		t.Fatal(
			"risk projection missing",
			err,
		)
	}

	return p, rescheduling.ApprovalCommand{
		ProposalID:     d.ID,
		ExpectedDigest: p.Digest(),
		Strategy:       rescheduling.StrategyDeadlineFirst,
		Actor:          "local-user",
		Reason:         "recover missed work",

		ApprovedAt: d.CreatedAt.Add(
			time.Minute,
		),
	}
}

func (f *fixture) counts(
	t *testing.T,
	versions int,
	approvals int,
) {
	t.Helper()

	ctx := context.Background()

	var n, m int

	if err := f.db.Reader().QueryRowContext(
		ctx,
		`
		SELECT count(*)
		FROM schedule_plan_versions
		`,
	).Scan(&n); err != nil {
		t.Fatal(err)
	}

	if err := f.db.Reader().QueryRowContext(
		ctx,
		`
		SELECT count(*)
		FROM domain_events
		WHERE event_type = ?
		`,
		approvedEvent,
	).Scan(&m); err != nil {
		t.Fatal(err)
	}

	if n != versions || m != approvals {
		t.Fatalf(
			"versions %d, approvals %d; want %d, %d",
			n,
			m,
			versions,
			approvals,
		)
	}
}

func TestApprovalAtomicRollbackAndRetry(
	t *testing.T,
) {
	f := newFixture(t)

	ctx := context.Background()

	p, c := f.draft(t)

	if err := f.repo.SaveProposal(
		ctx,
		p,
	); err != nil {
		t.Fatal(err)
	}

	// Repeated draft saves must be idempotent.
	if err := f.repo.SaveProposal(
		ctx,
		p,
	); err != nil {
		t.Fatal(err)
	}

	stored, err := f.repo.GetProposal(
		ctx,
		c.ProposalID,
	)

	if err != nil ||
		stored.JSON() != p.JSON() {

		t.Fatal(
			"draft round trip",
			err,
		)
	}

	// Generating and saving a proposal does not
	// create an approved schedule.
	f.counts(t, 1, 0)

	// Fail only the approval history insert,
	// after the schedule append.
	//
	// This is test-only failure injection.
	f.exec(
		t,
		`
		CREATE TRIGGER fail_approval
		BEFORE INSERT ON domain_events
		WHEN NEW.event_type = 'schedule.rescheduling_approved'
		BEGIN
			SELECT RAISE(ABORT, 'injected failure');
		END
		`,
	)

	if _, err := f.repo.Approve(
		ctx,
		c,
	); err == nil {
		t.Fatal("expected injected failure")
	}

	// Both operations must have rolled back.
	f.counts(t, 1, 0)

	f.exec(
		t,
		`DROP TRIGGER fail_approval`,
	)

	// Concurrent approval retries must create
	// exactly one new version and history event.
	const n = 6

	var wg sync.WaitGroup

	type outcome struct {
		result rescheduling.ApprovalResult
		err    error
	}

	results := make(
		chan outcome,
		n,
	)

	for i := 0; i < n; i++ {
		wg.Add(1)

		go func() {
			defer wg.Done()

			r, err := f.repo.Approve(
				ctx,
				c,
			)

			results <- outcome{
				r,
				err,
			}
		}()
	}

	wg.Wait()

	close(results)

	created := 0

	for o := range results {
		if o.err != nil ||
			o.result.Version != 2 {

			t.Fatal(
				o.err,
				o.result,
			)
		}

		if !o.result.AlreadyApproved {
			created++
		}
	}

	if created != 1 {
		t.Fatal(
			"expected exactly one approval",
			created,
		)
	}

	f.counts(t, 2, 1)

	var original string

	if err := f.db.Reader().QueryRowContext(
		ctx,
		`
		SELECT snapshot_json
		FROM schedule_plan_versions
		WHERE version = 1
		`,
	).Scan(&original); err != nil ||
		original != f.baseline.SnapshotJSON() {

		t.Fatal(
			"baseline changed",
			err,
		)
	}

	// The committed version must match exactly
	// the reviewed candidate.
	_, selected, err := p.SelectForApproval(c)
	if err != nil {
		t.Fatal(err)
	}

	expected, err := scheduling.NewSchedulePlanVersion(
		f.baseline.Key(),
		2,
		c.ApprovedAt,
		selected,
	)
	if err != nil {
		t.Fatal(err)
	}

	var saved string

	if err := f.db.Reader().QueryRowContext(
		ctx,
		`
		SELECT snapshot_json
		FROM schedule_plan_versions
		WHERE version = 2
		`,
	).Scan(&saved); err != nil ||
		saved != expected.SnapshotJSON() {

		t.Fatal(
			"approved version differs",
			err,
		)
	}

	// Retry after the original planning horizon
	// has expired must still return the same result.
	c.ApprovedAt = c.ApprovedAt.Add(
		24 * time.Hour,
	)

	r, err := f.repo.Approve(
		ctx,
		c,
	)

	if err != nil ||
		!r.AlreadyApproved ||
		r.Version != 2 {

		t.Fatal(
			"retry failed",
			err,
		)
	}

	// Approving the same proposal with a different
	// strategy must not create another version.
	c.Strategy =
		rescheduling.StrategyAffectedFirst

	if _, err := f.repo.Approve(
		ctx,
		c,
	); !errors.Is(
		err,
		rescheduling.ErrAlreadyApproved,
	) {
		t.Fatal(err)
	}

	f.counts(t, 2, 1)
}

func TestApprovalRejectsStaleSources(
	t *testing.T,
) {
	for _, tc := range []struct {
		name   string
		change func(*testing.T, *fixture)
	}{
		{
			"task",

			func(t *testing.T, f *fixture) {
				f.exec(
					t,
					`
					UPDATE tasks
					SET title = 'Edited',
					    revision = revision + 1
					`,
				)
			},
		},
		{
			"calendar insertion",

			func(t *testing.T, f *fixture) {
				at := f.in.Horizon.Start.UnixMilli()

				blockID := id.UUID{4}

				f.exec(
					t,
					`
					INSERT INTO calendar_blocks (
						id,
						title,
						block_type,
						start_at_ms,
						end_at_ms,
						time_zone,
						created_at_ms,
						updated_at_ms
					)
					VALUES (
						?,
						'Appointment',
						'external_commitment',
						?,
						?,
						'Asia/Tokyo',
						?,
						?
					)
					`,
					blockID.Bytes(),
					at,
					at+60000,
					at,
					at,
				)
			},
		},
		{
			"availability deletion",

			func(t *testing.T, f *fixture) {
				f.exec(
					t,
					`DELETE FROM availability_rules`,
				)
			},
		},
		{
			"new version",

			func(t *testing.T, f *fixture) {
				f.exec(
					t,
					`
					INSERT INTO schedule_plan_versions
					SELECT
						project_id,
						plan_date,
						time_zone,
						2,
						created_at_ms,
						snapshot_format,
						snapshot_json
					FROM schedule_plan_versions
					WHERE version = 1
					`,
				)
			},
		},
	} {
		t.Run(
			tc.name,
			func(t *testing.T) {
				f := newFixture(t)

				ctx := context.Background()

				p, c := f.draft(t)

				if err := f.repo.SaveProposal(
					ctx,
					p,
				); err != nil {
					t.Fatal(err)
				}

				pending, _ := f.draft(t)

				tc.change(t, f)

				// Source changes between calculation
				// and saving must reject the proposal.
				if err := f.repo.SaveProposal(
					ctx,
					pending,
				); !errors.Is(
					err,
					rescheduling.ErrStaleProposal,
				) {
					t.Fatal(
						"saved stale draft",
						err,
					)
				}

				// Source changes after saving must
				// reject subsequent approval.
				if _, err := f.repo.Approve(
					ctx,
					c,
				); !errors.Is(
					err,
					rescheduling.ErrStaleProposal,
				) {
					t.Fatal(
						"approved stale draft",
						err,
					)
				}

				n := 1

				if tc.name == "new version" {
					n = 2
				}

				f.counts(t, n, 0)
			},
		)
	}
}
