
# Integration Tests

Integration tests exercise real adapters and boundaries rather than isolated domain logic.

## Conventions

- Use t.TempDir() for every database and filesystem fixture.
- Never point tests at the user's real FINISHLINE data directory.
- Use a fresh test encryption key.
- Clear test keys after closing the database.
- Gate tests requiring native toolchains or devices.
- Test the real SQLCipher driver and migration workflow.
- Test transactions, foreign keys and recovery.
- Use synthetic test data only.

No integration test may modify the user's production database.
