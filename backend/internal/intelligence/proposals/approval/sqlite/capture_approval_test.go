package sqlite_test

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"sync"
	"testing"
	"time"

	capture "github.com/ashklucy5/finishline/backend/internal/features/capture/domain"
	capturesqlite "github.com/ashklucy5/finishline/backend/internal/features/capture/infrastructure/sqlite"
	projectsqlite "github.com/ashklucy5/finishline/backend/internal/features/projects/infrastructure/sqlite"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/intake"
	approval "github.com/ashklucy5/finishline/backend/internal/intelligence/proposals/approval"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type captureApprovalFixture struct {
	fixture *approvalFixture
	capture *capture.CaptureItem
	repo    *capturesqlite.Repository

	plan    intake.ReviewPlan
	command approval.CaptureApprovalCommand
}

func newCaptureApprovalFixture(
	t *testing.T,
) *captureApprovalFixture {
	t.Helper()

	ctx := context.Background()
	fixture := newApprovalFixture(t)

	if err := projectsqlite.EnsureGraphRevisionTriggers(
		ctx,
		fixture.database.Writer(),
	); err != nil {
		t.Fatal(err)
	}

	repo, err := capturesqlite.NewRepository(
		fixture.database.Writer(),
		fixture.database.Reader(),
	)
	if err != nil {
		t.Fatal(err)
	}

	item, err := capture.NewCaptureItem(
		approvalTestID(t, fixture.now),
		capture.CreateParams{
			RawText: "I need to finish my research paper",
			Source:  capture.SourceManual,
		},
		fixture.now,
	)
	if err != nil {
		t.Fatal(err)
	}

	if err := repo.Create(ctx, item); err != nil {
		t.Fatal(err)
	}

	// Generate review evidence from the same persisted representation
	// later used by the transactional approval repository.
	item, err = repo.FindByID(ctx, item.ID())
	if err != nil {
		t.Fatal(err)
	}

	input := intake.ReviewInput{
		Title:       "Research manuscript",
		PlaybookID:  "thesis-project",
		Scope:       "Complete and validate the manuscript.",
		Done:        "A verified manuscript is ready for submission.",
		Progress:    "Not started.",
		Constraints: "Preserve existing commitments.",
		TargetDate:  "2027-01-15",

		Answers: map[string]string{
			"thesis.topic": "Hydraulic system diagnosis",
		},

		TaskMinutes: make(map[string]int),

		MaxFocusMinutes:     60,
		BufferBeforeMinutes: 5,
		BreakAfterMinutes:   5,
	}

	preview, err := intake.PrepareCaptureReview(
		item,
		"Asia/Tokyo",
		input,
		fixture.now.Add(time.Minute),
	)
	if err != nil {
		t.Fatal(err)
	}

	for _, item := range preview.Proposal.Tasks {
		input.TaskMinutes[item.LocalID] = 20
	}

	plan, err := intake.PrepareCaptureReview(
		item,
		"Asia/Tokyo",
		input,
		fixture.now.Add(time.Minute),
	)
	if err != nil {
		t.Fatal(err)
	}

	proposalID, err := id.Parse(plan.Proposal.ID)
	if err != nil {
		t.Fatal(err)
	}

	return &captureApprovalFixture{
		fixture: fixture,
		capture: item,
		repo:    repo,
		plan:    plan,

		command: approval.CaptureApprovalCommand{
			CaptureID:        item.ID(),
			ProposalID:       proposalID,
			ExpectedRevision: plan.Proposal.Revision,
			ReviewDigest:     plan.Digest,
			TimeZone:         "Asia/Tokyo",
			Input:            input,
			Actor:            "local_user",
			OccurredAt:       fixture.now.Add(2 * time.Minute),
			Confirmed:        true,
		},
	}
}

func assertNoCaptureApprovalWrites(
	t *testing.T,
	fixture *captureApprovalFixture,
) {
	t.Helper()

	for _, table := range []string{
		"projects",
		"milestones",
		"tasks",
		"task_dependencies",
		"commitments",
		"schedule_plan_versions",
		"domain_events",
	} {
		if countRows(
			t,
			fixture.fixture.database,
			"SELECT count(*) FROM "+table,
		) != 0 {
			t.Fatalf(
				"failed approval left records in %s",
				table,
			)
		}
	}
}

