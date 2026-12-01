
# Unit Tests

Place unit tests beside the implementation they exercise.

Use:

- Same-package tests for internal behavior.
- External-package tests for public contracts.
- Deterministic clocks.
- Generated identifiers.
- Temporary directories.
- Synthetic data.

Unit tests must not depend on:

- The user's real database.
- Network availability.
- Personal application data.
- Production credentials.
- External services.

All unit tests must be discoverable through:

    go test ./...
