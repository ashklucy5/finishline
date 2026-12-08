package sqlite_test

import (
	"context"
	"crypto/rand"
	"errors"
	"io"
	"log/slog"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/intelligence/decomposition"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/facts"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/proposals"
	approval "github.com/ashklucy5/finishline/backend/internal/intelligence/proposals/approval"
	approvalsqlite "github.com/ashklucy5/finishline/backend/internal/intelligence/proposals/approval/sqlite"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/templates"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"

	historysqlite "github.com/ashklucy5/finishline/backend/internal/features/history/infrastructure/sqlite"
	"github.com/ashklucy5/finishline/backend/internal/platform/database/migrator"
	platformsqlite "github.com/ashklucy5/finishline/backend/internal/platform/database/sqlite"
)

type approvalFixture struct {
	database *platformsqlite.Database
	service  *approval.Service
	now      time.Time
}

func newApprovalFixture(t *testing.T) *approvalFixture {
	t.Helper()

	ctx := context.Background()

	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		t.Fatalf("generate SQLCipher key: %v", err)
	}

	database, err := platformsqlite.Open(ctx, platformsqlite.Config{
		Path:           filepath.Join(t.TempDir(), "approval.db"),
		Key:            key,
		ReaderPoolSize: 2,
		BusyTimeout:    5 * time.Second,
	})
	clear(key)

	if err != nil {
		t.Fatalf("open SQLCipher database: %v", err)
	}

	t.Cleanup(func() {
		if err := database.Close(); err != nil {
			t.Errorf("close database: %v", err)
		}
	})

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))

	if _, err := migrator.Apply(ctx, database.Writer(), logger); err != nil {
		t.Fatalf("apply migrations: %v", err)
	}

	if err := historysqlite.EnsureTriggers(ctx, database.Writer()); err != nil {
		t.Fatalf("install History triggers: %v", err)
	}

	repository, err := approvalsqlite.NewRepository(database.Writer())
	if err != nil {
		t.Fatalf("construct approval repository: %v", err)
	}

	service, err := approval.NewService(repository)
	if err != nil {
		t.Fatalf("construct approval service: %v", err)
	}

	return &approvalFixture{
		database: database,
		service:  service,
		now:      time.Date(2026, 12, 8, 10, 0, 0, 0, time.UTC),
	}
}

func approvalTestID(t *testing.T, at time.Time) id.UUID {
	t.Helper()

	value, err := id.NewUUIDv7At(at)
	if err != nil {
		t.Fatalf("generate UUID: %v", err)
	}

	return value
}

func newReadyReview(
	t *testing.T,
	now time.Time,
	taskTitle string,
	sourceRevisions []proposals.SourceRevision,
	requiredGap bool,
) (*proposals.ProposalReview, approval.ApproveProposalCommand) {
	t.Helper()

	outline := decomposition.Outline{
		WorkItems: []templates.WorkItemTemplate{
			{
				ID:       "planning",
				Kind:     templates.WorkItemKindMilestone,
				Title:    "Planning",
				Position: 0,
			},
			{
				ID:            "define-scope",
				Kind:          templates.WorkItemKindTask,
				Title:         taskTitle,
				Description:   "Define the project scope.",
				ParentID:      "planning",
				Position:      0,
				ActivityLevel: templates.ActivityLevelRecommended,
			},
		},
	}

	if requiredGap {
		outline.FactRequirements = []templates.FactRequirement{
			{
				Key:                      "project.deadline",
				ValueType:                facts.ValueTypeDate,
				RequiredForInstantiation: true,
				Prompt:                   "When must the project be completed?",
			},
		}
	}

	draft, err := decomposition.NewDecomposer().DecomposeFromOutline(
		decomposition.Objective{
			Title:       "Prepare a community workshop",
			Description: "Plan and deliver a community learning workshop.",
		},
		outline,
		nil,
	)
	if err != nil {
		t.Fatalf("decompose outline: %v", err)
	}

	proposalID := approvalTestID(t, now)

	proposal, err := proposals.NewProposal(proposals.ProposalParams{
		ID:              proposalID,
		CreatedAt:       now,
		Draft:           draft,
		SourceRevisions: sourceRevisions,
	})
	if err != nil {
		t.Fatalf("create proposal: %v", err)
	}

	review, err := proposals.NewProposalReview(
		proposal,
		proposals.StartReviewParams{
			StartedAt: now.Add(time.Minute),
			Actor:     "user",
		},
	)
	if err != nil {
		t.Fatalf("start review: %v", err)
	}

	ready, err := review.MarkReadyForApproval(
		proposals.ReadyForApprovalCommand{
			ExpectedRevision: 1,
			OccurredAt:       now.Add(2 * time.Minute),
			Actor:            "user",
		},
	)
	if err != nil {
		t.Fatalf("mark proposal ready: %v", err)
	}

	return ready, approval.ApproveProposalCommand{
		ExpectedRevision: 1,
		Actor:            "user",
		OccurredAt:       now.Add(3 * time.Minute),
	}
}

