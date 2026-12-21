# December 21, 2026 — authoritative checkpoint update

Commit `c1ec1fa` on `main`, synchronized with `origin/main`; user supplied clean `git status --short`, empty staged diff and successful fetch/push. Latest full regression and vet are user-reported green. This update supersedes older current-status statements, not historical evidence. Sections 9–11 of the native intelligence work are accepted; original roadmap phases 10 (hardening) and 11 (Flutter) are not complete. No fresh checkout of that commit was inspected; the available backend archive contains only 17 migrations and predates the latest work. Verify source before replacing files.

# FINISHLINE — Development progress

Checkpoint: 2026-12-21. This snapshot records reported development evidence, not an independently executed CI run.

## Current status
Native planning and execution intelligence: completed for the agreed scope. Latest combined update: user reports all green. Earlier full regression and vet runs were also reported green. No new schema migration was required by the final review extension. Git commit and push confirmed at c1ec1fa.

## Roadmap reconciliation
The original master roadmap and the later native-intelligence section numbering are different. Sections 9–11 of the recent native-intelligence work are closed; original roadmap Phase 9 optional AI adapters has substantial implementation, Phase 10 production hardening/API freeze and Phase 11 Flutter remain open. Do not equate these numbering systems.

| Original roadmap | Status at checkpoint |
|---|---|
| 0 Compatibility | Partial; final FFI and physical Android acceptance outstanding |
| 1 Go foundation | Implemented |
| 2 Storage/security | Windows implementation and recovery tests reported; cross-platform gate open |
| 3 Core domains | Implemented and regression tested |
| 4 Intelligence base | Implemented, extended by native review |
| 5 Graph/roadmap | Implemented; synthetic benchmark evidence available |
| 6 Scheduling | Implemented; reviewed scenario forecasting added |
| 7 Execution | Implemented; native notification delivery deferred |
| 8 Knowledge/analytics | Implemented for supported formats; performance evidence requires final archival |
| 9 Optional AI | Budgeted drafts and semantic validation implemented; provider/platform acceptance remains |
| 10 Hardening/API freeze | Next major engineering gate |
| 11 Flutter | Not certified complete |
| 12 ML/sync | Deferred |

## Implemented capabilities
### Foundation and storage
Go modular monolith; configuration, IDs, structured errors, logging, SQLCipher SQLite, Atlas schema management, protected recovery and encrypted attachments. Recovery tests rejected second recovery points and malformed markers, preserved original evidence and left the live database unchanged. Windows SQLCipher 4.17.0 community was observed in earlier output.

### Core work management
Capture inbox, life areas, goals, goal metrics, projects, milestones, deliverables, tasks, tags, recurrence, calendar, availability, knowledge and history. Dependency graph supports four relationship types and lag. Canonical commands preserve revisions and history. Recurrence and scheduling use explicit time-zone-aware inputs.

### Native planning and review
Capture compiler, structured facts, clarification, rule engine, templates, decomposition, proposals, graph and roadmap. Review v2 adds custom/edited outlines, typed answers, explicit edges, confirmed estimate ranges and life-area assignments. Review output includes criticality, missing estimates/ranges, advisory scenarios and editable outline. Approval revalidates digest, source revision and references, creates canonical project/milestones/tasks/dependencies atomically and supports idempotent replay. It does not create commitments automatically.

### Execution and adaptive learning
Commitments, focus sessions, accountability, missed-work analysis, local reminder lifecycle, remaining-work evidence and rescheduling. Explicit remaining effort wins over commitment evidence, then linked focus review. Unknown or tied latest evidence is not treated as certainty. Explicit estimates take precedence over historical baselines; measured category history can use chronological median/EWMA policy. Template priors are versioned fallback suggestions only.

### Knowledge and analytics
Execution insights, project health dashboard, contextual memory, notes and encrypted attachment retrieval. Document extraction supports UTF-8, UTF-16 and DOCX main text, with bounded source/expanded sizes and chunks. FTS5 supports indexed retrieval. Shared documenttext package avoids feature-to-intelligence architecture violations. PDF/OCR deferred.

