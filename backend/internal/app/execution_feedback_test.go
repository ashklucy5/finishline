package app

import (
	"context"
	"errors"
	"testing"
	"time"

	availability "github.com/ashklucy5/finishline/backend/internal/features/availability"
	availabilitysqlite "github.com/ashklucy5/finishline/backend/internal/features/availability/infrastructure/sqlite"
	calendar "github.com/ashklucy5/finishline/backend/internal/features/calendar"
	calendarsqlite "github.com/ashklucy5/finishline/backend/internal/features/calendar/infrastructure/sqlite"
	d "github.com/ashklucy5/finishline/backend/internal/features/execution/domain"
	execsqlite "github.com/ashklucy5/finishline/backend/internal/features/execution/infrastructure/sqlite"
	taskmodule "github.com/ashklucy5/finishline/backend/internal/features/tasks"
	taskapp "github.com/ashklucy5/finishline/backend/internal/features/tasks/application"
	taskdomain "github.com/ashklucy5/finishline/backend/internal/features/tasks/domain"
	tasksqlite "github.com/ashklucy5/finishline/backend/internal/features/tasks/infrastructure/sqlite"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/estimation"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/graph/readmodel"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/rescheduling"
	reschedulesqlite "github.com/ashklucy5/finishline/backend/internal/intelligence/rescheduling/infrastructure/sqlite"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/scheduling"
	versionsqlite "github.com/ashklucy5/finishline/backend/internal/intelligence/scheduling/infrastructure/sqlite"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

// Test adapters delegate the read operations to the actual repositories.
// All production planning, execution, completion, and approval rules run.
type phase7CTaskReader struct {
	taskmodule.Service
	repo *tasksqlite.Repository
}

func (r phase7CTaskReader) GetTask(
	ctx context.Context,
	key id.UUID,
) (*taskmodule.Task, error) {
	return r.repo.FindByID(ctx, key)
}

type phase7CRelationships struct {
	taskmodule.RelationshipService
	goals *tasksqlite.TaskGoalLinkRepository
	deps  *tasksqlite.TaskDependencyRepository
}

func (r phase7CRelationships) ListTaskGoals(
	ctx context.Context,
	key id.UUID,
) ([]*taskmodule.TaskGoalLink, error) {
	return r.goals.ListByTaskID(ctx, key)
}

func (r phase7CRelationships) ListTaskDependencies(
	ctx context.Context,
	key id.UUID,
) ([]*taskmodule.TaskDependency, error) {
	return r.deps.ListByTaskID(ctx, key)
}

func TestPhase7CExecutionPlanningFeedback(t *testing.T) {
	ctx := context.Background()
	_, db, now := durableFixture(t)
	clock := executionTestClock{now}

	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}

	execRepo, err := execsqlite.NewRepository(
		db.Writer(),
		db.Reader(),
		clock,
	)
	check(err)

	taskRepo, err := tasksqlite.NewRepository(db.Writer())
	check(err)

	goals, err := tasksqlite.NewTaskGoalLinkRepository(db.Writer())
	check(err)

	deps, err := tasksqlite.NewTaskDependencyRepository(db.Writer())
	check(err)

	definitions, err := tasksqlite.NewDefinitionOfDoneRepository(
		db.Writer(),
	)
	check(err)

	completions, err := tasksqlite.NewTaskCompletionRepository(
		db.Writer(),
	)
	check(err)

	completion, err := taskapp.NewTaskCompletionService(
		taskRepo,
		definitions,
		completions,
		clock,
	)
	check(err)

	avRepo, err := availabilitysqlite.NewRepository(db.Writer())
	check(err)

	av, err := availability.NewModule(avRepo, clock)
	check(err)

	calRepo, err := calendarsqlite.NewRepository(db.Writer())
	check(err)

	cal, err := calendar.NewModule(calRepo, clock)
	check(err)

	graphRepo, err := readmodel.NewSQLiteRepository(db.Reader())
	check(err)

	graph, err := readmodel.NewService(graphRepo, nil, nil)
	check(err)

	versions, err := versionsqlite.NewRepository(
		db.Writer(),
		db.Reader(),
	)
	check(err)

	proposals, err := reschedulesqlite.NewRepository(db.Writer())
	check(err)

	a := &Application{
		taskService: phase7CTaskReader{
			repo: taskRepo,
		},
		taskRelationships: phase7CRelationships{
			goals: goals,
			deps:  deps,
		},
		taskCompletion:      completion,
		availabilityService: av.Service(),
		calendarService:     cal.Service(),
		graphReadModel:      graph,
		execution: &executionService{
			repo: execRepo,
			zone: "UTC",
		},
	}

	check(a.SetScheduleVersions(versions, clock))
	check(a.SetReschedulingRepository(proposals))

	area, project := id.UUID{71}, id.UUID{72}

	_, err = db.Writer().ExecContext(
		ctx,
		`INSERT INTO life_areas(
			id,name,created_at_ms,updated_at_ms
		) VALUES(?,?,?,?)`,
		area.Bytes(),
		"Execution feedback",
		now.UnixMilli(),
		now.UnixMilli(),
	)
	check(err)

	_, err = db.Writer().ExecContext(
		ctx,
		`INSERT INTO projects(
			id,title,created_at_ms,updated_at_ms
		) VALUES(?,?,?,?)`,
		project.Bytes(),
		"Phase 7C project",
		now.UnixMilli(),
		now.UnixMilli(),
	)
	check(err)

	createTask := func(
		key id.UUID,
		projectID *id.UUID,
		title string,
		estimate *taskdomain.DurationEstimate,
	) {
		t.Helper()

		item, err := taskdomain.NewTask(
			key,
			taskdomain.TaskCreateParams{
				ProjectID:  projectID,
				LifeAreaID: &area,
				Title:      title,
				Type:       taskdomain.TaskTypeTask,
				Estimate:   estimate,
			},
			*now,
		)
		check(err)
		check(taskRepo.Create(ctx, item))
	}

	estimate, err := taskdomain.NewLikelyDurationEstimate(20)
	check(err)

	missedID, adaptiveID := id.UUID{73}, id.UUID{74}

	createTask(missedID, &project, "Committed work", estimate)
	createTask(adaptiveID, &project, "Unestimated comparable work", nil)

	before, err := a.TaskDurationBaseline(ctx, adaptiveID, nil)
	check(err)

	if before.Source != estimation.SourceMissing {
		t.Fatalf("expected unknown estimate before execution: %+v", before)
	}

	// Produce real focus reviews and canonical Task completion decisions.
	for i, duration := range []time.Duration{
		time.Minute,
		90 * time.Second,
		100 * time.Second,
	} {
		sampleID := id.UUID{byte(80 + i)}

		createTask(sampleID, nil, "Completed comparable work", nil)

		f, err := execRepo.StartFocus(
			ctx,
			d.StartFocusCommand{
				TaskID:       sampleID,
				TaskRevision: 1,
			},
		)
		check(err)

		*now = now.Add(duration)

		f, err = execRepo.ChangeFocus(
			ctx,
			d.FocusCommand{
				ID:       f.ID,
				Token:    *f.LeaseToken,
				Revision: f.Revision,
				Action:   "end",
			},
		)
		check(err)

		_, err = execRepo.ReviewFocus(
			ctx,
			d.ReviewCommand{
				SessionID:       f.ID,
				Outcome:         "finished_work",
				ConfirmedMillis: duration.Milliseconds(),
			},
		)
		check(err)

		_, err = a.TaskCompletion().CompleteTask(
			ctx,
			taskmodule.CompleteTaskCommand{
				TaskID:           sampleID,
				ExpectedRevision: 1,
				Mode:             taskmodule.TaskCompletionNormal,
			},
		)
		check(err)
	}

	after, err := a.TaskDurationBaseline(ctx, adaptiveID, nil)
	check(err)

	if after.Source != estimation.SourceHistory ||
		after.HistoryTasks != 3 ||
		after.Estimate == nil ||
		after.Estimate.LikelyMinutes == nil ||
		*after.Estimate.LikelyMinutes != 2 {
		t.Fatalf(
			"real execution did not change application estimate: %+v",
			after,
		)
	}

	if after.HistoryPolicy != estimation.AdaptivePolicyVersion {
		t.Fatalf(
			"real execution history did not activate adaptation: %+v",
			after,
		)
	}

	if after.HistoryMedianMins == nil ||
		*after.HistoryMedianMins != 2 {
		t.Fatal("incorrect median from completed execution history")
	}

	if after.HistoryEWMAMins == nil ||
		*after.HistoryEWMAMins != 1 {
		t.Fatal("incorrect EWMA from chronological completion history")
	}

	if after.HistoryLatestCompletedAt == nil {
		t.Fatal("historical completion provenance is unavailable")
	}

	explicit, err := a.TaskDurationBaseline(ctx, missedID, nil)
	check(err)

	if explicit.Source != estimation.SourceExplicit ||
		explicit.Estimate == nil ||
		explicit.Estimate.LikelyMinutes == nil ||
		*explicit.Estimate.LikelyMinutes != 20 {
		t.Fatalf("execution history overwrote explicit estimate: %+v", explicit)
	}

	t.Log("PHASE7C_CANONICAL_COMPLETION_ESTIMATION_FEEDBACK=PASS")

	date := now.Format("2006-01-02")

	_, err = av.Service().CreateAvailabilityRule(
		ctx,
		availability.CreateAvailabilityRuleCommand{
			Weekday:       now.Weekday(),
			StartTime:     "10:00",
			EndTime:       "23:00",
			TimeZone:      "UTC",
			EffectiveFrom: date,
		},
	)
	check(err)

	plan := scheduling.SchedulePlanKey{
		ProjectID: project,
		PlanDate:  date,
		TimeZone:  "UTC",
	}

	options := SlotPreviewOptions{
		TimeZone: "UTC",
		Horizon: scheduling.Interval{
			Start: now.Add(10 * time.Minute),
			End:   now.Add(2 * time.Hour),
		},
	}

	version, err := a.CreateProjectScheduleVersion(
		ctx,
		plan,
		options,
	)
	check(err)

	snapshot, err := version.Snapshot()
	check(err)

	var block *scheduling.Interval
	adaptiveFound := false

	for _, decision := range snapshot.Decisions {
		if decision.TaskID == missedID {
			block = decision.Block
		}

		if decision.TaskID == adaptiveID {
			adaptiveFound = true

			if decision.Block == nil ||
				decision.Block.End.Sub(decision.Block.Start) != 2*time.Minute {
				t.Fatalf(
					"history estimate was not used by slot planner: %+v",
					decision,
				)
			}
		}
	}

	if block == nil || !adaptiveFound {
		t.Fatal("baseline work blocks missing")
	}

	c, err := execRepo.CreateCommitment(
		ctx,
		d.CommitCommand{
			TaskID:       missedID,
			TaskRevision: 1,
			Zone:         "UTC",
			Start:        block.Start,
			End:          block.End,
			Plan: &d.PlanRef{
				ProjectID: project,
				Date:      date,
				Zone:      "UTC",
				Version:   version.Version(),
			},
		},
	)
	check(err)

	preview, err := a.PreviewProjectSlots(ctx, project, options)
	check(err)

	for _, decision := range preview.Decisions {
		if decision.TaskID == missedID &&
			(decision.Block != nil ||
				decision.Reason != "explicit_commitment") {
			t.Fatalf("commitment was scheduled twice: %+v", decision)
		}

		if decision.Block != nil &&
			decision.Block.Start.Before(c.End) &&
			c.Start.Before(decision.Block.End) {
			t.Fatalf(
				"new allocation overlaps explicit commitment: %+v",
				decision,
			)
		}
	}

	t.Log("PHASE7C_COMMITMENT_CAPACITY=PASS")

	// Two observed sessions. A newer unreviewed session invalidates older
	// remaining-effort evidence; we must not silently use the older review.
	*now = c.Start

	startAndEnd := func() d.FocusSession {
		t.Helper()

		f, err := execRepo.StartFocus(
			ctx,
			d.StartFocusCommand{
				TaskID:       missedID,
				TaskRevision: 1,
				CommitmentID: &c.ID,
			},
		)
		check(err)

		*now = now.Add(time.Minute)

		f, err = execRepo.ChangeFocus(
			ctx,
			d.FocusCommand{
				ID:       f.ID,
				Token:    *f.LeaseToken,
				Revision: f.Revision,
				Action:   "end",
			},
		)
		check(err)

		return f
	}

	first := startAndEnd()
	oldRemaining := 13

	_, err = execRepo.ReviewFocus(
		ctx,
		d.ReviewCommand{
			SessionID:        first.ID,
			Outcome:          "progressed",
			ConfirmedMillis:  60000,
			RemainingMinutes: &oldRemaining,
		},
	)
	check(err)

	*now = now.Add(time.Second)

	latest := startAndEnd()

	*now = c.End.Add(time.Second)

	count, err := execRepo.ResolveExpiredCommitments(ctx)
	check(err)

	if count != 1 {
		t.Fatalf("expected one missed commitment, got %d", count)
	}

	c, err = execRepo.GetCommitment(ctx, c.ID)
	check(err)

	if c.Status != "missed" || c.RemainingMinutes != nil {
		t.Fatalf("missed commitment invented effort: %+v", c)
	}

	horizon := SlotPreviewOptions{
		TimeZone: "UTC",
		Horizon: scheduling.Interval{
			Start: now.Add(5 * time.Minute),
			End:   now.Add(time.Hour),
		},
	}

	if _, err := a.CreateCommitmentReschedulingProposal(
		ctx,
		c.ID,
		c.Revision,
		nil,
		horizon,
	); !errors.Is(err, d.ErrEvidence) {
		t.Fatalf(
			"unreviewed latest session should leave remaining work unknown: %v",
			err,
		)
	}

	zero := 0

	_, err = execRepo.ReviewFocus(
		ctx,
		d.ReviewCommand{
			SessionID:        latest.ID,
			Outcome:          "progressed",
			ConfirmedMillis:  60000,
			RemainingMinutes: &zero,
		},
	)
	check(err)

	if _, err := a.CreateCommitmentReschedulingProposal(
		ctx,
		c.ID,
		c.Revision,
		nil,
		horizon,
	); !errors.Is(err, d.ErrState) {
		t.Fatalf("zero remaining work must not create a replan: %v", err)
	}

	seven := 7

	_, err = execRepo.ReviewFocus(
		ctx,
		d.ReviewCommand{
			SessionID:        latest.ID,
			ExpectedVersion:  1,
			Outcome:          "progressed",
			ConfirmedMillis:  60000,
			RemainingMinutes: &seven,
		},
	)
	check(err)

	proposal, err := a.CreateCommitmentReschedulingProposal(
		ctx,
		c.ID,
		c.Revision,
		nil,
		horizon,
	)
	check(err)

	doc, err := proposal.Document()
	check(err)

	if doc.Impact.Observation.RemainingWork != 7*time.Minute ||
		doc.Source.LatestVersion != version.Version() ||
		len(doc.Candidates) != 3 {
		t.Fatalf("incorrect review-driven proposal: %+v", doc)
	}

	approve := func(
		p rescheduling.Proposal,
	) (rescheduling.ApprovalResult, error) {
		document, err := p.Document()
		check(err)

		return a.ApproveProjectReschedulingProposal(
			ctx,
			rescheduling.ApprovalCommand{
				ProposalID:     document.ID,
				ExpectedDigest: p.Digest(),
				Strategy:       rescheduling.StrategyDeadlineFirst,
				Actor:          "phase7c-test",
				Reason:         "Accept reviewed remaining work",
			},
		)
	}

	nine := 9

	_, err = execRepo.ReviewFocus(
		ctx,
		d.ReviewCommand{
			SessionID:        latest.ID,
			ExpectedVersion:  2,
			Outcome:          "progressed",
			ConfirmedMillis:  60000,
			RemainingMinutes: &nine,
		},
	)
	check(err)

	if _, err := approve(proposal); !errors.Is(
		err,
		rescheduling.ErrStaleProposal,
	) {
		t.Fatalf("changed review should invalidate pending approval: %v", err)
	}

	current, err := a.LatestProjectScheduleVersion(ctx, plan)
	check(err)

	if current.Version() != version.Version() {
		t.Fatal("stale approval changed schedule history")
	}

	proposal, err = a.CreateCommitmentReschedulingProposal(
		ctx,
		c.ID,
		c.Revision,
		nil,
		horizon,
	)
	check(err)

	doc, err = proposal.Document()
	check(err)

	if doc.Impact.Observation.RemainingWork != 9*time.Minute {
		t.Fatal("recreated proposal ignored updated evidence")
	}

	// A newly committed reservation is also a changed planning input.
	extra, err := execRepo.CreateCommitment(
		ctx,
		d.CommitCommand{
			TaskID:       adaptiveID,
			TaskRevision: 1,
			Zone:         "UTC",
			Start:        horizon.Horizon.Start.Add(30 * time.Minute),
			End:          horizon.Horizon.Start.Add(31 * time.Minute),
		},
	)
	check(err)

	if _, err := approve(proposal); !errors.Is(
		err,
		rescheduling.ErrStaleProposal,
	) {
		t.Fatalf("new commitment should invalidate pending approval: %v", err)
	}

	_, err = execRepo.ResolveCommitment(
		ctx,
		d.ResolveCommand{
			ID:       extra.ID,
			Revision: extra.Revision,
			Status:   "cancelled",
			Reason:   "Fixture reservation released",
		},
	)
	check(err)

	proposal, err = a.CreateCommitmentReschedulingProposal(
		ctx,
		c.ID,
		c.Revision,
		nil,
		horizon,
	)
	check(err)

	accepted, err := approve(proposal)
	check(err)

	if accepted.Version != version.Version()+1 {
		t.Fatalf("incorrect accepted version: %+v", accepted)
	}

	retry, err := approve(proposal)
	check(err)

	if !retry.AlreadyApproved || retry.Version != accepted.Version {
		t.Fatalf("approval retry was not idempotent: %+v", retry)
	}

	if _, err := a.CreateCommitmentReschedulingProposal(
		ctx,
		c.ID,
		c.Revision,
		nil,
		horizon,
	); !errors.Is(err, d.ErrStale) {
		t.Fatalf("old commitment silently used a newer baseline: %v", err)
	}

	original, err := a.GetProjectScheduleVersion(
		ctx,
		plan,
		version.Version(),
	)
	check(err)

	if original.SnapshotJSON() != version.SnapshotJSON() {
		t.Fatal("historical baseline changed")
	}

	task, err := taskRepo.FindByID(ctx, missedID)
	check(err)

	if task.Status() != taskdomain.TaskStatusReady ||
		task.Revision() != 1 {
		t.Fatal("focus review or rescheduling mutated canonical Task")
	}

	t.Log("PHASE7C_MISSED_REVIEW_STALE_APPROVAL_AND_HISTORY=PASS")
}
