# Image CAPTCHA Implementation Guide

## Contents

1. Architecture and trust boundary
2. State model
3. Generation
4. Image rendering
5. Verification and consumption
6. Runtime flow
7. HTTP contract
8. Backend integration
9. Frontend integration
10. Failure semantics
11. Reusable Go asset
12. Acceptance checklist

## 1. Architecture and trust boundary

The browser receives only:

- an unguessable challenge ID;
- a rendered image;
- the text typed by the user.

The server keeps:

- the expected answer;
- the expiry time;
- the storage record used to enforce one-time consumption.

The client is never authoritative. A request succeeds only when the server can find the ID, confirm that it has not expired, compare the normalized answer, and atomically consume the record.

```text
Browser                 Backend API                 CAPTCHA store
   |                         |                           |
   | GET /captcha            |                           |
   |------------------------>| generate id + answer      |
   |                         |-------------------------->| save(id, answer, expiry)
   |<------------------------| id + Base64 PNG           |
   |                         |                           |
   | POST /login             |                           |
   | id + typed answer       |                           |
   |------------------------>| atomic verify + consume   |
   |                         |-------------------------->|
   |                         |<--------------------------| valid / invalid
   |<------------------------| login result              |
```

## 2. State model

The minimum server record is:

```go
type Record struct {
    Answer    string
    ExpiresAt time.Time
}
```

For production stores, adding an attempt counter is useful:

```go
type Record struct {
    Answer    string
    ExpiresAt time.Time
    Attempts  int
}
```

The challenge moves through these states:

```text
created -> active -> consumed
                  \-> expired
```

`created` is an implementation detail; the externally visible states are active, consumed, and expired. A wrong answer normally leaves the record active. A correct answer with `consume=true` deletes it. Expired records must be rejected even if physical cleanup has not run yet.

## 3. Generation

### 3.1 Answer

Generate the answer one character at a time from a fixed alphabet using a cryptographically secure random source:

```go
n, err := rand.Int(rand.Reader, big.NewInt(int64(len(alphabet))))
```

Avoid `math/rand` for both the answer and the ID. The default alphabet is:

```text
23456789ABCDEFGHJKLMNPQRSTUVWXYZ
```

It excludes `0`, `O`, `1`, and `I` to reduce transcription ambiguity.

Store the answer in a normalized form, normally uppercase. Normalize user input with the same rule before comparison.

### 3.2 Challenge ID

Use a random value that an attacker cannot predict or enumerate. A UUID is acceptable. The reference implementation uses 16 random bytes encoded as 32 hexadecimal characters, which provides the same 128 bits of entropy without an external dependency.

The ID is a capability to locate the server record. It must not encode the answer or any recoverable secret.

### 3.3 TTL

Choose an expiry at generation time:

```go
expiresAt := now.Add(ttl)
```

Five minutes is a practical default. Shorter TTLs reduce the window for guessing; longer TTLs tolerate slower forms but increase storage and replay exposure.

### 3.4 Persistence

The active record must be written before the response is sent. Otherwise the client can receive an image whose ID is not yet resolvable.

The store must also enforce expiry. Do not rely solely on a cleanup job, because an expired record may still be read between cleanup runs.

## 4. Image rendering

The reference renderer uses only Go's standard `image`, `image/color`, and `image/png` packages.

Rendering steps:

1. Create an RGBA canvas, normally `120 × 40`.
2. Fill the background with a light neutral color.
3. Draw randomized noise lines.
4. Draw each character as a 5×7 bitmap pattern.
5. Apply a small random vertical offset and per-character color.
6. Encode the canvas as PNG.
7. Base64-encode the PNG bytes for JSON transport.

The character is rendered from a bitmap pattern rather than a system font, so the implementation has no font dependency. A pattern for `A` is:

```text
01110
10001
10001
11111
10001
10001
10001
```

Noise should make casual OCR harder without making the challenge unreadable. Keep the noise lines behind the characters and use lower-contrast colors.

Return the raw Base64 string, not a Data URL:

```json
{
  "id": "257a8f0e4a2a47ecb7f1d8c01d3f76aa",
  "image": "iVBORw0KGgo..."
}
```

The browser adds the MIME prefix:

```tsx
<img src={`data:image/png;base64,${image}`} alt="Verification image" />
```

## 5. Verification and consumption

Verification must be a single atomic operation from the caller's perspective:

```text
lookup ID
  -> reject if missing
  -> reject if expired
  -> compare normalized answer
  -> delete if consume=true
  -> return success
```

The lookup, comparison, and delete must occur under the same lock, transaction, or Redis script. A sequence of separate `Get` and `Delete` calls can let two concurrent requests both succeed.

### 5.1 Normalization

Apply the same normalization on both sides:

```go
code = strings.ToUpper(strings.TrimSpace(code))
```

Do not preserve mixed-case meaning unless the alphabet intentionally includes it.

### 5.2 Wrong answers

A wrong answer should not delete a valid record by default. This permits a user to correct a typo while keeping the original expiry. If the threat model requires stricter behavior, count attempts and invalidate after a small threshold.

### 5.3 Consumption timing

There are two valid designs:

- **Consume on CAPTCHA success:** safest against replay. A later password failure still requires a new image.
- **Consume only after the full form succeeds:** better UX for typo correction, but the challenge can be reused with multiple password guesses until another success path consumes it.

The reference login flow consumes on CAPTCHA success and verifies the answer before password checking. The frontend must therefore refresh after any failed login.

## 6. Runtime flow

```mermaid
sequenceDiagram
    participant U as User
    participant W as Web client
    participant H as HTTP handler
    participant S as Auth service
    participant C as CAPTCHA service
    participant R as Store

    U->>W: Open login page
    W->>H: GET /auth/captcha
    H->>C: Generate()
    C->>R: Save(id, answer, expiry)
    C-->>H: id + Base64 PNG
    H-->>W: {id, image}
    W-->>U: Render image

    U->>W: Submit identifier, password, CAPTCHA
    W->>H: POST /auth/login
    H->>S: Login(input)
    S->>C: Verify(id, answer, consume=true)
    C->>R: atomic lookup + compare + delete
    R-->>C: valid or invalid
    alt valid
        C-->>S: true
        S->>S: Verify account and password
        S-->>H: token + user
        H-->>W: success
    else invalid, expired, or consumed
        C-->>S: false
        S-->>H: invalid CAPTCHA
        H-->>W: error
        W->>H: GET /auth/captcha
    end
```

## 7. HTTP contract

### 7.1 Fetch

```http
GET /auth/captcha
Cache-Control: no-store
```

```json
{
  "id": "random-challenge-id",
  "image": "base64-png-without-data-url-prefix"
}
```

Keep this endpoint unauthenticated because it must be reachable before login, but rate-limit it by client identity.

### 7.2 Submit

```json
{
  "identifier": "user identifier",
  "password": "password",
  "captcha_id": "random-challenge-id",
  "captcha_code": "typed answer"
}
```

Adapt field names to the target project's existing API. Preserve a stable difference between:

- invalid CAPTCHA;
- invalid account or password;
- rate limited;
- storage/internal failure.

Do not return the expected answer in any error payload.

## 8. Backend integration

A framework-neutral service boundary is:

```go
type Service struct {
    store Store
    cfg   Config
}

func (s *Service) Generate(ctx context.Context) (Challenge, error)
func (s *Service) Verify(ctx context.Context, id, code string, consume bool) (bool, error)
```

The HTTP layer should only:

1. bind and validate the request;
2. call the service;
3. map `false` to a stable invalid-CAPTCHA status;
4. map storage errors to an internal error;
5. pass the authenticated request into the normal login service.

Keep the answer out of logs and request traces. Logging the ID is acceptable for correlation, but not the answer or the full record.

## 9. Frontend integration

The client needs two pieces of state:

```ts
const [captchaId, setCaptchaId] = useState("")
const [captchaCode, setCaptchaCode] = useState("")
```

On mount and on refresh:

1. call the CAPTCHA endpoint;
2. replace `captchaId`;
3. clear `captchaCode`;
4. update the image source.

On submit, include both fields. On failure, call refresh because the challenge may already have been consumed:

```ts
try {
  await authApi.login({
    identifier,
    password,
    captcha_id: captchaId,
    captcha_code: captchaCode,
  })
} catch (error) {
  await loadCaptcha()
  throw error
}
```

Do not disable the refresh action while the image request is in flight; avoid firing multiple overlapping refreshes from one click. Keep the image button keyboard-accessible and give it an accessible label.

## 10. Failure semantics

| Condition | Server behavior | Client behavior |
| --- | --- | --- |
| Missing ID or answer | Reject as invalid parameters | Keep form open; refresh if needed |
| Unknown ID | Reject as invalid CAPTCHA | Refresh image |
| Expired record | Reject and remove record | Refresh image |
| Wrong answer | Reject; normally leave record active | Let user retry or refresh |
| Correct answer, record consumed | Continue login | No reuse; refresh on later failure |
| Store unavailable | Internal error; do not call it a wrong answer | Show generic retry message |
| Rate limited | Return the project's throttling status | Explain wait time; do not imply bad credentials |

## 11. Reusable Go asset

`assets/go/captcha` contains:

- `Service` for generation and verification;
- `MemoryStore` for a single process;
- a `Store` interface for a shared adapter;
- PNG rendering and Base64 transport;
- tests for expiry, normalization, replay, and concurrent consumption.

Run its tests from the skill root:

```bash
go test ./...
```

Do not copy the in-memory store into a multi-replica service without an explicit operational limitation. Implement the same atomic contract with Redis instead.

## 12. Acceptance checklist

- [ ] The response contains an ID and image, but never the answer.
- [ ] Generating a challenge stores it before returning.
- [ ] TTL is checked on every verification.
- [ ] Wrong answers do not accidentally consume or expose a record.
- [ ] A correct answer consumes the record exactly once.
- [ ] Concurrent verification cannot produce two successes.
- [ ] Login failure triggers a visible refresh path.
- [ ] Generation and login paths are rate-limited.
- [ ] Storage failure is distinct from an invalid answer.
- [ ] Sensitive values are absent from logs and analytics.
- [ ] The chosen store works across every deployed instance.
- [ ] The image is readable at the target form's size and has an accessible label.
