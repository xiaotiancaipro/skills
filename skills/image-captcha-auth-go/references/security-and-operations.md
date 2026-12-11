# Image CAPTCHA Security and Operations

## Threat Model

An image CAPTCHA is an abuse-control mechanism, not a complete authentication factor. Evaluate it against these threats:

| Threat | Control |
| --- | --- |
| Automated scripted logins | Random answer, short TTL, rate limits |
| Answer dumping from page state | Keep the answer server-side |
| Replay of a captured request | Atomic one-time consumption |
| Enumeration of challenge IDs | Random 128-bit IDs |
| Brute-force guessing | Per-ID attempt limit or aggressive per-IP limits |
| Account enumeration through errors | Stable generic credential and recovery responses |
| Credential stuffing after CAPTCHA solving | Separate account/IP failure throttling |
| Distributed load | Shared, bounded storage and distributed rate limits |
| CAPTCHA farming | Risk scoring, device/network signals, or a managed CAPTCHA when warranted |

CAPTCHA does not replace password hashing, MFA, account lockout, bot detection, or audit logging. It raises the cost of automated abuse and must be combined with those controls where the risk requires it.

## Storage Choice

### In-process memory

Use only when all traffic for a challenge reaches one process, or when sticky sessions make that effectively true.

```text
map[id]record + mutex
```

Properties:

- simple and dependency-free;
- fast;
- lost on restart;
- not shared across replicas;
- not suitable for independent autoscaling;
- cleanup must be bounded to avoid unbounded growth.

### Redis or another shared atomic store

Use when the service has multiple replicas. The store must provide more than `GET` and `DEL`; it must provide an atomic verify-and-consume operation.

Recommended record:

```text
key: captcha:{id}
value: { answer, attempts, expiresAt }
TTL: same as the challenge TTL
```

For Redis, a Lua script should:

1. read the key;
2. reject missing or expired records;
3. compare the normalized answer;
4. increment attempts on wrong answers;
5. delete on success or when the attempt limit is reached;
6. return a small result code.

Use a key prefix and namespace it by environment. Do not store the CAPTCHA answer under a user-controlled key without an ID prefix.

## Rate Limiting

Apply limits at multiple layers:

1. **Generation endpoint** by IP and, when available, device or session fingerprint.
2. **Verification/login endpoint** by IP.
3. **Account failure throttle** by a stable normalized identifier plus IP or another trusted risk key.
4. **Per-challenge attempt limit** when the store supports it.

Example starting points:

| Layer | Example |
| --- | --- |
| `GET /auth/captcha` | 60 requests / minute / IP |
| `POST /auth/login` | 10 requests / 5 minutes / IP |
| Account failure | 5 failures / 15 minutes / key |
| Per challenge | 3–5 wrong guesses, then invalidate |

These are starting points, not universal policy. Tune them using normal traffic, abuse signals, proxy topology, and the cost of false positives.

Do not trust `X-Forwarded-For` unless the application is configured with trusted proxies. Otherwise an attacker can forge the rate-limit key. Return `Retry-After` for request-level throttling.

## Login Ordering

A defensible order for password login is:

1. validate request shape;
2. verify and consume the CAPTCHA;
3. check account/IP throttling;
4. normalize the identifier;
5. look up the user;
6. verify the password with a password hash;
7. clear failure counters and issue a session token.

Consequences:

- A CAPTCHA is spent even if the password is later wrong.
- The frontend must refresh after any failed login.
- Unknown accounts should execute a dummy password hash verification to reduce timing differences.
- CAPTCHA failures should not count as password failures unless the product explicitly chooses that behavior.

If the product requires CAPTCHA consumption only on full success, ensure the challenge cannot be reused across parallel credential attempts and explicitly test that behavior.

## Error Semantics

Use distinct internal branches but safe client responses:

- invalid CAPTCHA: actionable, non-secret;
- invalid credentials: generic, no account-existence hint;
- rate limited: include wait behavior;
- internal storage failure: generic retry message, alert the operator.

