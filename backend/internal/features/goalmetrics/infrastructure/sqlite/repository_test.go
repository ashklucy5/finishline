package sqlite

import (
	"context"
	"crypto/rand"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"path/filepath"
	"testing"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/features/goalmetrics/domain"
	"github.com/ashklucy5/finishline/backend/internal/features/goalmetrics/ports"
	goalsdomain "github.com/ashklucy5/finishline/backend/internal/features/goals/domain"
	goalssqlite "github.com/ashklucy5/finishline/backend/internal/features/goals/infrastructure/sqlite"
	"github.com/ashklucy5/finishline/backend/internal/platform/database/migrator"
	platformsqlite "github.com/ashklucy5/finishline/backend/internal/platform/database/sqlite"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

var _ ports.Repository = (*Repository)(nil)

type goalMetricRepositoryFixture struct {
	repository *Repository
	db         *sql.DB
	goalID     id.UUID
	now        time.Time
}

func newGoalMetricRepositoryFixture(t *testing.T) goalMetricRepositoryFixture {
	t.Helper()

	ctx := context.Background()
	key := make([]byte, 32)

	if _, err := rand.Read(key); err != nil {
		t.Fatalf("generate test encryption key: %v", err)
	}

	database, err := platformsqlite.Open(
		ctx,
		platformsqlite.Config{
			Path:           filepath.Join(t.TempDir(), "goal-metrics-contract.db"),
			Key:            key,
			ReaderPoolSize: 2,
			BusyTimeout:    5 * time.Second,
		},
	)
	clear(key)

	if err != nil {
		t.Fatalf("open test database: %v", err)
	}

	t.Cleanup(func() {
		if err := database.Close(); err != nil {
			t.Errorf("close test database: %v", err)
		}
	})

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))

	if _, err := migrator.Apply(ctx, database.Writer(), logger); err != nil {
		t.Fatalf("apply embedded Atlas migrations: %v", err)
	}

	now := time.Date(2026, time.December, 2, 12, 0, 0, 0, time.UTC)
	goalID := insertGoalMetricTestGoal(t, database.Writer(), now)

	repository, err := NewRepository(database.Writer())
	if err != nil {
		t.Fatalf("construct goal metric repository: %v", err)
	}

	return goalMetricRepositoryFixture{
		repository: repository,
		db:         database.Writer(),
		goalID:     goalID,
		now:        now,
	}
}

func insertGoalMetricTestGoal(
	t *testing.T,
	db *sql.DB,
	now time.Time,
) id.UUID {
	t.Helper()

	areaID, err := id.NewUUIDv7At(now.Add(-time.Hour))
	if err != nil {
		t.Fatalf("generate life area ID: %v", err)
	}

	const insertArea = `
        INSERT INTO life_areas (
            id,
            name,
            description,
            color,
            sort_order,
            archived_at_ms,
            created_at_ms,
            updated_at_ms,
            revision
        )
        VALUES (?, ?, '', '', 0, NULL, ?, ?, 1);
    `

	if _, err := db.ExecContext(
		context.Background(),
		insertArea,
		areaID.Bytes(),
		"Goal Metrics Test Area",
		now.Add(-time.Hour).UnixMilli(),
		now.Add(-time.Hour).UnixMilli(),
	); err != nil {
		t.Fatalf("insert test life area: %v", err)
	}

	goalID, err := id.NewUUIDv7At(now)
	if err != nil {
		t.Fatalf("generate goal ID: %v", err)
	}

	goal, err := goalsdomain.NewGoal(
		goalID,
		goalsdomain.CreateParams{
			AreaID:   areaID,
			Title:    "Goal Metrics repository test",
			Priority: goalsdomain.PriorityP2,
		},
		now,
	)
	if err != nil {
		t.Fatalf("construct parent goal: %v", err)
	}

	goalRepository, err := goalssqlite.NewRepository(db)
	if err != nil {
		t.Fatalf("construct parent goal repository: %v", err)
	}

	if err := goalRepository.Create(context.Background(), goal); err != nil {
		t.Fatalf("insert parent goal: %v", err)
	}

	return goalID
}

