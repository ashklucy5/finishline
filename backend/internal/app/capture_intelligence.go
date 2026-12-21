package app

import (
	"context"
	"errors"
	"strings"
	"time"
	"unicode"

	"github.com/ashklucy5/finishline/backend/internal/features/search"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/graph/readmodel"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/intake"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/scheduling"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type CaptureMatch struct {
	EntityType search.EntityType `json:"entity_type"`
	EntityID   string            `json:"entity_id"`
	Title      string            `json:"title"`
	Similarity float64           `json:"similarity"`
}

type CaptureIntelligenceReport struct {
	Preview        intake.Preview          `json:"preview"`
	DuplicateState string                  `json:"duplicate_state"`
	SimilarRecords []CaptureMatch          `json:"similar_records"`
	CapacityState  string                  `json:"capacity_state"`
	Capacity       *intake.CapacityPreview `json:"capacity,omitempty"`
}

// AnalyzeCapture is a local, read-only orchestration boundary. It never
// touches provider credentials, dispatches inference, or changes the inbox.
func (a *Application) AnalyzeCapture(ctx context.Context, key id.UUID, zone string) (CaptureIntelligenceReport, error) {
	var out CaptureIntelligenceReport
	if ctx == nil || a == nil || a.Capture() == nil || key.IsZero() {
		return out, intake.ErrInvalidInput
	}
	if err := ctx.Err(); err != nil {
		return out, err
	}
	item, err := a.Capture().GetCaptureItem(ctx, key)
	if err != nil {
		return out, err
	}
	if item == nil || item.ID() != key {
		return out, intake.ErrInvalidInput
	}
	out.Preview, err = intake.Compile(item, zone, time.Now().UTC())
	if err != nil {
		return out, err
	}
	out.SimilarRecords = []CaptureMatch{}
	out.DuplicateState = "not_searched"
	out.CapacityState = "no_parsed_target"
	query := strings.TrimSpace(out.Preview.Candidate.Title)
	if query == "" {
		query = strings.TrimSpace(item.RawText())
	}
	hasWord := strings.ContainsFunc(query, func(r rune) bool { return unicode.IsLetter(r) || unicode.IsNumber(r) })
	if a.Search() != nil && hasWord && len([]rune(query)) <= 200 {
		matches, err := a.Search().SuggestDuplicates(
			ctx,
			search.DuplicateQuery{
				Text:            query,
				Limit:           5,
				IncludeProjects: true,
			},
		)
		if err != nil {
			return CaptureIntelligenceReport{}, err
		}
		out.DuplicateState = "checked"
		for _, m := range matches {
			out.SimilarRecords = append(out.SimilarRecords, CaptureMatch{EntityType: m.Result.EntityType, EntityID: m.Result.EntityID.String(), Title: m.Result.Title, Similarity: m.Similarity})
		}
	}
	if out.Preview.DeadlineAt == nil {
		return out, nil
	}
	service, err := a.graphReadModelService()
	if errors.Is(err, ErrGraphIntelligenceUnavailable) {
		out.CapacityState = "read_model_unavailable"
		return out, nil
	}
	if err != nil {
		return CaptureIntelligenceReport{}, err
	}
	source, err := service.LoadDashboardSource(ctx, readmodel.DashboardQuery{Limit: 1, HorizonDays: 30, LookbackDays: 1})
	if errors.Is(err, readmodel.ErrDashboardUnavailable) {
		out.CapacityState = "read_model_unavailable"
		return out, nil
	}
	if err != nil {
		return CaptureIntelligenceReport{}, err
	}
	configured := false
	for _, rule := range source.Rules {
		if !rule.IsArchived() {
			configured = true
			break
		}
	}
	var free []scheduling.Interval
	if configured {
		free, err = scheduling.FreeIntervals(scheduling.Interval{Start: source.AsOf, End: source.CapacityThrough}, source.Rules, source.Blocks)
		if err != nil {
			return CaptureIntelligenceReport{}, err
		}
	}
	capacity := intake.AssessCapacity(source.AsOf, source.CapacityThrough, *out.Preview.DeadlineAt, configured, free, source.Reserved, out.Preview.EffortMinutes)
	out.Capacity = &capacity
	out.CapacityState = "checked"
	return out, nil
}
