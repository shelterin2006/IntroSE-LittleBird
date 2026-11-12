# FG01 Quickstart and Validation Guide
Performed by: OpenCode (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: OpenCode

## Current Design Validation
Performed by: OpenCode (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: OpenCode

Run from repository `src/` on the existing docs branch:

```bash
SPECIFY_FEATURE_DIRECTORY=specs/001-fg01-auth-rbac bash .specify/scripts/bash/check-prerequisites.sh --json --require-spec
```

Expected: feature directory and available artifacts resolve without assuming the Git branch is numbered. This validates artifact prerequisites only, not feature behavior. Review [spec.md](spec.md), [data-model.md](data-model.md), and [contracts/http.md](contracts/http.md).

## Runtime Prerequisites
Performed by: OpenCode (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: OpenCode

Runtime commands do not exist yet. After ADR/Jira approval, implement manifests aligned with root baseline, approved disposable PostgreSQL, migrations, application startup/test commands, and `.env.example` placeholders. Configure local credentials, trusted origin, session/CSRF and hashing parameters outside Git. Never use real production credentials to validate this guide.

## Acceptance Runbook After Implementation
Performed by: OpenCode (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: OpenCode

1. Create one valid account: expect learner role and one profile, no automatic session. Repeat with case/whitespace variation: expect 409 and unchanged row counts.
2. Submit role/status fields: expect rejection, never administrator privilege. Try invalid password length/display name: expect 422.
3. Login correctly: expect session cookie and same identity after reload. Try wrong credentials/disabled account: expect generic 401. Verify disabled status also blocks an existing session.
4. Exercise guest/learner/admin management permissions and two-learner private-resource access: expect 401/403/404 boundaries without disclosure.
5. Logout then retry old cookie: expect 401. Repeat logout: expect 204. Test expired/revoked session and cookie clearing attributes.
6. Test untrusted Origin/CSRF and rate-limit budgets against approved ADR; every rejection must leave state unchanged.
7. Check latest two desktop Chrome/Edge/Firefox/Safari versions where available, 1280×800 and width 1024 without horizontal scrolling, keyboard/focus, ≥4.5:1 text contrast and Vietnamese names. Record unavailable platforms instead of claiming support.

Record exact implemented commands, environment/browser versions, expected/actual outcomes and failures under `docs/test/`. No runtime pass is claimed by this draft.