func newIncreaseMetricForRepositoryTest(
	t *testing.T,
	goalID id.UUID,
	name string,
	now time.Time,
) *domain.GoalMetric {
	t.Helper()

	metricID, err := id.NewUUIDv7At(now)
	if err != nil {
		t.Fatalf("generate goal metric ID: %v", err)
	}

	baseline := 0.0
	current := 2.0

	metric, err := domain.NewGoalMetric(
		metricID,
		domain.CreateParams{
			GoalID:        goalID,
			Name:          name,
			TargetValue:   10,
			CurrentValue:  &current,
			BaselineValue: &baseline,
			Unit:          "credits",
			Direction:     domain.DirectionIncrease,
		},
		now,
	)
	if err != nil {
		t.Fatalf("construct goal metric: %v", err)
	}

	return metric
}

func TestNewGoalMetricRepositoryRequiresDatabase(t *testing.T) {
	repository, err := NewRepository(nil)

	if err == nil {
		t.Fatal("expected error for nil database")
	}
	if repository != nil {
		t.Fatal("expected nil repository")
	}
}

func TestGoalMetricRepositoryCreateAndFindRoundTrip(t *testing.T) {
	fixture := newGoalMetricRepositoryFixture(t)

	metric := newIncreaseMetricForRepositoryTest(
		t,
		fixture.goalID,
		"Completed credits",
		fixture.now.Add(time.Minute),
	)

	if err := fixture.repository.Create(context.Background(), metric); err != nil {
		t.Fatalf("create metric: %v", err)
	}

	actual, err := fixture.repository.FindByID(
		context.Background(),
		metric.ID(),
	)
	if err != nil {
		t.Fatalf("find metric: %v", err)
	}

	if actual.ID() != metric.ID() || actual.GoalID() != fixture.goalID {
		t.Fatal("metric identifiers were not preserved")
	}
	if actual.Name() != metric.Name() || actual.Unit() != metric.Unit() {
		t.Fatal("metric text fields were not preserved")
	}
	if actual.TargetValue() != metric.TargetValue() ||
		actual.CurrentValue() != metric.CurrentValue() {
		t.Fatal("metric values were not preserved")
	}
	if actual.BaselineValue() == nil || *actual.BaselineValue() != 0 {
		t.Fatal("metric baseline was not preserved")
	}
	if actual.Direction() != domain.DirectionIncrease ||
		actual.Revision() != 1 {
		t.Fatal("metric direction or revision was not preserved")
	}
	if !actual.CreatedAt().Equal(metric.CreatedAt()) ||
		!actual.UpdatedAt().Equal(metric.UpdatedAt()) {
		t.Fatal("metric timestamps were not preserved")
	}
}

func TestGoalMetricRepositoryPersistsMaintainBounds(t *testing.T) {
	fixture := newGoalMetricRepositoryFixture(t)

	metricID, err := id.NewUUIDv7At(fixture.now.Add(time.Minute))
	if err != nil {
		t.Fatal(err)
	}

	current := 3.8
	minimum := 3.5
	maximum := 4.0

	metric, err := domain.NewGoalMetric(
		metricID,
		domain.CreateParams{
			GoalID:           fixture.goalID,
			Name:             "Maintain GPA",
			TargetValue:      3.5,
			CurrentValue:     &current,
			Unit:             "GPA",
			Direction:        domain.DirectionMaintain,
			MaintainMinValue: &minimum,
			MaintainMaxValue: &maximum,
		},
		fixture.now.Add(time.Minute),
	)
	if err != nil {
		t.Fatalf("construct maintain metric: %v", err)
	}

	if err := fixture.repository.Create(context.Background(), metric); err != nil {
		t.Fatalf("create maintain metric: %v", err)
	}

	actual, err := fixture.repository.FindByID(
		context.Background(),
		metricID,
	)
	if err != nil {
		t.Fatalf("find maintain metric: %v", err)
	}

	if actual.MaintainMinValue() == nil ||
		*actual.MaintainMinValue() != minimum {
		t.Fatal("maintain minimum was not preserved")
	}
	if actual.MaintainMaxValue() == nil ||
		*actual.MaintainMaxValue() != maximum {
		t.Fatal("maintain maximum was not preserved")
	}

	progress := actual.Progress()

	if progress.MaintainState != domain.MaintainStateWithinRange ||
		!progress.Satisfied {
		t.Fatal("maintain progress was not restored correctly")
	}
}

