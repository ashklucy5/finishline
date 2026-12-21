package sqlite

import (
	"context"
	"crypto/rand"
	"errors"
	"io"
	"log/slog"
	"path/filepath"
	"testing"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/features/availability/domain"
	"github.com/ashklucy5/finishline/backend/internal/features/availability/ports"
	"github.com/ashklucy5/finishline/backend/internal/platform/database/migrator"
	platformsqlite "github.com/ashklucy5/finishline/backend/internal/platform/database/sqlite"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type repositoryFixture struct {
	repository *Repository
	now        time.Time
}

func newRepositoryFixture(t *testing.T) repositoryFixture {
	t.Helper()

	ctx := context.Background()
	key := make([]byte, 32)

	if _, err := rand.Read(key); err != nil {
		t.Fatalf("generate test encryption key: %v", err)
	}

	database, err := platformsqlite.Open(
		ctx,
		platformsqlite.Config{
			Path:           filepath.Join(t.TempDir(), "availability-contract.db"),
			Key:            key,
			ReaderPoolSize: 1,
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

	logger := slog.New(
		slog.NewTextHandler(io.Discard, nil),
	)

	if _, err := migrator.Apply(
		ctx,
		database.Writer(),
		logger,
	); err != nil {
		t.Fatalf("apply embedded Atlas migrations: %v", err)
	}

	repository, err := NewRepository(database.Writer())
	if err != nil {
		t.Fatalf("construct availability repository: %v", err)
	}

	return repositoryFixture{
		repository: repository,
		now: time.Date(
			2026,
			time.December,
			8,
			10,
			0,
			0,
			0,
			time.UTC,
		),
	}
}

func newRuleForRepositoryTest(
	t *testing.T,
	weekday time.Weekday,
	start string,
	end string,
	now time.Time,
) *domain.AvailabilityRule {
	t.Helper()

	ruleID, err := id.NewUUIDv7At(now)
	if err != nil {
		t.Fatalf("generate availability rule ID: %v", err)
	}

	rule, err := domain.NewPersistedAvailabilityRule(
		ruleID,
		domain.AvailabilityRuleParams{
			Weekday:       weekday,
			StartTime:     start,
			EndTime:       end,
			TimeZone:      "Asia/Tokyo",
			EffectiveFrom: "2026-12-01",
		},
		now,
	)
	if err != nil {
		t.Fatalf("construct availability rule: %v", err)
	}

	return rule
}

func TestNewAvailabilityRepositoryRequiresDatabase(t *testing.T) {
	repository, err := NewRepository(nil)

	if err == nil {
		t.Fatal("expected nil database error")
	}
	if repository != nil {
		t.Fatal("expected nil repository")
	}
}

func TestAvailabilityRepositoryCreateAndFindRoundTrip(t *testing.T) {
	fixture := newRepositoryFixture(t)

	rule := newRuleForRepositoryTest(
		t,
		time.Monday,
		"09:00",
		"17:00",
		fixture.now,
	)

	if err := fixture.repository.Create(
		context.Background(),
		rule,
	); err != nil {
		t.Fatalf("create availability rule: %v", err)
	}

	actual, err := fixture.repository.FindByID(
		context.Background(),
		rule.ID(),
	)
	if err != nil {
		t.Fatalf("find availability rule: %v", err)
	}

	if actual.ID() != rule.ID() ||
		actual.Weekday() != time.Monday ||
		actual.StartTime() != "09:00" ||
		actual.EndTime() != "17:00" ||
		actual.TimeZone() != "Asia/Tokyo" ||
		actual.Revision() != 1 {
		t.Fatalf(
			"round-trip mismatch: %#v",
			actual.Snapshot(),
		)
	}
}

func TestAvailabilityRepositoryListFiltersAndOrders(t *testing.T) {
	fixture := newRepositoryFixture(t)
	ctx := context.Background()

	mondayLate := newRuleForRepositoryTest(
		t, time.Monday, "13:00", "17:00", fixture.now,
	)
	mondayEarly := newRuleForRepositoryTest(
		t, time.Monday, "09:00", "12:00", fixture.now.Add(time.Second),
	)
	tuesday := newRuleForRepositoryTest(
		t, time.Tuesday, "09:00", "17:00", fixture.now.Add(2*time.Second),
	)

	for _, rule := range []*domain.AvailabilityRule{
		mondayLate,
		tuesday,
		mondayEarly,
	} {
		if err := fixture.repository.Create(ctx, rule); err != nil {
			t.Fatalf("create rule: %v", err)
		}
	}

	monday := time.Monday

	listed, err := fixture.repository.List(
		ctx,
		ports.ListOptions{
			Weekday: &monday,
			Limit:   10,
		},
	)
	if err != nil {
		t.Fatalf("list Monday rules: %v", err)
	}

	if len(listed) != 2 {
		t.Fatalf("Monday rule count = %d, want 2", len(listed))
	}

	if listed[0].StartTime() != "09:00" ||
		listed[1].StartTime() != "13:00" {
		t.Fatalf(
			"unexpected order: %q then %q",
			listed[0].StartTime(),
			listed[1].StartTime(),
		)
	}
}

func TestAvailabilityRepositorySaveUsesOptimisticRevision(t *testing.T) {
	fixture := newRepositoryFixture(t)
	ctx := context.Background()

	rule := newRuleForRepositoryTest(
		t,
		time.Monday,
		"09:00",
		"17:00",
		fixture.now,
	)

	if err := fixture.repository.Create(ctx, rule); err != nil {
		t.Fatal(err)
	}

	stale := rule.Clone()

	if err := rule.UpdateDetails(
		domain.AvailabilityRuleParams{
			Weekday:       time.Monday,
			StartTime:     "10:00",
			EndTime:       "18:00",
			TimeZone:      "Asia/Tokyo",
			EffectiveFrom: "2026-12-01",
		},
		fixture.now.Add(time.Minute),
	); err != nil {
		t.Fatal(err)
	}

	if err := fixture.repository.Save(ctx, rule, 1); err != nil {
		t.Fatalf("save first update: %v", err)
	}

	if err := stale.UpdateDetails(
		domain.AvailabilityRuleParams{
			Weekday:       time.Monday,
			StartTime:     "11:00",
			EndTime:       "19:00",
			TimeZone:      "Asia/Tokyo",
			EffectiveFrom: "2026-12-01",
		},
		fixture.now.Add(2*time.Minute),
	); err != nil {
		t.Fatal(err)
	}

	if err := fixture.repository.Save(ctx, stale, 1); !errors.Is(
		err,
		ports.ErrAvailabilityRuleRevisionConflict,
	) {
		t.Fatalf(
			"stale save error = %v, want revision conflict",
			err,
		)
	}
}

func TestAvailabilityRepositoryArchiveAndRestore(t *testing.T) {
	fixture := newRepositoryFixture(t)
	ctx := context.Background()

	rule := newRuleForRepositoryTest(
		t,
		time.Friday,
		"09:00",
		"17:00",
		fixture.now,
	)

	if err := fixture.repository.Create(ctx, rule); err != nil {
		t.Fatal(err)
	}

	if err := rule.Archive(fixture.now.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}

	if err := fixture.repository.Save(ctx, rule, 1); err != nil {
		t.Fatalf("save archive: %v", err)
	}

	active, err := fixture.repository.List(
		ctx,
		ports.ListOptions{Limit: 20},
	)
	if err != nil {
		t.Fatal(err)
	}
	if len(active) != 0 {
		t.Fatalf("active count = %d, want 0", len(active))
	}

	all, err := fixture.repository.List(
		ctx,
		ports.ListOptions{
			IncludeArchived: true,
			Limit:           20,
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 1 || !all[0].IsArchived() {
		t.Fatalf("archived list = %#v", all)
	}

	if err := rule.Restore(fixture.now.Add(2 * time.Minute)); err != nil {
		t.Fatal(err)
	}

	if err := fixture.repository.Save(ctx, rule, 2); err != nil {
		t.Fatalf("save restore: %v", err)
	}

	actual, err := fixture.repository.FindByID(ctx, rule.ID())
	if err != nil {
		t.Fatal(err)
	}

	if actual.IsArchived() || actual.Revision() != 3 {
		t.Fatalf(
			"restored rule state = archived:%t revision:%d",
			actual.IsArchived(),
			actual.Revision(),
		)
	}
}

func TestAvailabilityRepositoryFindMissing(t *testing.T) {
	fixture := newRepositoryFixture(t)

	missingID, err := id.NewUUIDv7At(fixture.now)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := fixture.repository.FindByID(
		context.Background(),
		missingID,
	); !errors.Is(err, ports.ErrAvailabilityRuleNotFound) {
		t.Fatalf("missing lookup error = %v", err)
	}
}