func countRows(
	t *testing.T,
	db *platformsqlite.Database,
	query string,
) int {
	t.Helper()

	var count int

	if err := db.Reader().QueryRowContext(
		context.Background(),
		query,
	).Scan(&count); err != nil {
		t.Fatalf("count records: %v", err)
	}

	return count
}

func TestApproveProposalCommitsAllEntitiesAndHistory(t *testing.T) {
	fixture := newApprovalFixture(t)

	review, command := newReadyReview(
		t,
		fixture.now,
		"Define the workshop scope",
		nil,
		false,
	)

	outcome, err := fixture.service.Approve(
		context.Background(),
		review,
		command,
	)
	if err != nil {
		t.Fatalf("Approve(): %v", err)
	}

	if outcome.Result.AlreadyCommitted {
		t.Fatal("first approval unexpectedly reported an earlier commit")
	}

	if outcome.Review == nil ||
		outcome.Review.Status() != proposals.ReviewStatusApproved {
		t.Fatal("review was not returned in approved state")
	}

	if _, err := id.Parse(outcome.Result.ProjectID); err != nil {
		t.Fatalf("invalid Project ID: %v", err)
	}

	if len(outcome.Result.MilestoneIDs) != 1 ||
		len(outcome.Result.TaskIDs) != 1 {
		t.Fatal("approval returned incomplete local ID mappings")
	}

	if countRows(t, fixture.database, "SELECT COUNT(*) FROM projects") != 1 {
		t.Fatal("Project was not committed")
	}
	if countRows(t, fixture.database, "SELECT COUNT(*) FROM milestones") != 1 {
		t.Fatal("Milestone was not committed")
	}
	if countRows(t, fixture.database, "SELECT COUNT(*) FROM tasks") != 1 {
		t.Fatal("Task was not committed")
	}

	if countRows(
		t,
		fixture.database,
		"SELECT COUNT(*) FROM domain_events WHERE event_type = 'proposal.approved'",
	) != 1 {
		t.Fatal("proposal approval history was not committed")
	}

	if countRows(
		t,
		fixture.database,
		"SELECT COUNT(*) FROM domain_events WHERE event_type = 'project.created'",
	) != 1 {
		t.Fatal("Project history trigger did not run")
	}

	if countRows(
		t,
		fixture.database,
		"SELECT COUNT(*) FROM domain_events WHERE event_type = 'task.created'",
	) != 1 {
		t.Fatal("Task history trigger did not run")
	}

	taskID, err := id.Parse(outcome.Result.TaskIDs["define-scope"])
	if err != nil {
		t.Fatal(err)
	}

	milestoneID, err := id.Parse(outcome.Result.MilestoneIDs["planning"])
	if err != nil {
		t.Fatal(err)
	}

	var (
		projectBytes   []byte
		milestoneBytes []byte
		title          string
		priority       int
		status         string
	)

	err = fixture.database.Reader().QueryRowContext(
		context.Background(),
		`SELECT project_id, milestone_id, title, priority, status
		 FROM tasks WHERE id = ?`,
		taskID.Bytes(),
	).Scan(
		&projectBytes,
		&milestoneBytes,
		&title,
		&priority,
		&status,
	)
	if err != nil {
		t.Fatalf("read committed Task: %v", err)
	}

	if len(projectBytes) != 16 ||
		len(milestoneBytes) != 16 ||
		title != "Define the workshop scope" ||
		priority != 3 ||
		status != "ready" {
		t.Fatal("committed Task fields are incorrect")
	}

	if string(milestoneBytes) != string(milestoneID.Bytes()) {
		t.Fatal("Task was not connected to its approved Milestone")
	}

	var approvalPayload string

	if err := fixture.database.Reader().QueryRowContext(
		context.Background(),
		`SELECT payload_json FROM domain_events
		 WHERE event_type = 'proposal.approved'`,
	).Scan(&approvalPayload); err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(approvalPayload, "recommended_support") ||
		!strings.Contains(approvalPayload, "define-scope") {
		t.Fatal("approval history lost proposal work-item metadata")
	}
}