func TestGoalMetricRepositoryEnforcesGoalForeignKey(t *testing.T) {
	fixture := newGoalMetricRepositoryFixture(t)

	missingGoalID, err := id.NewUUIDv7At(
		fixture.now.Add(-2 * time.Hour),
	)
	if err != nil {
		t.Fatal(err)
	}

	metric := newIncreaseMetricForRepositoryTest(
		t,
		missingGoalID,
		"Metric with missing goal",
		fixture.now.Add(time.Minute),
	)

	if err := fixture.repository.Create(context.Background(), metric); err == nil {
		t.Fatal("expected foreign-key constraint error")
	}
}

func TestGoalMetricRepositoryFindReturnsNotFound(t *testing.T) {
	fixture := newGoalMetricRepositoryFixture(t)

	missingID, err := id.NewUUIDv7At(fixture.now.Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}

	_, err = fixture.repository.FindByID(
		context.Background(),
		missingID,
	)

	if !errors.Is(err, ports.ErrGoalMetricNotFound) {
		t.Fatalf("got %v, want ErrGoalMetricNotFound", err)
	}
}

func TestGoalMetricRepositoryListByGoalIDAndPagination(t *testing.T) {
	fixture := newGoalMetricRepositoryFixture(t)

	metrics := make([]*domain.GoalMetric, 0, 3)

	for index := 0; index < 3; index++ {
		metric := newIncreaseMetricForRepositoryTest(
			t,
			fixture.goalID,
			fmt.Sprintf("Metric %d", index+1),
			fixture.now.Add(time.Duration(index+1)*time.Minute),
		)

		if err := fixture.repository.Create(context.Background(), metric); err != nil {
			t.Fatalf("create metric %d: %v", index, err)
		}

		metrics = append(metrics, metric)
	}

	listed, err := fixture.repository.ListByGoalID(
		context.Background(),
		fixture.goalID,
		ports.ListOptions{Limit: 2, Offset: 1},
	)
	if err != nil {
		t.Fatalf("list metrics: %v", err)
	}

	if len(listed) != 2 {
		t.Fatalf("listed %d metrics, want 2", len(listed))
	}

	if listed[0].ID() != metrics[1].ID() ||
		listed[1].ID() != metrics[0].ID() {
		t.Fatal("metrics were not ordered by updated timestamp with pagination")
	}

	empty, err := fixture.repository.ListByGoalID(
		context.Background(),
		fixture.goalID,
		ports.ListOptions{Limit: 10, Offset: 10},
	)
	if err != nil {
		t.Fatalf("list beyond final page: %v", err)
	}

	if empty == nil || len(empty) != 0 {
		t.Fatal("empty metric result should be a non-nil empty slice")
	}
}

func TestGoalMetricRepositorySaveUsesOptimisticConcurrency(t *testing.T) {
	fixture := newGoalMetricRepositoryFixture(t)

	created := newIncreaseMetricForRepositoryTest(
		t,
		fixture.goalID,
		"Completed credits",
		fixture.now.Add(time.Minute),
	)

	if err := fixture.repository.Create(context.Background(), created); err != nil {
		t.Fatalf("create metric: %v", err)
	}

	firstCopy, err := fixture.repository.FindByID(
		context.Background(),
		created.ID(),
	)
	if err != nil {
		t.Fatal(err)
	}

	staleCopy, err := fixture.repository.FindByID(
		context.Background(),
		created.ID(),
	)
	if err != nil {
		t.Fatal(err)
	}

	if err := firstCopy.RecordMeasurement(
		5,
		fixture.now.Add(2*time.Minute),
	); err != nil {
		t.Fatal(err)
	}

	if err := fixture.repository.Save(
		context.Background(),
		firstCopy,
		1,
	); err != nil {
		t.Fatalf("save first update: %v", err)
	}

	if err := staleCopy.RecordMeasurement(
		7,
		fixture.now.Add(3*time.Minute),
	); err != nil {
		t.Fatal(err)
	}

	if err := fixture.repository.Save(
		context.Background(),
		staleCopy,
		1,
	); !errors.Is(err, ports.ErrGoalMetricRevisionConflict) {
		t.Fatalf("got %v, want ErrGoalMetricRevisionConflict", err)
	}

	actual, err := fixture.repository.FindByID(
		context.Background(),
		created.ID(),
	)
	if err != nil {
		t.Fatal(err)
	}

	if actual.CurrentValue() != 5 || actual.Revision() != 2 {
		t.Fatalf(
			"current=%v revision=%d, want current=5 revision=2",
			actual.CurrentValue(),
			actual.Revision(),
		)
	}
}

