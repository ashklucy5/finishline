# December 21, 2026 — authoritative checkpoint update

Commit `c1ec1fa` on `main`, synchronized with `origin/main`; user supplied clean `git status --short`, empty staged diff and successful fetch/push. Latest full regression and vet are user-reported green. This update supersedes older current-status statements, not historical evidence. Sections 9–11 of the native intelligence work are accepted; original roadmap phases 10 (hardening) and 11 (Flutter) are not complete. No fresh checkout of that commit was inspected; the available backend archive contains only 17 migrations and predates the latest work. Verify source before replacing files.

## Binding decisions added after December 18

- Offline Windows and Android only. No Web, HTTP server, SaaS, synchronization, Kafka, Kubernetes or Redis. External AI APIs are optional outbound integrations, not a hosted FINISHLINE backend. No Ollama or local LLM.
- Atlas HCL is the sole schema authority. Generate SQL using Atlas, inspect actual SQL and checksum, rehearse against an encrypted clone, obtain explicit approval and apply only via normal bootstrap. Never hand-edit SQL or atlas.sum. Preserve recovery markers and snapshots on failure; reject a second recovery point.
- Native review must preserve source capture, typed answers, scope, completion criteria, explicit dependencies and confirmed estimate ranges. Unknown values remain unknown. Suggestions and template priors are not confirmed estimates. Digest binds reviewed content, not an authentication signature. Approval must revalidate revisions, be atomic and idempotent, preserve history and not create calendar commitments implicitly.
- Adaptive effort uses comparable completed work with confirmed session reviews; explicit estimates win. Minimum three comparable observations; chronological EWMA smoothing 0.25, median and P75, missing timestamps fall back to median. Never rewrite user estimates or claim statistical probabilities from three scenarios.
- Calendar forecasts distinguish continuous critical path from available calendar time. Respect protected commitments, focus limits and buffers. Thirty-day preview horizon is bounded; incomplete placement is not proof of impossibility. No automatic scope reduction or deadline movement.
- Document extraction remains local, bounded and limited to supported text and DOCX; no PDF/OCR promise. Encrypted attachments remain canonical; extracted text is derived and lifecycle-linked.
- Provider keys remain encrypted; no keys in arguments/logs. Groq first for creation, at most one safe fallback; daily non-Groq only, durable request accounting and no retries on ambiguous dispatch. Provider free eligibility must be checked. Fixture success is not live provider certification.
- Mandatory reminders are local: ten minutes before a main-task deadline and next day if incomplete; completion cancels pending reminders. Subtask reminders optional. OS delivery remains a separate platform gate.
- Deliver complete pasteable source, exact Windows paths, functionality-based identifiers, consolidated batches. Continue automatically after all green except migration approval. Graphify is assistant-side only.

## Prior approved specification (preserved in full)

FINISHLINE
Adaptive Execution & Decision Model
Formal Product, Architecture & Engineering Specification
Document version: 1.1
Status: Finalized core specification with approved AI operations addendum
Project: FINISHLINE
Last updated: 18 December 2026
Backend: Go
Architecture: Local-first modular monolith
Intelligence: Deterministic, explainable and adaptive
AI dependency: None for core functionality
1. Executive Summary
FINISHLINE is an intelligent personal execution-management system designed to help users accomplish objectives through structured work, intelligent planning, decision analysis and adaptive execution.

Unlike conventional task managers, FINISHLINE must understand that users do not always follow their original plans.

Tasks can be postponed, skipped, replaced or completed differently. Deadlines can change. Available time can decrease. New responsibilities can appear.

The system must respond intelligently to these changes rather than treating deviations as failures.

The Adaptive Execution & Decision Model introduces a unified framework for:
- Understanding user objectives.
- Structuring objectives into executable work.
- Identifying requirements and alternative execution paths.
- Estimating effort and uncertainty.
- Calculating deadlines and available capacity.
- Simulating alternative decisions.
- Evaluating consequences and trade-offs.
- Recommending ranked execution strategies.
- Adapting plans after user approval.
- Learning from actual execution history.
Central principle: There is more than one way to reach an objective.

