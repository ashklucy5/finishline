# FINISHLINE Requirement Engine

Phase 5.2 introduces deterministic prerequisite requirements.

## Purpose

Represent:

- Required prerequisites.
- Recommended support.
- Optional activities.
- AND prerequisite groups.
- OR alternative routes.
- Readiness and blocking explanations.

This package is independent of SQLite, Flutter, HTTP and AI providers.

## Requirement strength

| Strength | Meaning |
|---|---|
| required | Must be satisfied to proceed with the defined target |
| recommended | Useful preparation that does not block the target |
| optional | Additional activity that can be skipped |

## Group mode

| Mode | Meaning |
|---|---|
| all | Every member must be satisfied |
| any | At least one member must be satisfied |

Multiple required groups are conjunctive.

Example:

- Application form: ALL
- Acceptable CV: ANY(existing CV, prepare new CV)

This represents:

application form AND (existing CV OR new CV)

## Member states

- satisfied
- pending
- in_progress
- unavailable
- skipped

Missing member states default to pending.

## Readiness

- ready: all required groups are satisfied
- needs_action: a required group has a viable unfinished route
- blocked: a required group has no viable route

Recommended and optional groups never change overall readiness.

## Separation from dependency timing

The requirement engine does not define:

- finish-to-start
- start-to-start
- finish-to-finish
- start-to-finish
- lag minutes

Those belong to canonical task_dependencies.

Requirement strength and logical prerequisite groups describe whether a route is needed. Dependency edges describe when work can occur.

They are complementary, not interchangeable.

## Determinism

- Stable identifiers.
- Sorted groups and members.
- Stable alternative ordering.
- No inferred completion.
- No implicit hard dependencies.
- No persistence or canonical Task mutation.

## Example

```go
set, err := requirements.NewSet(document)
if err != nil {
    return err
}

result, err := set.Evaluate(requirements.EvaluationInput{
    States: states,
})
if err != nil {
    return err
}

fmt.Println(result.Readiness)
fmt.Println(result.NextActions)
fmt.Println(result.AlternativeRoutes)
