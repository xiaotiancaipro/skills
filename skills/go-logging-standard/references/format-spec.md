# Plain-Text Logging Standard

> Standard version: `1.0`
>
> Scope: application, HTTP access, database, and panic records for Go services

This specification defines a portable plain-text logging format. It is intentionally simple: the output can be read by humans, parsed with a regular expression, or forwarded unchanged to a log collector.

## Contents

- [1. Design overview](#1-design-overview)
- [2. Record format](#2-record-format)
- [3. Levels](#3-levels)
- [4. Modules](#4-modules)
- [5. System records](#5-system-records)
- [6. HTTP access records](#6-http-access-records)
- [7. Database records](#7-database-records)
- [8. Panic records](#8-panic-records)
- [9. Security and privacy](#9-security-and-privacy)
- [10. Operational constraints](#10-operational-constraints)
- [11. Known limitations](#11-known-limitations)
- [12. Validation](#12-validation)
- [13. Change control](#13-change-control)

## 1. Design overview

| Item | Convention |
| --- | --- |
| Output | `stdout` |
| Encoding | Plain text |
| Record shape | One line per event, except panic stacks |
| Timestamp | `YYYY-MM-DD HH:mm:ss`, process-local time, no zone suffix |
| Levels | `INFO`, `WARN`, `ERROR`, `FATAL` |
| Modules | `SYS`, `GIN`, `GORM`; additional adapters use a stable four-character uppercase name |
| Caller | Source basename and line number |
| Concurrent writes | Mutex-protected within the process |
| File rotation | Runtime or platform responsibility |
| Structured fields | `key=value` inside the message; not JSON |
| Request correlation | Not part of version 1.0 |

The standard does not require a particular package path. A common placement is an internal logging package dedicated to the service.

### 1.1 Compatibility baselines

| Component | Baseline |
| --- | --- |
| Core logger | Go 1.18 or newer |
| Gin adapter | Gin `v1.10.0` or newer; Go 1.20 or newer with Gin `v1.10.0` |
| GORM adapter | A release that provides `logger.Config.ParameterizedQueries` and `ParamsFilter`; verified with GORM `v1.25.12` and newer |
| Bundled test module | Go 1.20, Gin `v1.10.0`, GORM `v1.25.12` |

Newer Gin releases can raise their Go requirement. Select a version supported by the target project's toolchain.

## 2. Record format

### 2.1 Logical shape

```text
<time> - <level> - <module> - [<file>:<line>] <message>
```

### 2.2 Exact template

```go
"%s - %-5s - %-4s - [%s] %s\n"
```

Arguments, in order:

1. timestamp;
2. level;
3. module;
4. caller location;
5. message.

### 2.3 Fields

| Field | Example | Rule |
| --- | --- | --- |
| `time` | `2026-01-15 09:30:12` | Fixed 19-character local timestamp |
| `level` | `INFO` | Uppercase; right-padded to five characters |
| `module` | `SYS` | Uppercase; right-padded to four characters |
| `file:line` | `worker.go:42` | Source basename and 1-based line number |
| `message` | `service listening on http://127.0.0.1:3000` | Free text; normally one line |

Separate fields with the literal ` - `.

### 2.4 Alignment

```text
2026-01-15 09:30:12 - INFO  - SYS  - [worker.go:42] service listening on http://127.0.0.1:3000
2026-01-15 09:30:13 - WARN  - SYS  - [worker.go:57] cache unavailable; retry_at=2026-01-15T09:31:13+08:00: connection refused
2026-01-15 09:30:14 - ERROR - GIN  - [gin.go:44] panic recovered: boom
2026-01-15 09:30:15 - FATAL - SYS  - [main.go:18] database: connection refused
```

- `INFO` and `WARN` receive one padding space: `INFO  -`, `WARN  -`.
- `ERROR` and `FATAL` fill the level column: `ERROR -`, `FATAL -`.
- `SYS` and `GIN` receive one padding space: `SYS  -`, `GIN  -`.
- `GORM` fills the module column: `GORM -`.
- Values longer than their columns are not truncated; they break alignment and should not be used.

## 3. Levels

| Level | Use for | Examples |
| --- | --- | --- |
| `INFO` | Normal lifecycle, access, successful background work, slow SQL | Server start, one HTTP request |
| `WARN` | Recoverable failures, retries, degraded dependencies | Client disconnect, scheduled retry |
| `ERROR` | Failed operations requiring attention | Panic, failed sync, database error |
| `FATAL` | The process cannot continue | Invalid startup configuration |

Rules:

- Use only the four defined uppercase values.
- Version 1.0 has no level filtering. Every emitted record is written.
- Write once at the decision point. Do not log and also return the same error through every layer.
- `FATAL` writes the record and exits with code `1`; defer functions do not run.

## 4. Modules

| Module | Responsibility |
| --- | --- |
| `SYS` | Application code, lifecycle, background jobs, and general system events |
| `GIN` | Gin debug output, access records, and panic recovery |
| `GORM` | Slow queries and database errors |

The application API fixes the module to `SYS`; callers do not pass arbitrary module strings. Introduce a separate helper or logger type when a new adapter needs a new module.

For a non-Gin or non-GORM adapter, use a stable four-character uppercase module name and document it with the standard. Do not put the module name only inside the message.

## 5. System records

Use the core API for application events:

```go
logging.Infof("service listening on http://%s", addr)
logging.Warnf("cache unavailable: %v", err)
logging.Errorf("sync job %d: %v", jobID, err)
logging.Fatalf("database: %v", err)
```

The caller field points to the line that called the helper, not to the helper implementation.

### Message shape

Prefer:

```text
<event>: <detail>
<action> <entity> <id>: <error>
```

Examples:

```text
service listening on http://127.0.0.1:3000
storage: local directory=data
sync job 12: authentication failed
queue 32 item 84 attempt 2 failed; retry_at=2026-01-15T09:31:13+08:00: connection reset
```

Requirements:

- Use a short, stable English event name.
- Use lowercase `snake_case` for stable `key=value` fields.
- Put the error last and render it with `%v`.
- Include a resource type and identifier instead of dumping the full object.
- Trim trailing line breaks from the message.
- Do not add internal line breaks to normal system messages.

## 6. HTTP access records

If the service has an HTTP adapter, write one `INFO` record after each request. The module identifies the adapter; the provided package uses `GIN`.

Message template:

```text
[%3d] [%9s] [%15s] [%7s] <path>
```

| Field | Width and alignment | Source |
| --- | --- | --- |
| Status | 3, right | HTTP response status |
| Latency | 9, right | Request duration |
| Client IP | 15, right | Framework client-IP value |
| Method | 7, right | HTTP method |
| Path | Variable | URL path plus sanitized query |
| Adapter errors | Optional | Appended after ` - ` |

Example:

```text
2026-01-15 09:30:16 - INFO  - GIN  - [gin.go:47] [200] [ 12.345ms] [      127.0.0.1] [    GET] /api/items
2026-01-15 09:30:17 - INFO  - GIN  - [gin.go:47] [ 404] [  1.203ms] [      127.0.0.1] [   POST] /api/missing - record not found
```

### Latency precision

| Duration | Precision |
| --- | --- |
| `> 1m` | Truncate to 10 seconds |
| `> 1s` | Truncate to 10 milliseconds |
| `> 1ms` | Truncate to 10 microseconds |
| `<= 1ms` | Keep `time.Duration.String()` precision |

### Query sanitization

The path may include a query string, but sensitive values must be replaced before logging. Treat at least the following as sensitive:

- password or passphrase fields;
- password confirmation and nested or bracketed password fields;
- access, refresh, ID, or generic token fields;
- API keys, access-key identifiers, and client secrets;
- session identifiers and cookies;
- authorization values;
- signatures;
- OAuth and PKCE verifier values.

Preserve non-sensitive query pairs when practical, and do not record request or response bodies by default.

The adapter must also flatten newlines and tabs in non-panic messages before writing. Configure Gin before creating the router, use `gin.New()` rather than `gin.Default()`, and do not add `gin.Logger()` or `gin.Recovery()` alongside the adapters. Install `GinLogger()` before `GinRecovery()` so a recovered panic still produces an access record with status 500.

## 7. Database records

The reference GORM adapter records only slow queries and errors:

```go
gormlogger.Config{
    SlowThreshold:        200 * time.Millisecond,
    LogLevel:             gormlogger.Warn,
    ParameterizedQueries: true,
}
```

Rules:

- The slow threshold is `200ms` unless the project explicitly adopts a different standard version.
- Fast successful queries are silent.
- Bound SQL parameters are never logged; keep placeholders such as `?`.
- Flatten line breaks in adapter output.
- Prefer a source location extracted from the framework trace; fall back to the adapter caller.

Level mapping:

| Condition | Level |
| --- | --- |
| GORM info template | `INFO` |
| GORM warning template | `WARN` |
| GORM error template | `ERROR` |
| GORM trace whose second argument is the slow-query marker string | `INFO` |
| GORM trace whose second argument is an error | `ERROR` |
| Unknown trace format | `ERROR` |

Classify the GORM template and trace arguments before rendering the message. Do not search the final SQL or error text for markers: either can legitimately contain strings such as `SLOW SQL >=`, `[info]`, `[warn]`, or `[error]`.

Example:

```text
2026-01-15 09:30:18 - INFO  - GORM - [store.go:42] SLOW SQL >= 200ms [312.100ms] [rows:42] SELECT * FROM items WHERE owner_id = ? AND deleted_at IS NULL
2026-01-15 09:30:19 - ERROR - GORM - [store.go:51] [error] failed to query items: connection reset by peer
```

For a different database layer, preserve the same modifier/level/caller contract and apply equivalent filtering.

When using GORM, pass `GORMLogger()` through `gorm.Config.Logger` and leave GORM's default logger disabled.

## 8. Panic records

Recover panics at the HTTP boundary, write an `ERROR` record, and return HTTP 500:

```text
2026-01-15 09:30:20 - ERROR - GIN  - [gin.go:44] panic recovered: boom
goroutine 34 [running]:
main.handler(...)
    /path/to/handler.go:20 +0x...
```

The recovered value is flattened to one line before the stack is appended. The first line follows the standard header. Stack lines are an intentional exception to the one-line rule and do not repeat the log prefix.

Suppress the framework's built-in recovery writer. A single panic must produce exactly one log record; routing both the framework recovery output and the custom handler into the logger creates duplicates and often leaks framework formatting or ANSI control codes.

## 9. Security and privacy

Never log:

- passwords, encryption keys, JWTs, OAuth tokens, or sessions;
- request or response bodies containing user data;
- uploaded or downloaded file contents;
- database bound parameters;
- full payment-card numbers, government identifiers, or equivalent sensitive data.

Be cautious with:

- contact addresses, usernames, client IPs, and other personal identifiers;
- query strings, which can contain credentials;
- SQL text, which may reveal schema or business semantics.

Use identifiers and counts instead of full payloads. Define retention and access controls outside the logger.

## 10. Operational constraints

- Write to `stdout`; do not implement local file rotation in the logger.
- Let the platform capture, rotate, archive, and retain logs.
- Use `FATAL` only for unrecoverable startup or runtime failures.
- Avoid duplicate error records across call layers.
- Keep high-volume paths quiet; preserve access logs, slow database logs, and exceptional events by default.

## 11. Known limitations

| Limitation | Consequence |
| --- | --- |
| No time-zone suffix | Cross-zone deployments cannot derive absolute time from the line alone |
| Second-level timestamp | Ordering within a second relies on process write order |
| Plain text, not JSON | Collector needs a regex or parser |
| No request or trace ID | Cross-service correlation is indirect |
| No level filter | `INFO` cannot be disabled dynamically |
| Panic stack is multi-line | Line-oriented collectors split one event into many |

Resolve these through a versioned format change rather than silently altering separators or field order.

## 12. Validation

Format tests should verify:

- timestamp, level, module, caller, and message positions;
- padding and ` - ` separators;
- access field widths and order;
- query redaction, including passphrases, JWTs, private keys, sessions, signatures, nested password fields, and OAuth verifiers;
- one-line flattening of framework debug output and private errors;
- slow-query-only database logging;
- GORM warning and error level mapping when SQL or error text contains level markers;
- parameter filtering;
- panic recovery with no framework-owned duplicate record;
- `Warnf`, `Errorf`, `Fatal`, and `Fatalf` formatting;
- fatal exit status 1.

Suggested assertions:

```go
pattern := regexp.MustCompile(
    `^\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2} - INFO  - SYS  - \[logger_test\.go:\d+\] hello 42\n$`,
)
```

```go
pattern := regexp.MustCompile(
    `^\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2} - INFO  - GIN  - \[gin\.go:\d+\] \[200\] \[ *[^]]+\] \[ +127\.0\.0\.1\] \[    GET\] /api/status\n$`,
)
```

Adjust the expected caller filename when the test lives in another file.

## 13. Change control

When changing the format:

1. Update the implementation.
2. Update format tests.
3. Update this reference and the version.
4. State whether the change is compatible.
5. Verify the migrated service with the same assertions.

Keep this field order unless a versioned migration explicitly replaces it:

```text
time -> level -> module -> caller -> message
```