FINISHLINE should continuously help users discover practical ways forward while remaining honest about requirements, risks and consequences.
2. Fundamental Product Principles
The following principles are mandatory across all future intelligence and planning modules.
2.1 Adaptive rather than rigid
The original plan is a starting point, not an unchangeable instruction.

When circumstances change, FINISHLINE should reconsider the execution strategy.
2.2 Recommended tasks are not mandatory requirements
Skipping a recommended activity must not automatically invalidate the objective.

For example, skipping customized CV preparation does not automatically prevent a job application.

The system should examine whether an existing CV, a shorter preparation route or another acceptable approach is available.
2.3 Multiple execution paths
Where possible, the system should identify alternative ways to satisfy the same requirement or achieve the same objective.
2.4 Explainable intelligence
Every recommendation should explain:
- What is being recommended.
- Why it is recommended.
- Which information supports the recommendation.
- What advantages it offers.
- What disadvantages it introduces.
- What happens if the user chooses another route.
2.5 User-controlled execution
FINISHLINE may calculate, recommend and prepare changes.

It must not silently make material changes to the user's canonical plan.

Explicit approval is required before committing scenario-generated plan modifications.
2.6 Supportive realism
FINISHLINE must communicate constructively without hiding genuine constraints.

It must not automatically label objectives as failed, impossible or blocked merely because a task was skipped.

When a route is unavailable under confirmed conditions, the system should explain the specific requirement and investigate alternatives.
3. Canonical Work Model
FINISHLINE must maintain distinct concepts.
Entity	Responsibility
Goal	Represents a desired outcome.
Project	Organizes coordinated work toward an outcome.
Milestone	Represents a meaningful checkpoint.
Task	Represents executable work.
Subtask	Represents a smaller unit of work.
Metric	Represents an optional measurable indicator.
Dependency	Represents a genuine prerequisite relationship.
Requirement	Represents a condition that must be satisfied.
Alternative route	Represents another way to accomplish an objective.
Ordinary daily tasks must be supported without requiring users to create goals or metrics.

A user should be able to capture:

"I need to finish my homework before Friday."

FINISHLINE should be capable of organizing and scheduling that work independently.
4. Work Relationship and Requirement Model
A conventional dependency graph is insufficient for adaptive execution.

FINISHLINE must distinguish four relationship types.
4.1 Required prerequisite
A confirmed condition that must be satisfied for a particular action.

Example: An application portal requires an acceptable CV attachment.
4.2 Recommended support
An activity that improves preparation or outcome quality but is not necessarily required.

Example: Researching a company before applying.

Skipping it should trigger consequence analysis, not automatic rejection of the objective.
4.3 Alternative route
Another acceptable way of satisfying a requirement.

Example:
- Reuse an existing CV.
- Prepare a new CV.
- Use another document format if the employer accepts it.
4.4 Optional activity
An additional activity that provides value without being necessary for the primary objective.

Example: Completing an additional interview practice session.
4.5 AND/OR requirement logic
The intelligence engine must support:

AND: All specified requirements must be satisfied.

OR: At least one acceptable alternative must be satisfied.

Example:

To submit an application:
- Application form must be completed.
- Required contact information must be provided.
- An acceptable CV must be supplied if the employer requires one.
The acceptable CV may come from either an existing document or a newly prepared document.

All applicable AND conditions must be satisfied, while one valid member of an OR group is sufficient.

Nested AND/OR expressions may be introduced where real use cases justify them.

The engine must validate graph cycles and avoid treating optional or recommended relationships as hard prerequisites.
5. Task Estimation Model
Every estimated task should support three duration values.
- Minimum duration.
- Expected duration.
- Maximum duration.
Represented as:

D = [Dmin, Dexpected, Dmax]

Validation:

0 ≤ Dmin ≤ Dexpected ≤ Dmax

