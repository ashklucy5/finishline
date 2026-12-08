//go:build windows

package integration

import (
	"bytes"
	"context"
	"testing"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/app"
	"github.com/ashklucy5/finishline/backend/internal/bootstrap"
	"github.com/ashklucy5/finishline/backend/internal/config"

	goalmetricsmodule "github.com/ashklucy5/finishline/backend/internal/features/goalmetrics"
	goalsmodule "github.com/ashklucy5/finishline/backend/internal/features/goals"
	goalsdomain "github.com/ashklucy5/finishline/backend/internal/features/goals/domain"
	knowledgemodule "github.com/ashklucy5/finishline/backend/internal/features/knowledge"
	lifeareasmodule "github.com/ashklucy5/finishline/backend/internal/features/lifeareas"
	projectmodule "github.com/ashklucy5/finishline/backend/internal/features/projects"
	projectdomain "github.com/ashklucy5/finishline/backend/internal/features/projects/domain"
	recurrencemodule "github.com/ashklucy5/finishline/backend/internal/features/recurrence"
	recurrencedomain "github.com/ashklucy5/finishline/backend/internal/features/recurrence/domain"
	searchmodule "github.com/ashklucy5/finishline/backend/internal/features/search"
	tagsmodule "github.com/ashklucy5/finishline/backend/internal/features/tags"
	taskmodule "github.com/ashklucy5/finishline/backend/internal/features/tasks"
)

type bootstrapApplication struct {
	app    *app.Application
	closed bool
}

func openCrossDomainApplication(
	t *testing.T,
	ctx context.Context,
	dataDir string,
) *bootstrapApplication {
	t.Helper()

	application, err := bootstrap.NewWithOptions(
		ctx,
		config.Options{
			DataDir:  dataDir,
			LogLevel: "error",
		},
	)
	if err != nil {
		t.Fatalf("bootstrap FINISHLINE application: %v", err)
	}

	wrapper := &bootstrapApplication{
		app: application,
	}

	t.Cleanup(func() {
		if !wrapper.closed {
			if err := wrapper.app.Close(); err != nil {
				t.Errorf("cleanup FINISHLINE application: %v", err)
			}
			wrapper.closed = true
		}
	})

	return wrapper
}

func closeCrossDomainApplication(
	t *testing.T,
	application *bootstrapApplication,
) {
	t.Helper()

	if application == nil ||
		application.app == nil ||
		application.closed {
		return
	}

	if err := application.app.Close(); err != nil {
		t.Fatalf("close FINISHLINE application: %v", err)
	}

	application.closed = true
}

func requireCrossDomain(
	t *testing.T,
	condition bool,
	message string,
) {
	t.Helper()

	if !condition {
		t.Fatal(message)
	}
}

