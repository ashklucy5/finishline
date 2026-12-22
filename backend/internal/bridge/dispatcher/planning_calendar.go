package dispatcher

import (
	"context"
	"errors"
	"sort"
	"strings"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/app"
	"github.com/ashklucy5/finishline/backend/internal/bridge/protocol"
	"github.com/ashklucy5/finishline/backend/internal/features/availability"
	availabilitydomain "github.com/ashklucy5/finishline/backend/internal/features/availability/domain"
	availabilityports "github.com/ashklucy5/finishline/backend/internal/features/availability/ports"
	"github.com/ashklucy5/finishline/backend/internal/features/calendar"
	calendardomain "github.com/ashklucy5/finishline/backend/internal/features/calendar/domain"
	calendarports "github.com/ashklucy5/finishline/backend/internal/features/calendar/ports"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/scheduling"
)

const (
	planningDateFormat = "2006-01-02"
	planningWallFormat = "2006-01-02 15:04"

	planningPageSize = 100
	planningMaxRows  = 2000
)

type planningCalendarInput struct {
	Date     string `json:"date"`
	TimeZone string `json:"timezone"`
	Days     int    `json:"days"`
}

type planningRuleInput struct {
	ID             string  `json:"id"`
	Revision       int64   `json:"revision"`
	Operation      string  `json:"operation"`
	Weekday        int     `json:"weekday"`
	StartTime      string  `json:"start_time"`
	EndTime        string  `json:"end_time"`
	TimeZone       string  `json:"timezone"`
	EffectiveFrom  string  `json:"effective_from"`
	EffectiveUntil *string `json:"effective_until"`
	Confirmed      bool    `json:"confirmed"`
}