func TestReviewedCaptureApprovalCommitsCompleteGraph(t *testing.T) {
	ctx := context.Background()
	fixture := newCaptureApprovalFixture(t)

	result, err := fixture.fixture.service.ApproveCaptureReview(
		ctx,
		fixture.command,
	)
	if err != nil {
		t.Fatal(err)
	}

	if result.AlreadyCommitted ||
		result.ProjectID == "" ||
		len(result.TaskIDs) != len(fixture.plan.Proposal.Tasks) ||
		len(result.MilestoneIDs) != len(fixture.plan.Proposal.Milestones) {
		t.Fatalf("invalid approval result: %+v", result)
	}

	db := fixture.fixture.database

	if countRows(t, db, "SELECT count(*) FROM projects") != 1 {
		t.Fatal("project was not materialized")
	}

	if countRows(
		t,
		db,
		"SELECT count(*) FROM tasks WHERE estimate_minutes = 20",
	) != len(fixture.plan.Proposal.Tasks) {
		t.Fatal("reviewed task estimates were not preserved")
	}

	if countRows(
		t,
		db,
		"SELECT count(*) FROM task_dependencies",
	) != len(fixture.plan.Graph.Dependencies) {
		t.Fatal("dependency graph was not materialized")
	}

	projectID, err := id.Parse(result.ProjectID)
	if err != nil {
		t.Fatal(err)
	}

	var targetDate string
	var timezone string
	var graphRevision int64

	if err := db.Reader().QueryRowContext(
		ctx,
		`
		SELECT target_date, timezone, graph_revision
		FROM projects
		WHERE id = ?;
		`,
		projectID.Bytes(),
	).Scan(
		&targetDate,
		&timezone,
		&graphRevision,
	); err != nil {
		t.Fatal(err)
	}

	if targetDate != fixture.command.Input.TargetDate ||
		timezone != fixture.command.TimeZone ||
		graphRevision <= 1 {
		t.Fatal("project scheduling metadata was not preserved")
	}

	for _, edge := range fixture.plan.Graph.Dependencies {
		from, err := id.Parse(result.TaskIDs[edge.Predecessor])
		if err != nil {
			t.Fatal(err)
		}

		to, err := id.Parse(result.TaskIDs[edge.Successor])
		if err != nil {
			t.Fatal(err)
		}

		var count int

		if err := db.Reader().QueryRowContext(
			ctx,
			`
			SELECT count(*)
			FROM task_dependencies
			WHERE predecessor_task_id = ?
			  AND successor_task_id = ?
			  AND dependency_type = 'finish_to_start'
			  AND lag_minutes = 0;
			`,
			from.Bytes(),
			to.Bytes(),
		).Scan(&count); err != nil {
			t.Fatal(err)
		}

		if count != 1 {
			t.Fatal("incorrect canonical dependency mapping")
		}
	}

	after, err := fixture.repo.FindByID(
		ctx,
		fixture.capture.ID(),
	)
	if err != nil {
		t.Fatal(err)
	}

	if after.Status() != capture.StatusProcessed ||
		after.ProcessedAt() == nil ||
		after.RawText() != fixture.capture.RawText() ||
		!after.CapturedAt().Equal(fixture.capture.CapturedAt()) ||
		after.Source() != fixture.capture.Source() {
		t.Fatal("capture lifecycle or original evidence is incorrect")
	}

	var raw []byte

	if err := db.Reader().QueryRowContext(
		ctx,
		`
		SELECT payload_json
		FROM domain_events
		WHERE event_type = 'proposal.approved';
		`,
	).Scan(&raw); err != nil {
		t.Fatal(err)
	}

	var history struct {
		CaptureReview *approval.CaptureApprovalEvidence `json:"capture_review"`
	}

	if err := json.Unmarshal(raw, &history); err != nil {
		t.Fatal(err)
	}

	if history.CaptureReview == nil ||
		history.CaptureReview.Digest != fixture.plan.Digest ||
		history.CaptureReview.SourceSHA256 != fixture.plan.Source.Digest ||
		!reflect.DeepEqual(
			history.CaptureReview.Input,
			fixture.plan.Review,
		) {
		t.Fatal("reviewed approval evidence was not persisted")
	}

	if countRows(
		t,
		db,
		"SELECT count(*) FROM commitments",
	) != 0 {
		t.Fatal("approval created unauthorized commitments")
	}

	if countRows(
		t,
		db,
		"SELECT count(*) FROM schedule_plan_versions",
	) != 0 {
		t.Fatal("approval accepted an unapproved schedule")
	}

	t.Log("REVIEWED_CAPTURE_APPROVAL=PASS")
	t.Log("CANONICAL_DEPENDENCY_MAPPING=PASS")
	t.Log("ORIGINAL_CAPTURE_PRESERVED=PASS")
	t.Log("UNAUTHORIZED_SCHEDULE_WRITES=NONE")
}