### Optional semantic intelligence
Persistent objective drafts, structured multi-goal evaluation, route alternatives, provider privacy controls, durable request accounting, bounded fallback and review-only reassessment. Offline fixture mode is distinct from live budgeted requests. Current provider allowance must be verified before actual requests.

## Migration ledger
- Revision 14: 20261210045626_cognitive_routes.sql (earlier baseline).
- Revision 15: 20261218042924_ai_objective_operations.sql.
- Revision 16: 20261218085908_ai_objective_operations_policy_corrections.sql; protected rehearsal and normal bootstrap reported successful.
- Revision 17: 20261220134329_execution_accountability_reminders.sql; protected rehearsal passed after reopening restored database. Earlier recorded SHA-256: 886CF8274F13EAB051CE2534516799ABCF7A2B0575DB1E07771D4587B82596C2.
- Revision 18: document intelligence, expected final count 18. Latest live revision reported as 20261221021012; obtain exact filename and hash from repository.
- Final native review extension: no additional migration.

## Performance evidence
Earlier Go benchmark medians: dense 1,000-node/5,000-edge graph build 10.26 ms, analysis 0.82 ms, critical path 2.06 ms, impact 4.21 ms. Chain 10,000-node graph build 11.70 ms; impact 25.71 ms. Cached read-model hit approximately 0.136 ms. These are benchmark average operation timings across runs, not p95 measurements. Later opt-in acceptance measurements are recorded below. Archive raw logs. Android performance remains unverified.

## Final native acceptance coverage
Custom typed project review; edited outline and digest changes; invalid graph/range rejection; explicit independent tasks; historical estimate precedence; unconfirmed estimate safety; three-scenario forecasting and deadline sensitivity; preservation of three-point estimates, life areas, dependency type/lag and scenario history; archived life-area rejection; replay safety and no unauthorized commitments. User reports the final suite green; raw final per-test output is not retained here.

## Known limitations and next work
No arbitrary automatic decomposition for unfamiliar objectives. No invented estimates or statistical confidence intervals. Capture review uses a 30-day verified calendar horizon; external waits and competing unscheduled work remain uncertain. Deliverables and nested subtasks are separate canonical features, not automatically generated by capture review. Native OS notifications, physical Android, FFI ownership/cancellation, race/fuzz/soak testing, final API documentation, production threat review and Flutter UI remain outstanding or require explicit evidence. No cloud sync or ML training in current scope.

## Later measured performance acceptance (Windows)

Synthetic fixture: 1,000 projects, 10,000 tasks, 5,000 dependencies, 50,000 events, 2,000 notes, 2,000 attachments and indexed documents. 100 samples per operation. Opt-in FINISHLINE_RUN_PERFORMANCE=1, TestPerformanceAcceptance.

| Operation | p95 ms |
|---|---:|
| Cold graph load/analysis | 19.5352 |
| Cached graph | 1.0266 |
| Portfolio dashboard | 30.3696 |
| Dense project dashboard | 28.5692 |
| Task FTS | 9.6605 |
| Document context | 37.4932 |
| Native memory context | 42.3272 |
| Task create | 2.2713 |
| Task update | 12.4949 |
| Transaction with event | 12.2469 |

Read targets below 100 ms and write targets below 25 ms met in this fixture. Go retained heap delta 0.01 MiB; sampled peak 7.26 MiB. Integrity before/after passed. Not native leak proof or Android certification. Dense graph build median improved from 10.256775 to 3.166851 ms through UUID byte comparison.

## Next acceptance gates

1. Inspect current checkout and reconcile requirements against actual source; identify missing reliability and security work before coding.
2. Test crash recovery, cancellation, concurrent approval, durable job/event semantics and encryption/backup restoration; reuse existing components.
3. Freeze versioned application and C ABI contracts only after ownership, errors, cancellation and lifecycle tests pass.
4. Run race, fuzz, soak, Windows native and Android emulator integration; physical ARM64 remains required before release.
5. Integrate Flutter and native notification adapters without duplicating Go rules. Defer cloud, Web and ML.

# Historical progress register through December 18 (preserved)

