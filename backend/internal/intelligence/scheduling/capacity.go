package scheduling

import (
	"fmt"
	"sort"
	"time"
	_ "time/tzdata"

	availability "github.com/ashklucy5/finishline/backend/internal/features/availability/domain"
	calendar "github.com/ashklucy5/finishline/backend/internal/features/calendar/domain"
)

// FreeIntervals projects recurring working hours into absolute time, then
// subtracts active calendar blocks. All returned endpoints are UTC.
func FreeIntervals(
	horizon Interval,
	rules []*availability.AvailabilityRule,
	blocks []*calendar.CalendarBlock,
) ([]Interval, error) {
	start, end := horizon.Start.UTC(), horizon.End.UTC()
	if start.IsZero() || end.IsZero() || !start.Before(end) {
		return nil, fmt.Errorf("planning horizon must have a start before its end")
	}

	type change struct {
		at      time.Time
		working int
		busy    int
	}
	var changes []change

	for _, rule := range rules {
		if err := rule.Validate(); err != nil {
			return nil, err
		}
		if rule.IsArchived() {
			continue
		}
		loc, err := time.LoadLocation(rule.TimeZone())
		if err != nil {
			return nil, err
		}
		from, err := time.Parse("15:04", rule.StartTime())
		if err != nil {
			return nil, err
		}
		to, err := time.Parse("15:04", rule.EndTime())
		if err != nil {
			return nil, err
		}
		fromOffset := time.Duration(from.Hour()*60+from.Minute()) * time.Minute
		toOffset := time.Duration(to.Hour()*60+to.Minute()) * time.Minute

		for cursor := start; cursor.Before(end); {
			local := cursor.In(loc)
			y, m, d := local.Date()
			_, offset := local.Zone()
			// Arithmetic origin for this date under this segment's offset.
			origin := time.Date(y, m, d, 0, 0, 0, 0, time.UTC).
				Add(-time.Duration(offset) * time.Second)
			stop := origin.Add(24 * time.Hour)
			if stop.After(end) {
				stop = end
			}
			_, transition := local.ZoneBounds()
			if transition.After(cursor) && transition.Before(stop) {
				stop = transition.UTC()
			}

			applies, err := rule.AppliesOn(local.Format("2006-01-02"))
			if err != nil {
				return nil, err
			}
			if applies {
				left, right := origin.Add(fromOffset), origin.Add(toOffset)
				if left.Before(cursor) {
					left = cursor
				}
				if right.After(stop) {
					right = stop
				}
				if left.Before(right) {
					changes = append(changes,
						change{at: left, working: 1},
						change{at: right, working: -1})
				}
			}
			cursor = stop
		}
	}

	for _, block := range blocks {
		if err := block.Validate(); err != nil {
			return nil, err
		}
		if block.IsArchived() {
			continue
		}
		left, right := block.StartAt().UTC(), block.EndAt().UTC()
		if left.Before(start) {
			left = start
		}
		if right.After(end) {
			right = end
		}
		if left.Before(right) {
			changes = append(changes, change{at: left, busy: 1}, change{at: right, busy: -1})
		}
	}

	sort.Slice(changes, func(i, j int) bool { return changes[i].at.Before(changes[j].at) })
	var free []Interval
	var opened time.Time
	working, busy := 0, 0
	for i := 0; i < len(changes); {
		at := changes[i].at
		wasFree := working > 0 && busy == 0
		for i < len(changes) && changes[i].at.Equal(at) {
			working += changes[i].working
			busy += changes[i].busy
			i++
		}
		isFree := working > 0 && busy == 0
		if !wasFree && isFree {
			opened = at
		}
		if wasFree && !isFree {
			free = append(free, Interval{Start: opened, End: at})
		}
	}
	return free, nil
}
