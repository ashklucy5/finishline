
# FINISHLINE Decomposition

This package converts a validated playbook or structured custom outline
into an in-memory Project/Milestone/Task draft.

## Entry paths

### Template-based decomposition

Use `DecomposeFromTemplate` when the user selects an optional playbook.

The draft preserves:
- Template ID and version.
- Milestone ordering.
- Task ordering.
- Milestone-to-task grouping.
- Recommended and optional activity levels.
- Referenced fact keys.
- Available fact identity and evidence provenance.

### Custom decomposition

Use `DecomposeFromOutline` when the user does not select a playbook.

The outline may be supplied by:
- The user.
- An imported structured plan.
- A future intelligence interpretation component.

The package validates the structure without requiring a predefined domain.

## Fact handling

Confirmed facts are recorded as available references.

Estimated and unknown facts remain distinguishable.

Missing or unconfirmed requirements are recorded as FactGap entries.

A required gap means the corresponding template information is not
established. It does not mean the user's overall objective is impossible.

## Persistence boundary

This package does not:
- Create a Project aggregate.
- Create a Milestone aggregate.
- Create a Task aggregate.
- Create dependency relationships.
- Write to SQLite.
- Change canonical records.
- Approve a proposal.

All identifiers in MilestoneDraft and TaskDraft are local outline identifiers,
not database UUIDs.

The resulting Draft is intended to become input to the proposal lifecycle.

## Natural-language boundary

This package is deterministic. It validates structured outlines;
it does not interpret arbitrary natural-language objectives.

A future interpretation component may transform an objective into a
custom Outline. Go remains responsible for validating that outline.

## Dependencies

The package depends on:
- Typed Facts.
- Versioned Templates.
- RuleInput for duplicate and fact identity validation.

It does not depend on:
- SQLite.
- Application bootstrap.
- CLI.
- Android.
- External AI providers.