FINISHLINE Development Progress
Version: 1.2
Last updated: 18 December 2026
Working references: FINISHLINE Architecture & Engineering Master Plan v1.1; FINISHLINE Adaptive Execution & Decision Model v1.1
1. Development governance
FINISHLINE follows phase-based engineering.

A phase is not complete merely because its source files exist or
the application compiles.

Completion requires:
- Documented implementation.
- Relevant automated tests.
- Successful acceptance checks.
- Recorded evidence.
- No unresolved blocking defects.
The remaining Phase 0 FFI checks are explicitly deferred to Phase 11.
Phase 0 is not marked complete.
2. Current project position
Status reconciled: 18 December 2026. Older phase records below remain historical evidence; this table is the current status reference.
Phase	Status	Notes
0. Compatibility spike	PARTIALLY COMPLETE	Windows Go/CGO and native Go shared-library work demonstrated. Flutter Dart FFI client validation remains deferred to Phase 11.
1. Go foundation	COMPLETE	Formally accepted on 30 November 2026.
2. Storage and security	COMPLETE	Formally accepted on 2 December 2026. Do not repeat its test campaign without a demonstrated regression.
3. Core domains	COMPLETE FOR CURRENT PROGRESSION	Capture and Goal/Project work progressed beyond the historical Batch 3.2D record. Preserve existing feature ownership and implementation.
4. Deterministic intelligence	COMPLETE FOR CURRENT PROGRESSION	Existing deterministic intelligence is part of the accepted later graph, scheduling and planning foundations. Reuse it.
5. Graph and roadmap	COMPLETE	Phase 5 accepted; all nine batches recorded in the master handoff.
6. Scheduling and risk	COMPLETE FOR CURRENT SCOPE	Phase 6 accepted, including Windows and Android x86_64 emulator benchmark evidence. Physical ARM64 verification remains deferred.
7A. Objective and node intelligence	IN PROGRESS	V2 semantic contracts, application orchestration and CLI/end-to-end evaluation accepted. Current work: durable AI operations and pre-task draft lifecycle.
7B. Execution, accountability and reminders	NOT STARTED	Future work after the current Phase 7A objective/draft lifecycle scope. Reuse accepted Phase 6 scheduling and rescheduling.
8. Knowledge and analytics	NOT STARTED AS A PHASE	Some knowledge, attachment and FTS5 capabilities already exist. Audit and reuse them.
9. Optional LLM capabilities	PARTIALLY IMPLEMENTED UNDER 7A	Provider-neutral and multi-provider integration is being used by Phase 7A. Further expansion remains optional.
10. Integration and hardening	NOT STARTED	Later backend integration, security and performance acceptance.
11. Flutter	NOT STARTED	Frontend remains deferred until backend acceptance. One Flutter codebase is intended for Windows and Android; Web remains deferred.
12. ML and encrypted synchronization	DEFERRED	Optional future work. No synchronization or cloud infrastructure without explicit approval.
3. Phase 1 evidence
Go module and repository
Status: Implemented.

Evidence:
- Go module exists.
- Feature-first package structure exists.
- Bootstrap and application packages exist.
- Platform and shared packages exist.
Bootstrap and dependency injection
Status: Implemented; application lifecycle tests added.

Evidence:
- Manual dependency injection.
- Application constructor validation.
- Public Projects service injection.
- Idempotent database shutdown.
Shared primitives
Status: Implemented and tested.

Components:
- UUIDv7 identifiers.
- Clock abstraction.
- Structured application errors.
- Reusable validation.
Structured logging
Status: Implemented and tested.

Evidence:
- JSON slog handler.
- Configurable minimum level.
- Sensitive attribute redaction.
- Nested group redaction.
- Scoped attribute redaction.
Feature contracts and ownership
Status: Initial implementation.

Evidence:
- Projects public module contract.
- Module ownership register.
- Module contract documentation.
- Cross-feature dependency rules.
Testing foundation
Status: Implemented; coverage will expand with features.

Verified:
- Clock unit tests.
- UUIDv7 unit tests.
- Validation tests.
- Shared error tests.
- Logging redaction tests.
- Projects module contract tests.
- SQLCipher repository contract tests.
- Architecture dependency tests.
- Integration test scaffolding.
- UUIDv7 benchmarks.
CLI use-case harness
Status: Implemented and manually verified.

