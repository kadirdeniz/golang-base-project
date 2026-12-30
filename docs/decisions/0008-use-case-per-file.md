# 0008. One file per use case

Status: accepted, 2026-12-27; changed 2026-12-30 ("spec file" became "test file").

## Decision

- A core service is one package, `internal/core/services/<service>/`:
  - `service.go` holds the `Service` struct with its ports and `NewService`;
  - every use case has its own file, `<use_case>.go`, holding its `<UseCase>Input` and the method;
  - every use case has its own test file, `<use_case>_test.go`, next to it.
- There is no `input.go`.
- When a service's dependencies grow (more than a handful of ports), it is split by domain into smaller services.

## Why

One file per use case keeps files small and makes adding a use case predictable for an agent: a new file and a new test file. This replaces fitness-app's "no file per use case" rule, which produced 400-line services with 1,000-line spec files.

## Where it lives

- `internal/core/services/todo/service.go`, `create.go`, `create_test.go`.
