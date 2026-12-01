
# FINISHLINE

### Intelligent Personal Execution Management System

FINISHLINE is an independently developed, local-first personal execution management system designed to help people transform high-level objectives into structured, measurable and executable plans.

Unlike conventional to-do applications, FINISHLINE focuses on the complete execution lifecycle: capturing ideas, organizing life areas, defining goals, structuring projects, connecting dependencies, calculating feasible plans and learning from actual execution.

The long-term vision is to build a deterministic execution intelligence engine that helps users understand what needs to be done, why it matters, what depends on it and whether their plans are realistically achievable.

## Product Vision

FINISHLINE is designed around the following lifecycle:

Capture → Understand → Clarify → Structure → Connect → Calculate → Approve → Execute → Learn → Adapt

The system aims to provide:

- Life area and goal organization.
- Project and milestone management.
- Deliverable and task decomposition.
- Dependency-aware planning.
- Visual roadmaps and task networks.
- Priority and workload calculations.
- Deadline feasibility analysis.
- Execution monitoring.
- Adaptive planning based on actual progress.
- Intelligent recommendations with user-controlled approval.

## Engineering Architecture

FINISHLINE follows a local-first, feature-oriented modular monolith architecture.

### Backend

- Go modular monolith.
- Feature-first domain organization.
- Domain, application, ports and infrastructure boundaries.
- SQLite with SQLCipher encryption.
- Atlas database migrations.
- Structured logging.
- FTS5 search.
- Explicit application dependency injection.
- Unit, integration and architecture tests.

### Frontend

The planned frontend uses one Flutter codebase for:

- Windows.
- Android.
- Web.

Windows and Android will communicate with the Go backend through Dart FFI.

Flutter Web will communicate through a versioned HTTP/JSON API.

### AI and Intelligence

The core intelligence engine is designed to work locally and deterministically without requiring an LLM or internet connection.

Python is reserved for optional machine learning training and evaluation.

AI-generated changes will be treated as proposals requiring controlled validation and user approval.

### Storage and Security

- Encrypted SQLite database using SQLCipher.
- Windows DPAPI integration.
- Android Keystore integration.
- Protected database and vault master-key management.
- Encrypted attachments.
- Portable encrypted backup and recovery.
- Optional encrypted device synchronization planned for the future.

## Implemented Capabilities

The backend currently includes:

### 1. Secure Storage Foundation

- SQLCipher encrypted database.
- Protected key management.
- Database integrity verification.
- Secure backup and recovery.
- Portable encrypted backup format.
- Windows and Android native integration.

### 2. Capture

- Capture item creation.
- Retrieval and listing.
- Processing lifecycle.
- Archiving.
- SQLite persistence.

### 3. Life Areas

- Life area creation and management.
- Description, color and ordering.
- Archiving and restoration.
- Revision-based concurrency control.

### 4. Goals

- Goal creation and retrieval.
- Life area association.
- Desired outcomes and success criteria.
- Target dates and priorities.
- Controlled goal lifecycle.
- Archiving and restoration.
- Revision-based concurrency control.

## Cross-Platform Engineering

A real Windows-to-Android portable backup and restoration workflow has been successfully tested.

The verification included:

- Archive decryption.
- Database restoration.
- Attachment restoration verification.
- Android Keystore installation.
- Go native library initialization.
- Restored profile activation.
- Database reopening after Android restart.

## Technology Stack

| Area | Technology |
|---|---|
| Backend | Go |
| Database | SQLite |
| Database encryption | SQLCipher |
| Migrations | Atlas |
| Native integration | C ABI, JNI, Dart FFI |
| Desktop and mobile UI | Flutter |
| Web communication | HTTP/JSON API |
| Optional AI/ML | Python |
| Testing | Go testing, integration and architecture tests |

## Repository Structure

```text
FINISHLINE/
├── backend/
│   ├── cmd/
│   ├── internal/
│   │   ├── app/
│   │   ├── bootstrap/
│   │   ├── features/
│   │   ├── platform/
│   │   └── shared/
│   ├── migrations/
│   ├── tests/
│   ├── vendor/
│   ├── go.mod
│   └── go.sum
├── docs/
├── tools/
├── .editorconfig
├── .gitignore
└── README.md
```

## Development Roadmap

FINISHLINE is under active development.

The current development stage is Phase 3: Core Domain Development.

Completed work includes:

- Backend foundation.
- Encrypted storage and security.
- Portable backup and restoration.
- Capture domain.
- Life Areas domain.
- Goals domain.
- Goals CLI integration.

Upcoming work includes:

- Goal metrics.
- Project and goal relationships.
- Milestones and deliverables.
- Tasks and subtasks.
- Task dependencies.
- Scheduling constraints.
- Recurrence.
- Deterministic planning and critical-path analysis.
- Workload and feasibility calculations.
- Flutter frontend.
- Optional AI capabilities.

## Engineering Principles

- Local-first operation.
- Security by design.
- Domain logic independent of database implementations.
- Explicit module boundaries.
- Deterministic business rules.
- User-controlled AI operations.
- Backward-compatible data handling.
- Automated testing before acceptance.
- No unnecessary infrastructure.
- No silent data loss.

## Project Status

FINISHLINE is an independent software engineering project under active development.

The backend foundation and initial core domains are implemented and tested. The full planning engine, Flutter interfaces and advanced execution intelligence capabilities remain under development.
