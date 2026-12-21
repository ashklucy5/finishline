package app

import (
	"context"
	"crypto/rand"
	"io"
	"log/slog"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	capture "github.com/ashklucy5/finishline/backend/internal/features/capture"
	capturesqlite "github.com/ashklucy5/finishline/backend/internal/features/capture/infrastructure/sqlite"
	"github.com/ashklucy5/finishline/backend/internal/features/search"
	searchsqlite "github.com/ashklucy5/finishline/backend/internal/features/search/infrastructure/sqlite"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/graph/readmodel"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/intake"
	"github.com/ashklucy5/finishline/backend/internal/platform/database/migrator"
	platformsqlite "github.com/ashklucy5/finishline/backend/internal/platform/database/sqlite"
	"github.com/ashklucy5/finishline/backend/internal/shared/clock"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

func TestAnalyzeCapturePreservesStoredInbox(t *testing.T) {
	ctx := context.Background()
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		t.Fatal(err)
	}
	db, err := platformsqlite.Open(ctx, platformsqlite.Config{
		Path: filepath.Join(t.TempDir(), "capture.db"),
		Key:  key, ReaderPoolSize: 2, BusyTimeout: 5 * time.Second,
	})
	if err != nil {
		clear(key)
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Error(err)
		}
		clear(key)
	})
	if _, err := migrator.Apply(ctx, db.Writer(), slog.New(slog.NewTextHandler(io.Discard, nil))); err != nil {
		t.Fatal(err)
	}
	if err := searchsqlite.EnsureSchema(ctx, db.Writer()); err != nil {
		t.Fatal(err)
	}
	projectID := id.UUID{1}
	now := time.Now().UnixMilli()
	if _, err := db.Writer().ExecContext(ctx, "INSERT INTO projects(id,title,created_at_ms,updated_at_ms) VALUES(?,?,?,?)",
		projectID.Bytes(), "I need to finish my research paper", now, now); err != nil {
		t.Fatal(err)
	}
	repo, err := capturesqlite.NewRepository(db.Writer(), db.Reader())
	if err != nil {
		t.Fatal(err)
	}
	module, err := capture.NewModule(repo, clock.SystemClock{})
	if err != nil {
		t.Fatal(err)
	}
	application := &Application{captureService: module.Service()}
	item, err := application.Capture().CreateCaptureItem(ctx, capture.CreateCaptureItemCommand{
		RawText: "I need to finish my research paper in 2 days",
		Source:  capture.SourceManual,
	})
	if err != nil {
		t.Fatal(err)
	}
	before, err := application.Capture().GetCaptureItem(ctx, item.ID())
	if err != nil {
		t.Fatal(err)
	}
	var projectsBefore, tasksBefore int
	if err := db.Reader().QueryRowContext(ctx, "SELECT count(*) FROM projects").Scan(&projectsBefore); err != nil {
		t.Fatal(err)
	}
	if err := db.Reader().QueryRowContext(ctx, "SELECT count(*) FROM tasks").Scan(&tasksBefore); err != nil {
		t.Fatal(err)
	}
	report, err := application.AnalyzeCapture(ctx, item.ID(), "Asia/Tokyo")
	if err != nil {
		t.Fatal(err)
	}
	if report.Preview.Proposal == nil || report.Preview.CommitAllowed || !report.Preview.ReadOnly ||
		report.CapacityState != "read_model_unavailable" {
		t.Fatalf("unexpected preview: %+v", report)
	}
	graphRepo, err := readmodel.NewSQLiteRepository(db.Reader())
	if err != nil {
		t.Fatal(err)
	}
	graphService, err := readmodel.NewService(graphRepo, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := application.SetGraphReadModel(graphService); err != nil {
		t.Fatal(err)
	}
	searchRepo, err := searchsqlite.NewRepository(db.Reader())
	if err != nil {
		t.Fatal(err)
	}
	searchModule, err := search.NewModule(searchRepo)
	if err != nil {
		t.Fatal(err)
	}
	if err := application.SetSearch(searchModule.Service()); err != nil {
		t.Fatal(err)
	}
	report, err = application.AnalyzeCapture(ctx, item.ID(), "Asia/Tokyo")
	if err != nil {
		t.Fatal(err)
	}
	if report.DuplicateState != "checked" || report.CapacityState != "checked" ||
		report.Capacity == nil || report.Capacity.Assessment != "availability_unknown" {
		t.Fatalf("missing local evidence: %+v", report)
	}
	found := false
	for _, match := range report.SimilarRecords {
		if match.EntityID == projectID.String() && match.EntityType == search.EntityProject {
			found = true
		}
	}
	if !found {
		t.Fatal("existing project not suggested by local duplicate search")
	}
	reviewInput := intake.ReviewInput{
		Title:       "Research manuscript",
		PlaybookID:  "thesis-project",
		Scope:       "Prepare a complete manuscript.",
		Done:        "The manuscript is ready for submission.",
		Progress:    "Not started.",
		Constraints: "Preserve existing commitments.",
		TargetDate: time.Now().
			UTC().
			AddDate(0, 0, 2).
			Format("2006-01-02"),
		Answers: map[string]string{
			"thesis.topic": "Hydraulic system diagnosis",
		},
		TaskMinutes: make(map[string]int),
	}

	for _, item := range report.Preview.Proposal.Tasks {
		reviewInput.TaskMinutes[item.LocalID] = 20
	}

	review, err := application.ReviewCapture(
		ctx,
		item.ID(),
		"UTC",
		reviewInput,
	)
	if err != nil {
		t.Fatal(err)
	}

	if !review.Plan.ReadOnly ||
		review.Plan.CommitAllowed ||
		review.Plan.Digest == "" ||
		review.Plan.CriticalPathMinutes == nil {
		t.Fatal("application did not produce a valid reviewed plan")
	}

	if review.CapacityState != "checked" ||
		review.Schedule == nil ||
		review.Schedule.State != "availability_unknown" {
		t.Fatalf("unexpected review capacity result: %+v", review)
	}

	reviewInput.TaskMinutes = nil

	suggestedReview, err := application.ReviewCapture(
		ctx,
		item.ID(),
		"UTC",
		reviewInput,
	)
	if err != nil {
		t.Fatal(err)
	}

	if len(suggestedReview.Plan.MissingEstimates) !=
		len(suggestedReview.Plan.Proposal.Tasks) {
		t.Fatal("missing estimates were silently accepted")
	}

	if len(suggestedReview.EstimateSuggestions) !=
		len(suggestedReview.Plan.Proposal.Tasks) {
		t.Fatal("native estimate suggestions missing")
	}

	for _, suggestion := range suggestedReview.EstimateSuggestions {
		if suggestion.Source != "template_prior" ||
			suggestion.Range == nil ||
			!suggestion.RequiresConfirmation {
			t.Fatalf("invalid estimate suggestion: %+v", suggestion)
		}
	}

	if suggestedReview.Plan.CriticalPathMinutes != nil {
		t.Fatal("unconfirmed priors entered the reviewed critical path")
	}

	after, err := application.Capture().GetCaptureItem(ctx, item.ID())
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(before.Snapshot(), after.Snapshot()) {
		t.Fatal("analysis modified the stored capture")
	}
	var projectsAfter, tasksAfter int
	if err := db.Reader().QueryRowContext(ctx, "SELECT count(*) FROM projects").Scan(&projectsAfter); err != nil {
		t.Fatal(err)
	}
	if err := db.Reader().QueryRowContext(ctx, "SELECT count(*) FROM tasks").Scan(&tasksAfter); err != nil {
		t.Fatal(err)
	}
	if projectsAfter != projectsBefore || tasksAfter != tasksBefore {
		t.Fatal("read-only analysis materialized work")
	}
}
