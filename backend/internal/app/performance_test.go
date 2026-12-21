package app

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"fmt"
	"os"
	"runtime"
	"sort"
	"testing"
	"time"

	searchapp "github.com/ashklucy5/finishline/backend/internal/features/search/application"
	searchdomain "github.com/ashklucy5/finishline/backend/internal/features/search/domain"
	searchsqlite "github.com/ashklucy5/finishline/backend/internal/features/search/infrastructure/sqlite"
	taskapp "github.com/ashklucy5/finishline/backend/internal/features/tasks/application"
	taskdomain "github.com/ashklucy5/finishline/backend/internal/features/tasks/domain"
	tasksqlite "github.com/ashklucy5/finishline/backend/internal/features/tasks/infrastructure/sqlite"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/graph"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/graph/readmodel"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/memory"
	"github.com/ashklucy5/finishline/backend/internal/shared/clock"
	"github.com/ashklucy5/finishline/backend/internal/shared/documenttext"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

const (
	performanceProjectCount    = 1000
	performanceTaskCount       = 10000
	performanceDenseTaskCount  = 1000
	performanceDependencyCount = 5000
	performanceEventCount      = 50000
	performanceNoteCount       = 2000
	performanceHistoryDays     = 120
	performanceSamples         = 100
	performanceWarmups         = 5
	performanceReadTarget      = 100 * time.Millisecond
)

type performanceFixture struct {
	projects []id.UUID
	tasks    []id.UUID
}

func performanceRequire(t *testing.T, err error) {
	t.Helper()

	if err != nil {
		t.Fatal(err)
	}
}

func newPerformanceID(t *testing.T) id.UUID {
	t.Helper()

	key, err := id.NewUUIDv7()
	performanceRequire(t, err)

	return key
}

func performancePercentile(
	sorted []time.Duration,
	percent int,
) time.Duration {
	return sorted[(len(sorted)*percent+99)/100-1]
}

func measurePerformance(
	t *testing.T,
	name string,
	target time.Duration,
	operation func(int) error,
) {
	t.Helper()

	for i := 0; i < performanceWarmups; i++ {
		if err := operation(i); err != nil {
			t.Fatalf("%s warmup %d: %v", name, i, err)
		}
	}

	samples := make([]time.Duration, performanceSamples)

	var total time.Duration

	for i := range samples {
		start := time.Now()

		err := operation(i + performanceWarmups)

		elapsed := time.Since(start)

		if err != nil {
			t.Fatalf("%s sample %d: %v", name, i, err)
		}

		samples[i] = elapsed
		total += elapsed
	}

	sort.Slice(samples, func(i, j int) bool {
		return samples[i] < samples[j]
	})

	p95 := performancePercentile(samples, 95)

	t.Logf(
		"%s samples=%d min=%s p50=%s p95=%s p99=%s max=%s avg=%s",
		name,
		len(samples),
		samples[0],
		performancePercentile(samples, 50),
		p95,
		performancePercentile(samples, 99),
		samples[len(samples)-1],
		total/time.Duration(len(samples)),
	)

	if p95 >= target {
		t.Errorf("%s=FAIL p95=%s target=%s", name, p95, target)
	} else {
		t.Logf("%s=PASS p95=%s target=%s", name, p95, target)
	}
}