func TestReviewedCaptureApprovalIsIdempotent(t *testing.T) {
	ctx := context.Background()
	fixture := newCaptureApprovalFixture(t)

	first, err := fixture.fixture.service.ApproveCaptureReview(
		ctx,
		fixture.command,
	)
	if err != nil {
		t.Fatal(err)
	}

	retry := fixture.command
	retry.OccurredAt = retry.OccurredAt.Add(time.Hour)

	second, err := fixture.fixture.service.ApproveCaptureReview(
		ctx,
		retry,
	)
	if err != nil {
		t.Fatal(err)
	}

	if !second.AlreadyCommitted ||
		second.ProjectID != first.ProjectID ||
		!reflect.DeepEqual(first.TaskIDs, second.TaskIDs) ||
		!reflect.DeepEqual(first.MilestoneIDs, second.MilestoneIDs) {
		t.Fatal("approval replay did not return original mappings")
	}

	if countRows(
		t,
		fixture.fixture.database,
		"SELECT count(*) FROM projects",
	) != 1 {
		t.Fatal("approval replay created a duplicate project")
	}

	retry.Input.Title = "Changed input"

	_, err = fixture.fixture.service.ApproveCaptureReview(
		ctx,
		retry,
	)

	if !errors.Is(err, approval.ErrReviewDigestConflict) {
		t.Fatal("approval replay accepted different reviewed inputs")
	}

	t.Log("APPROVAL_IDEMPOTENCY=PASS")
}

func TestReviewedCaptureApprovalRejectsChangedContent(t *testing.T) {
	fixture := newCaptureApprovalFixture(t)

	command := fixture.command
	command.Input.Title = "Unreviewed project title"

	_, err := fixture.fixture.service.ApproveCaptureReview(
		context.Background(),
		command,
	)

	if !errors.Is(err, approval.ErrReviewDigestConflict) {
		t.Fatal("modified review content was accepted")
	}

	assertNoCaptureApprovalWrites(t, fixture)
}

func TestReviewedCaptureApprovalRequiresConfirmation(t *testing.T) {
	fixture := newCaptureApprovalFixture(t)

	command := fixture.command
	command.Confirmed = false

	_, err := fixture.fixture.service.ApproveCaptureReview(
		context.Background(),
		command,
	)

	if !errors.Is(err, approval.ErrCaptureApprovalConfirmation) {
		t.Fatal("approval succeeded without confirmation")
	}

	assertNoCaptureApprovalWrites(t, fixture)
}

func TestReviewedCaptureApprovalRejectsStaleCapture(t *testing.T) {
	ctx := context.Background()
	fixture := newCaptureApprovalFixture(t)

	before := fixture.capture.UpdatedAt()

	if err := fixture.capture.ChangeStatus(
		capture.StatusArchived,
		fixture.command.OccurredAt,
	); err != nil {
		t.Fatal(err)
	}

	if err := fixture.repo.Save(
		ctx,
		fixture.capture,
		before,
	); err != nil {
		t.Fatal(err)
	}

	_, err := fixture.fixture.service.ApproveCaptureReview(
		ctx,
		fixture.command,
	)

	if !errors.Is(err, approval.ErrSourceRevisionConflict) {
		t.Fatal("approval accepted a stale capture")
	}

	assertNoCaptureApprovalWrites(t, fixture)

	t.Log("STALE_CAPTURE_REJECTED=PASS")
}

