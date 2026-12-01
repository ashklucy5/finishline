
# FINISHLINE Architecture Decision Register

Version: 1.1
Last updated: 2 December 2026

This document records approved architecture decisions and
their implementation status.

An adopted decision does not mean its implementation is complete.

## Baseline architectural decisions

### Go modular monolith

Status: Adopted.

Go is the single owner of business logic, domain rules,
application services and deterministic intelligence.

Distributed infrastructure is deferred until justified
by measurable requirements.

### Local-first architecture

Status: Adopted.

The local database is the source of truth.

Core functionality must not require:
- Internet connectivity.
- A cloud account.
- An LLM provider.
- A remote database.

### Feature-first architecture

Status: Adopted.

Each feature owns its domain rules, application services,
repository contracts and authoritative database writes.

### Hexagonal architecture

Status: Adopted.

Domain and application logic depend on abstractions.
Infrastructure implements outbound ports.

### SQLCipher and Atlas

Status: Adopted; Phase 2 validation formally accepted on 2 December 2026.

SQLCipher provides encrypted local SQLite storage. Atlas manages schema migrations. Windows and Android storage/security acceptance evidence is recorded in DEVELOPMENT_PROGRESS.md.

### Deterministic intelligence

Status: Adopted.

Core recommendations and scheduling decisions must work
without requiring generative AI.

AI-generated changes remain proposals requiring
Go validation and appropriate user approval.

## ADR-011: Unified Flutter frontend

Status: Adopted.

Decision:

Use one Flutter codebase for:
- Windows.
- Android.
- Web.

Do not maintain a separate React or Next.js frontend.

The same Flutter widgets, feature modules, navigation,
design system and state-management approach are shared.

Platform-specific communication is isolated behind
transport adapters.

## ADR-012: Multi-transport Go backend

Status: Adopted.

Decision:

Support multiple interfaces to the same Go application core.

Native transport:
- Versioned C ABI.
- Dart FFI.
- Windows DLL.
- Android shared library.

Browser transport:
- Versioned REST API.
- JSON request and response contracts.
- OpenAPI documentation.

Development interface:
- Direct Go CLI application-service calls.

All transports invoke the same Go application services.
No transport may duplicate domain business rules.

## ADR-013: Local browser and future SaaS deployment

Status: Adopted direction; implementation deferred.

Local browser mode:
- Flutter Web.
- Local Go HTTP server.
- Loopback-only binding.
- SQLCipher local database.
- Authenticated local session.
- Strict browser-origin validation.

Future hosted SaaS:
- Flutter Web.
- Hosted Go HTTP API.
- PostgreSQL storage adapter.
- Authentication and authorization.
- Tenant isolation.
- Operational security and monitoring.

PostgreSQL is a future adapter, not a replacement
for local SQLCipher storage.

## Additional engineering decisions

### CLI as the development harness

Status: Implemented.

The CLI invokes public application services.
It must not contain feature-specific SQL queries.

### Optimistic concurrency

Status: Implemented for Projects.

Project updates require the expected revision.
Stale writes are rejected instead of silently overwriting newer data.

### Soft deletion

Status: Implemented for Projects.

Archiving preserves the project record.
Restoration is an explicit operation.

### UUIDv7 identifiers

Status: Implemented.

UUIDv7 is used for time-ordered 128-bit identifiers.
Local benchmark evidence is maintained in DEVELOPMENT_PROGRESS.md.

### Transactional domain events

Status: Required architectural direction; implementation pending.

Important domain events must be persisted in the same
transaction as their corresponding state changes.

Full event sourcing is not adopted.

## Decision change process

Any architectural change must include:

1. Decision identifier.
2. Problem statement.
3. Considered alternatives.
4. Selected decision.
5. Consequences and trade-offs.
6. Implementation status.
7. Required tests and migration impact.

Previous decisions must not be silently overwritten.
Superseded decisions remain part of the engineering history.

## Phase 2 Acceptance Decision

Date: 2 December 2026

Decision: Phase 2 — Storage and Security is formally complete and accepted.

Evidence includes:
- SQLCipher correct-key reopen, wrong-key rejection and integrity verification.
- Reader/writer configuration validation.
- Windows DPAPI persistence for database and vault master keys.
- Android Keystore-backed key installation and persistence.
- Attachment encryption tests for round-trip, tampering, wrong-key and no-overwrite behavior.
- FLBKUP01 and FLBKUP02 backup/restore test suites.
- Portable archive password and recovery-key recovery, wrong-credential rejection, KDF validation and independent key wrapping.
- Windows portable archive creation/restoration and recovered-key reopening.
- Android Go shared-library loading, five native exports, JNI restore boundary, SQLCipher reopening and persistent active-profile restoration.
- Real Windows-generated FLBKUP02 archive transferred to Android and restored; the restored profile survived force-stop and restart.