The expected value represents the most likely planning estimate, not a guaranteed completion time.

Example:
Activity	Minimum	Expected	Maximum
Research company	1h	2h	3h
Prepare CV	1h	3h	5h
Write cover letter	30m	1h	2h
5.1 Estimation sources
Estimates may originate from:
1. User input.
2. Project templates.
3. Historical task completion data.
4. Category-level statistics.
5. Approved estimation rules.
The system must retain the source of an estimate.

When sufficient execution history exists, estimates may be improved using category medians, percentiles and exponentially weighted updates.
5.2 Missing estimates
If duration is unknown, FINISHLINE must not silently invent a precise value.

It should ask the user, use an applicable historical estimate with an appropriate qualification, or mark the duration as unknown.
5.3 Schedule sensitivity
The planner should calculate optimistic, expected and pessimistic schedules using the three duration values.

These represent planning scenarios, not statistically established probabilities.
6. Deadline Classification
FINISHLINE must support two deadline classes.
6.1 Hard deadline
A fixed external cutoff or explicitly non-negotiable commitment.

Examples:
- University submission deadline.
- Job application closing time.
- Examination start time.
The automatic planner must not move a hard deadline.

If the deadline becomes infeasible under current conditions, the system should explore alternatives such as:
- Reducing preparation scope.
- Using existing materials.
- Increasing available work capacity if the user agrees.
- Finding another acceptable submission route.
- Requesting an extension where appropriate.
- Identifying another opportunity.
An expired deadline does not automatically mean the broader objective is over.
6.2 Flexible deadline
A target date that can be reconsidered.

Examples:
- Finish a personal project this month.
- Complete a course before the end of the semester.
- Finish a personal learning plan.
The system may propose a new date, explain the consequences and request approval.
6.3 Classification rules
Deadline classification must come from explicit user input or reliable contextual evidence.

If the classification is unknown and materially affects planning, FINISHLINE should ask.

The system must not silently convert flexible targets into hard deadlines or hard deadlines into flexible ones.
7. Mathematical and Reasoning Engines
The Adaptive Execution Model consists of cooperating engines.
7.1 Dependency and Graph Engine
Responsibilities:
- Dependency validation.
- AND/OR requirement evaluation.
- Cycle detection.
- Topological ordering.
- Parallel-task identification.
- Critical-path calculation.
- Downstream impact analysis.
- Alternative-route discovery.
Initial algorithms:
- DFS for cycle detection.
- Kahn's algorithm for topological ordering.
- DAG dynamic programming for critical-path calculations.
Expected graph complexity for these basic algorithms: O(V + E).
7.2 Time and Effort Estimation Engine
Responsibilities:
- Duration ranges.
- Historical estimate adaptation.
- Estimate provenance.
- Uncertainty handling.
- Planned versus actual effort comparison.
7.3 Constraint and Scheduling Engine
Responsibilities:
- Available capacity.
- Working hours.
- External commitments.
- Task dependencies.
- Deadline constraints.
- Schedule conflicts.
- Workload distribution.
- Feasibility evaluation.
Daily capacity:

AvailableCapacity = WorkingTime - Commitments - Breaks

Daily overload:

Overload = max(0, Workload - AvailableCapacity)
7.4 Scenario Simulation Engine
Responsibilities:
- Create an immutable planning snapshot.
- Apply hypothetical decisions to a temporary scenario.
- Recalculate affected tasks.
- Discover alternative execution paths.
- Recalculate deadlines and capacity.
- Compare outcomes.
- Produce an explanation of consequences.
The simulator must never mutate canonical task records during simulation.
7.5 Decision and Recommendation Engine
Responsibilities:
- Compare alternative routes.
- Rank candidate strategies.
- Evaluate trade-offs.
- Consider user preferences.
- Identify risks.
- Produce actionable recommendations.
7.6 Explainability and Learning Engine
Responsibilities:
- Store reason codes.
- Preserve evidence provenance.
- Identify assumptions.
- Record recommendation outcomes.
- Compare estimates against actual results.
- Improve future planning.
8. Scenario Simulation Specification
The What-If Scenario Engine is a first-class architectural capability.
8.1 Supported hypothetical decisions
The initial scenario model must support:
- Complete a task.
- Postpone a task.
- Skip a task.
- Replace a task with an alternative.
- Reduce task scope.
- Split a task.
- Change a flexible deadline.
- Reallocate available time.
- Select another execution route.
These operations modify only the temporary scenario.
8.2 Simulation workflow
1. Retrieve the current canonical planning state.
2. Create an immutable snapshot.
3. Record relevant entity revisions.
4. Accept the user's hypothetical decision.
5. Generate candidate alternative routes.
6. Validate requirements and dependencies.
7. Calculate time and capacity.
8. Evaluate deadline implications.
9. Calculate downstream consequences.
10. Compare alternatives.
11. Rank recommendations.
12. Present the results for user review.
8.3 Scenario consequences
Every scenario should evaluate:
- Time saved.
- Additional time required.
- Expected completion date.
- Deadline slack.
- Workload changes.
- Affected tasks.
- Requirement satisfaction.
- Alternative routes.
- Potential quality changes.
- Risks and uncertainty.
- New opportunities.
Consequences must be classified as:

Confirmed: Supported by known facts or deterministic rules.

Estimated: Calculated from estimates or historical observations.

Unknown: Cannot be reliably established from available information.

FINISHLINE must never invent success probabilities or unsupported numerical predictions.
9. Alternative Ranking Model
FINISHLINE must present ranked alternatives.

Ranking should use two stages.
Stage 1: Feasibility and requirement evaluation
Evaluate whether each alternative:
- Satisfies confirmed requirements.
- Respects applicable hard deadlines.
- Satisfies necessary dependencies.
- Uses available or explicitly proposed capacity.
- Depends on unverified assumptions.
Routes that require additional conditions must remain visible with those conditions clearly explained.

A route that is not currently feasible must not automatically eliminate the broader objective.
Stage 2: Alternative comparison
Use multi-objective comparison across:
1. Alignment with the user's objective.
2. Hard-deadline feasibility.
3. Expected outcome quality.
4. Time and effort.
5. Risk and uncertainty.
6. Schedule disruption.
7. User preferences.
Use Pareto comparison to identify trade-offs, followed by transparent preference-based ranking.

If the user has not configured preferences, use a documented default ranking policy.

Every ranked alternative must include its ranking rationale.

The system must not pretend that one alternative is universally best when meaningful trade-offs exist.
10. Adaptive Plan Approval
The system may recommend changes but must preserve user control.
10.1 Approval workflow
1. Calculate a proposed revised plan.
2. Compare it with the existing plan.
3. Show changed tasks and dates.
4. Explain advantages and disadvantages.
5. Identify affected commitments.
6. Request approval.
7. Revalidate source revisions.
8. Commit approved changes transactionally.
9. Record the decision and relevant domain event.
10.2 Stale scenario protection
If the underlying plan changes after scenario generation, FINISHLINE must detect the revision mismatch.

The scenario must be revalidated before approval is committed.

It must never overwrite newer user decisions.
10.3 Original-plan preservation
Rejected scenarios must leave the canonical plan unchanged.

Approved changes must preserve appropriate history.
11. User Experience Requirements
Scenario results should consistently present:
1. Selected decision.
2. Original plan.
3. Ranked alternatives.
4. Advantages.
5. Disadvantages.
6. Time and workload implications.
7. Deadline implications.
8. Potential risks.
9. Recommended next action.
10. Approval controls.
Communication must remain supportive and realistic.

Preferred language:
- "Here is another way to approach this."
- "This option saves approximately two hours."
- "The trade-off is less preparation time."
- "Your deadline remains achievable under these assumptions."
- "This route requires confirmation from the employer."
- "Here are three alternatives to consider."
Avoid automatic failure declarations, unsupported impossibility claims and judgmental language.
12. Go Architecture and Package Responsibilities
The implementation must follow the existing FINISHLINE modular-monolith architecture.

