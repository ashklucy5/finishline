# ADR-0002: Native Go Bridge

Status: Accepted for proof of concept.

## Decision

Use Go c-shared libraries and a C ABI.

- Windows: amd64 DLL.
- Android: arm64 shared library.
- Flutter: dedicated Dart FFI package.

## Safety

- Never expose Go-managed pointers to Dart.
- Return C-owned memory.
- Provide matching memory-free functions.
- Recover panics at the FFI boundary.
- Version the protocol.
- Keep long operations asynchronous.
- Never block Flutter's UI isolate.

## Temporary test exports

- FLVersion
- FLAdd