Verified workflow:
- Create project.
- List projects.
- Retrieve project.
- Update project.
- Change project status.
- Archive project.
- Exclude archived projects from default listing.
- Include archived projects when requested.
- Restore project.
- Verify persistence across separate application processes.
Test database:
C:\FINISHLINE-Test
Engineering documentation
Status: In progress.

Required:
- DEVELOPMENT_PROGRESS.md
- DECISIONS.md
- Module ownership register.
- Module contract documentation.
- Phase 1 acceptance evidence.
4. UUIDv7 performance baseline
Environment:
- Operating system: Windows
- Architecture: amd64
- Processor: Intel Core i5-12500H
- Benchmark date: 30 November 2026
Operation	Result	Allocations
UUIDv7 generation	99.77 ns/op	0
UUID string conversion	34.81 ns/op	1
UUID parsing	50.72 ns/op	0
These are measured baseline values, not universal performance guarantees.
5. Phase 1 remaining work
No outstanding Phase 1 acceptance items remain. Phase 1 was formally accepted on 30 November 2026; its evidence is retained in Section 8.
6. Phase 2 status
Phase 2 — Storage and Security was formally accepted on 2 December 2026. The acceptance evidence is recorded in Section 9. Do not repeat the Phase 2 test campaign unless a specific regression or defect is demonstrated.
7. Current development rule
Phases 1–6 have passed their documented acceptance gates for the current project scope. Phase 7A — Objective and Node Intelligence is active.

Continue backend-first through Go domain modules, application services, ports, SQLite adapters, provider adapters, tests and CLI workflows. Do not begin Flutter development before backend acceptance.

The remaining Phase 0 Flutter Dart FFI client checks are deferred to Phase 11 and must be verified before accepting native Flutter clients.

The current product remains local-first and offline-capable. No Web, SaaS, cloud database, synchronization or hosting work is authorized.
8. Phase 1 — Formal Completion Record
Status: COMPLETE

Completion date: 30 November 2026

Verified environment:
- Go: 1.26.10
- Operating system: Windows
- Architecture: amd64
- Compiler: CGO enabled
- Editor: Visual Studio Code
Acceptance evidence
- [x] Go module and repository structure established.
- [x] Bootstrap and manual dependency injection implemented.
- [x] Shared IDs, clock, errors and validation implemented.
- [x] Structured JSON logging and sensitive-data redaction tested.
- [x] Public Projects module contract established.
- [x] Module ownership and contract documentation created.
- [x] Unit testing foundation established.
- [x] SQLCipher repository contract tests passed.
- [x] Architecture dependency tests passed.
- [x] CLI use-case harness implemented.
- [x] Application lifecycle tests passed.
- [x] Project lifecycle manually verified through CLI.
- [x] UUIDv7 performance baseline recorded.
- [x] DEVELOPMENT_PROGRESS.md and DECISIONS.md created.
Final verification
Commands successfully executed:
go fmt ./...
go test ./...
go vet ./...
Additional verification:
go test ./cmd/finishline-cli -v
go test ./internal/app -v
go test ./internal/platform/logging -v
go test ./internal/shared/id -run '^$' -bench . -benchmem
CLI integration evidence
Successfully verified:
- Project creation.
- Project listing and retrieval.
- Project updating.
- Status transitions.
- Soft deletion through archiving.
- Archived-project filtering.
- Project restoration.
- Persistence across separate application processes.
Test database:
C:\FINISHLINE-Test
Completion decision
Phase 1 — Go Foundation is formally accepted.

The existing Projects implementation is preserved. It is the initial Phase 3 feature foundation, not a completed Phase 3 deliverable.

Phase 2 was subsequently accepted on 2 December 2026. Phase 3 is now active as recorded in Sections 9 and 10.
9. Phase 2 — Formal Acceptance Record
Status: COMPLETE / ACCEPTED