func TestApproveProposalIsIdempotent(t *testing.T) {
	fixture := newApprovalFixture(t)

	review, command := newReadyReview(
		t,
		fixture.now,
		"Prepare workshop materials",
		nil,
		false,
	)

	first, err := fixture.service.Approve(
		context.Background(),
		review,
		command,
	)
	if err != nil {
		t.Fatalf("first approval: %v", err)
	}

	second, err := fixture.service.Approve(
		context.Background(),
		review,
		command,
	)
	if err != nil {
		t.Fatalf("repeated approval: %v", err)
	}

	if first.Result.ProjectID != second.Result.ProjectID {
		t.Fatal("repeated approval returned a different Project ID")
	}

	if first.Result.TaskIDs["define-scope"] !=
		second.Result.TaskIDs["define-scope"] {
		t.Fatal("repeated approval returned a different Task ID")
	}

	if !second.Result.AlreadyCommitted {
		t.Fatal("repeated approval was not recognized as already committed")
	}

	if countRows(t, fixture.database, "SELECT COUNT(*) FROM projects") != 1 ||
		countRows(t, fixture.database, "SELECT COUNT(*) FROM milestones") != 1 ||
		countRows(t, fixture.database, "SELECT COUNT(*) FROM tasks") != 1 ||
		countRows(
			t,
			fixture.database,
			"SELECT COUNT(*) FROM domain_events WHERE event_type = 'proposal.approved'",
		) != 1 {
		t.Fatal("repeated approval created duplicate canonical records")
	}
}

func TestApproveProposalRollsBackEveryWriteOnFailure(t *testing.T) {
	fixture := newApprovalFixture(t)

	_, err := fixture.database.Writer().ExecContext(
		context.Background(),
		`
		CREATE TRIGGER fail_approval_task
		BEFORE INSERT ON tasks
		WHEN NEW.title = 'Fail task'
		BEGIN
			SELECT RAISE(ABORT, 'injected Task failure');
		END;
		`,
	)
	if err != nil {
		t.Fatalf("create failure trigger: %v", err)
	}

	review, command := newReadyReview(
		t,
		fixture.now,
		"Fail task",
		nil,
		false,
	)

	_, err = fixture.service.Approve(
		context.Background(),
		review,
		command,
	)
	if err == nil {
		t.Fatal("approval unexpectedly succeeded")
	}

	if countRows(t, fixture.database, "SELECT COUNT(*) FROM projects") != 0 ||
		countRows(t, fixture.database, "SELECT COUNT(*) FROM milestones") != 0 ||
		countRows(t, fixture.database, "SELECT COUNT(*) FROM tasks") != 0 ||
		countRows(t, fixture.database, "SELECT COUNT(*) FROM domain_events") != 0 {
		t.Fatal("failed approval left partially committed records or history")
	}
}