func seedPerformanceDatabase(
	t *testing.T,
	ctx context.Context,
	writer *sql.DB,
) performanceFixture {
	t.Helper()

	start := time.Now()
	now := time.Now().UTC().Truncate(time.Millisecond)
	created := now.AddDate(0, 0, -180).UnixMilli()
	eventStart := now.AddDate(0, 0, -performanceHistoryDays)

	f := performanceFixture{
		projects: make([]id.UUID, performanceProjectCount),
		tasks:    make([]id.UUID, performanceTaskCount),
	}

	tx, err := writer.BeginTx(ctx, nil)
	performanceRequire(t, err)

	defer tx.Rollback()

	prepare := func(query string) func(...any) {
		t.Helper()

		stmt, err := tx.PrepareContext(ctx, query)
		performanceRequire(t, err)

		// Commit and Rollback close statements prepared
		// by the transaction.
		return func(args ...any) {
			t.Helper()

			if _, err := stmt.ExecContext(ctx, args...); err != nil {
				t.Fatalf("seed %s: %v", query, err)
			}
		}
	}

	insertProject := prepare(`
		INSERT INTO projects (
			id, title, status, priority, timezone,
			created_at_ms, updated_at_ms
		)
		VALUES (?, ?, 'active', ?, 'UTC', ?, ?)
	`)

	for i := range f.projects {
		f.projects[i] = newPerformanceID(t)

		insertProject(
			f.projects[i].Bytes(),
			fmt.Sprintf("Performance project %04d", i),
			1+i%5,
			created,
			created,
		)
	}

	insertTask := prepare(`
		INSERT INTO tasks (
			id, project_id, title, description,
			task_type, status, priority, estimate_minutes,
			due_at_ms, created_at_ms, updated_at_ms, revision
		)
		VALUES (?, ?, ?, ?, 'task', 'ready', ?, ?, ?, ?, ?, ?)
	`)

	for i := range f.tasks {
		f.tasks[i] = newPerformanceID(t)

		project := 0

		if i >= performanceDenseTaskCount {
			project = 1 + (i-performanceDenseTaskCount)%
				(performanceProjectCount-1)
		}

		title := fmt.Sprintf(
			"Prepare engineering work item %05d",
			i,
		)

		if i%10 == 0 {
			title = fmt.Sprintf(
				"Review quarterly delivery report %05d",
				i,
			)
		}

		updated := eventStart.Add(
			time.Duration(4*performanceTaskCount+i) *
				3 * time.Minute,
		)

		insertTask(
			f.tasks[i].Bytes(),
			f.projects[project].Bytes(),
			title,
			"Review requirements and coordinate implementation.",
			1+i%5,
			15+(i%12)*15,
			now.AddDate(0, 0, i%90-30).UnixMilli(),
			created,
			updated.UnixMilli(),
			5,
		)
	}

	insertDependency := prepare(`
		INSERT INTO task_dependencies (
			predecessor_task_id,
			successor_task_id,
			dependency_type,
			lag_minutes
		)
		VALUES (?, ?, 'finish_to_start', 0)
	`)

	edges := 0

	for distance := 1; distance < performanceDenseTaskCount &&
		edges < performanceDependencyCount; distance++ {

		for from := 0; from+distance < performanceDenseTaskCount &&
			edges < performanceDependencyCount; from++ {

			insertDependency(
				f.tasks[from].Bytes(),
				f.tasks[from+distance].Bytes(),
			)

			edges++
		}
	}

	if edges != performanceDependencyCount {
		t.Fatalf("dependency count: %d", edges)
	}

	insertEvent := prepare(`
		INSERT INTO domain_events (
			id, aggregate_type, aggregate_id, event_type,
			event_version, source_revision, payload_json,
			occurred_at_ms
		)
		VALUES (?, 'task', ?, ?, 1, ?, ?, ?)
	`)

	eventTypes := []string{
		"performance_task_created",
		"performance_task_estimated",
		"performance_task_prioritized",
		"performance_task_scheduled",
		"performance_task_reviewed",
	}

	for i := 0; i < performanceEventCount; i++ {
		revision := 1 + i/performanceTaskCount

		occurred := eventStart.Add(
			time.Duration(i) * 3 * time.Minute,
		)

		insertEvent(
			newPerformanceID(t).Bytes(),
			f.tasks[i%performanceTaskCount].Bytes(),
			eventTypes[revision-1],
			revision,
			fmt.Sprintf(
				`{"synthetic":true,"sequence":%d}`,
				i,
			),
			occurred.UnixMilli(),
		)
	}

	insertNote := prepare(`
		INSERT INTO notes (
			id, owner_type, project_id, title,
			body, created_at_ms, updated_at_ms
		)
		VALUES (?, 'project', ?, ?, ?, ?, ?)
	`)

	insertAttachment := prepare(`
		INSERT INTO attachment_metadata (
			id, note_id, file_name, relative_path,
			mime_type, size_bytes, sha256, created_at_ms
		)
		VALUES (?, ?, 'reference.txt', ?, 'text/plain', ?, ?, ?)
	`)

	insertDocument := prepare(`
		INSERT INTO documents (
			id, source_revision, source_sha256,
			extractor_version, extractor, status,
			reason_code, extracted_runes, chunk_count,
			processed_at_ms, revision
		)
		VALUES (?, 1, ?, ?, 'text_utf8', 'indexed', '', ?, 1, ?, 1)
	`)

	forChunk := prepare(`
		INSERT INTO document_chunks (
			document_id, ordinal, start_rune, end_rune, body
		)
		VALUES (?, 0, 0, ?, ?)
	`)

	for i := 0; i < performanceNoteCount; i++ {
		noteID := newPerformanceID(t)
		attachmentID := newPerformanceID(t)

		body := fmt.Sprintf(
			"Quarterly delivery evidence %04d. "+
				"Review procurement requirements, supplier availability, "+
				"implementation risks and acceptance criteria. "+
				"Record dependencies and verify the next action before "+
				"committing to the delivery schedule.",
			i,
		)

		insertNote(
			noteID.Bytes(),
			f.projects[i%performanceProjectCount].Bytes(),
			fmt.Sprintf("Delivery reference %04d", i),
			body,
			created,
			created,
		)

		source := []byte(body)
		hash := sha256.Sum256(source)
		hashText := hex.EncodeToString(hash[:])

		result, err := documenttext.Extract(
			ctx,
			"reference.txt",
			"text/plain",
			source,
		)

		performanceRequire(t, err)
		performanceRequire(t, documenttext.ValidateResult(result))

		if result.Status != documenttext.StatusIndexed ||
			len(result.Chunks) != 1 {

			t.Fatalf(
				"unexpected extraction result for document %d",
				i,
			)
		}

		chunk := result.Chunks[0]

		insertAttachment(
			attachmentID.Bytes(),
			noteID.Bytes(),
			"attachments/"+attachmentID.String()+".flatt",
			len(source),
			hashText,
			created,
		)

		insertDocument(
			attachmentID.Bytes(),
			hashText,
			documenttext.EngineVersion,
			result.ExtractedRunes,
			created,
		)

		forChunk(
			attachmentID.Bytes(),
			chunk.EndRune,
			chunk.Body,
		)
	}

	insertBlock := prepare(`
		INSERT INTO calendar_blocks (
			id, title, block_type, start_at_ms,
			end_at_ms, time_zone, created_at_ms, updated_at_ms
		)
		VALUES (
			?, 'Synthetic calendar block',
			'external_commitment', ?, ?, 'UTC', ?, ?
		)
	`)

	insertFocus := prepare(`
		INSERT INTO focus_sessions (
			id, task_id, task_type, planned_minutes,
			status, started_at_ms, ended_at_ms,
			last_observed_at_ms, updated_at_ms
		)
		VALUES (?, ?, 'task', 30, 'ended', ?, ?, ?, ?)
	`)

	insertRule := prepare(`
		INSERT INTO reminder_rules (
			id, task_id, kind, time_zone,
			custom_due_at_ms, created_at_ms, updated_at_ms
		)
		VALUES (?, ?, 'custom', 'UTC', ?, ?, ?)
	`)

	insertReminder := prepare(`
		INSERT INTO reminder_instances (
			id, rule_id, task_id, occurrence_key,
			rule_revision, due_at_ms, available_at_ms,
			status, delivered_at_ms, resolved_at_ms,
			created_at_ms, updated_at_ms
		)
		VALUES (?, ?, ?, ?, 1, ?, ?, 'acknowledged', ?, ?, ?, ?)
	`)

	for day := 0; day < performanceHistoryDays; day++ {
		base := now.AddDate(0, 0, -day-1)

		for slot := 0; slot < 4; slot++ {
			index := day*4 + slot
			taskID := f.tasks[index]

			startAt := base.Add(
				-time.Duration(slot*2) * time.Hour,
			)

			endAt := startAt.Add(30 * time.Minute)

			startMS := startAt.UnixMilli()
			endMS := endAt.UnixMilli()

			insertBlock(
				newPerformanceID(t).Bytes(),
				startMS,
				endMS,
				created,
				created,
			)

			insertFocus(
				newPerformanceID(t).Bytes(),
				taskID.Bytes(),
				startMS,
				endMS,
				endMS,
				endMS,
			)

			ruleID := newPerformanceID(t)

			dueMS := startAt.Add(
				-10 * time.Minute,
			).UnixMilli()

			insertRule(
				ruleID.Bytes(),
				taskID.Bytes(),
				dueMS,
				created,
				created,
			)

			insertReminder(
				newPerformanceID(t).Bytes(),
				ruleID.Bytes(),
				taskID.Bytes(),
				fmt.Sprintf("performance-%d", index),
				dueMS,
				dueMS,
				dueMS,
				startMS,
				created,
				startMS,
			)
		}
	}

	for day := 0; day < 30; day++ {
		startAt := now.AddDate(0, 0, day).Add(time.Hour)

		insertBlock(
			newPerformanceID(t).Bytes(),
			startAt.UnixMilli(),
			startAt.Add(time.Hour).UnixMilli(),
			created,
			created,
		)
	}

	insertRecurrence := prepare(`
		INSERT INTO recurrence_series (
			id, template_task_id, frequency, interval,
			start_date, local_time, time_zone,
			next_occurrence_key, next_generation_at_ms,
			created_at_ms, updated_at_ms
		)
		VALUES (?, ?, 'daily', 1, ?, '09:00', 'UTC', ?, ?, ?, ?)
	`)

	tomorrow := now.AddDate(0, 0, 1)

	next := time.Date(
		tomorrow.Year(),
		tomorrow.Month(),
		tomorrow.Day(),
		9, 0, 0, 0,
		time.UTC,
	)

	date := next.Format("2006-01-02")

	for i := 0; i < 100; i++ {
		insertRecurrence(
			newPerformanceID(t).Bytes(),
			f.tasks[9000+i].Bytes(),
			date,
			date,
			next.UnixMilli(),
			created,
			created,
		)
	}

	performanceRequire(t, tx.Commit())

	t.Logf(
		"PERFORMANCE_FIXTURE_CREATED=PASS elapsed=%s",
		time.Since(start),
	)

	return f
}

