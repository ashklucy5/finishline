# ADR-0001: Modular Monolith

Status: Accepted.

## Decision

FINISHLINE will use a modular Go monolith for its local application.

SQLite will be the local source of truth on each device.

## Reasons

- No network overhead for core operations.
- Offline functionality.
- Independent domain modules.
- Testable business logic.
- No unnecessary microservices.

## Future extensions

Optional AI providers, encrypted synchronization and
a relay service can be added independently.