func TestApproveProposalRejectsStaleSourceRevision(t *testing.T) {
	fixture := newApprovalFixture(t)

	sourceID := approvalTestID(t, fixture.now.Add(-time.Hour))
	sourceTimestamp := fixture.now.Add(-time.Hour).UnixMilli()

	_, err := fixture.database.Writer().ExecContext(
		context.Background(),
		`
		INSERT INTO projects (
			id, title, description, status, priority,
			timezone, created_at_ms, updated_at_ms, revision
		)
		VALUES (?, 'Source Project', '', 'planning', 3, 'UTC', ?, ?, 2);
		`,
		sourceID.Bytes(),
		sourceTimestamp,
		sourceTimestamp,
	)
	if err != nil {
		t.Fatalf("insert source Project: %v", err)
	}

	review, command := newReadyReview(
		t,
		fixture.now,
		"Prepare another project",
		[]proposals.SourceRevision{
			{
				EntityType: "project",
				EntityID:   sourceID.String(),
				Revision:   1,
				Fields:     []string{"title"},
			},
		},
		false,
	)

	_, err = fixture.service.Approve(
		context.Background(),
		review,
		command,
	)

	if !errors.Is(err, approval.ErrSourceRevisionConflict) {
		t.Fatalf("approval error = %v, want source revision conflict", err)
	}

	if countRows(t, fixture.database, "SELECT COUNT(*) FROM projects") != 1 ||
		countRows(t, fixture.database, "SELECT COUNT(*) FROM milestones") != 0 ||
		countRows(t, fixture.database, "SELECT COUNT(*) FROM tasks") != 0 ||
		countRows(
			t,
			fixture.database,
			"SELECT COUNT(*) FROM domain_events WHERE event_type = 'proposal.approved'",
		) != 0 {
		t.Fatal("stale proposal created canonical records")
	}
}

func TestApproveProposalRequiresClarificationForRequiredFacts(t *testing.T) {
	fixture := newApprovalFixture(t)

	review, command := newReadyReview(
		t,
		fixture.now,
		"Prepare a workshop",
		nil,
		true,
	)

	_, err := fixture.service.Approve(
		context.Background(),
		review,
		command,
	)

	if !errors.Is(err, approval.ErrProposalNeedsClarification) {
		t.Fatalf("approval error = %v, want clarification requirement", err)
	}

	if countRows(t, fixture.database, "SELECT COUNT(*) FROM projects") != 0 {
		t.Fatal("incomplete proposal created a Project")
	}
}

func TestConcurrentApprovalCreatesOnlyOneProject(t *testing.T) {
	fixture := newApprovalFixture(t)

	review, command := newReadyReview(
		t,
		fixture.now,
		"Prepare community materials",
		nil,
		false,
	)

	type result struct {
		outcome approval.ApprovalOutcome
		err     error
	}

	results := make(chan result, 2)

	var wg sync.WaitGroup

	for range 2 {
		wg.Add(1)

		go func() {
			defer wg.Done()

			outcome, err := fixture.service.Approve(
				context.Background(),
				review,
				command,
			)

			results <- result{
				outcome: outcome,
				err:     err,
			}
		}()
	}

	wg.Wait()
	close(results)

	var (
		projectID        string
		alreadyCommitted int
		successCount     int
	)

	for result := range results {
		if result.err != nil {
			t.Fatalf("concurrent approval: %v", result.err)
		}

		successCount++

		if projectID == "" {
			projectID = result.outcome.Result.ProjectID
		} else if projectID != result.outcome.Result.ProjectID {
			t.Fatal("concurrent approvals produced different Project IDs")
		}

		if result.outcome.Result.AlreadyCommitted {
			alreadyCommitted++
		}
	}

	if successCount != 2 || alreadyCommitted != 1 {
		t.Fatalf(
			"successes = %d, already committed = %d",
			successCount,
			alreadyCommitted,
		)
	}

	if countRows(t, fixture.database, "SELECT COUNT(*) FROM projects") != 1 ||
		countRows(t, fixture.database, "SELECT COUNT(*) FROM milestones") != 1 ||
		countRows(t, fixture.database, "SELECT COUNT(*) FROM tasks") != 1 ||
		countRows(
			t,
			fixture.database,
			"SELECT COUNT(*) FROM domain_events WHERE event_type = 'proposal.approved'",
		) != 1 {
		t.Fatal("concurrent approval created duplicate records")
	}
}
