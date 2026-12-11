# Package Boundaries and Placement

Use this reference when a file could plausibly belong in several packages or when an existing repository needs an incremental restructuring.

## Dependency direction

```text
cmd
├── config
├── infrastructure adapters
├── repositories
├── services
├── handlers and router
└── workers

handler  -> service -> repository -> infrastructure
handler  -> dto/model
service  -> dto/model/repository
repository -> model/dto
model    -> standard library
```

Not every arrow must use an interface. A dependency is acceptable when the direction is clear, the lifetime is explicit, and tests can replace the boundary without hidden global state.

Three deliberate exceptions are common in the layered profile:

- `cmd` may construct anything because it is the composition root.
- The router may construct a repository for middleware such as session authentication.
- A transaction-heavy service may receive the database handle directly and keep its SQL in the service package. This avoids pass-through repositories that only forward arguments.

Those exceptions do not permit SQL in handlers, HTTP types in services, or handler imports in repositories.

## Placement decisions

| Change | Primary location | Notes |
| --- | --- | --- |
| Add an HTTP endpoint | `internal/handler/` | Register it through the existing router contract; keep route authorization and body limits visible. |
| Add request or response fields | `internal/dto/` | Do not expose persistence rows or internal infrastructure objects. |
| Add business rules or a use-case workflow | `internal/service/` | Put pure invariants in `internal/model/` when they do not need I/O. |
| Add a query, transaction, cache operation, or external call | `internal/repository/` or service-owned adapter | Use a repository when the capability is shared or replaceable; keep direct SQL when a wrapper adds no boundary. |
| Add an environment variable | `internal/config/` and `.env.example` | Validate required values at startup; never commit the populated `.env`. |
| Add a migration | `internal/migrations/` | Append a new ordered migration; never rewrite an applied one. |
| Add authentication, CORS, recovery, or request identity | `internal/middleware/` | Keep business authorization rules in services or model policy. |
| Add a shared typed error or logging adapter | `internal/pkg/` | Keep the package cohesive; do not create a general utility drawer. |
| Add compiled frontend serving | `internal/webui/` | Keep business behavior in the Go service and frontend source in `web`. |
| Add frontend pages, API clients, or component tests | `web/` | Keep the contract aligned with `internal/dto/` and the HTTP routes. |
| Add an OpenAPI or protobuf contract | `api/` | Do not place transport implementation there. |
| Add deployment manifests | `deployments/` or `deploy/` | Keep secrets outside the repository. |
| Add an architecture note or runbook | `docs/` | Use it for maintained decisions, not unowned generated output. |
| Add repeatable automation | `Makefile` or `scripts/` | Make the supported path discoverable from the README or Makefile. |

## Boundary rules

- A handler translates HTTP into a service call and translates the result back. It does not own domain decisions.
- A service owns orchestration, domain authorization decisions, transactions, retries, and background workflow. It does not import Gin, `http.Request`, router types, or embedded UI packages.
- A repository owns I/O mechanics and reusable persistence behavior. It does not decide whether a user is allowed to perform an action.
- A model owns entities, invariants, enums, and pure state transitions. It does not import database, cache, HTTP, or logging packages.
- A DTO is a deliberate external contract. It may mirror a model, but it should not become a second unreviewed domain layer.
- A package name should describe a cohesive capability. Avoid top-level `utils`, `common`, `helpers`, and `base` packages.
- Export an identifier only when another package or test consumes it. Prefer package-private helpers when possible.
- Import cycles indicate a missing contract or a misplaced responsibility. Do not break them with global variables or duplicated types.
- A module may not import another module's repository or handler. Cross-module access goes through a service contract or event.
- A migration registry may be global even when domain code is modular. The order must remain deterministic and append-only.

## Review checklist

Use this checklist for a structure review or before declaring a refactor complete.

- The chosen profile matches the current deployables and ownership model.
- Every directory contains real code, tests, assets, or an explicit build handoff.
- `cmd` contains composition and process lifecycle only.
- Handlers contain no SQL or transaction orchestration.
- Services and repositories contain no Gin or handler imports.
- Models contain no infrastructure imports.
- Cross-module imports use service contracts or events, not another module's repository or handler.
- The frontend output directory matches the Go embed path and the placeholder file remains tracked.
- Migrations are new, ordered, and immutable.
- `.env.example` documents required keys without secrets.
- The README, Makefile, and build commands still describe the supported workflow.
- `gofmt`, `go test ./...`, `go vet ./...`, and `go build ./...` pass, or every blocked check is reported.
- Frontend tests and builds pass when `web/` changed.
- The diff contains no empty scaffolding, stale imports, or dead compatibility packages.

## Incremental migration playbook

1. State the concrete problem: navigation, ownership, dependency cycle, build lifecycle, or test coupling.
2. Select the smallest target profile that solves that problem.
3. Pick one cohesive vertical slice, not an entire layer.
4. Add the destination package and its public contract.
5. Move one type set, use case, adapter, or handler group.
6. Update imports, tests, route registration, and build references.
7. Run `gofmt`, `go test ./...`, `go vet ./...`, and `go build ./...`.
8. Delete the old path only when no caller remains.
9. Repeat only after the first slice is stable and the improvement is measurable.
10. Document accepted tradeoffs and any remaining mixed-profile areas.

Avoid a repository-wide move that combines relocation, behavior changes, dependency inversion, and new abstractions in one patch. When behavior must change, separate the structural move from the behavioral change so review and rollback remain possible.

## Review output

When reporting a structure decision, include:

- the selected profile and the reason it fits;
- the resulting or proposed tree;
- the dependency direction and any intentional exceptions;
- the files or domains moved, and the migration impact;
- the checks run and any checks that could not run;
- the next threshold that would justify another structural change.
