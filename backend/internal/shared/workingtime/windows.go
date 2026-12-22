package workingtime

import (
	"fmt"
	"sort"
	"strings"
	"time"
	_ "time/tzdata"
)

type Interval struct {
	Start time.Time
	End   time.Time
}

type Rule struct {
	Weekday        time.Weekday
	StartTime      string
	EndTime        string
	TimeZone       string
	EffectiveFrom  string
	EffectiveUntil *string
}

type change struct {
	at      time.Time
	working int
	busy    int
}

func FreeIntervals(
	horizon Interval,
	rules []Rule,
	busy []Interval,
) ([]Interval, error) {
	start, end := horizon.Start.UTC(), horizon.End.UTC()

	if start.IsZero() || end.IsZero() || !start.Before(end) {
		return nil, fmt.Errorf("invalid working-time horizon")
	}

	var changes []change

	for _, rule := range rules {
		windows, err := projectRule(start, end, rule)
		if err != nil {
			return nil, err
		}

		for _, window := range windows {
			changes = append(
				changes,
				change{at: window.Start, working: 1},
				change{at: window.End, working: -1},
			)
		}
	}

	for _, window := range busy {
		left := window.Start.UTC()
		right := window.End.UTC()

		if left.IsZero() || right.IsZero() || !left.Before(right) {
			return nil, fmt.Errorf("invalid busy interval")
		}

		if left.Before(start) {
			left = start
		}

		if right.After(end) {
			right = end
		}

		if left.Before(right) {
			changes = append(
				changes,
				change{at: left, busy: 1},
				change{at: right, busy: -1},
			)
		}
	}

	sort.Slice(changes, func(i, j int) bool {
		return changes[i].at.Before(changes[j].at)
	})

	var free []Interval
	var opened time.Time

	workingCount, busyCount := 0, 0

	for i := 0; i < len(changes); {
		at := changes[i].at

		wasFree := workingCount > 0 && busyCount == 0

		for i < len(changes) && changes[i].at.Equal(at) {
			workingCount += changes[i].working
			busyCount += changes[i].busy
			i++
		}

		isFree := workingCount > 0 && busyCount == 0

		if !wasFree && isFree {
			opened = at
		}

		if wasFree && !isFree {
			free = append(free, Interval{
				Start: opened,
				End:   at,
			})
		}
	}

	return free, nil
}

func projectRule(
	start time.Time,
	end time.Time,
	rule Rule,
) ([]Interval, error) {
	if rule.Weekday < time.Sunday ||
		rule.Weekday > time.Saturday {
		return nil, fmt.Errorf("invalid working-time weekday")
	}

	if rule.TimeZone == "" ||
		rule.TimeZone == "Local" ||
		strings.TrimSpace(rule.TimeZone) != rule.TimeZone {
		return nil, fmt.Errorf("explicit working-time zone required")
	}

	loc, err := time.LoadLocation(rule.TimeZone)
	if err != nil {
		return nil, err
	}

	from, err := time.Parse("15:04", rule.StartTime)
	if err != nil || from.Format("15:04") != rule.StartTime {
		return nil, fmt.Errorf("invalid working start time")
	}

	to, err := time.Parse("15:04", rule.EndTime)
	if err != nil ||
		to.Format("15:04") != rule.EndTime ||
		!to.After(from) {
		return nil, fmt.Errorf("invalid working end time")
	}

	const dateFormat = "2006-01-02"

	effectiveFrom, err := time.Parse(dateFormat, rule.EffectiveFrom)

	if err != nil ||
		effectiveFrom.Format(dateFormat) != rule.EffectiveFrom {
		return nil, fmt.Errorf("invalid working effective date")
	}

	if rule.EffectiveUntil != nil {
		until, err := time.Parse(dateFormat, *rule.EffectiveUntil)

		if err != nil ||
			until.Format(dateFormat) != *rule.EffectiveUntil ||
			until.Before(effectiveFrom) {
			return nil, fmt.Errorf("invalid working effective date range")
		}
	}

	fromOffset := time.Duration(
		from.Hour()*60+from.Minute(),
	) * time.Minute

	toOffset := time.Duration(
		to.Hour()*60+to.Minute(),
	) * time.Minute

	var result []Interval

	for cursor := start; cursor.Before(end); {
		local := cursor.In(loc)

		year, month, day := local.Date()

		_, offset := local.Zone()

		origin := time.Date(
			year,
			month,
			day,
			0,
			0,
			0,
			0,
			time.UTC,
		).Add(-time.Duration(offset) * time.Second)

		stop := origin.Add(24 * time.Hour)

		if stop.After(end) {
			stop = end
		}

		_, transition := local.ZoneBounds()

		if transition.After(cursor) && transition.Before(stop) {
			stop = transition.UTC()
		}

		if !stop.After(cursor) {
			return nil, fmt.Errorf("invalid time-zone progression")
		}

		date := local.Format(dateFormat)

		applies := local.Weekday() == rule.Weekday &&
			date >= rule.EffectiveFrom &&
			(rule.EffectiveUntil == nil ||
				date <= *rule.EffectiveUntil)

		if applies {
			left := origin.Add(fromOffset)
			right := origin.Add(toOffset)

			if left.Before(cursor) {
				left = cursor
			}

			if right.After(stop) {
				right = stop
			}

			if left.Before(right) {
				result = append(result, Interval{
					Start: left.UTC(),
					End:   right.UTC(),
				})
			}
		}

		cursor = stop
	}

	return result, nil
}