func verifyPerformanceCounts(
	t *testing.T,
	ctx context.Context,
	reader *sql.DB,
) {
	t.Helper()

	checks := []struct {
		table string
		want  int
	}{
		{"projects", performanceProjectCount},
		{"tasks", performanceTaskCount},
		{"task_dependencies", performanceDependencyCount},
		{"domain_events", performanceEventCount},
		{"notes", performanceNoteCount},
		{"attachment_metadata", performanceNoteCount},
		{"documents", performanceNoteCount},
		{"document_chunks", performanceNoteCount},
		{"document_search", performanceNoteCount},
		{"calendar_blocks", 510},
		{"focus_sessions", 480},
		{"reminder_rules", 480},
		{"reminder_instances", 480},
		{"recurrence_series", 100},
	}

	for _, check := range checks {
		var count int

		err := reader.QueryRowContext(
			ctx,
			"SELECT COUNT(*) FROM "+check.table,
		).Scan(&count)

		performanceRequire(t, err)

		if count != check.want {
			t.Fatalf(
				"%s count=%d want=%d",
				check.table,
				count,
				check.want,
			)
		}

		t.Logf("%s=%d", check.table, count)
	}

	verifyPerformanceIntegrity(t, ctx, reader)
}

func verifyPerformanceIntegrity(
	t *testing.T,
	ctx context.Context,
	reader *sql.DB,
) {
	t.Helper()

	rows, err := reader.QueryContext(
		ctx,
		"PRAGMA quick_check",
	)
	performanceRequire(t, err)

	defer rows.Close()

	found := false

	for rows.Next() {
		var result string

		performanceRequire(t, rows.Scan(&result))

		if result != "ok" {
			t.Fatalf("quick_check: %s", result)
		}

		found = true
	}

	performanceRequire(t, rows.Err())

	if !found {
		t.Fatal("quick_check returned no result")
	}

	performanceRequire(t, rows.Close())

	fkRows, err := reader.QueryContext(
		ctx,
		"PRAGMA foreign_key_check",
	)
	performanceRequire(t, err)

	defer fkRows.Close()

	if fkRows.Next() {
		t.Fatal("foreign key violation")
	}

	performanceRequire(t, fkRows.Err())

	t.Log("DATABASE_INTEGRITY=PASS")
}

