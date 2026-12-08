
# FINISHLINE Deterministic Input Parsing

This package parses a deliberately limited, documented grammar into
typed values compatible with the existing FINISHLINE domain.

It does not use AI, machine-local timezone assumptions, or implicit
interpretation of unsupported expressions.

## Date and time

Supported absolute forms:

- YYYY-MM-DD
- RFC3339 timestamps with an explicit timezone.
- YYYY-MM-DD HH:MM when an explicit location is supplied.

Supported relative calendar forms:

- today
- tomorrow
- yesterday
- in N days
- in N weeks
- next Monday through next Sunday

Supported clock expressions:

- HH:MM (24-hour)
- 3pm
- 3:30pm
- 10:15am

A relative or local expression must use an explicit Context.

RFC3339 timestamps are normalized to UTC.

Nonexistent and ambiguous local times are rejected rather than silently
adjusted. Use an RFC3339 offset to disambiguate a repeated local time.

## Duration

Durations represent active working minutes, not calendar time.

Supported units:

- h, hr, hrs, hour, hours
- m, min, mins, minute, minutes

Supported combinations include:

- 90m
- 90 minutes
- 1h 30m
- 1 hour 30 minutes

Days and weeks are not duration units.

A duration estimate accepts either:

- One likely-only duration.
- Three values in minimum / likely / maximum order.

Two-bound ranges are rejected. The parser does not invent a midpoint.

## Priority

Supported values:

- 1 through 5
- P1 through P5
- priority 1 through priority 5

The parser does not interpret high, medium, low or urgent.
Priority meanings remain application-configurable.

## Deadline classification

Only explicit hard and flexible values are accepted.

The parser does not infer deadline classification from prose.

## Domain integration

The parser returns existing FINISHLINE domain types for Task priority,
Project priority, DeadlineKind and DurationEstimate.

Temporal values use the typed Facts value model.

## Safety boundaries

This package does not:

- Create or update Tasks.
- Create or update Projects.
- Modify canonical records.
- Assume the user's timezone.
- Guess missing dates.
- Infer hard deadlines.
- Infer priority from subjective words.
- Convert calendar days into active working duration.

All results must be validated by the relevant application/domain
service before they are used in canonical operations.