func TestGoalMetricRepositoryLoadsLegacyIncreaseWithoutInventedBaseline(t *testing.T) {
	fixture := newGoalMetricRepositoryFixture(t)

	metricID, err := id.NewUUIDv7At(fixture.now.Add(time.Minute))
	if err != nil {
		t.Fatal(err)
	}

	const query = `
        INSERT INTO goal_metrics (
            id,
            goal_id,
            metric,
            target_value,
            current_value,
            unit,
            direction,
            created_at_ms,
            updated_at_ms,
            baseline_value,
            maintain_min_value,
            maintain_max_value,
            revision
        )
        VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, NULL, NULL, NULL, 1);
    `

	if _, err := fixture.db.ExecContext(
		context.Background(),
		query,
		metricID.Bytes(),
		fixture.goalID.Bytes(),
		"Legacy completed credits",
		60.0,
		36.0,
		"credits",
		string(domain.DirectionIncrease),
		fixture.now.UnixMilli(),
		fixture.now.UnixMilli(),
	); err != nil {
		t.Fatalf("insert legacy metric: %v", err)
	}

	metric, err := fixture.repository.FindByID(
		context.Background(),
		metricID,
	)
	if err != nil {
		t.Fatalf("load legacy metric: %v", err)
	}

	progress := metric.Progress()

	if !progress.NeedsConfiguration {
		t.Fatal("legacy metric should require baseline configuration")
	}
	if progress.Percentage != nil {
		t.Fatal("legacy metric must not receive an invented progress percentage")
	}
}

func TestGoalMetricRepositoryRejectsInvalidInputs(t *testing.T) {
	fixture := newGoalMetricRepositoryFixture(t)
	ctx := context.Background()

	if err := fixture.repository.Create(ctx, nil); err == nil {
		t.Fatal("expected error for nil metric")
	}

	if _, err := fixture.repository.FindByID(ctx, id.UUID{}); !errors.Is(
		err,
		domain.ErrInvalidGoalMetricID,
	) {
		t.Fatalf("got %v, want ErrInvalidGoalMetricID", err)
	}

	if _, err := fixture.repository.ListByGoalID(
		ctx,
		id.UUID{},
		ports.ListOptions{Limit: 10},
	); !errors.Is(err, domain.ErrInvalidGoalMetricGoalID) {
		t.Fatalf("got %v, want ErrInvalidGoalMetricGoalID", err)
	}

	if _, err := fixture.repository.ListByGoalID(
		ctx,
		fixture.goalID,
		ports.ListOptions{Limit: 0},
	); err == nil {
		t.Fatal("expected error for invalid list limit")
	}

	if _, err := fixture.repository.ListByGoalID(
		ctx,
		fixture.goalID,
		ports.ListOptions{Limit: 10, Offset: -1},
	); err == nil {
		t.Fatal("expected error for negative list offset")
	}

	cancelledCtx, cancel := context.WithCancel(ctx)
	cancel()

	if err := fixture.repository.Create(cancelledCtx, nil); !errors.Is(
		err,
		context.Canceled,
	) {
		t.Fatalf("got %v, want context.Canceled", err)
	}
}