Never include the expected answer, raw store record, password hash, bearer token, or account lookup result in an error response.

## Caching and Transport

- Send `Cache-Control: no-store` on CAPTCHA responses.
- Send `Cache-Control: no-store` on login responses containing tokens.
- Use HTTPS in every non-local environment.
- Do not put the CAPTCHA ID or answer in URLs; use the request body or headers as appropriate.
- Do not embed the answer in HTML, JavaScript state, DOM attributes, or analytics events.
- Consider `Pragma: no-cache` for older proxies when required by the deployment.

## Logging and Monitoring

Safe to log:

- challenge generation count;
- verification success/failure counts;
- expiry counts;
- rate-limit decisions;
- latency and storage errors;
- a challenge ID for correlation, if access to logs is restricted.

Do not log:

- the answer;
- the full CAPTCHA record;
- raw login request bodies;
- passwords;
- complete tokens or session cookies.

Recommended alerts:

- storage error rate;
- verification failure rate spike;
- CAPTCHA generation rate spike;
- login throttling spike;
- response latency spike;
- memory or Redis key growth;
- unexpected process restart invalidating challenges.

## Multi-instance Deployment

For multiple replicas, choose one:

- shared atomic store such as Redis;
- session affinity that guarantees generation and verification hit the same store/process;
- a dedicated CAPTCHA service.

Do not rely on a random load balancer with an in-memory map. The user will see intermittent “invalid CAPTCHA” errors that are difficult to reproduce.

Also move request-rate and account-failure counters to a shared system if limits must be global. Otherwise each replica enforces its own quota.

## Cleanup and Bounds

Even with TTL, implement one or more of:

- lazy deletion on read;
- periodic cleanup;
- a maximum store size;
- Redis TTL plus a bounded key namespace;
- alerting on record count and memory use.

For an in-memory store, cleanup must not block request handling for an unbounded time. A once-per-minute sweep with short lock duration is adequate for small deployments.

## Accessibility and UX

- Provide a visible refresh control with an accessible name.
- Mark the image with useful alt text; do not use the image as the only source of instructions.
- Keep the form usable by keyboard and screen readers.
- Avoid tiny fonts, low contrast, or excessive distortion.
- Add an audio or alternative challenge when accessibility requirements demand it.
- Explain that the CAPTCHA is case-insensitive only if that is true.

## Test Matrix

### Unit tests

- PNG output has the correct signature and non-empty dimensions.
- The generated record expires at the configured TTL.
- Answers normalize consistently.
- Wrong answers do not consume a valid record.
- Correct answers consume exactly once.
- Expired records fail and are removed.
- Concurrent verification has one winner.
- Cleanup removes only expired records.

### Integration tests

- The HTTP response never contains the answer.
- The login endpoint passes the CAPTCHA ID and answer to the service.
- Invalid CAPTCHA, invalid credentials, and throttling map to distinct safe responses.
- Storage failure maps to an internal error, not an invalid answer.
- The frontend refreshes after each failure that may consume the challenge.
- The selected store works across all replicas.

### Operational checks

- Metrics and alerts are present.
- Secret values are absent from logs.
- TTL and rate-limit values are configurable.
- A restart or cache flush has an understood UX.
- The CAPTCHA endpoint is not cached by a proxy.
- Trusted proxy configuration prevents forged client IPs.

## Production Defaults

Use the reference defaults as a baseline, then record any deviation:

- 4-character answer;
- 32-character unambiguous alphabet;
- 5-minute TTL;
- 120 × 40 PNG;
- 6 noise lines;
- 128-bit random ID;
- atomic verification and consumption;
- generation and verification rate limits;
- refresh after failed login.

If the threat model requires a stronger challenge, change explicit parameters and test readability before increasing complexity. A longer CAPTCHA is not automatically a better anti-abuse control.
