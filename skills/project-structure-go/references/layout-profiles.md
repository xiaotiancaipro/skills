# Go Layout Profiles

Use this reference after inventorying the repository. Choose one primary profile, then add only the directories that have a current owner and a current deliverable.

## Selection matrix

| Situation | Primary profile | Why |
| --- | --- | --- |
| One service, one team, and the layer packages remain small enough to navigate | Pragmatic layered monolith | Lowest ceremony; the default for a new backend |
| One deployment, several business domains, or multiple owning teams | Domain modular monolith | Explicit ownership without deploying separate services |
| API, worker, migration command, or admin command share substantial domain code | Multi-binary single module | Separate process entrypoints without artificial repository splits |
| Services have independent release, ownership, or versioning boundaries | Multi-module repository | Explicit module contracts and independent build pipelines |

Line counts and team sizes are warnings, not universal thresholds. A large package can still be cohesive. A small package can still have the wrong boundary.

## Profile A: Pragmatic layered monolith

Use this profile for one backend and, when needed, one separately built web frontend. It is the closest match to the reference project.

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
│   │   ├── errs/
│   │   ├── logger/
│   │   └── version/
│   ├── repository/
│   ├── service/
│   └── webui/
├── web/
├── .env.example
├── Makefile
├── VERSION
├── go.mod
├── go.sum
└── README.md
```

### Reference project mapping

The reference project is a Go and PostgreSQL application with a React and Vite frontend. Its structure is intentionally pragmatic rather than strict clean architecture.

| Path | Actual responsibility |
| --- | --- |
| `cmd/main.go` | Loads environment and configuration, connects PostgreSQL, Redis, and MinIO, applies migrations and bootstrap data, constructs repositories and services, builds the router and worker, starts the HTTP server, and coordinates graceful shutdown. |
| `internal/config/` | Parses and validates environment variables and exposes typed connection and endpoint helpers. |
| `internal/handler/` | Contains Gin handlers, route registration, middleware wiring, request binding, response mapping, health endpoints, and embedded SPA fallback. |
| `internal/middleware/` | Provides request ID, authentication, permission gates, portal checks, idempotency, CORS, recovery, and request principal helpers. |
| `internal/service/` | Contains use cases, authorization orchestration, workflows, background workers, and integrations. Several services receive `*repository.DB` and execute complex SQL or transactions directly. |
| `internal/repository/` | Provides GORM and raw SQL wrappers, transactions, migration execution, Redis cache, MinIO storage, session and auth persistence, and model or MCP clients. It is not a mandatory wrapper for every query. |
| `internal/model/` | Holds domain entities, enums, sessions, principals, pagination, and business state transitions. |
| `internal/dto/` | Defines request and response contracts for the HTTP surface. |
| `internal/migrations/` | Embeds ordered SQL files and exposes one immutable migration registry. |
| `internal/pkg/` | Holds typed application errors, logging adapters, and version metadata. |
| `internal/webui/` | Embeds the compiled frontend from `dist` and serves the SPA. |
| `web/` | Holds the React frontend, Vitest tests, lint checks, and Vite configuration. `vite.config.ts` writes the production build into `internal/webui/dist`. |

The reference project uses `.env.example`, the `Makefile`, and `VERSION` as part of the build and runtime contract. A root `README.md` is recommended even when those files exist so that build, migration, and startup expectations are discoverable without reading source.

### Strengths

- A developer can find HTTP behavior, use cases, persistence, and shared primitives by role.
- The structure allows direct SQL for complex reporting and transaction-heavy workflows without a ceremonial repository for every statement.
- The frontend and backend remain independently testable while the final artifact is one Go binary.
- The composition root makes infrastructure choices explicit at startup.

### Risks

- `internal/service` can become a god package containing unrelated domains. The reference project already concentrates many domains and dozens of files in this package.
- `internal/handler` and its router can become a second god package as endpoints grow.
- Layer-only navigation makes ownership fuzzy when several teams change different domains in the same files.
- Shared utilities accumulate in `internal/pkg` or `service/helpers.go` when boundaries are not named.

### Evolve when

- Two teams need independent ownership of different domains.
- A change to one domain repeatedly forces edits across unrelated files in the same layer.
- A service package contains several clusters that communicate more with themselves than with the rest of the package.
- Different process lifecycles appear, such as API, worker, scheduled job, or migration command.
- The cost of finding and testing one domain grows faster than the codebase.

### First extraction

Extract one high-churn domain instead of adding another global layer. Keep the first module as one package until independent dependencies or adapters justify subpackages.

```text
internal/modules/knowledge/
├── dto.go
├── handler.go
├── model.go
├── repository.go
└── service.go
```

Move only the knowledge-related code and leave shared logging, errors, database, and web embedding in their current platform packages. Repeat only after the first seam is stable.

## Profile B: Domain modular monolith

Use this profile when one deployment still makes sense but domain ownership no longer does.

```text
.
├── cmd/
│   └── api/
│       └── main.go
├── internal/
│   ├── platform/
│   │   ├── config/
│   │   ├── database/
│   │   ├── httpserver/
│   │   ├── logging/
│   │   └── webui/
│   ├── modules/
│   │   ├── auth/
│   │   ├── enterprise/
│   │   ├── knowledge/
│   │   ├── researcher/
│   │   └── workflow/
│   └── migrations/
├── web/
├── go.mod
├── go.sum
└── Makefile
```

Each module owns its transport adapter, use cases, persistence adapter, domain types, and DTOs. Start with one package per module:

```text
internal/modules/researcher/
├── dto.go
├── handler.go
├── model.go
├── repository.go
└── service.go
```

Split a module into `handler`, `service`, and `repository` subpackages only when it has multiple adapters, independent test seams, or dependency pressure. Do not split solely to make the tree look architectural.

Rules:

- A module may import `internal/platform` and its own packages.
- A module may call another module's public service contract or consume an event. It must not import another module's handler or repository.
- Shared code belongs in `platform` only when it is genuinely technical and domain-neutral.
- `internal/platform` must not import domain modules; only `cmd` wires domain modules to platform.
- Keep one canonical migration order. Module-owned SQL can be registered into a global ordered registry if the module boundary is useful.
- Keep cross-module transactions explicit. A shared database is not permission to reach into another module's tables indiscriminately.
- Keep route registration centralized or provide a registration contract; do not create hidden global route mutation.

## Profile C: Multiple binaries

Use multiple binaries when processes have different lifecycles, scaling rules, permissions, or failure modes.

```text
.
├── cmd/
│   ├── api/
│   │   └── main.go
│   ├── migrate/
│   │   └── main.go
│   └── worker/
│       └── main.go
├── internal/
│   ├── app/
│   │   ├── api.go
│   │   ├── migrate.go
│   │   └── worker.go
│   ├── config/
│   ├── handler/
│   ├── migrations/
│   ├── repository/
│   └── service/
├── go.mod
└── Makefile
```

Use `internal/app` only when the commands share substantial construction logic. Each `Run...` function should accept a context and typed configuration and return an error. If commands are simple, keep each `cmd` entrypoint thin and share only the constructors that genuinely repeat.

Rules:

- Only `cmd` packages contain `main`.
- A command never imports another command.
- Each binary has its own flags, required configuration, tests, and build target.
- Shared domain and infrastructure code remains in `internal`; do not create a separate module for each command.
- Do not put process-specific global state in a shared package.

## Profile D: Multi-module repository

Use multiple Go modules only when services need independent release cadence, versioning, dependency control, or repository ownership.

```text
.
├── go.work
├── services/
│   ├── order/
│   │   ├── go.mod
│   │   ├── cmd/
│   │   │   └── api/
│   │   │       └── main.go
│   │   ├── internal/
│   │   └── api/
│   └── user/
│       ├── go.mod
│       ├── cmd/
│       │   └── api/
│       │       └── main.go
│       ├── internal/
│       └── api/
├── pkg/
└── deploy/
```

Rules:

- A service module must be independently buildable and testable.
- Do not import another service's `internal` packages.
- Shared code must live in a deliberately versioned module or a root `pkg` with a compatibility contract.
- `go.work` is for local development and cross-repository work; CI should still prove each module builds on its own.
- Do not add production `replace` directives that hide unreleased cross-module dependencies.
- Split modules only after the operational boundary exists. A folder boundary is cheaper than a module boundary.

## Optional root directories

Add these only when they hold real content and have a named owner.

| Directory | Use it for | Do not use it for |
| --- | --- | --- |
| `api/` | OpenAPI, protobuf, JSON Schema, and other published contracts. | HTTP handler implementations. |
| `build/` | Dockerfiles, packaging scripts, and release artifacts definitions. | Compiled binaries or copied output. |
| `configs/` | Non-secret configuration templates and deployment defaults. | Runtime secrets or code-only configuration. |
| `deployments/` or `deploy/` | Helm charts, Kubernetes manifests, Compose files, and systemd units. | Application source. |
| `docs/` | Architecture decisions, runbooks, and maintained operator documentation. | Generated dumps with no owner. |
| `pkg/` | Packages intended for external import and supported as a public API. | Application internals that only this repository consumes. |
| `scripts/` | Repeatable local, CI, release, or migration automation. | Ad hoc commands that belong in the Makefile or a Go command. |
| `test/` | Black-box, end-to-end, contract, and shared fixture suites. | Unit tests that belong beside the package under test. |
| `tools/` | Tool dependency declarations and code generation drivers. | Runtime application logic. |

Choose singular or plural naming once and use it consistently. `deploy/` and `deployments/` are both valid; using both is not.
