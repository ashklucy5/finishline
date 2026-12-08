# FINISHLINE Roadmap Projection

Batch 5.6 provides deterministic Project roadmap and Milestone projections.

## Responsibilities

- Project-wide Task completion rollups.
- Milestone Task completion rollups.
- Milestone schedule indicators.
- Task dependency aggregation between Milestones.
- Internal Milestone dependency counts.
- Unassigned dependency counts.
- Completion status mismatch detection.
- Stable Milestone ordering.

## Task membership

A Task belongs to a Milestone only when its canonical milestone_id
references that Milestone.

Child Tasks do not automatically inherit their parent's Milestone.

Tasks linked to archived or unavailable Milestones remain included in
the Project-wide progress calculation and are counted as unassigned
in the active roadmap projection.

## Completion calculation

Completion percentage:

completed Tasks / total assigned Tasks * 100

The result is rounded to two decimal places.

Task statuses are never changed by the projection.

## Schedule indicators

| Signal | Meaning |
|---|---|
| completed | Milestone explicitly marked completed |
| cancelled | Milestone explicitly cancelled |
| missed | Milestone explicitly marked missed |
| no_target | No target timestamp |
| overdue | Target timestamp has passed |
| at_risk | Target is within the configured warning window |
| on_track | Target is outside the warning window |

The at-risk window is configurable.

The projection does not infer that an unfinished Milestone is impossible
or automatically change its persisted status.

## Dependency aggregation

Milestone dependencies are derived from canonical Task dependency edges.

They are not new canonical Milestone relationships.

Dependencies are classified as:

- Internal to one Milestone.
- Incoming from another Milestone.
- Outgoing to another Milestone.
- Incoming from an unassigned Task.
- Outgoing to an unassigned Task.

Dependency types remain visible in aggregated results.

## Completion mismatch

A completed Milestone with assigned unfinished Tasks receives
completion_status_mismatch = true.

The projection does not automatically reopen the Milestone.

## Determinism

- Stable Milestone ordering.
- Stable dependency ordering.
- Stable dependency type ordering.
- No implicit Task completion.
- No automatic status transitions.
- No canonical database writes.

## Example

```go
roadmap, err := roadmap.BuildProjectRoadmap(
    snapshot,
    roadmap.ProjectionOptions{
        AsOf:         time.Now().UTC(),
        AtRiskWindow: 72 * time.Hour,
    },
)
if err != nil {
    return err
}

fmt.Println(roadmap.ProjectProgress)
fmt.Println(roadmap.Milestones)
fmt.Println(roadmap.Dependencies)
## Roadmap Intelligence and What-If Impact — Batch 5.7

The impact engine connects Roadmap projections with the Critical Path
and Task duration impact engine.

### Scenario inputs

- Exact canonical duration estimates.
- Explicit duration overrides.
- Additional duration increases.

Scenario values never modify canonical Tasks.

### Impact calculations

- Baseline Project completion duration.
- Adjusted Project completion duration.
- Project delay.
- Directly affected Tasks.
- Downstream affected Tasks.
- Baseline and adjusted critical Tasks.
- Baseline and adjusted critical paths.
- Milestone-level delay summaries.
- Milestone criticality changes.

### Missing estimates

The engine never invents exact duration estimates.

Missing estimates are returned as structured errors containing Task IDs
and titles. Explicit scenario overrides can supply missing estimates.

### Alternative routes

Critical paths are exposed for comparison. They are not automatically
treated as alternative execution routes.

Logical AND/OR requirement alternatives remain the responsibility of
the Requirements Engine.

### User control

The engine only calculates scenarios.

It does not:
- Modify canonical Task durations.
- Change Task completion.
- Change Milestone status.
- Rearrange Tasks.
- Approve schedule changes.
- Commit an alternative plan.

All proposed canonical changes require explicit user approval.