func TestCrossDomainWorkflowPersistsAcrossApplicationRestart(t *testing.T) {
	ctx, cancel := context.WithTimeout(
		context.Background(),
		2*time.Minute,
	)
	defer cancel()

	// Isolated database and encrypted vault.
	// Never uses the user's normal FINISHLINE data directory.
	dataDir := t.TempDir()

	// ========================================================
	// APPLICATION INSTANCE 1: CREATE COMPLETE WORKFLOW
	// ========================================================

	first := openCrossDomainApplication(t, ctx, dataDir)

	// --------------------------------------------------------
	// 1. Life Area -> Goal
	// --------------------------------------------------------

	area, err := first.app.LifeAreas().CreateLifeArea(
		ctx,
		lifeareasmodule.CreateLifeAreaCommand{
			Name:        "Crossdomain Engineering",
			Description: "Cross-domain integration test area",
			Color:       "#64748B",
			SortOrder:   1,
		},
	)
	if err != nil {
		t.Fatalf("create Life Area: %v", err)
	}

	goal, err := first.app.Goals().CreateGoal(
		ctx,
		goalsmodule.CreateGoalCommand{
			AreaID:          area.ID(),
			Title:           "Crossdomain Delivery Goal",
			Outcome:         "Deliver a complete integrated workflow",
			SuccessCriteria: "All linked records remain consistent after restart",
			Priority:        goalsdomain.PriorityP3,
		},
	)
	if err != nil {
		t.Fatalf("create Goal: %v", err)
	}

	// --------------------------------------------------------
	// 2. Goal Metrics
	// --------------------------------------------------------

	baseline := 0.0
	current := 0.0

	metric, err := first.app.GoalMetrics().CreateGoalMetric(
		ctx,
		goalmetricsmodule.CreateGoalMetricCommand{
			GoalID:        goal.ID(),
			Name:          "Integrated workflow milestones",
			TargetValue:   10,
			CurrentValue:  &current,
			BaselineValue: &baseline,
			Unit:          "milestones",
			Direction:     goalmetricsmodule.DirectionIncrease,
		},
	)
	if err != nil {
		t.Fatalf("create Goal Metric: %v", err)
	}

	metric, err = first.app.GoalMetrics().RecordGoalMetricMeasurement(
		ctx,
		goalmetricsmodule.RecordGoalMetricMeasurementCommand{
			MetricID:         metric.ID(),
			ExpectedRevision: metric.Revision(),
			Value:            2,
		},
	)
	if err != nil {
		t.Fatalf("record Goal Metric measurement: %v", err)
	}

	// --------------------------------------------------------
	// 3. Project -> Goal association
	// --------------------------------------------------------

	project, err := first.app.Projects().CreateProject(
		ctx,
		projectmodule.CreateProjectCommand{
			Title:       "Crossdomain Project",
			Description: "Project for full workflow integration",
			Priority:    projectdomain.PriorityP3,
			Timezone:    "UTC",
		},
	)
	if err != nil {
		t.Fatalf("create Project: %v", err)
	}

	if _, err := first.app.GoalProjects().LinkProjectToGoal(
		ctx,
		projectmodule.LinkProjectToGoalCommand{
			GoalID:    goal.ID(),
			ProjectID: project.ID(),
		},
	); err != nil {
		t.Fatalf("link Project to Goal: %v", err)
	}

	project, err = first.app.Projects().ChangeProjectStatus(
		ctx,
		projectmodule.ChangeProjectStatusCommand{
			ProjectID:        project.ID(),
			ExpectedRevision: project.Revision(),
			Status:           projectdomain.StatusActive,
		},
	)
	if err != nil {
		t.Fatalf("activate Project: %v", err)
	}

	// --------------------------------------------------------
	// 4. Project -> Milestone -> Deliverable
	// --------------------------------------------------------

	milestone, err := first.app.Planning().CreateMilestone(
		ctx,
		projectmodule.CreateMilestoneCommand{
			ProjectID:   project.ID(),
			Title:       "Crossdomain Foundation",
			Description: "Complete the shared foundation",
			Sequence:    1,
		},
	)
	if err != nil {
		t.Fatalf("create Milestone: %v", err)
	}

	milestoneID := milestone.ID()

	deliverable, err := first.app.Planning().CreateDeliverable(
		ctx,
		projectmodule.CreateDeliverableCommand{
			ProjectID:          project.ID(),
			MilestoneID:        &milestoneID,
			Title:              "Crossdomain Integrated Deliverable",
			AcceptanceCriteria: "All domain relationships persist correctly",
		},
	)
	if err != nil {
		t.Fatalf("create Deliverable: %v", err)
	}

	// --------------------------------------------------------
	// 5. Deliverable -> Tasks
	// --------------------------------------------------------

	projectID := project.ID()
	areaID := area.ID()

	primaryTask, err := first.app.Tasks().CreateTask(
		ctx,
		taskmodule.CreateTaskCommand{
			ProjectID:   &projectID,
			LifeAreaID:  &areaID,
			MilestoneID: &milestoneID,
			Title:       "Crossdomain Primary Task",
			Description: "Implement the primary integrated workflow",
			Type:        taskmodule.TaskTypeTask,
			Priority:    taskmodule.TaskPriority3,
		},
	)
	if err != nil {
		t.Fatalf("create primary Task: %v", err)
	}

	templateTask, err := first.app.Tasks().CreateTask(
		ctx,
		taskmodule.CreateTaskCommand{
			ProjectID:   &projectID,
			LifeAreaID:  &areaID,
			MilestoneID: &milestoneID,
			Title:       "Crossdomain Recurring Template",
			Description: "Recurring integrated workflow preparation",
			Type:        taskmodule.TaskTypeTask,
			Priority:    taskmodule.TaskPriority3,
		},
	)
	if err != nil {
		t.Fatalf("create recurrence template Task: %v", err)
	}

	if _, err := first.app.TaskRelationships().LinkTaskGoal(
		ctx,
		taskmodule.LinkTaskGoalCommand{
			TaskID: primaryTask.ID(),
			GoalID: goal.ID(),
		},
	); err != nil {
		t.Fatalf("link Task to Goal: %v", err)
	}

	if _, err := first.app.TaskRelationships().LinkTaskDeliverable(
		ctx,
		taskmodule.LinkTaskDeliverableCommand{
			TaskID:        primaryTask.ID(),
			DeliverableID: deliverable.ID(),
			Role:          taskmodule.DeliverableContributionRequired,
		},
	); err != nil {
		t.Fatalf("link Task to Deliverable: %v", err)
	}

	if _, err := first.app.TaskRelationships().AddTaskDependency(
		ctx,
		taskmodule.AddTaskDependencyCommand{
			PredecessorTaskID: primaryTask.ID(),
			SuccessorTaskID:   templateTask.ID(),
			Type:              taskmodule.DependencyFinishToStart,
			LagMinutes:        0,
		},
	); err != nil {
		t.Fatalf("create Task dependency: %v", err)
	}

	primaryTask, err = first.app.Tasks().ChangeTaskStatus(
		ctx,
		taskmodule.ChangeTaskStatusCommand{
			TaskID:           primaryTask.ID(),
			ExpectedRevision: primaryTask.Revision(),
			Status:           taskmodule.TaskStatusInProgress,
		},
	)
	if err != nil {
		t.Fatalf("change primary Task status: %v", err)
	}

	// --------------------------------------------------------
	// 6. Task -> Tag
	// --------------------------------------------------------

	tag, err := first.app.Tags().CreateTag(
		ctx,
		tagsmodule.CreateTagCommand{
			Name:  "crossdomain-integration",
			Color: "#0F766E",
		},
	)
	if err != nil {
		t.Fatalf("create Tag: %v", err)
	}

	if _, err := first.app.Tags().LinkTaskTag(
		ctx,
		tagsmodule.LinkTaskTagCommand{
			TaskID: primaryTask.ID(),
			TagID:  tag.ID(),
		},
	); err != nil {
		t.Fatalf("link Tag to Task: %v", err)
	}

	// --------------------------------------------------------
	// 7. Task -> Recurrence -> generated occurrence
	// --------------------------------------------------------

	series, err := first.app.Recurrence().CreateSeries(
		ctx,
		recurrencemodule.CreateSeriesCommand{
			TemplateTaskID: templateTask.ID(),
			Rule: recurrencedomain.RecurrenceRule{
				Frequency: recurrencedomain.RecurrenceDaily,
				Interval:  1,
			},
			Schedule: recurrencedomain.RecurrenceSchedule{
				StartDate: "2030-01-01",
				LocalTime: "09:00",
				TimeZone:  "UTC",
			},
		},
	)
	if err != nil {
		t.Fatalf("create Recurrence series: %v", err)
	}

	nextOccurrenceKey := series.NextOccurrenceKey()

	occurrence, created, err := first.app.Recurrence().GenerateOccurrence(
		ctx,
		recurrencemodule.GenerateOccurrenceCommand{
			SeriesID:         series.ID(),
			OccurrenceKey:    nextOccurrenceKey,
			ExpectedRevision: series.Revision(),
		},
	)
	if err != nil {
		t.Fatalf("generate recurrence occurrence: %v", err)
	}

	if !created || occurrence == nil || occurrence.TaskID.IsZero() {
		t.Fatal("recurrence did not create a valid occurrence Task")
	}

	// --------------------------------------------------------
	// 8. Knowledge: Project Note, Task Note and Project Decision
	// --------------------------------------------------------

	projectIDForNote := project.ID()

	projectNote, err := first.app.Knowledge().CreateNote(
		ctx,
		knowledgemodule.CreateNoteCommand{
			ProjectID: &projectIDForNote,
			Title:     "Crossdomain Integration Note",
			Body:      "Crossdomain workflow persistence and recovery notes",
		},
	)
	if err != nil {
		t.Fatalf("create Project Note: %v", err)
	}

	taskIDForNote := primaryTask.ID()

	taskNote, err := first.app.Knowledge().CreateNote(
		ctx,
		knowledgemodule.CreateNoteCommand{
			TaskID: &taskIDForNote,
			Title:  "Crossdomain Task Execution Note",
			Body:   "Crossdomain task execution details",
		},
	)
	if err != nil {
		t.Fatalf("create Task Note: %v", err)
	}

	decision, err := first.app.Knowledge().CreateProjectDecision(
		ctx,
		knowledgemodule.CreateProjectDecisionCommand{
			ProjectID:    project.ID(),
			Title:        "Crossdomain Architecture Decision",
			Context:      "Review of the integrated domain workflow",
			Decision:     "Keep domain ownership explicit",
			Rationale:    "Preserve clear aggregate and lifecycle boundaries",
			Consequences: "Relationships remain independently verifiable",
		},
	)
	if err != nil {
		t.Fatalf("create Project Decision: %v", err)
	}

	// --------------------------------------------------------
	// 9. Encrypted attachment owned by the Task Note
	// --------------------------------------------------------

	attachmentContent := []byte(
		"FINISHLINE cross-domain encrypted attachment persistence test.",
	)

	attachment, err := first.app.Knowledge().AddAttachment(
		ctx,
		knowledgemodule.AddAttachmentCommand{
			NoteID:    taskNote.ID(),
			FileName:  "crossdomain-reference.txt",
			MIMEType:  "text/plain",
			SizeBytes: int64(len(attachmentContent)),
			Source:    bytes.NewReader(attachmentContent),
		},
	)
	if err != nil {
		t.Fatalf("add encrypted attachment: %v", err)
	}

	if err := first.app.Knowledge().VerifyAttachment(
		ctx,
		knowledgemodule.AttachmentIDQuery{
			AttachmentID: attachment.ID(),
		},
	); err != nil {
		t.Fatalf("verify encrypted attachment before restart: %v", err)
	}

	// --------------------------------------------------------
	// 10. Search projection and duplicate suggestions
	// --------------------------------------------------------

	searchResults, err := first.app.Search().Search(
		ctx,
		searchmodule.SearchQuery{
			Text: "crossdomain",
		},
	)
	if err != nil {
		t.Fatalf("Search before restart: %v", err)
	}

	foundProject := false
	foundTask := false
	foundNote := false
	foundDecision := false

	for _, result := range searchResults {
		switch result.EntityType {
		case searchmodule.EntityProject:
			foundProject = foundProject || result.EntityID == project.ID()
		case searchmodule.EntityTask:
			foundTask = foundTask || result.EntityID == primaryTask.ID()
		case searchmodule.EntityNote:
			foundNote = foundNote || result.EntityID == projectNote.ID()
		case searchmodule.EntityProjectDecision:
			foundDecision = foundDecision || result.EntityID == decision.ID()
		}
	}

	requireCrossDomain(t, foundProject, "Search omitted the Project")
	requireCrossDomain(t, foundTask, "Search omitted the primary Task")
	requireCrossDomain(t, foundNote, "Search omitted the Project Note")
	requireCrossDomain(t, foundDecision, "Search omitted the Project Decision")

	duplicates, err := first.app.Search().SuggestDuplicates(
		ctx,
		searchmodule.DuplicateQuery{
			Text:  "Crossdomain Integration Note",
			Limit: 10,
		},
	)
	if err != nil {
		t.Fatalf("duplicate suggestions before restart: %v", err)
	}

	foundDuplicate := false

	for _, suggestion := range duplicates {
		if suggestion.Result.EntityID == projectNote.ID() {
			foundDuplicate = true
			break
		}
	}

	requireCrossDomain(
		t,
		foundDuplicate,
		"duplicate suggestions omitted the Project Note",
	)

	// --------------------------------------------------------
	// 11. Verify cross-domain relationships before restart
	// --------------------------------------------------------

	goalProjectLinks, err := first.app.GoalProjects().ListGoalProjectLinksByGoal(
		ctx,
		projectmodule.ListGoalProjectLinksByGoalQuery{
			GoalID: goal.ID(),
		},
	)
	if err != nil {
		t.Fatalf("list Goal-Project links: %v", err)
	}
	requireCrossDomain(
		t,
		len(goalProjectLinks) == 1,
		"Goal-Project association was not persisted",
	)

	taskGoalLinks, err := first.app.TaskRelationships().ListTaskGoals(
		ctx,
		primaryTask.ID(),
	)
	if err != nil {
		t.Fatalf("list Task-Goal links: %v", err)
	}
	requireCrossDomain(
		t,
		len(taskGoalLinks) == 1,
		"Task-Goal association was not persisted",
	)

	taskDeliverableLinks, err := first.app.TaskRelationships().ListTaskDeliverables(
		ctx,
		primaryTask.ID(),
	)
	if err != nil {
		t.Fatalf("list Task-Deliverable links: %v", err)
	}
	requireCrossDomain(
		t,
		len(taskDeliverableLinks) == 1,
		"Task-Deliverable association was not persisted",
	)

	taskDependencies, err := first.app.TaskRelationships().ListTaskDependencies(
		ctx,
		primaryTask.ID(),
	)
	if err != nil {
		t.Fatalf("list Task dependencies: %v", err)
	}
	requireCrossDomain(
		t,
		len(taskDependencies) == 1,
		"Task dependency was not persisted",
	)

	taskTags, err := first.app.Tags().ListTaskTags(
		ctx,
		primaryTask.ID(),
	)
	if err != nil {
		t.Fatalf("list Task Tags: %v", err)
	}
	requireCrossDomain(
		t,
		len(taskTags) == 1,
		"Task-Tag association was not persisted",
	)

	projectHistoryBeforeRestart, err := first.app.History().ListProjectHistory(
		ctx,
		project.ID(),
		200,
		0,
	)
	if err != nil {
		t.Fatalf("read Project History before restart: %v", err)
	}

	if len(projectHistoryBeforeRestart) < 4 {
		t.Fatalf(
			"Project History contains %d events, want at least 4",
			len(projectHistoryBeforeRestart),
		)
	}

	// Save identifiers required after reopening the application.
	areaID = area.ID()
	goalID := goal.ID()
	metricID := metric.ID()
	projectIDValue := project.ID()
	milestoneIDValue := milestone.ID()
	deliverableID := deliverable.ID()
	primaryTaskID := primaryTask.ID()
	templateTaskID := templateTask.ID()
	occurrenceTaskID := occurrence.TaskID
	tagID := tag.ID()
	seriesID := series.ID()
	projectNoteID := projectNote.ID()
	taskNoteID := taskNote.ID()
	decisionID := decision.ID()
	attachmentID := attachment.ID()

	// Close database and vault handles before reopening.
	closeCrossDomainApplication(t, first)

	// ========================================================
	// APPLICATION INSTANCE 2: VERIFY PERSISTENCE AFTER RESTART
	// ========================================================

	second := openCrossDomainApplication(t, ctx, dataDir)
	defer closeCrossDomainApplication(t, second)

	// --------------------------------------------------------
	// 12. Life Area and Goal
	// --------------------------------------------------------

	loadedArea, err := second.app.LifeAreas().GetLifeArea(ctx, areaID)
	if err != nil {
		t.Fatalf("read Life Area after restart: %v", err)
	}
	requireCrossDomain(
		t,
		loadedArea.Name() == "Crossdomain Engineering",
		"Life Area changed after restart",
	)

	loadedGoal, err := second.app.Goals().GetGoal(ctx, goalID)
	if err != nil {
		t.Fatalf("read Goal after restart: %v", err)
	}
	requireCrossDomain(
		t,
		loadedGoal.Title() == "Crossdomain Delivery Goal",
		"Goal changed after restart",
	)

	loadedMetric, err := second.app.GoalMetrics().GetGoalMetric(ctx, metricID)
	if err != nil {
		t.Fatalf("read Goal Metric after restart: %v", err)
	}
	requireCrossDomain(
		t,
		loadedMetric.CurrentValue() == 2,
		"Goal Metric measurement was not persisted",
	)

	// --------------------------------------------------------
	// 13. Project and Goal association
	// --------------------------------------------------------

	loadedProject, err := second.app.Projects().GetProject(ctx, projectIDValue)
	if err != nil {
		t.Fatalf("read Project after restart: %v", err)
	}
	requireCrossDomain(
		t,
		loadedProject.Title() == "Crossdomain Project",
		"Project changed after restart",
	)
	requireCrossDomain(
		t,
		loadedProject.Status() == projectdomain.StatusActive,
		"Project status was not persisted",
	)

	loadedGoalProjectLinks, err := second.app.GoalProjects().ListGoalProjectLinksByGoal(
		ctx,
		projectmodule.ListGoalProjectLinksByGoalQuery{
			GoalID: goalID,
		},
	)
	if err != nil {
		t.Fatalf("read Goal-Project association after restart: %v", err)
	}
	requireCrossDomain(
		t,
		len(loadedGoalProjectLinks) == 1,
		"Goal-Project association disappeared after restart",
	)

	// --------------------------------------------------------
	// 14. Milestone and Deliverable
	// --------------------------------------------------------

	milestones, err := second.app.Planning().ListMilestones(
		ctx,
		projectmodule.ListMilestonesQuery{
			ProjectID: projectIDValue,
		},
	)
	if err != nil {
		t.Fatalf("read Milestones after restart: %v", err)
	}
	requireCrossDomain(
		t,
		len(milestones) == 1 && milestones[0].ID() == milestoneIDValue,
		"Milestone did not persist",
	)

	deliverables, err := second.app.Planning().ListDeliverablesByProject(
		ctx,
		projectmodule.ListDeliverablesByProjectQuery{
			ProjectID: projectIDValue,
		},
	)
	if err != nil {
		t.Fatalf("read Deliverables after restart: %v", err)
	}
	requireCrossDomain(
		t,
		len(deliverables) == 1 && deliverables[0].ID() == deliverableID,
		"Deliverable did not persist",
	)

	// --------------------------------------------------------
	// 15. Tasks, relationships, Tags and Recurrence
	// --------------------------------------------------------

	loadedPrimaryTask, err := second.app.Tasks().GetTask(ctx, primaryTaskID)
	if err != nil {
		t.Fatalf("read primary Task after restart: %v", err)
	}
	requireCrossDomain(
		t,
		loadedPrimaryTask.Status() == taskmodule.TaskStatusInProgress,
		"Task status was not persisted",
	)

	if _, err := second.app.Tasks().GetTask(ctx, templateTaskID); err != nil {
		t.Fatalf("read recurrence template Task after restart: %v", err)
	}

	if _, err := second.app.Tasks().GetTask(ctx, occurrenceTaskID); err != nil {
		t.Fatalf("read generated occurrence Task after restart: %v", err)
	}

	loadedTaskGoals, err := second.app.TaskRelationships().ListTaskGoals(
		ctx,
		primaryTaskID,
	)
	if err != nil {
		t.Fatalf("read Task-Goal links after restart: %v", err)
	}
	requireCrossDomain(
		t,
		len(loadedTaskGoals) == 1 &&
			loadedTaskGoals[0].GoalID() == goalID,
		"Task-Goal association disappeared",
	)

	loadedTaskDeliverables, err := second.app.TaskRelationships().ListTaskDeliverables(
		ctx,
		primaryTaskID,
	)
	if err != nil {
		t.Fatalf("read Task-Deliverable links after restart: %v", err)
	}
	requireCrossDomain(
		t,
		len(loadedTaskDeliverables) == 1 &&
			loadedTaskDeliverables[0].DeliverableID() == deliverableID,
		"Task-Deliverable association disappeared",
	)

	loadedDependencies, err := second.app.TaskRelationships().ListTaskDependencies(
		ctx,
		primaryTaskID,
	)
	if err != nil {
		t.Fatalf("read Task dependencies after restart: %v", err)
	}
	requireCrossDomain(
		t,
		len(loadedDependencies) == 1,
		"Task dependency disappeared",
	)

	loadedTags, err := second.app.Tags().ListTaskTags(
		ctx,
		primaryTaskID,
	)
	if err != nil {
		t.Fatalf("read Task Tags after restart: %v", err)
	}
	requireCrossDomain(
		t,
		len(loadedTags) == 1 && loadedTags[0].ID() == tagID,
		"Task Tag disappeared",
	)

	loadedSeries, err := second.app.Recurrence().GetSeries(ctx, seriesID)
	if err != nil {
		t.Fatalf("read Recurrence series after restart: %v", err)
	}
	requireCrossDomain(
		t,
		loadedSeries.GeneratedCount() == 1,
		"Recurrence generated count was not persisted",
	)

	occurrences, err := second.app.Recurrence().ListOccurrences(ctx, seriesID)
	if err != nil {
		t.Fatalf("read Recurrence occurrences after restart: %v", err)
	}
	requireCrossDomain(
		t,
		len(occurrences) == 1 &&
			occurrences[0].TaskID == occurrenceTaskID,
		"Recurrence occurrence was not persisted",
	)

	// --------------------------------------------------------
	// 16. Notes, Project Decision and encrypted Attachment
	// --------------------------------------------------------

	loadedProjectNote, err := second.app.Knowledge().GetNote(ctx, projectNoteID)
	if err != nil {
		t.Fatalf("read Project Note after restart: %v", err)
	}
	requireCrossDomain(
		t,
		loadedProjectNote.Title() == "Crossdomain Integration Note",
		"Project Note changed after restart",
	)

	loadedTaskNote, err := second.app.Knowledge().GetNote(ctx, taskNoteID)
	if err != nil {
		t.Fatalf("read Task Note after restart: %v", err)
	}
	requireCrossDomain(
		t,
		loadedTaskNote.Title() == "Crossdomain Task Execution Note",
		"Task Note changed after restart",
	)

	loadedDecision, err := second.app.Knowledge().GetProjectDecision(
		ctx,
		decisionID,
	)
	if err != nil {
		t.Fatalf("read Project Decision after restart: %v", err)
	}
	requireCrossDomain(
		t,
		loadedDecision.Title() == "Crossdomain Architecture Decision",
		"Project Decision changed after restart",
	)

	loadedAttachments, err := second.app.Knowledge().ListAttachments(
		ctx,
		knowledgemodule.ListAttachmentsQuery{
			NoteID: taskNoteID,
		},
	)
	if err != nil {
		t.Fatalf("read attachment metadata after restart: %v", err)
	}
	requireCrossDomain(
		t,
		len(loadedAttachments) == 1 &&
			loadedAttachments[0].ID() == attachmentID,
		"Attachment metadata disappeared after restart",
	)

	if err := second.app.Knowledge().VerifyAttachment(
		ctx,
		knowledgemodule.AttachmentIDQuery{
			AttachmentID: attachmentID,
		},
	); err != nil {
		t.Fatalf("verify encrypted Attachment after restart: %v", err)
	}

	var exported bytes.Buffer

	if err := second.app.Knowledge().ExportAttachment(
		ctx,
		knowledgemodule.AttachmentIDQuery{
			AttachmentID: attachmentID,
		},
		&exported,
	); err != nil {
		t.Fatalf("export encrypted Attachment after restart: %v", err)
	}

	requireCrossDomain(
		t,
		bytes.Equal(exported.Bytes(), attachmentContent),
		"decrypted Attachment content changed after restart",
	)

	// --------------------------------------------------------
	// 17. History projections after restart
	// --------------------------------------------------------

	projectHistoryAfterRestart, err := second.app.History().ListProjectHistory(
		ctx,
		projectIDValue,
		200,
		0,
	)
	if err != nil {
		t.Fatalf("read Project History after restart: %v", err)
	}

	foundProjectCreated := false
	foundTaskCreated := false
	foundTaskStatusChanged := false

	for _, event := range projectHistoryAfterRestart {
		switch event.EventType() {
		case "project.created":
			foundProjectCreated = true
		case "task.created":
			foundTaskCreated = true
		case "task.status_changed":
			foundTaskStatusChanged = true
		}
	}

	requireCrossDomain(
		t,
		foundProjectCreated,
		"Project History lost project.created",
	)
	requireCrossDomain(
		t,
		foundTaskCreated,
		"Project History lost task.created",
	)
	requireCrossDomain(
		t,
		foundTaskStatusChanged,
		"Project History lost task.status_changed",
	)

	loadedTaskHistory, err := second.app.History().ListTaskHistory(
		ctx,
		primaryTaskID,
		100,
		0,
	)
	if err != nil {
		t.Fatalf("read Task History after restart: %v", err)
	}
	requireCrossDomain(
		t,
		len(loadedTaskHistory) >= 2,
		"Task History did not preserve Task lifecycle events",
	)

	// --------------------------------------------------------
	// 18. FTS5 Search after restart
	// --------------------------------------------------------

	loadedSearchResults, err := second.app.Search().Search(
		ctx,
		searchmodule.SearchQuery{
			Text: "crossdomain",
		},
	)
	if err != nil {
		t.Fatalf("Search after restart: %v", err)
	}

	foundPersistedProject := false
	foundPersistedTask := false
	foundPersistedNote := false
	foundPersistedDecision := false

	for _, result := range loadedSearchResults {
		switch result.EntityType {
		case searchmodule.EntityProject:
			foundPersistedProject = foundPersistedProject ||
				result.EntityID == projectIDValue
		case searchmodule.EntityTask:
			foundPersistedTask = foundPersistedTask ||
				result.EntityID == primaryTaskID
		case searchmodule.EntityNote:
			foundPersistedNote = foundPersistedNote ||
				result.EntityID == projectNoteID
		case searchmodule.EntityProjectDecision:
			foundPersistedDecision = foundPersistedDecision ||
				result.EntityID == decisionID
		}
	}

	requireCrossDomain(
		t,
		foundPersistedProject,
		"Search lost Project after restart",
	)
	requireCrossDomain(
		t,
		foundPersistedTask,
		"Search lost Task after restart",
	)
	requireCrossDomain(
		t,
		foundPersistedNote,
		"Search lost Note after restart",
	)
	requireCrossDomain(
		t,
		foundPersistedDecision,
		"Search lost Project Decision after restart",
	)

	// --------------------------------------------------------
	// 19. Duplicate suggestions after restart
	// --------------------------------------------------------

	loadedDuplicates, err := second.app.Search().SuggestDuplicates(
		ctx,
		searchmodule.DuplicateQuery{
			Text:  "Crossdomain Integration Note",
			Limit: 10,
		},
	)
	if err != nil {
		t.Fatalf("duplicate suggestions after restart: %v", err)
	}

	foundPersistedDuplicate := false

	for _, suggestion := range loadedDuplicates {
		if suggestion.Result.EntityID == projectNoteID {
			foundPersistedDuplicate = true
			break
		}
	}

	requireCrossDomain(
		t,
		foundPersistedDuplicate,
		"duplicate suggestions lost the Project Note after restart",
	)
}
