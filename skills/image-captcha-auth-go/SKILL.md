---
name: image-captcha-auth-go
description: Implement or review server-verified image CAPTCHA flows for login and other sensitive forms, especially Go/Gin backends with web clients. Covers generation, one-time verification, storage, rate limiting, frontend integration, and operational tradeoffs. Do not use for SMS/email OTP or third-party risk-based CAPTCHA services.
---

# Image CAPTCHA Auth

Use this skill when a password form needs a generated image challenge that the server creates, stores, and verifies. The default pattern is a Go backend returning a CAPTCHA ID plus a Base64 PNG, and a web client submitting both values with the login request.

## Outcome

Implement or review a complete flow that:

- generates an unguessable challenge with a server-side answer;
- renders a readable PNG without trusting client-side state;
- expires the challenge after a short TTL;
- verifies and consumes it atomically;
- returns a stable API contract for the client;
- refreshes the image when a submission can no longer reuse it;
- layers rate limits around generation, verification, and credential failures.

## Non-negotiables

- Never send the answer to the client, place it in HTML state, or verify the challenge only in the browser.
- Use `crypto/rand` or an equivalent cryptographically secure source for both the answer and the challenge ID.
- Keep the answer and expiry server-side. The ID is a lookup key, not proof of correctness.
- Make verification and consumption one atomic operation. Concurrent requests must not both succeed with one challenge.
- Define when consumption happens. If the CAPTCHA is consumed before password verification, the client must fetch a new image after any failed login attempt.
- Do not log CAPTCHA answers, raw challenge records, credentials, or complete request bodies.
- Do not use an in-process store when traffic can reach multiple application instances unless the deployment guarantees session affinity and the limitation is explicitly accepted.

## Decide Before Coding

Inspect the target and settle these choices first:

1. **Storage:** in-memory for a single instance, Redis or another shared atomic store for multiple instances.
2. **Consumption point:** on successful CAPTCHA verification, or only after the complete form succeeds. Prefer consuming as soon as verification succeeds to prevent reuse; document the resulting UX.
3. **Challenge scope:** login only, credential recovery, registration, or other forms. Do not share one challenge across unrelated actions.
4. **Difficulty:** character length, alphabet, TTL, image size, and rate limits. Start from the reference defaults and change them deliberately.
5. **API convention:** preserve the target's response envelope and error-code style instead of copying another project's transport layer verbatim.

## Workflow

1. **Inspect the login path.** Find the backend route, controller, account service, response envelope, frontend API client, login form, and existing rate limits.
2. **Choose the store.** Use `assets/go/captcha` directly only for a single-process deployment. For multiple replicas, implement the same `Store` contract with Redis and an atomic verify-and-delete script.
3. **Implement generation.** Create a cryptographically random answer and ID, render a PNG, Base64-encode it, and persist `{answer, expiry}` under the ID.
4. **Implement verification.** Normalize input consistently, reject missing or expired records, compare the answer, and consume at most once.
5. **Integrate authentication.** Verify the CAPTCHA before expensive password work if that is the target's abuse model. Keep account lockout and IP rate limits separate from CAPTCHA correctness.
6. **Integrate the client.** Fetch a fresh image on mount, attach `captcha_id` and `captcha_code` to the form request, and refresh after every submission that may have consumed the challenge.
7. **Cover failure semantics.** Distinguish invalid CAPTCHA, invalid credentials, throttling, and storage failure without exposing account existence or the answer.
8. **Verify behavior.** Test expiry, case normalization, wrong answers, one-time consumption, concurrent redemption, restart or shared-store behavior, and all rate-limit paths.

## Reference Defaults

The bundled Go reference uses these values because they are simple and operationally easy to reason about:

| Setting | Default |
| --- | --- |
| Answer length | 4 characters |
| Alphabet | `23456789ABCDEFGHJKLMNPQRSTUVWXYZ` |
| TTL | 5 minutes |
| Image | 120 × 40 PNG |
| Noise | 6 random lines |
| ID | 128-bit random value |

Use a larger alphabet or length only when the threat model requires it; readability and accessibility also matter.

## Reference Routing

Read only what the task needs:

| Need | Read |
| --- | --- |
| Generation, rendering, verification, API shape, frontend flow, runtime sequence | [references/implementation-guide.md](references/implementation-guide.md) |
| Threat model, storage choice, rate limits, Redis design, operations, test matrix | [references/security-and-operations.md](references/security-and-operations.md) |
| Reusable Go implementation and tests | `assets/go/captcha/` |

The Go asset is a framework-neutral starting point. Adapt the storage and HTTP layers to the target project rather than introducing a parallel architecture just to preserve the sample.

## Integration Rules

- Keep the image endpoint unauthenticated but rate-limited; a login CAPTCHA must be obtainable before authentication exists.
- Return `id` and the raw Base64 PNG string. Let the client add `data:image/png;base64,`.
- Trim and uppercase the submitted answer before comparison; preserve the same normalization on creation and verification.
- Use `Cache-Control: no-store` on CAPTCHA responses and login responses where the framework allows it.
- Give generation and verification storage errors a distinct internal error path; do not silently treat a store outage as a wrong answer.
- Refresh the CAPTCHA after invalid CAPTCHA, bad credentials, throttling, or transport failure when the old challenge may already be consumed.
- Keep the CAPTCHA challenge independent of the password. Do not derive the answer from the password, account, or client IP.

## Verification

At minimum, prove that:

- the generated image is a valid PNG and the answer never appears in the response;
- the answer is case-insensitive after the documented normalization;
- a wrong answer does not consume the challenge;
- a correct answer consumes it exactly once, including under concurrency;
- an expired or unknown ID fails;
- the client fetches a new challenge after a failed login;
- rate limiting does not leak whether an account exists;
- the selected store works with the actual number of backend instances;
- the project's tests, typecheck, lint, and build pass.
