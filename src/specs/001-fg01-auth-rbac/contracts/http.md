# FG01 HTTP and Service Contracts
Performed by: OpenCode (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: OpenCode

## Common Protocol
Performed by: OpenCode (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: OpenCode

Proposed contract pending OpenAPI approval. Prefix `/api/v1`; JSON; UTC ISO timestamps/UUIDs. Success `{data:...}` except 204 has no body. Errors `{error:{code,message,fields?,requestId}}`; never include secrets or stack traces.

Missing/expired/revoked identity → 401; insufficient role → 403; absent/non-owned resource → 404; duplicate/state conflict → 409; malformed JSON → 400; validated field failure → 422; throttling → 429. Reject unknown protected identity fields rather than silently granting them.

## Endpoints
Performed by: OpenCode (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: OpenCode

| Method / path | Request | Response data / success | Access |
| --- | --- | --- | --- |
| POST /auth/register | email, password, displayName | `{user:{id,email,role}}`, 201; no implicit login | Public, rate-limited |
| POST /auth/login | email, password | `{user:{id,email,role}}`, 200 + session cookie | Public, rate-limited |
| POST /auth/logout | Empty | 204; revoke current session and clear cookie | Safe if no session |
| GET /auth/me | None | `{id,email,role}`, 200 | Active session |

Cookies: opaque raw random token only in cookie, token digest on server; HttpOnly, SameSite=Lax, Secure on deployments. Explicit local HTTP exception is development-only.
Use an agreed cookie name/path/domain consistently when setting/clearing; no token in JSON/local storage. CSRF protection and Origin policy cover authenticated mutations including logout; exact mechanism/parameters require approved ADR before implementation.

## Shared Service Boundaries
Performed by: OpenCode (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: OpenCode

- Auth middleware returns verified principal `{userId,role}` or denies; rechecks disabled-account status on each request.
- Role guard rejects non-admin management access. Ownership guard is applied by profile/attempt modules, with 404 for private non-owned resources.
- FG03 initializer `initializeProfile(transaction,userId,displayName)` joins account creation transaction. Failure rolls back registration; auth must not write profile SQL directly.
- No public role/status change, session enumeration, password-reset or admin-bootstrap endpoint is introduced by this slice.
- OpenAPI schemas/examples, hash/session security ADRs, input-length checks and frontend generation must be approved before code. This prose is not a generated/validated OpenAPI file.