func performanceHeapBytes() uint64 {
	var stats runtime.MemStats

	runtime.ReadMemStats(&stats)

	return stats.HeapAlloc
}

func TestPerformanceAcceptance(t *testing.T) {
	if os.Getenv("FINISHLINE_RUN_PERFORMANCE") != "1" {
		t.Skip("set FINISHLINE_RUN_PERFORMANCE=1 to run")
	}

	ctx := context.Background()

	_, db, _ := durableFixture(t)

	writer := db.Writer()
	reader := db.Reader()

	t.Logf(
		"ENVIRONMENT os=%s arch=%s cpus=%d go=%s",
		runtime.GOOS,
		runtime.GOARCH,
		runtime.NumCPU(),
		runtime.Version(),
	)

	runtime.GC()

	initialHeap := performanceHeapBytes()

	f := seedPerformanceDatabase(t, ctx, writer)

	start := time.Now()

	performanceRequire(
		t,
		searchsqlite.EnsureSchema(ctx, writer),
	)

	t.Logf(
		"FTS_INITIALIZATION=PASS elapsed=%s",
		time.Since(start),
	)

	verifyPerformanceCounts(t, ctx, reader)

	searchRepo, err := searchsqlite.NewRepository(reader)
	performanceRequire(t, err)

	searchService, err := searchapp.NewService(searchRepo)
	performanceRequire(t, err)

	graphRepo, err := readmodel.NewSQLiteRepository(reader)
	performanceRequire(t, err)

	graphService, err := readmodel.NewService(
		graphRepo,
		nil,
		nil,
	)
	performanceRequire(t, err)

	application := &Application{
		graphReadModel: graphService,
	}

	taskRepo, err := tasksqlite.NewRepository(writer)
	performanceRequire(t, err)

	taskService, err := taskapp.NewTaskService(
		taskRepo,
		nil,
		nil,
		nil,
		clock.SystemClock{},
	)
	performanceRequire(t, err)

	runtime.GC()

	t.Logf(
		"MEMORY_INITIAL_MIB=%.2f MEMORY_LOADED_MIB=%.2f",
		float64(initialHeap)/(1<<20),
		float64(performanceHeapBytes())/(1<<20),
	)

	denseProject := f.projects[0]

	t.Run("GraphColdLoadAndAnalysis", func(t *testing.T) {
		measurePerformance(
			t,
			"GRAPH_COLD_LOAD_AND_ANALYSIS",
			performanceReadTarget,
			func(_ int) error {
				graphService.InvalidateProject(denseProject)

				snapshot, err := graphService.GetProjectGraph(
					ctx,
					denseProject,
				)

				if err != nil {
					return err
				}

				if snapshot == nil ||
					snapshot.Graph == nil ||
					len(snapshot.Tasks) != performanceDenseTaskCount ||
					len(snapshot.Dependencies) != performanceDependencyCount {

					return fmt.Errorf("invalid dense graph snapshot")
				}

				analysis, err := snapshot.Graph.Analyze(
					graph.AnalysisInput{},
				)

				if err != nil {
					return err
				}

				if len(analysis.TopologicalOrder) != performanceDenseTaskCount {
					return fmt.Errorf("incomplete graph analysis")
				}

				return nil
			},
		)
	})

	t.Run("GraphCachedLoad", func(t *testing.T) {
		_, err := graphService.GetProjectGraph(
			ctx,
			denseProject,
		)
		performanceRequire(t, err)

		measurePerformance(
			t,
			"GRAPH_CACHED_LOAD",
			performanceReadTarget,
			func(_ int) error {
				snapshot, err := graphService.GetProjectGraph(
					ctx,
					denseProject,
				)

				if err != nil {
					return err
				}

				if snapshot == nil ||
					len(snapshot.Tasks) != performanceDenseTaskCount ||
					len(snapshot.Dependencies) != performanceDependencyCount {

					return fmt.Errorf("invalid cached graph")
				}

				return nil
			},
		)

		t.Logf(
			"GRAPH_CACHE_STATS=%+v",
			graphService.CacheStats(),
		)
	})

	t.Run("PortfolioDashboard", func(t *testing.T) {
		query := readmodel.DashboardQuery{
			Limit:        20,
			HorizonDays:  14,
			LookbackDays: 30,
		}

		measurePerformance(
			t,
			"PORTFOLIO_DASHBOARD",
			performanceReadTarget,
			func(_ int) error {
				report, err := application.Dashboard(
					ctx,
					query,
				)

				if err != nil {
					return err
				}

				if report.TotalProjects != performanceProjectCount ||
					len(report.Projects) != 20 {

					return fmt.Errorf(
						"unexpected dashboard count: total=%d shown=%d",
						report.TotalProjects,
						len(report.Projects),
					)
				}

				return nil
			},
		)
	})

	t.Run("DenseProjectDashboard", func(t *testing.T) {
		query := readmodel.DashboardQuery{
			ProjectID:    &denseProject,
			HorizonDays:  14,
			LookbackDays: 30,
		}

		measurePerformance(
			t,
			"DENSE_PROJECT_DASHBOARD",
			performanceReadTarget,
			func(_ int) error {
				report, err := application.Dashboard(
					ctx,
					query,
				)

				if err != nil {
					return err
				}

				if len(report.Projects) != 1 ||
					report.Projects[0].ProjectID != denseProject {

					return fmt.Errorf("incorrect project dashboard")
				}

				return nil
			},
		)
	})

	t.Run("CommonTaskSearch", func(t *testing.T) {
		query := searchapp.SearchQuery{
			Text:       "quarterly",
			EntityType: searchdomain.EntityTask,
			Limit:      50,
		}

		measurePerformance(
			t,
			"TASK_FTS5_SEARCH",
			performanceReadTarget,
			func(_ int) error {
				results, err := searchService.Search(
					ctx,
					query,
				)

				if err != nil {
					return err
				}

				if len(results) != 50 {
					return fmt.Errorf(
						"expected 50 search results, got %d",
						len(results),
					)
				}

				for _, result := range results {
					if result.EntityType != searchdomain.EntityTask {
						return fmt.Errorf(
							"incorrect search entity type",
						)
					}
				}

				return nil
			},
		)
	})

	t.Run("ProjectDocumentRetrieval", func(t *testing.T) {
		measurePerformance(
			t,
			"DOCUMENT_CONTEXT_RETRIEVAL",
			performanceReadTarget,
			func(i int) error {
				projectID := f.projects[i%len(f.projects)]

				snapshot, err := searchService.ReadContext(
					ctx,
					searchdomain.ContextQuery{
						ProjectID: &projectID,
						Text:      "procurement",
						Limit:     10,
					},
				)

				if err != nil {
					return err
				}

				if snapshot.DocumentCoverage.Indexed != 2 ||
					len(snapshot.DocumentMatches.Items) != 2 {

					return fmt.Errorf(
						"unexpected document coverage: indexed=%d matches=%d",
						snapshot.DocumentCoverage.Indexed,
						len(snapshot.DocumentMatches.Items),
					)
				}

				return nil
			},
		)
	})

	t.Run("NativeContextualMemory", func(t *testing.T) {
		measurePerformance(
			t,
			"NATIVE_CONTEXTUAL_MEMORY",
			performanceReadTarget,
			func(i int) error {
				taskIndex := performanceDenseTaskCount +
					i%(len(f.tasks)-performanceDenseTaskCount)

				taskID := f.tasks[taskIndex]

				snapshot, err := searchService.ReadContext(
					ctx,
					searchdomain.ContextQuery{
						TaskID: &taskID,
						Text:   "delivery",
						Limit:  10,
					},
				)

				if err != nil {
					return err
				}

				if len(snapshot.DocumentMatches.Items) != 2 {
					return fmt.Errorf(
						"missing contextual document evidence",
					)
				}

				_, err = memory.Build(ctx, snapshot)

				return err
			},
		)
	})

	writeTarget := 25 * time.Millisecond

	if runtime.GOOS == "android" {
		writeTarget = 50 * time.Millisecond
	}

	t.Run("TaskCreate", func(t *testing.T) {
		measurePerformance(
			t,
			"TASK_CREATE",
			writeTarget,
			func(i int) error {
				task, err := taskService.CreateTask(
					ctx,
					taskapp.CreateTaskCommand{
						Title: fmt.Sprintf(
							"Performance standalone task %d",
							i,
						),
						Type:     taskdomain.TaskTypeTask,
						Priority: taskdomain.TaskPriority3,
					},
				)

				if err != nil {
					return err
				}

				if task == nil || task.ID().IsZero() {
					return fmt.Errorf(
						"task creation returned invalid ID",
					)
				}

				return nil
			},
		)
	})

	t.Run("TaskUpdate", func(t *testing.T) {
		task, err := taskService.CreateTask(
			ctx,
			taskapp.CreateTaskCommand{
				Title:    "Performance update fixture",
				Type:     taskdomain.TaskTypeTask,
				Priority: taskdomain.TaskPriority3,
			},
		)
		performanceRequire(t, err)

		measurePerformance(
			t,
			"TASK_UPDATE",
			writeTarget,
			func(i int) error {
				title := fmt.Sprintf(
					"Performance updated task %d",
					i,
				)

				previous := task.Revision()

				updated, err := taskService.UpdateTask(
					ctx,
					taskapp.UpdateTaskCommand{
						TaskID:           task.ID(),
						ExpectedRevision: previous,
						Title:            &title,
					},
				)

				if err != nil {
					return err
				}

				if updated == nil ||
					updated.Revision() != previous+1 ||
					updated.Title() != title {

					return fmt.Errorf("invalid task update result")
				}

				task = updated

				return nil
			},
		)
	})

	t.Run("TaskTransactionWithEvent", func(t *testing.T) {
		measurePerformanceEventTransaction(
			t,
			ctx,
			writer,
			reader,
			f.tasks[len(f.tasks)-1],
			writeTarget,
		)
	})

	t.Run("MemoryStability", func(t *testing.T) {
		runtime.GC()

		baseline := performanceHeapBytes()
		peak := baseline

		for round := 0; round < 5; round++ {
			for i := 0; i < 50; i++ {
				projectID := f.projects[(round*50+i)%len(f.projects)]

				snapshot, err := searchService.ReadContext(
					ctx,
					searchdomain.ContextQuery{
						ProjectID: &projectID,
						Text:      "procurement",
						Limit:     10,
					},
				)
				performanceRequire(t, err)

				_, err = memory.Build(ctx, snapshot)
				performanceRequire(t, err)

				_, err = graphService.GetProjectGraph(
					ctx,
					denseProject,
				)
				performanceRequire(t, err)

				peak = max(
					peak,
					performanceHeapBytes(),
				)
			}

			runtime.GC()

			t.Logf(
				"MEMORY_ROUND=%d retained_mib=%.2f",
				round+1,
				float64(performanceHeapBytes())/(1<<20),
			)
		}

		finalHeap := performanceHeapBytes()
		growth := int64(finalHeap) - int64(baseline)

		t.Logf(
			"MEMORY_BASELINE_MIB=%.2f "+
				"MEMORY_SAMPLED_PEAK_MIB=%.2f "+
				"MEMORY_FINAL_MIB=%.2f "+
				"MEMORY_RETAINED_DELTA_MIB=%.2f",
			float64(baseline)/(1<<20),
			float64(peak)/(1<<20),
			float64(finalHeap)/(1<<20),
			float64(growth)/(1<<20),
		)

		const maximumRetainedGrowth = 32 << 20

		if growth > maximumRetainedGrowth {
			t.Errorf(
				"MEMORY_STABILITY=REVIEW retained_growth=%d",
				growth,
			)
			return
		}

		t.Log("MEMORY_STABILITY_SCREEN=PASS")
	})

	t.Run("FinalDatabaseIntegrity", func(t *testing.T) {
		verifyPerformanceIntegrity(
			t,
			ctx,
			reader,
		)
	})

	if !t.Failed() {
		t.Log("PERFORMANCE_ACCEPTANCE=PASS")
	}
}

