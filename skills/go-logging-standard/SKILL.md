---
name: go-logging-standard
description: Define, apply, or review a portable plain-text logging standard for Go services, including fixed fields, levels, HTTP access logs, database logs, and format tests. Use when logging conventions must be shared across Go projects.
---

# Go Logging Standard

Use this skill when a Go service needs a consistent, project-neutral log format that can be copied to other services. The standard favors predictable text output and simple ingestion over framework defaults or JSON-first logging.

## Outcome

Produce or update a logging layer that:

- emits one predictable text record per event;
- gives every record a timestamp, level, module, caller location, and message;
- supports application logs plus optional HTTP and database adapters;
- keeps sensitive values out of logs;
- includes executable format tests.

If the target already has a formal incompatible logging standard, do not replace it silently. Preserve the existing contract unless the user explicitly asks to migrate it.

## Core format

```text
<time> - <level> - <module> - [<file>:<line>] <message>
```

Use this exact template:

```go
"%s - %-5s - %-4s - [%s] %s\n"
```

Rules that must not drift:

- Timestamp layout is `2006-01-02 15:04:05`, using process-local time and no zone suffix.
- Levels are uppercase: `INFO`, `WARN`, `ERROR`, `FATAL`.
- Modules are uppercase and padded to four characters. The core module is `SYS`; the provided adapters use `GIN` and `GORM`.
- Caller location uses the source basename and line number, such as `worker.go:42`.
- Field order and the ` - ` separators stay fixed.
- Normal records stay on one line. Trim trailing carriage returns and newlines from messages.
- Write to `stdout`. Leave rotation, retention, and collection to the runtime platform.
- Protect multi-goroutine writes so individual records do not interleave.

`FATAL` writes the record and exits with status 1. Use it only when the process cannot continue.

## Workflow

1. Inspect the target's existing logger, frameworks, output destination, and test conventions.
2. Decide whether to copy the provided implementation or implement equivalent behavior in the project's existing logging package.
3. Keep a framework-neutral core. Add adapters only for frameworks the target actually uses.
4. Route third-party framework logs through adapters instead of leaving multiple output formats in place.
5. Add or adapt format tests before or alongside the integration.
6. Run the relevant tests and inspect at least one real system, access, and database record if those adapters are enabled.

## Reusable assets

The `assets/logging/` package is a starting point, not a requirement to keep the directory name or package path unchanged.

- `logger.go`: core record writer and system log API
- `gin.go`: optional Gin debug, access, panic, and query-redaction adapter
- `gorm.go`: optional GORM slow-query and error adapter
- `logger_test.go`: system format, flattening, concurrency, and FATAL tests
- `gin_test.go`: access format, redaction, debug output, and recovery tests
- `gorm_test.go`: slow-query, warning, error, and parameter-filter tests
- `test_helpers_test.go`: shared test output capture

Copy only the files the target needs. Copy `test_helpers_test.go` with any test file that uses it. Keep the package name `logging` or rename it consistently. Do not add project-specific names, domains, or business entities to the reusable format itself.

## Compatibility

- The core logger requires Go 1.18 or newer.
- The Gin adapter requires Gin `v1.10.0` or newer because it uses `gin.DebugPrintFunc`. Gin `v1.10.0` requires Go 1.20 or newer.
- The GORM adapter requires a GORM release that provides `logger.Config.ParameterizedQueries` and `ParamsFilter`; it is verified against GORM `v1.25.12` and newer.
- Newer Gin releases can raise their Go requirement; choose a Gin version supported by the target toolchain.
- The bundled test module pins Go 1.20 and the minimum tested Gin and GORM releases so verification is repeatable.

## HTTP access records

When an HTTP framework is present, emit one access record after each request:

```text
[%3d] [%9s] [%15s] [%7s] <path>
```

The fields are HTTP status, latency, client IP, method, and path. Append Gin private errors after the path when present. Sanitize sensitive query parameters before writing the path; raw query values such as tokens, passwords, API keys, sessions, signatures, authorization values, and OAuth verifiers must never reach the log. Cover nested or bracketed keys such as `user[password]` and prefixed forms such as `password_confirmation`.

Do not log request or response bodies by default.

## Gin integration

Configure Gin before creating the router or registering routes. Use `gin.New()` rather than `gin.Default()` so Gin's default Logger and Recovery middleware do not create a second logging format.

```go
gin.SetMode(gin.ReleaseMode)
logging.ConfigureGin()

router := gin.New()
router.Use(logging.GinLogger(), logging.GinRecovery())
```

Keep the order shown: the access logger is outer and recovery is inner, so a recovered panic still produces an access record with status 500. Do not enable `gin.Logger()` or `gin.Recovery()` when these adapters are active.

## Database records

For GORM, record only slow queries and errors:

- slow threshold: `200ms`;
- parameterized SQL only;
- no bound parameters;
- flatten line breaks in the adapter;
- map slow SQL to `INFO`, warnings to `WARN`, and errors or unknown warn-level traces to `ERROR`.
- classify GORM output from its template and trace arguments, not from marker substrings in SQL or error text.

For another database layer, preserve the same module/level/caller/message contract and apply equivalent parameter filtering.

Wire the GORM adapter when opening the database:

```go
db, err := gorm.Open(dialector, &gorm.Config{Logger: logging.GORMLogger()})
```

Do not leave GORM's default logger enabled in parallel with this adapter.

## Message conventions

Prefer a stable event-oriented message:

```text
<event>: <detail>
<action> <entity> <id>: <error>
```

Use lowercase `snake_case` for stable `key=value` fields. Put errors at the end and render them with `%v`. Include a resource type and ID when available, not the full resource payload.

Do not record the same error at every layer. Record it where the code decides to stop, retry, or degrade.

## Safety and quality

- Never log passwords, encryption keys, JWTs, OAuth tokens, sessions, request bodies, uploaded or downloaded file contents, database bound parameters, or sensitive personal data.
- Treat client IPs, user identifiers, and query strings as sensitive or personal data when defining retention policies.
- Do not mix `log.Printf`, `fmt.Printf`, `slog`, and the standard logger in normal application paths.
- Avoid logging high-volume success events unless the project has an explicit audit requirement.
- Keep panic stacks even though they make the record multi-line; the first line must still follow the standard header.

## Validation

Run these checks from this skill directory:

```bash
go test ./...
go vet ./...
```

After copying the assets into a target project, run:

```bash
go test ./<logging-package>
```

Verify these invariants:

- system records match the exact field widths and caller format;
- access records preserve the status, latency, IP, method, and path order;
- all normal records stay on one line; only panic stacks may span lines;
- sensitive query values, including passphrases, JWTs, private keys, nested password fields, and OAuth verifiers, are redacted;
- fast database queries are silent;
- slow database queries are recorded without parameters;
- GORM warning and error branches map to `WARN` and `ERROR`, even when SQL or error text contains level markers;
- panic recovery emits exactly one standard record without a framework-owned duplicate;
- `Warnf`, `Errorf`, `Fatal`, and `Fatalf` match the expected levels and padding;
- `FATAL` exits with status 1.

## Detailed reference

Read [references/format-spec.md](./references/format-spec.md) when implementing the full standard, reviewing compatibility, defining level semantics, or adding a new framework adapter.

## Change control

If the format must change, update the implementation, tests, reference specification, and standard version together. Prefer extending the message convention or adding an adapter over changing field order or separators.