Proposed future intelligence structure:

backend/internal/intelligence/
- graph/
- estimation/
- rules/
- templates/
- decomposition/
- planning/
- scheduling/
- scenarios/
- recommendations/
- explainability/
The scenario package may contain:
- snapshot/
- decisions/
- simulation/
- comparison/
These are proposed implementation boundaries. Packages should be created only when their development phase begins.
Architectural boundaries
Domain and feature modules

Own canonical entities, validation and business rules.

Intelligence engines

Read canonical information through approved application contracts and calculate derived results.

Scenario engine

Operates on immutable planning snapshots and produces alternative proposals.

Application layer

Coordinates use cases and approval workflows.

SQLite adapters

Persist approved canonical changes and required history.

Flutter

Eventually presents scenarios and collects user decisions. It must not duplicate Go business rules.
13. Proposed Scenario Contracts
The following are conceptual contracts for later implementation. They are not yet finalized database schemas.
PlanningSnapshot
Must contain:
- Snapshot identifier.
- Capture timestamp.
- Relevant entity identifiers.
- Entity revisions.
- Task relationships.
- Deadline information.
- Duration estimates.
- Capacity information.
- User planning preferences.
- Applicable rules and their versions.
ScenarioRequest
Must contain:
- Base snapshot identifier.
- Hypothetical decisions.
- Affected entity identifiers.
- Scenario configuration.
- Requested comparison mode.
ScenarioResult
Must contain:
- Scenario identifier.
- Baseline reference.
- Candidate alternatives.
- Requirement evaluation.
- Expected completion ranges.
- Deadline implications.
- Workload implications.
- Consequence analysis.
- Evidence.
- Assumptions.
- Recommendation ranking.
AlternativePlan
Must contain:
- Alternative identifier.
- Ranking position.
- Proposed changes.
- Expected outcome.
- Time implications.
- Advantages.
- Disadvantages.
- Risks.
- Unresolved conditions.
- Explanation.
14. Persistence and Data Integrity
The initial scenario simulator should use temporary, immutable in-memory snapshots.

It should not create permanent database copies for every hypothetical decision.

Approved changes should be committed through existing application and repository boundaries.

Important changes should generate appropriate transactional history events.

Scenario simulation must remain possible offline.

No cloud database, external AI provider or distributed infrastructure is required.

The final database representation of alternative requirement groups and approved scenario history must be designed after inspecting the actual feature schemas and ownership boundaries.
15. Testing and Acceptance Requirements
The following test categories are mandatory.
Domain tests
- AND requirement evaluation.
- OR requirement evaluation.
- Recommended task skipping.
- Optional task skipping.
- Alternative-route selection.
- Dependency cycle detection.
- Invalid requirement configurations.
- Duration range validation.
- Hard and flexible deadline behavior.
Scenario tests
- Complete a task hypothetically.
- Postpone a task.
- Skip a recommended task.
- Skip a required task with an available alternative.
- Evaluate a route requiring external confirmation.
- Compare multiple candidate routes.
- Detect affected downstream work.
- Verify that hypothetical operations do not modify canonical data.
Scheduling tests
- Parallel activities.
- Deadline slack.
- Capacity overload.
- Minimum, expected and maximum durations.
- Flexible deadline adjustment.
- Hard deadline preservation.
- Schedule redistribution.
Integration tests
- Snapshot creation.
- Source revision validation.
- Stale scenario rejection.
- Approved-plan commit.
- Transaction rollback.
- History-event consistency.
Important invariants
1. Identical snapshot, engine version and scenario request must produce deterministic results.
2. Scenario simulation must never mutate canonical data.
3. Skipping recommended work must not automatically invalidate an objective.
4. Hard requirements must not be silently ignored.
5. Alternative routes must be evaluated independently.
6. Material plan changes require approval.
7. Stale scenarios must not overwrite newer revisions.
8. Unsupported predictions must not be presented as facts.
16. Implementation Roadmap
The Adaptive Execution Model will be implemented progressively.
Stage	Implementation
Phase 3	Goals, projects, tasks, subtasks and core relationships
Phase 4	Deterministic rules, playbooks and decomposition
Phase 5	Graph reasoning, AND/OR requirements and alternative routes
Phase 6	Estimation, scheduling, capacity and deadline analysis
Phase 6 extension	What-If simulation and alternative comparison
Phase 7–8	Execution feedback, learning and adaptive recommendations
Phase 9	Optional LLM-assisted interpretation and proposal generation
Phase 10	Integration, security, performance and backend API hardening
Phase 11	Flutter presentation and interaction
Phase 12	Optional ML and encrypted synchronization
No future stage should be implemented prematurely.
17. Relationship with Existing FINISHLINE Architecture
This specification extends the approved Architecture & Engineering Master Plan v1.1.

