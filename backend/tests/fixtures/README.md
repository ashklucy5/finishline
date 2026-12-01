
# Test Fixtures

Store small, deterministic and non-personal fixtures here.

Prefer constructing simple entities directly in Go tests.

Use files when the fixture itself is important, such as:

- Migration snapshots.
- Parser samples.
- Dependency graph datasets.
- Scheduling scenarios.

Never store:

- Real user databases.
- Encryption keys.
- Passwords.
- Credentials.
- Personal task content.