// Measures the storage cost of an atomic task update and event append
// separately from ordinary task-service writes.
func measurePerformanceEventTransaction(
	t *testing.T,
	ctx context.Context,
	writer, reader *sql.DB,
	taskID id.UUID,
	target time.Duration,
) {
	t.Helper()

	var revision int64

	performanceRequire(
		t,
		reader.QueryRowContext(
			ctx,
			"SELECT revision FROM tasks WHERE id=?",
			taskID.Bytes(),
		).Scan(&revision),
	)

	measurePerformance(
		t,
		"TASK_TRANSACTION_WITH_EVENT",
		target,
		func(i int) error {
			tx, err := writer.BeginTx(ctx, nil)

			if err != nil {
				return err
			}

			defer tx.Rollback()

			now := time.Now().UTC().UnixMilli()

			eventID, err := id.NewUUIDv7()

			if err != nil {
				return err
			}

			result, err := tx.ExecContext(
				ctx,
				`UPDATE tasks
				 SET title = ?,
				     revision = revision + 1,
				     updated_at_ms = ?
				 WHERE id = ? AND revision = ?`,
				fmt.Sprintf("Transactional task %d", i),
				now,
				taskID.Bytes(),
				revision,
			)

			if err != nil {
				return err
			}

			affected, err := result.RowsAffected()

			if err != nil {
				return err
			}

			if affected != 1 {
				return fmt.Errorf("transaction revision conflict")
			}

			_, err = tx.ExecContext(
				ctx,
				`INSERT INTO domain_events (
					id, aggregate_type, aggregate_id,
					event_type, event_version,
					source_revision, payload_json,
					occurred_at_ms
				)
				VALUES (
					?, 'task', ?, 'performance_task_updated',
					1, ?, ?, ?
				)`,
				eventID.Bytes(),
				taskID.Bytes(),
				revision+1,
				fmt.Sprintf(
					`{"synthetic":true,"iteration":%d}`,
					i,
				),
				now,
			)

			if err != nil {
				return err
			}

			if err := tx.Commit(); err != nil {
				return err
			}

			revision++

			return nil
		},
	)

	var count int

	err := reader.QueryRowContext(
		ctx,
		`SELECT COUNT(*)
		 FROM domain_events
		 WHERE aggregate_id=?
		   AND event_type='performance_task_updated'`,
		taskID.Bytes(),
	).Scan(&count)

	performanceRequire(t, err)

	if count != performanceSamples+performanceWarmups {
		t.Fatalf("missing committed events: %d", count)
	}

	t.Log("TASK_EVENT_TRANSACTION_INTEGRITY=PASS")
}