It does not replace or invalidate:
- Go modular monolith.
- Feature-first architecture.
- SQLite and SQLCipher.
- Atlas migrations.
- Local-first operation.
- Deterministic intelligence.
- Versioned FFI and HTTP transport direction.
- User approval for material proposals.
- Existing dependency and module ownership rules.
The existing development sequence remains authoritative.

The current implementation priority remains Phase 3, Batch 3.2C — Goal Metrics.

This document does not authorize changing existing working code or introducing premature infrastructure.
18. Final Product Definition
FINISHLINE should be able to answer six fundamental questions:
1. What should I accomplish?
2. What work is necessary to accomplish it?
3. What should I prioritize right now?
4. What happens if I change my plan?
5. What other ways can I reach the same objective?
6. How can I adapt and continue making progress?
The system must be mathematically grounded, deterministic where facts permit, honest about uncertainty, adaptive to changing circumstances and respectful of user control.

FINISHLINE is not designed to enforce a perfect schedule. It is designed to help users make progress despite imperfect schedules, unexpected changes and competing responsibilities.
19. Approved AI Operations, API Budget and Reminder Policy
Decision date: 18 December 2026
Status: LOCKED PRODUCT DECISION
Implementation status: Approved; implementation and acceptance remain pending.

This addendum extends the existing deterministic, local-first architecture. It does not make AI a dependency of core FINISHLINE functionality.
19.1 Local-first and free-tier-first operation
- Task state, change detection, deadline classification and reminder scheduling remain local backend responsibilities.
- Core functionality must continue when no AI provider is configured, available or within quota.
- Use free API access wherever available.
- Do not incur paid API usage, purchase credits or subscribe to a provider without explicit user approval.
- Provider credentials are supplied by the user and stored through the existing encrypted credential boundary.
- Never hard-code credentials or expose them in logs, errors or generated reports.
19.2 Locked API request allocation
The allocation unit is one root task/objective plan, including its generated subtasks. Subtasks do not receive separate AI allowances.
Initial task creation
- Maximum: two provider HTTP requests total.
- Groq is the primary initial task suggester.
- Use Groq first.
- Use at most one non-Groq fallback request, only when necessary.
- Do not call a fallback after a valid result.
- Never exceed two actual provider requests for initial creation.
Daily reassessment after creation
- Local backend logic checks for changes once per day.
- Maximum: one AI provider request per root task/objective per day.
- Daily reassessment must use a non-Groq provider.
- Groq is reserved for initial task creation.
- Consolidate multiple eligible manual edits into one daily request.
- If the daily allowance is already used, defer further AI reassessment.
- Every outbound provider request consumes the allowance, including failed requests and retries.
- No hidden retries or fallback calls may exceed the allocation.
19.3 Provider routing and quota protection
- Groq is the primary provider for initial task creation.
- OpenRouter, DeepSeek and Hugging Face are alternative provider options, subject to user configuration, model access and free-tier limits.
- Daily reassessment must not use Groq.
- The user's reported current constraints are: Groq provides 50 calls per day; OpenRouter has limited free access; DeepSeek has not yet been configured; Hugging Face access must be restricted to models permitted by its free tier.
- A previous Hugging Face access denial resulted from attempting to use a premium model with free-tier access. Do not repeat that mistake.
- The user reports a five-minute Hugging Face token/quota reset window. Verify the actual model and account limits before relying on it.
- Provider limits and model eligibility must be checked before a request. Do not assume that an adapter being present means the account can use that model.
- If no eligible free provider is available, defer the AI operation. Do not silently switch to a paid model or service.
19.4 Manual-change trigger and local daily detection
Only a genuine manual user edit to task content can trigger automatic daily AI reassessment.