Acceptance date: 2 December 2026
Storage and security evidence
- [x] SQLCipher encrypted database opens and reopens with the correct key.
- [x] Wrong-key rejection verified.
- [x] Database integrity checking verified.
- [x] Reader/writer configuration verified.
- [x] Windows DPAPI database-key and vault master-key persistence verified.
- [x] Android Keystore-backed key installation and persistence verified.
- [x] No plaintext vault master key is stored in ordinary application storage.
- [x] Attachment encryption round-trip, tampering rejection, wrong-key rejection and no-overwrite tests passed.
- [x] FLBKUP01 legacy backup and restore tests passed.
- [x] FLBKUP02 portable backup and restore tests passed, including password and recovery-key recovery, wrong-credential rejection, KDF validation, independent key wrapping and restored database/key verification.
- [x] FLBKUP02 used Argon2id (64 MiB memory, 3 iterations, parallelism 2), AES-256-GCM and a random 256-bit recovery key encoded as Base32 with checksum.
Windows evidence
- [x] DPAPI-protected database key persistence verified.
- [x] DPAPI-protected vault master-key persistence verified.
- [x] Portable archive creation and restoration verified.
- [x] Recovered protected keys reopened successfully.
Android evidence
- [x] Go shared library loaded through the Android runtime boundary.
- [x] Native exports verified: FLVersion, FLAdd, FLInitialize, FLShutdown and FLRestorePortable.
- [x] JNI loading and portable-restore boundary verified.
- [x] SQLCipher initialization and database reopening verified.
- [x] Android Keystore key installation and persistence verified.
- [x] Restored active profile survived force-stop and application restart.
Restored profile ID: 5b374c5c6fd440a8926d6fde24ec8dee

Restored database path within the Android app-private area: no_backup/finishline/profiles/5b374c5c6fd440a8926d6fde24ec8dee/finishline.db

Observed restored database size: 204800 bytes.
Real Windows-to-Android acceptance
A portable FLBKUP02 archive created from the Windows FINISHLINE data directory was transferred to Android and restored successfully. Android reported archive decryption, database restoration, attachment restoration verification, Keystore installation, Go initialization and active-profile activation as PASS. The restored profile was then reopened after force-stop/restart.

The tested source archive contained four manifest files and no attachment payloads because the Windows profile had no attachment directory. Attachment payload restoration is covered by separate Go tests; a cross-device archive containing real attachment payloads remains an untested scenario and is not represented as completed evidence.
Acceptance decision
Phase 2 is formally closed. Do not repeat its completed infrastructure work as part of Phase 3. Reopen Phase 2 only if a demonstrated regression or defect requires it.
10. Phase 3 — Resumption Record
Phase 3 resumed on 2 December 2026 after Phase 1 and Phase 2 acceptance.

The first implementation batch follows the Phase 3 checklist in Master Plan v1.1: Capture inbox and source tracking. The existing capture_items table and migration are reused. Capture implementation and its local build/test acceptance remain pending until integrated and verified in the development repository.
10. Phase 3 — Batch 3.1 Capture Inbox Acceptance
Status: ACCEPTED

Acceptance date: 2 December 2026

Scope delivered:
- Capture item domain entity and validated source/status values.
- Original capture text is preserved unchanged.
- Capture application service and repository port.
- SQLite persistence using the existing capture_items table.
- Optimistic concurrency for status updates using updated_at_ms.
- Public Capture module contract and bootstrap integration.
- CLI create, list, show, process and archive commands.
Automated verification
Commands successfully executed in the Windows backend environment:
go fmt ./...
go test -mod=vendor ./internal/platform/backup -run TestRecoveryKeyRejectsInvalidChecksum -count=100
go test -mod=vendor ./internal/platform/backup -count=1
go test -mod=vendor ./... -count=1
go vet -mod=vendor ./...
Results:
- Recovery-key checksum regression test passed 100 consecutive runs.
- Complete backup package passed.
- Complete backend test suite passed with -count=1 (uncached test execution).
- go vet passed across the complete backend.
- Capture domain and application tests passed.
- Capture SQLite repository integration tests passed.
- Existing Projects SQLite integration tests passed.
- SQLCipher database tests passed using vendored dependencies.
CLI acceptance evidence
A separate temporary test data directory was used. The same Capture ID persisted across separate CLI processes:
01a2332e-d810-7294-acfa-92d95cfbb6df
Verified operations:
- Create a manual capture item.
- List the inbox and retrieve the created item.
- Process the item and verify its processed timestamp.
- Archive the processed item.
- List with --include-archived and verify the archived item remains available.
- Confirm the original captured text remained unchanged.
- Reopen the encrypted database successfully between CLI invocations.
The CLI smoke-test output was supplied on 2 December 2026 and is retained in the development conversation.
Batch acceptance decision
Phase 3 Batch 3.1 — Capture Inbox is formally accepted on 2 December 2026. This acceptance covers the delivered Capture vertical slice and its stated tests/CLI workflow. It does not mean Phase 3 as a whole is complete.
11. Historical Phase 3 planning note — superseded
At the time of the 2 December 2026 update, the next planned batch was Batch 3.2 — Life Areas, Goals and Goal Metrics. Subsequent development progressed through the accepted Phase 5 and Phase 6 work and into Phase 7A. This historical note is not the current next-step instruction. Preserve and inspect the existing life_areas, goals and goal_metrics schema; never rewrite an applied migration.
Phase 3 — Batch 3.2D: Goal-Project Associations
Status: ACCEPTED
Acceptance date: 3 December 2026

