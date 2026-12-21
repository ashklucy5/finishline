package sqlite_test

import (
	"context"
	"errors"
	"testing"

	task "github.com/ashklucy5/finishline/backend/internal/features/tasks/domain"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/intake"
	approval "github.com/ashklucy5/finishline/backend/internal/intelligence/proposals/approval"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/templates"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

func customApprovalInput(
	area id.UUID,
) intake.ReviewInput {
	dependencies := []intake.SuggestedDependency{
		{
			Predecessor: "prepare",
			Successor:   "execute",
			Type:        task.DependencyStartToStart,
			LagMinutes:  15,
			Reason:      "Execution follows initial preparation.",
		},
	}

	return intake.ReviewInput{
		Title:       "Custom operational project",
		PlaybookID:  "custom",
		Scope:       "Prepare and execute the reviewed work.",
		Done:        "Execution is verified.",
		Progress:    "Not started.",
		Constraints: "Respect existing obligations.",
		TargetDate:  "2027-01-15",

		Outline: &intake.ReviewOutline{
			WorkItems: []templates.WorkItemTemplate{
				{
					ID:       "delivery",
					Kind:     templates.WorkItemKindMilestone,
					Title:    "Delivery",
					Position: 0,
				},
				{
					ID:            "prepare",
					Kind:          templates.WorkItemKindTask,
					Title:         "Prepare",
					ParentID:      "delivery",
					Position:      0,
					ActivityLevel: templates.ActivityLevelRecommended,
				},
				{
					ID:            "execute",
					Kind:          templates.WorkItemKindTask,
					Title:         "Execute",
					ParentID:      "delivery",
					Position:      1,
					ActivityLevel: templates.ActivityLevelRecommended,
				},
			},
		},

		Dependencies: &dependencies,

		TaskEstimates: map[string]intake.EstimateRange{
			"prepare": {
				OptimisticMinutes:  10,
				LikelyMinutes:      20,
				PessimisticMinutes: 40,
			},
			"execute": {
				OptimisticMinutes:  20,
				LikelyMinutes:      40,
				PessimisticMinutes: 80,
			},
		},

		TaskLifeAreas: map[string]string{
			"prepare": area.String(),
			"execute": area.String(),
		},
	}
}

func prepareCustomApproval(
	t *testing.T,
	fixture *captureApprovalFixture,
	archived bool,
) (approval.CaptureApprovalCommand, id.UUID) {
	t.Helper()

	ctx := context.Background()

	area := approvalTestID(t, fixture.fixture.now)

	var archivedAt any

	if archived {
		archivedAt = fixture.fixture.now.UnixMilli()
	}

	_, err := fixture.fixture.database.Writer().ExecContext(
		ctx,
		`
		INSERT INTO life_areas (
			id,
			name,
			created_at_ms,
			updated_at_ms,
			archived_at_ms
		)
		VALUES (?, ?, ?, ?, ?);
		`,
		area.Bytes(),
		"Reviewed operational work",
		fixture.fixture.now.UnixMilli(),
		fixture.fixture.now.UnixMilli(),
		archivedAt,
	)
	if err != nil {
		t.Fatal(err)
	}

	command := fixture.command
	command.Input = customApprovalInput(area)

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
	command.ExpectedRevision = plan.Proposal.Revision

	return command, area
}

func TestReviewedCustomApprovalPreservesAllPlanningInputs(t *testing.T) {
	ctx := context.Background()

	fixture := newCaptureApprovalFixture(t)

	command, area := prepareCustomApproval(
		t,
		fixture,
		false,
	)

	result, err := fixture.fixture.service.ApproveCaptureReview(
		ctx,
		command,
	)
	if err != nil {
		t.Fatal(err)
	}

	if len(result.TaskIDs) != 2 ||
		len(result.MilestoneIDs) != 1 {
		t.Fatal("custom project was not materialized")
	}

	db := fixture.fixture.database

	for local, expected := range command.Input.TaskEstimates {
		key, err := id.Parse(result.TaskIDs[local])
		if err != nil {
			t.Fatal(err)
		}

		var minimum int
		var likely int
		var maximum int
		var rawArea []byte

		err = db.Reader().QueryRowContext(
			ctx,
			`
			SELECT estimate_min_minutes,
			       estimate_minutes,
			       estimate_max_minutes,
			       life_area_id
			FROM tasks
			WHERE id = ?;
			`,
			key.Bytes(),
		).Scan(
			&minimum,
			&likely,
			&maximum,
			&rawArea,
		)
		if err != nil {
			t.Fatal(err)
		}

		if minimum != expected.OptimisticMinutes ||
			likely != expected.LikelyMinutes ||
			maximum != expected.PessimisticMinutes {
			t.Fatal("three-point estimate was not preserved")
		}

		if string(rawArea) != string(area.Bytes()) {
			t.Fatal("reviewed life-area assignment was lost")
		}
	}

	var dependencyType string
	var lag int

	err = db.Reader().QueryRowContext(
		ctx,
		`
		SELECT dependency_type, lag_minutes
		FROM task_dependencies;
		`,
	).Scan(
		&dependencyType,
		&lag,
	)
	if err != nil {
		t.Fatal(err)
	}

	if dependencyType != "start_to_start" ||
		lag != 15 {
		t.Fatal("reviewed dependency semantics were lost")
	}

	var scenarioCount int

	err = db.Reader().QueryRowContext(
		ctx,
		`
		SELECT json_array_length(
			json_extract(
				payload_json,
				'$.capture_review.scenarios'
			)
		)
		FROM domain_events
		WHERE event_type = 'proposal.approved';
		`,
	).Scan(&scenarioCount)
	if err != nil {
		t.Fatal(err)
	}

	if scenarioCount != 3 {
		t.Fatal("approval history lost reviewed scenarios")
	}

	replay, err := fixture.fixture.service.ApproveCaptureReview(
		ctx,
		command,
	)
	if err != nil {
		t.Fatal(err)
	}

	if !replay.AlreadyCommitted ||
		replay.ProjectID != result.ProjectID {
		t.Fatal("custom approval replay created new records")
	}

	if countRows(
		t,
		db,
		"SELECT count(*) FROM commitments",
	) != 0 {
		t.Fatal("project approval created unauthorized commitments")
	}

	t.Log("CUSTOM_PROJECT_APPROVAL=PASS")
	t.Log("THREE_POINT_ESTIMATE_PERSISTENCE=PASS")
	t.Log("LIFE_AREA_ASSIGNMENT_PERSISTENCE=PASS")
	t.Log("DEPENDENCY_TYPE_AND_LAG_PERSISTENCE=PASS")
	t.Log("SCENARIO_HISTORY_PERSISTENCE=PASS")
}

func TestReviewedCustomApprovalRejectsArchivedLifeArea(t *testing.T) {
	fixture := newCaptureApprovalFixture(t)

	command, _ := prepareCustomApproval(
		t,
		fixture,
		true,
	)

	_, err := fixture.fixture.service.ApproveCaptureReview(
		context.Background(),
		command,
	)

	if !errors.Is(err, approval.ErrSourceRevisionConflict) {
		t.Fatalf("unexpected archived category result: %v", err)
	}

	assertNoCaptureApprovalWrites(t, fixture)

	t.Log("ARCHIVED_LIFE_AREA_REJECTED=PASS")
}