The backend must preserve the origin of a change so it can distinguish:
- Manual user edits.
- AI-generated proposals.
- User-approved application of an AI proposal.
- System-derived deadline/status transitions.
- Reminder and notification events.
Automatic daily AI reassessment is not triggered by:
- No change.
- User inactivity or no response.
- A task remaining unchanged.
- Time passing.
- A locally calculated transition such as in-progress to approaching or overdue.
- Reminder delivery, acknowledgement or snooze.
- An AI proposal being generated or applied.
Multiple manual edits on the same day are consolidated into one eligible request. The daily detector itself makes no external API request.
19.5 Deadline-sensitive suggestion action
- Deadline states such as approaching and overdue are calculated locally.
- A deadline-state transition must never trigger an automatic AI request.
- Show an Ask AI for a suggestion action only when the task is deadline-sensitive.
- The user must explicitly press the action before any AI request is made.
- The action uses a non-Groq provider and consumes the same one-request daily reassessment allowance. It does not create an additional allowance.
- Once a suggestion has been generated, hide the action for that deadline revision.
- An AI suggestion is a proposal only. Material task or schedule changes require explicit user approval before the canonical plan is changed.
19.6 Mandatory task reminders
Every task with a deadline receives two mandatory reminders:
1. 10 minutes before the deadline.
2. The next day after the deadline, if the task remains incomplete.
Reminder timing, delivery state and cancellation are handled locally. They must not consume AI API requests.

When a task is completed, cancel its pending deadline reminders. Reminder scheduling must be persistent, idempotent and safe across application restarts.
19.7 Optional subtask reminders
- Users may request reminders for every subtask or selected subtasks.
- Subtask reminders use the ordinary reminder system.
- Subtask reminders are user-configured; they are not automatically assigned the two mandatory parent-task deadline reminders.
- Creating, scheduling, delivering or acknowledging a subtask reminder requires no AI API call.
19.8 AI response format
AI-generated plans and suggestions must be concise and actionable.
- Return one complete response for the whole task.
- Organize the response into clear steps.
- Each step contains one short sentence only.
- Prefer two or three words; use no more than eight words per step where practical.
- Avoid long sentences, paragraphs and repeated explanations.
- Preserve enough detail to make the complete task understandable.
19.9 Required implementation invariants
1. Enforce request limits in the Go backend, not only in the UI.
2. Persist request accounting so application restarts cannot reset allowances.
3. Make quota reservation concurrency-safe and idempotent.
4. Count every actual outbound provider request.
5. Never use Groq for daily reassessment.
6. Never call AI for a time-derived deadline transition.
7. Never call AI when no qualifying manual change exists.
8. Treat the deadline suggestion action as explicit user intent.
9. Keep reminder logic deterministic and local.
10. Require user approval before committing material AI-proposed changes.
11. Preserve task, proposal and approval history.
12. Keep the application usable when every AI provider is unavailable.
END OF APPROVED AI OPERATIONS ADDENDUM
END OF SPECIFICATION

Document: FINISHLINE Adaptive Execution & Decision Model
Version: 1.1
Status: Finalized core specification with approved AI operations addendum