Implemented:
- Many-to-many Goal-Project association.
- GoalReader cross-module boundary.
- Association application service.
- SQLite association repository.
- Contribution-weight management.
- Compare-and-set concurrency protection.
- Duplicate association protection.
- Bidirectional association queries.
- Pagination and deterministic ordering.
- Projects module integration.
- Application and bootstrap integration.
- Five Goal-Project CLI commands.
Database:
- Reused existing goal_projects table.
- No new migration required.
- Existing composite primary key and foreign keys preserved.
Automated verification:
- go fmt ./... passed.
- go test -mod=vendor ./... -count=1 passed.
- go vet -mod=vendor ./... passed.
- Architecture tests passed.
- CLI build passed.
Real encrypted SQLite acceptance:
- Association creation and retrieval passed.
- Duplicate association rejected.
- Contribution weight 1.0 -> 2.5 passed.
- Stale weight update rejected.
- Zero contribution weight accepted.
- Listing by Goal and Project passed.
- Unlinking passed.
- Both listing directions confirmed association removal.
A PowerShell assertion initially used an incorrect expected success-message substring. The actual CLI operation succeeded and both subsequent database queries confirmed deletion. No production defect was found.

Decision (as of 3 December 2026):
Batch 3.2D is formally accepted.
At that time Phase 3 remained IN PROGRESS. Later accepted Phase 5 and Phase 6 work confirms the project has since progressed beyond Phase 3.
12. Phase 7A — Objective and Node Intelligence status
Status: IN PROGRESS
Last reconciled: 18 December 2026
Accepted implementation evidence
- Phase 7A semantic AI driver work has progressed through provider-neutral contracts and integration review.
- V2 semantic contracts and application orchestration are accepted for the current scope.
- CLI and end-to-end evaluation for the V2 objective preview are accepted.
- Groq synthetic preview succeeded in the verified fixture workflow.
- The V2 read-only fixture verified two goals, four shared actions and two routes.
- Digest validation and the V1 authorization gate were verified.
- The read-only preview does not create canonical Goals, Projects or Tasks before explicit approval.
- Existing provider abstractions and multi-provider paths include Groq, OpenRouter, DeepSeek and Hugging Face. Actual provider access remains subject to user configuration, credentials, model eligibility and free-tier quota.
Do not describe synthetic fixture success as proof that every provider has live access. Do not repeat already accepted implementation work.
Current durable-draft migration status
The updated Atlas HCL schema has been used to generate:

20261218020228_ai_objective_draft_lifecycle.sql

Generation was performed in the isolated review directory:

.migration-review-corrected