The tested cross-device source archive had no attachment payloads because the source Windows profile had no attachment directory. Separate Go tests cover attachment payload restoration. A cross-device archive containing real attachment payloads remains an explicit untested scenario.

The detailed acceptance evidence, including the restored Android profile identifier and database size, is recorded in DEVELOPMENT_PROGRESS.md.

Decision consequence: Phase 2 is closed. Do not repeat its infrastructure work without a demonstrated regression or defect.

## Phase 3 Resumption Decision

Date: 2 December 2026

Decision: Resume Phase 3 — Core Domains. Phase 1 and Phase 2 exit gates have passed. This decision supersedes the 30 November 2026 progress snapshot in Master Plan v1.1 that paused Phase 3 pending Phase 1 and Phase 2 completion; the architecture and product scope in Master Plan v1.1 remain authoritative.

Implementation order follows the Phase 3 checklist. Capture inbox and source tracking is the first new vertical slice. Existing Projects implementation is preserved. No Flutter work, AI dependency, distributed infrastructure or Phase 4–6 planning engine is introduced in this phase.

The remaining Phase 0 Flutter Dart FFI checks remain deferred to Phase 11 and are not waived by the Android Go/JNI restore tests.

## ADR-014: Pin and vendor the compatible SQLCipher Go driver

Date: 2 December 2026

Status: Adopted.

Decision:
- Retain `github.com/0xCarbon/go-sqlite3` v1.15.1.
- Do not upgrade to the latest driver release; the user has confirmed that the latest release is not compatible with the project's Go 1.26.10 environment.
- Preserve a narrowly scoped Windows/GCC 16.2 workaround in the vendored `sqlite3-binding.c` source.
- Build and test with Go vendor mode (`-mod=vendor`) so the fix is reproducible and does not depend on a manually modified Go module cache.

Reason:
GCC 16.2 on Windows x86-64 generated invalid SECREL32 relocation addends for the TLS-address expression used to seed SQLCipher's non-cryptographic xoshiro/splitmix test/debug random generator. The four 64-bit SplitMix constants were valid; the failure was the compiler folding the TLS address and 64-bit addition into an invalid section-relative address expression.

The workaround keeps the thread-local address in a separate volatile `uintptr_t` before converting it to `uint64_t`:

    volatile uintptr_t a_addr = (uintptr_t) &xoshiro_s;
    uint64_t a = (uint64_t) a_addr;

The SplitMix64 algorithm, constants, SQLCipher cryptographic operations and encryption settings are unchanged.

Implementation:
- Applied the narrow source adjustment to the v1.15.1 module-cache copy.
- Regenerated the repository `vendor/` directory with `go mod vendor`.
- Verified that `vendor/github.com/0xCarbon/go-sqlite3/sqlite3-binding.c` contains the adjustment.
- Keep the `vendor/` directory under version control. Do not rely on a local module-cache edit as the permanent fix.

Verification evidence:
- Fresh SQLite package build and tests passed with the patched source.
- `go test -mod=vendor ./... -count=1` passed.
- `go vet -mod=vendor ./...` passed.
- SQLCipher/SQLite package tests passed.

Consequences:
- The compatible v1.15.1 driver remains pinned.
- Dependency updates require an explicit compatibility review and reapplication/revalidation of the patch if the upstream source changes.
- CI and clean development builds must use vendor mode until this decision is superseded.

## Phase 3 Batch 3.1 Acceptance Decision

Date: 2 December 2026

Decision: Accept Phase 3 Batch 3.1 — Capture Inbox.

Evidence:
- Capture domain and application tests passed.
- Capture SQLite integration tests passed.
- Full backend test suite passed with vendored dependencies and `-count=1`.
- Full backend `go vet` passed.
- Recovery-key checksum regression test passed 100 consecutive runs after correcting the test to modify a meaningful Base32 payload character rather than unused padding bits.
- End-to-end CLI smoke test passed for create, list, process, archive and listing archived items across separate application processes.

Scope consequence:
Capture is accepted as the first Phase 3 vertical slice. Phase 3 remains in progress. Next implementation batch is Life Areas, Goals and Goal Metrics, reusing the existing initial Atlas schema.
