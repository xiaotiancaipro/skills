---
name: project-structure-go
description: Use this skill when designing, scaffolding, reviewing, or refactoring the directory and package structure of a Go application or service, especially a backend with HTTP handlers, business services, persistence, SQL migrations, and an optional embedded web UI. It selects a layout proportional to project size, defines package responsibilities and dependency direction, and produces a minimal enterprise-ready repository tree. Do not use it for microservice decomposition, domain modeling, or general Go style, security, and performance review.
---

# Go Project Structure

Use this skill to make a Go repository easy to navigate, test, and deploy without cargo-culting a large enterprise tree. The default is a pragmatic layered monolith: `cmd` composes the application, `internal` owns implementation, and delivery surfaces such as `web`, `api`, and deployment files stay visibly separate from runtime code.

## Default layout

```text
.
├── cmd/
│   └── main.go
├── internal/
│   ├── config/
│   ├── dto/
│   ├── handler/
│   ├── middleware/
│   ├── migrations/
│   ├── model/
│   ├── pkg/
│   ├── repository/
│   ├── service/
│   └── webui/
├── web/
├── .env.example
├── Makefile
├── go.mod
├── go.sum
└── README.md
```

Treat this as a selection menu, not a required inventory. Omit directories the application does not use. Keep a single `cmd/main.go` while there is one binary; promote it to `cmd/server/main.go` only when a second executable such as a worker, migration command, or admin tool earns its own entrypoint.

## Package contract

| Path | Owns | Dependency rule |
| --- | --- | --- |
| `cmd/` | Process startup, dependency construction, signal handling, and graceful shutdown. | May import any internal package needed for composition, but contains no business rules. |
| `internal/config/` | Environment loading, parsing, defaults, and validation. | Produces typed configuration; does not construct clients or services. |
| `internal/handler/` | HTTP routes, binding, validation, status codes, response mapping, and SPA fallback. | May use DTOs, models, services, middleware, and typed errors; does not contain SQL or domain transactions. |
| `internal/middleware/` | Request identity, authentication, authorization gates, idempotency, CORS, and recovery. | May use repositories for infrastructure such as session lookup; does not own business workflows. |
| `internal/service/` | Use cases, orchestration, domain authorization decisions, transactions, and background work. | May use DTOs, models, repositories, configuration, and shared primitives; never imports handlers, Gin, or embedded UI packages. |
| `internal/repository/` | Database and transaction primitives, reusable data access, cache, object storage, and external adapters. | May use models, DTOs for protocol contracts, and shared primitives; never imports handlers, services, or UI packages. |
| `internal/model/` | Domain entities, enums, invariants, and state transitions. | Standard library only unless a domain value genuinely needs another neutral package. |
| `internal/dto/` | HTTP request and response contracts. | Prefer no imports from outer layers; expose only deliberate domain values or enums. |
| `internal/migrations/` | Ordered, append-only SQL migrations and embed declarations. | SQL and migration metadata only. |
| `internal/pkg/` | Cohesive cross-cutting primitives such as typed errors, logging, and version metadata. | No business workflows, no import cycles, and no catch-all utility package. |
| `internal/webui/` | Embedded compiled frontend and SPA serving behavior. | Serves assets; does not contain business logic. |
| `web/` | Frontend source, tests, and build configuration. | Talks to the Go service over HTTP; Go packages do not import frontend source. |

Repository boundaries are pragmatic. Shared connection and transaction primitives, plus reusable adapters, belong in `internal/repository`. A transaction-heavy use case may receive `*repository.DB` and keep its SQL in `internal/service`; wrapping every query in a pass-through repository adds indirection without creating a boundary. The hard rules are no SQL in handlers and no HTTP or handler imports in services and repositories.

## Workflow

1. **Inventory before moving.** Inspect `go.mod`, every `cmd` entrypoint, `internal`, tests, migrations, `web`, the `Makefile`, and deployment files. Record the current binaries, transport surfaces, data stores, background jobs, and frontend build handoff.
2. **Select one profile.** Use the layered monolith for one service and one owning team. Use a domain modular monolith when several domains or teams share one deployment. Use multiple binaries when process lifecycles differ. Use multiple modules only when release or ownership boundaries genuinely differ. Read `references/layout-profiles.md`.
3. **Map dependency direction.** Keep transport at the edge, business orchestration in services, I/O behind repositories or named adapters, and shared primitives below both. Identify cycles and cross-domain repository imports before editing.
4. **Change one seam at a time.** Add the destination package, move one cohesive use case or type set, update imports and tests, and delete the old path only after it has no callers. Do not perform a repository-wide move in one step.
5. **Keep one composition root.** Wire configuration, infrastructure, migrations, repositories, services, routes, workers, and graceful shutdown from `cmd`. Constructors should make dependencies explicit; avoid package-level mutable globals.
6. **Keep build handoffs explicit.** If a web UI exists, keep source in `web`, compiled assets in the embedded Go directory, a placeholder in version control, and the frontend output path aligned with `go:embed`.
7. **Verify and explain.** Run the checks below, then report the chosen profile, resulting tree, dependency decisions, migration impact, and anything that could not be verified.

Format every changed Go file with `gofmt`.

```bash
go test ./...
go vet ./...
go build ./...
```

When the frontend changes, run its test and build commands. When the project exposes a `Makefile` target as the supported workflow, exercise that target instead of duplicating it by hand.

## Constraints

- Preserve an established structure unless a concrete navigation, ownership, or dependency problem justifies changing it.
- Do not create speculative `api`, `build`, `configs`, `deployments`, `docs`, `pkg`, `scripts`, or `test` directories.
- Keep application code under `internal` by default. Use a root `pkg` only for packages that external consumers are expected to import and that have a compatibility contract.
- Keep `cmd` thin. It may assemble dependencies but must not implement business rules.
- Do not put SQL in handlers, and do not put Gin or HTTP types in services, repositories, or models.
- Do not introduce cross-module repository or handler imports. Modules communicate through service interfaces, typed contracts, or events.
- Do not add `domain`, `application`, `infrastructure`, and `interfaces` layers unless the project has enough complexity to justify the extra navigation and mapping.
- Treat migrations as append-only. Never edit a migration that may already have run.
- Never commit secrets. Keep `.env.example` and deployment templates limited to variable names and safe defaults.
- Avoid generic `utils`, `common`, and `helpers` packages. Name a package by the cohesive capability it owns.
- When moving the embedded UI, update the frontend output directory, the placeholder file, the `go:embed` pattern, and build commands together.

## Resources

Read only the resource needed for the current task:

| Need | Read |
| --- | --- |
| Choose a layout for a layered monolith, modular monolith, multi-binary module, or multi-module repository; inspect the reference project mapping and optional root directories. | `references/layout-profiles.md` |
| Decide ambiguous package placement, review dependency direction, or plan an incremental refactor. | `references/package-boundaries.md` |