Observed review-directory contents:
- 15 SQL migration files, including the new draft-lifecycle migration.
- atlas.sum present.
- New SQL file size: 13,150 bytes.
- Review atlas.sum size: 1,338 bytes.
Verified from the supplied PowerShell output:
- Atlas migration generation: PASS.
- atlas migrate validate against the review directory: PASS.
Not yet completed:
- The generated SQL content has not yet been reviewed.
- The review-directory atlas.sum content has not yet been reviewed.
- No approval to apply has been given.
- The new migration has NOT been applied.
- The official migration directory and database remain unchanged.
- The official Atlas history remains at 14 revisions, latest version 20261210045626.
The review directory is a disposable review copy, not the official migration history. Do not treat validation success as approval. The current HCL change is already present in the user's working tree; inspect the actual repository and do not recreate or replace it blindly.
Immediate next actions
1. Obtain the generated SQL and atlas.sum output using the user's PowerShell inspection commands.
2. Review the actual SQL for destructive changes, data preservation, foreign keys, constraints, indexes and repository compatibility.
3. Review checksum changes and migration ordering.
4. Resolve draft-history integrity, append-only behavior and approved-revision enforcement.
5. Implement durable draft lifecycle and request-allocation persistence only after the schema is approved.
6. Continue with daily local change detection, provider routing and deadline-triggered manual suggestions.
7. Record the approved reminder requirements for Phase 7B; do not begin the reminder subsystem in the current Phase 7A batch.
8. Verify the complete coherent backend batch once, then use targeted tests for subsequent corrections.
Verification boundary
The supplied output proves Atlas generation and review-directory validation only. It does not prove that the SQL is safe, that the migration is approved, that the official database has changed, or that the full backend test suite passed after this schema change.
13. Locked AI allocation and reminder policy
Decision date: 18 December 2026
Status: APPROVED PRODUCT POLICY; implementation remains pending.
API allocation
- Initial task/objective creation: maximum two provider HTTP requests total.
- Groq is the primary provider for initial creation.
- At most one non-Groq fallback is permitted, only when needed.
- After creation: at most one AI provider request per day for a qualifying update.
- Daily reassessment must use a non-Groq provider.
- The root task/objective and its generated subtasks share one allocation.
- The local backend checks for changes daily.
- Only genuine manual user edits qualify for automatic reassessment.
- No change, no response, inactivity and unchanged task state produce zero AI calls.
- Time-derived transitions to approaching or overdue produce zero automatic AI calls.
- A deadline-only Ask AI for a suggestion action is user-triggered and consumes the same daily allowance.
- Every outbound provider request, including failed requests and retries, counts.
- Never exceed the allocation through hidden retries or fallback calls.
Provider and cost constraints
- Free-tier-first. No paid usage without explicit approval.
- Groq is reserved for initial creation; the user reports a 50-call daily allowance.
- OpenRouter has limited free access.
- DeepSeek has not yet been configured by the user.
- Hugging Face must use models eligible for free-tier access. Do not repeat the previous premium-model/free-tier access denial.
- Verify provider quota and model eligibility before sending.
- If no eligible free provider is available, defer the operation.
- User-supplied credentials remain encrypted and must never be hard-coded or logged.
Deadline reminders
- Mandatory main-task reminder: 10 minutes before the deadline.
- Mandatory main-task reminder: the next day after the deadline, if still incomplete.
- These reminders are local and make no AI request.
- Users may request ordinary reminders for every subtask or selected subtasks.
- Subtask reminders do not receive the mandatory two-reminder policy automatically.
- Completed tasks cancel pending deadline reminders.
AI response format
- One complete response for the whole task.
- Clear steps.
- One short sentence per step.
- Prefer two or three words; maximum eight words per step where practical.
- No long sentences or repeated explanations.
Deadline suggestion control
- Show only when a deadline is approaching or overdue.
- A time-based state change never calls AI automatically.
- The user must press the action.
- Use a non-Groq provider within the daily allowance.
- Hide the action after a suggestion is generated for that deadline revision.
- Require explicit approval before changing canonical task data.
14. Current continuation and acceptance boundary
The immediate continuation is Phase 7A durable AI operations and pre-task draft lifecycle, not the older Phase 3 work and not the future Phase 7B execution subsystem.

Do not begin frontend work. Do not apply the pending migration. Do not claim live provider availability or full-suite verification without new evidence.

The next acceptance decision requires reviewed SQL, reviewed checksums, explicit migration approval, implementation, and the relevant backend verification.