type planningBlockInput struct {
	ID          string `json:"id"`
	Revision    int64  `json:"revision"`
	Operation   string `json:"operation"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Kind        string `json:"kind"`
	Start       string `json:"start"`
	End         string `json:"end"`
	TimeZone    string `json:"timezone"`
	Confirmed   bool   `json:"confirmed"`
}

type planningEntry struct {
	Start time.Time
	End   time.Time
	Data  object
}

func planningLocation(zone string) (*time.Location, error) {
	if zone == "" ||
		zone == "Local" ||
		len(zone) > 100 ||
		strings.TrimSpace(zone) != zone {
		return nil, errInvalidArgument
	}

	loc, err := time.LoadLocation(zone)
	if err != nil {
		return nil, errInvalidArgument
	}

	return loc, nil
}

// A local day is an elapsed-time interval, not necessarily 24 hours.
func planningDay(
	date string,
	loc *time.Location,
) (scheduling.Interval, error) {
	var result scheduling.Interval

	d, err := time.Parse(planningDateFormat, date)
	if err != nil || d.Format(planningDateFormat) != date {
		return result, errInvalidArgument
	}

	next := d.AddDate(0, 0, 1)

	lower := d.Add(-48 * time.Hour)
	upper := next.Add(48 * time.Hour)

	for cursor := lower; cursor.Before(upper); {
		local := cursor.In(loc)
		_, offset := local.Zone()
		_, transition := local.ZoneBounds()

		stop := upper
		if transition.After(cursor) && transition.Before(stop) {
			stop = transition.UTC()
		}

		start := d.Add(-time.Duration(offset) * time.Second)
		end := next.Add(-time.Duration(offset) * time.Second)

		if start.Before(cursor) {
			start = cursor
		}

		if end.After(stop) {
			end = stop
		}

		if start.Before(end) {
			if result.Start.IsZero() {
				result.Start = start
			} else if !result.End.Equal(start) {
				return scheduling.Interval{}, errInvalidArgument
			}

			result.End = end
		}

		cursor = stop
	}

	if result.Start.IsZero() ||
		!result.End.After(result.Start) {
		return scheduling.Interval{}, errInvalidArgument
	}

	return result, nil
}

// Reject ambiguous or nonexistent wall times unless the user supplies
// an explicit RFC3339 offset that agrees with the selected time zone.
func planningWall(
	value string,
	loc *time.Location,
) (time.Time, error) {
	value = strings.TrimSpace(value)

	if exact, err := time.Parse(time.RFC3339, value); err == nil {
		_, supplied := exact.Zone()
		_, actual := exact.In(loc).Zone()

		if supplied != actual {
			return time.Time{}, errInvalidArgument
		}

		return exact.UTC(), nil
	}

	wall, err := time.Parse(planningWallFormat, value)
	if err != nil ||
		wall.Format(planningWallFormat) != value {
		return time.Time{}, errInvalidArgument
	}

	lower := wall.Add(-48 * time.Hour)
	upper := wall.Add(48 * time.Hour)

	var matches []time.Time

	for cursor := lower; cursor.Before(upper); {
		local := cursor.In(loc)
		_, offset := local.Zone()
		_, transition := local.ZoneBounds()

		stop := upper
		if transition.After(cursor) && transition.Before(stop) {
			stop = transition.UTC()
		}

		candidate := wall.Add(-time.Duration(offset) * time.Second)

		if !candidate.Before(cursor) &&
			candidate.Before(stop) &&
			candidate.In(loc).Format(planningWallFormat) == value {

			duplicate := false

			for _, previous := range matches {
				if previous.Equal(candidate) {
					duplicate = true
				}
			}

			if !duplicate {
				matches = append(matches, candidate.UTC())
			}
		}

		cursor = stop
	}

	if len(matches) != 1 {
		return time.Time{}, errInvalidArgument
	}

	return matches[0], nil
}

func planningInterval(
	interval *scheduling.Interval,
	loc *time.Location,
) any {
	if interval == nil {
		return nil
	}

	return object{
		"start": interval.Start,
		"end":   interval.End,
		"start_label": interval.Start.In(loc).
			Format("Jan 02, 15:04 -07:00"),
		"end_label": interval.End.In(loc).
			Format("Jan 02, 15:04 -07:00"),
		"duration_ms": interval.End.Sub(interval.Start).Milliseconds(),
	}
}

func planningSubtract(
	free []scheduling.Interval,
	start time.Time,
	end time.Time,
) []scheduling.Interval {
	result := make([]scheduling.Interval, 0, len(free)+1)

	for _, w := range free {
		if !w.Start.Before(end) || !start.Before(w.End) {
			result = append(result, w)
			continue
		}

		if w.Start.Before(start) {
			result = append(result, scheduling.Interval{
				Start: w.Start,
				End:   start,
			})
		}

		if end.Before(w.End) {
			result = append(result, scheduling.Interval{
				Start: end,
				End:   w.End,
			})
		}
	}

	return result
}

func planningMilliseconds(intervals []scheduling.Interval) int64 {
	var total time.Duration

	for _, interval := range intervals {
		total += interval.End.Sub(interval.Start)
	}

	return total.Milliseconds()
}

func planningFutureMilliseconds(
	intervals []scheduling.Interval,
	now time.Time,
) int64 {
	var total time.Duration

	for _, window := range intervals {
		start := window.Start

		if start.Before(now) {
			start = now
		}

		if start.Before(window.End) {
			total += window.End.Sub(start)
		}
	}

	return total.Milliseconds()
}

func planningRuleOutput(rule *availability.AvailabilityRule) object {
	return object{
		"id":              rule.ID().String(),
		"revision":        rule.Revision(),
		"weekday":         int(rule.Weekday()),
		"start_time":      rule.StartTime(),
		"end_time":        rule.EndTime(),
		"timezone":        rule.TimeZone(),
		"effective_from":  rule.EffectiveFrom(),
		"effective_until": rule.EffectiveUntil(),
	}
}

func planningBlockOutput(
	block *calendar.Block,
	loc *time.Location,
) object {
	return object{
		"id":          block.ID().String(),
		"revision":    block.Revision(),
		"title":       block.Title(),
		"description": block.Description(),
		"kind":        block.BlockType(),
		"source":      block.Source(),
		"timezone":    block.TimeZone(),
		"start":       block.StartAt(),
		"end":         block.EndAt(),
		"start_edit":  block.StartAt().In(loc).Format(time.RFC3339),
		"end_edit":    block.EndAt().In(loc).Format(time.RFC3339),
		"interval": planningInterval(&scheduling.Interval{
			Start: block.StartAt(),
			End:   block.EndAt(),
		}, loc),
		"commitment": false,
	}
}

func loadPlanningRules(
	ctx context.Context,
	a *app.Application,
) ([]*availability.AvailabilityRule, error) {
	result := make([]*availability.AvailabilityRule, 0)

	for offset := 0; ; offset += planningPageSize {
		page, err := a.Availability().ListAvailabilityRules(
			ctx,
			availability.ListAvailabilityRulesQuery{
				Limit:  planningPageSize,
				Offset: offset,
			},
		)
		if err != nil {
			return nil, err
		}

		result = append(result, page...)

		if len(result) > planningMaxRows {
			return nil, bridgeFailure(protocol.CodeFailedPrecondition)
		}

		if len(page) < planningPageSize {
			return result, nil
		}
	}
}

func loadPlanningBlocks(
	ctx context.Context,
	a *app.Application,
	window scheduling.Interval,
) ([]*calendar.Block, error) {
	result := make([]*calendar.Block, 0)

	for offset := 0; ; offset += planningPageSize {
		page, err := a.Calendar().ListCalendarBlocks(
			ctx,
			calendar.ListBlocksQuery{
				WindowStart: &window.Start,
				WindowEnd:   &window.End,
				Limit:       planningPageSize,
				Offset:      offset,
			},
		)
		if err != nil {
			return nil, err
		}

		result = append(result, page...)

		if len(result) > planningMaxRows {
			return nil, bridgeFailure(protocol.CodeFailedPrecondition)
		}

		if len(page) < planningPageSize {
			return result, nil
		}
	}
}

func planningCalendar(
	ctx context.Context,
	a *app.Application,
	input planningCalendarInput,
) (object, error) {
	loc, err := planningLocation(input.TimeZone)
	if err != nil {
		return nil, err
	}

	if input.Days != 1 && input.Days != 7 {
		return nil, errInvalidArgument
	}

	now := time.Now().UTC()

	if input.Date == "" {
		input.Date = now.In(loc).Format(planningDateFormat)
	}

	base, err := time.Parse(planningDateFormat, input.Date)
	if err != nil {
		return nil, errInvalidArgument
	}

	if a.Availability() == nil || a.Calendar() == nil {
		return nil, bridgeFailure(protocol.CodeUnavailable)
	}

	windows := make([]scheduling.Interval, 0, input.Days)

	for i := 0; i < input.Days; i++ {
		date := base.AddDate(0, 0, i).Format(planningDateFormat)

		window, err := planningDay(date, loc)
		if err != nil {
			return nil, err
		}

		windows = append(windows, window)
	}

	horizon := scheduling.Interval{
		Start: windows[0].Start,
		End:   windows[len(windows)-1].End,
	}

	rules, err := loadPlanningRules(ctx, a)
	if err != nil {
		return nil, err
	}

	blocks, err := loadPlanningBlocks(ctx, a, horizon)
	if err != nil {
		return nil, err
	}

	repo, err := a.Execution()
	if err != nil {
		return nil, err
	}

	commitments, err := repo.ActiveCommitments(
		ctx,
		horizon.Start,
		horizon.End,
	)
	if err != nil {
		return nil, err
	}

	if len(commitments) > planningMaxRows {
		return nil, bridgeFailure(protocol.CodeFailedPrecondition)
	}

	all := make([]planningEntry, 0, len(blocks)+len(commitments))

	for _, block := range blocks {
		all = append(all, planningEntry{
			Start: block.StartAt(),
			End:   block.EndAt(),
			Data:  planningBlockOutput(block, loc),
		})
	}

	for _, commitment := range commitments {
		task, err := a.Tasks().GetTask(ctx, commitment.TaskID)
		if err != nil {
			return nil, err
		}

		if task == nil {
			return nil, bridgeFailure(protocol.CodeConflict)
		}

		data := commitmentOutput(commitment)

		data["title"] = task.Title()
		data["task_revision"] = task.Revision()
		data["kind"] = "task_commitment"
		data["commitment"] = true
		data["start_edit"] = commitment.Start.In(loc).Format(time.RFC3339)
		data["end_edit"] = commitment.End.In(loc).Format(time.RFC3339)
		data["interval"] = planningInterval(&scheduling.Interval{
			Start: commitment.Start,
			End:   commitment.End,
		}, loc)

		all = append(all, planningEntry{
			Start: commitment.Start,
			End:   commitment.End,
			Data:  data,
		})
	}

	sort.SliceStable(all, func(i, j int) bool {
		return all[i].Start.Before(all[j].Start)
	})

	days := make([]object, 0, len(windows))

	for i, window := range windows {
		working, err := scheduling.FreeIntervals(window, rules, nil)
		if err != nil {
			return nil, err
		}

		free, err := scheduling.FreeIntervals(window, rules, blocks)
		if err != nil {
			return nil, err
		}

		available := planningMilliseconds(free)

		for _, commitment := range commitments {
			free = planningSubtract(
				free,
				commitment.Start,
				commitment.End,
			)
		}

		entries := make([]object, 0)
		var previousEnd time.Time
		maxIndex := -1

		for _, entry := range all {
			if !entry.Start.Before(window.End) ||
				!window.Start.Before(entry.End) {
				continue
			}

			data := make(object, len(entry.Data)+1)

			for key, value := range entry.Data {
				data[key] = value
			}

			data["overlap"] = false

			if maxIndex >= 0 && entry.Start.Before(previousEnd) {
				data["overlap"] = true
				entries[maxIndex]["overlap"] = true
			}

			entries = append(entries, data)

			if maxIndex < 0 || entry.End.After(previousEnd) {
				maxIndex = len(entries) - 1
				previousEnd = entry.End
			}
		}

		days = append(days, object{
			"date":                 base.AddDate(0, 0, i).Format(planningDateFormat),
			"start":                window.Start,
			"end":                  window.End,
			"working_ms":           planningMilliseconds(working),
			"available_ms":         available,
			"unreserved_ms":        planningMilliseconds(free),
			"future_unreserved_ms": planningFutureMilliseconds(free, now),
			"entries":              entries,
		})
	}

	ruleResults := make([]object, 0, len(rules))

	for _, rule := range rules {
		ruleResults = append(ruleResults, planningRuleOutput(rule))
	}

	return object{
		"date":       input.Date,
		"timezone":   input.TimeZone,
		"today":      now.In(loc).Format(planningDateFormat),
		"as_of":      now,
		"configured": len(rules) > 0,
		"days":       days,
		"rules":      ruleResults,
		"read_only":  true,
	}, nil
}

func planningCalendarError(err error) error {
	switch {
	case err == nil:
		return nil

	case errors.Is(err, availabilityports.ErrAvailabilityRuleRevisionConflict),
		errors.Is(err, calendarports.ErrCalendarBlockRevisionConflict):
		return bridgeFailure(protocol.CodeConflict)

	case errors.Is(err, availabilityports.ErrAvailabilityRuleNotFound),
		errors.Is(err, calendarports.ErrCalendarBlockNotFound):
		return bridgeFailure(protocol.CodeNotFound)

	case matchesAny(
		err,
		availabilitydomain.ErrInvalidAvailabilityWeekday,
		availabilitydomain.ErrInvalidAvailabilityTime,
		availabilitydomain.ErrInvalidAvailabilityWindow,
		availabilitydomain.ErrInvalidAvailabilityTimeZone,
		availabilitydomain.ErrInvalidAvailabilityDate,
		availabilitydomain.ErrInvalidAvailabilityDateRange,
		calendardomain.ErrCalendarBlockTitleRequired,
		calendardomain.ErrInvalidCalendarBlockType,
		calendardomain.ErrInvalidCalendarBlockSource,
		calendardomain.ErrInvalidCalendarBlockWindow,
		calendardomain.ErrInvalidCalendarBlockTimeZone,
	):
		return errInvalidArgument

	case matchesAny(
		err,
		availabilitydomain.ErrAvailabilityRuleArchived,
		calendardomain.ErrCalendarBlockArchived,
	):
		return bridgeFailure(protocol.CodeFailedPrecondition)

	default:
		return err
	}
}

func registerPlanningCalendar(
	handlers map[string]Handler,
	a *app.Application,
) {
	handlers["planning.calendar"] = typed(
		func(ctx context.Context, input planningCalendarInput) (object, error) {
			return planningCalendar(ctx, a, input)
		},
	)

	handlers["planning.availability.write"] = typed(
		func(ctx context.Context, input planningRuleInput) (object, error) {
			if !input.Confirmed {
				return nil, bridgeFailure(protocol.CodeFailedPrecondition)
			}

			service := a.Availability()
			if service == nil {
				return nil, bridgeFailure(protocol.CodeUnavailable)
			}

			var result *availability.AvailabilityRule
			var err error

			switch input.Operation {
			case "archive":
				key, parseErr := parseID(input.ID)
				if parseErr != nil || input.Revision < 1 {
					return nil, errInvalidArgument
				}

				result, err = service.ArchiveAvailabilityRule(
					ctx,
					availability.ArchiveAvailabilityRuleCommand{
						RuleID:           key,
						ExpectedRevision: input.Revision,
					},
				)

			case "save":
				if input.Weekday < 0 || input.Weekday > 6 {
					return nil, errInvalidArgument
				}

				params := availability.AvailabilityRuleParams{
					Weekday:        time.Weekday(input.Weekday),
					StartTime:      input.StartTime,
					EndTime:        input.EndTime,
					TimeZone:       input.TimeZone,
					EffectiveFrom:  input.EffectiveFrom,
					EffectiveUntil: input.EffectiveUntil,
				}

				if _, err := availabilitydomain.NewAvailabilityRule(params); err != nil {
					return nil, planningCalendarError(err)
				}

				if input.ID == "" {
					result, err = service.CreateAvailabilityRule(
						ctx,
						availability.CreateAvailabilityRuleCommand{
							Weekday:        params.Weekday,
							StartTime:      params.StartTime,
							EndTime:        params.EndTime,
							TimeZone:       params.TimeZone,
							EffectiveFrom:  params.EffectiveFrom,
							EffectiveUntil: params.EffectiveUntil,
						},
					)
				} else {
					key, parseErr := parseID(input.ID)
					if parseErr != nil || input.Revision < 1 {
						return nil, errInvalidArgument
					}

					result, err = service.UpdateAvailabilityRule(
						ctx,
						availability.UpdateAvailabilityRuleCommand{
							RuleID:           key,
							ExpectedRevision: input.Revision,
							Weekday:          params.Weekday,
							StartTime:        params.StartTime,
							EndTime:          params.EndTime,
							TimeZone:         params.TimeZone,
							EffectiveFrom:    params.EffectiveFrom,
							EffectiveUntil:   params.EffectiveUntil,
						},
					)
				}

			default:
				return nil, errInvalidArgument
			}

			if err != nil {
				return nil, planningCalendarError(err)
			}

			return planningRuleOutput(result), nil
		},
	)

	handlers["planning.calendar.write"] = typed(
		func(ctx context.Context, input planningBlockInput) (object, error) {
			if !input.Confirmed {
				return nil, bridgeFailure(protocol.CodeFailedPrecondition)
			}

			service := a.Calendar()
			if service == nil {
				return nil, bridgeFailure(protocol.CodeUnavailable)
			}

			loc, err := planningLocation(input.TimeZone)
			if err != nil {
				return nil, err
			}

			var result *calendar.Block

			switch input.Operation {
			case "archive":
				key, parseErr := parseID(input.ID)
				if parseErr != nil || input.Revision < 1 {
					return nil, errInvalidArgument
				}

				current, loadErr := service.GetCalendarBlock(ctx, key)
				if loadErr != nil {
					return nil, planningCalendarError(loadErr)
				}

				if current.Source() != calendardomain.CalendarBlockSourceManual {
					return nil, bridgeFailure(protocol.CodeFailedPrecondition)
				}

				result, err = service.ArchiveCalendarBlock(
					ctx,
					calendar.ArchiveBlockCommand{
						BlockID:          key,
						ExpectedRevision: input.Revision,
					},
				)
				if err != nil {
					return nil, planningCalendarError(err)
				}

			case "save":
				start, err := planningWall(input.Start, loc)
				if err != nil {
					return nil, err
				}

				end, err := planningWall(input.End, loc)
				if err != nil || !end.After(start) {
					return nil, errInvalidArgument
				}

				kind := calendar.BlockType(input.Kind)

				if !kind.IsValid() ||
					strings.TrimSpace(input.Title) == "" {
					return nil, errInvalidArgument
				}

				if input.ID == "" {
					result, err = service.CreateCalendarBlock(
						ctx,
						calendar.CreateBlockCommand{
							Title:       input.Title,
							Description: input.Description,
							BlockType:   kind,
							Source:      calendardomain.CalendarBlockSourceManual,
							StartAt:     start,
							EndAt:       end,
							TimeZone:    input.TimeZone,
						},
					)
				} else {
					key, parseErr := parseID(input.ID)
					if parseErr != nil || input.Revision < 1 {
						return nil, errInvalidArgument
					}

					current, err := service.GetCalendarBlock(ctx, key)
					if err != nil {
						return nil, planningCalendarError(err)
					}

					if current.Source() != calendardomain.CalendarBlockSourceManual {
						return nil, bridgeFailure(protocol.CodeFailedPrecondition)
					}

					result, err = service.UpdateCalendarBlock(
						ctx,
						calendar.UpdateBlockCommand{
							BlockID:          key,
							ExpectedRevision: input.Revision,
							Title:            input.Title,
							Description:      input.Description,
							BlockType:        kind,
							Source:           current.Source(),
							StartAt:          start,
							EndAt:            end,
							TimeZone:         input.TimeZone,
						},
					)
				}

				if err != nil {
					return nil, planningCalendarError(err)
				}

			default:
				return nil, errInvalidArgument
			}

			return planningBlockOutput(result, loc), nil
		},
	)
}