func TestReviewedCaptureApprovalRollsBackEverything(t *testing.T) {
	ctx := context.Background()
	fixture := newCaptureApprovalFixture(t)

	before := fixture.capture.Snapshot()

	// Failure injection in an isolated test database.
	// Reject the final approval event after all other
	// canonical writes and capture processing.
	if _, err := fixture.fixture.database.Writer().ExecContext(
		ctx,
		`
		CREATE TEMP TRIGGER reject_reviewed_approval
		BEFORE INSERT ON domain_events
		WHEN NEW.event_type = 'proposal.approved'
		BEGIN
			SELECT RAISE(ABORT, 'injected approval failure');
		END;
		`,
	); err != nil {
		t.Fatal(err)
	}

	_, err := fixture.fixture.service.ApproveCaptureReview(
		ctx,
		fixture.command,
	)
	if err == nil {
		t.Fatal("expected injected approval failure")
	}

	assertNoCaptureApprovalWrites(t, fixture)

	after, err := fixture.repo.FindByID(
		ctx,
		fixture.capture.ID(),
	)
	if err != nil {
		t.Fatal(err)
	}

	if !reflect.DeepEqual(before, after.Snapshot()) {
		t.Fatal("rollback failed to restore the original inbox capture")
	}

	t.Log("APPROVAL_TRANSACTION_ROLLBACK=PASS")
	t.Log("CAPTURE_LIFECYCLE_ROLLBACK=PASS")
}

func TestReviewedCaptureApprovalSerializesCompetingPlans(t *testing.T) {
	ctx := context.Background()
	fixture := newCaptureApprovalFixture(t)

	alternative := fixture.command
	alternative.Input.Title = "Alternative research manuscript"

	plan, err := intake.PrepareCaptureReview(
		fixture.capture,
		alternative.TimeZone,
		alternative.Input,
		alternative.OccurredAt,
	)
	if err != nil {
		t.Fatal(err)
	}

	alternative.ProposalID, err = id.Parse(plan.Proposal.ID)
	if err != nil {
		t.Fatal(err)
	}

	alternative.ReviewDigest = plan.Digest

	commands := []approval.CaptureApprovalCommand{
		fixture.command,
		alternative,
	}

	errs := make([]error, len(commands))

	var wg sync.WaitGroup

	for index := range commands {
		wg.Add(1)

		go func(index int) {
			defer wg.Done()

			_, errs[index] = fixture.fixture.service.ApproveCaptureReview(
				ctx,
				commands[index],
			)
		}(index)
	}

	wg.Wait()

	successes := 0
	conflicts := 0

	for _, err := range errs {
		switch {
		case err == nil:
			successes++

		case errors.Is(err, approval.ErrSourceRevisionConflict):
			conflicts++

		default:
			t.Fatalf("unexpected competing approval outcome: %v", err)
		}
	}

	if successes != 1 || conflicts != 1 {
		t.Fatal("competing approvals were not serialized")
	}

	if countRows(
		t,
		fixture.fixture.database,
		"SELECT count(*) FROM projects",
	) != 1 {
		t.Fatal("competing plans created duplicate projects")
	}

	t.Log("COMPETING_APPROVALS_SERIALIZED=PASS")
}

func TestReviewedCaptureApprovalRejectsMissingEstimates(t *testing.T) {
	ctx := context.Background()
	fixture := newCaptureApprovalFixture(t)

	command := fixture.command

	command.Input.TaskMinutes = map[string]int{}

	plan, err := intake.PrepareCaptureReview(
		fixture.capture,
		command.TimeZone,
		command.Input,
		command.OccurredAt,
	)
	if err != nil {
		t.Fatal(err)
	}

	command.ProposalID, err = id.Parse(plan.Proposal.ID)
	if err != nil {
		t.Fatal(err)
	}

	command.ReviewDigest = plan.Digest

	_, err = fixture.fixture.service.ApproveCaptureReview(
		ctx,
		command,
	)

	if !errors.Is(err, approval.ErrProposalNeedsClarification) {
		t.Fatal("approval accepted missing task estimates")
	}

	assertNoCaptureApprovalWrites(t, fixture)
}
