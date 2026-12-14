# FG07 Quest UI Fixture Verification

Performed by: Codex (AI-assisted implementation) | Reviewed by: Pending peer review | Edited by: Codex

U06 was verified locally on `feat/fg07-quest-ui` on 2026-12-02. The [task list](../../src/specs/006-fg07-quest-ui/tasks.md) records completed fixture work and the D1–D3 integration dependencies.

## Automated Client Checks

Performed by: Codex (AI-assisted implementation) | Reviewed by: Pending peer review | Edited by: Codex

All commands used Node **24.22.3**. The official Darwin ARM64 archive matched its published SHA-256 checksum.

| Command | Result |
| --- | --- |
| `npm --prefix src/client test` | Pass. 76 tests in 14 files, including 16 QuestPage RTL tests. |
| `npm --prefix src/client run typecheck` | Pass. TypeScript strict checking completed with exit code 0. |
| `npm --prefix src/client run build` | Pass. TypeScript and Vite production build completed with exit code 0. |

The Quest test harness uses an injected read returning normalized, synthetic projections of [the specification examples](../../src/specs/006-fg07-quest-ui/spec.md#contract-decisions-for-clarification). Reload remounts the view and performs a new read. The post-submit failure tests assert that Retry and Check status use bodyless GETs. Older or unrelated results leave confirmation pending. Definitive results for the same attempt make the incomplete state or confirmed outcomes visible. Replay permission, locked actions, repeated outcomes and late updates are verified independently. [QuestPage tests](../../src/client/features/quests/quest-page.test.tsx) · [Read lifecycle tests](../../src/client/features/quests/use-quest.test.tsx)

The account-switch tests exercise the real auth provider, role guard, and credentialed request wrapper. A current 401 clears learner data and returns to sign-in. A deferred success or 401 from the previous learner has no effect after the next learner signs in. [Request tests](../../src/client/shared/api.test.ts) · [Auth tests](../../src/client/features/auth/auth-context.test.tsx) · [QuestPage tests](../../src/client/features/quests/quest-page.test.tsx)

The production route and map entry are pending. The built application was checked for the test endpoint, fixture identity and fixture quest title. The fixtures reside under `src/client/features/quests/test/` and are used by tests and the desktop harness.

## Desktop Evidence for PR Review

Performed by: Codex (AI-assisted implementation) | Reviewed by: Pending peer review | Edited by: Codex

Playwright ran Chrome **158.0.8127.89** headlessly on macOS **15.8.3**. A temporary Vite harness bound to localhost mounted `QuestPage` inside the real `AppShell`, `AuthProvider` and learner guard. Test middleware supplied the shared fixture projections through the credentialed request wrapper. The harness served the app's Jersey 10, Nunito and VT323 fonts locally. Both captures used scale factor 1 and full-page screenshots.

| Viewport | Procedure and expected behavior | Observed |
| --- | --- | --- |
| 1280 × 800 | Load the mixed fixture. Inspect checkpoint order, text labels, lock reasons and Replay availability. Tab to Start and press Enter. | Supplied order and lock reasons visible. Locked items had no launch action. Replay appeared only where permitted. Start showed a visible focus ring and opened the harness destination. [Screenshot](evidence/u06-quest-locked-1280.png) |
| 1024 × 800 | Load the pending fixture. Tab to Check status and activate it after the fixture read advances to the matching incomplete result. Reload the page. | The warning and focus ring were visible. The pending label changed only after the matching result. Check status and reload each sent one bodyless GET. [Screenshot](evidence/u06-quest-pending-1024.png) |

Both viewports fit the available width without horizontal scrolling and produced zero browser console or page errors. The focus outline measured 3 px. The lowest measured contrast across the sampled Quest text and background pairs was **7.61:1**.

## Integration Status

Performed by: Codex (AI-assisted implementation) | Reviewed by: Pending peer review | Edited by: Codex

D1–D3 remain open for the approved owner-scoped read, checkpoint and activity bindings, grant evidence, unlock rules and freshness. The follow-up review of D01/D02, the PA4 documents, and the cited T12 draft found evidence for the existing lesson and session flows. FG07 remains a B4 integration dependency. An unauthenticated Staging root check on 2026-12-02 returned HTTP 302 and established reachability to the access gate. The deployed FG07 build, approved contract and authenticated QA sessions are still needed for Staging acceptance. [Source evidence review](../../src/specs/006-fg07-quest-ui/spec.md#source-evidence-review) · [Staging prerequisites](../../src/specs/006-fg07-quest-ui/quickstart.md#staging-prerequisites)

## Clean Lockfile Revalidation

Performed by: Codex (AI-assisted implementation) | Reviewed by: Pending peer review | Edited by: Codex

On 2026-12-02, the full Quickstart command sequence ran in a temporary copy of the current client tree on Node **24.22.3**. This used the checked-in lockfile and a fresh dependency install while preserving the workspace's installed tools and staged files.

| Quickstart check | Result |
| --- | --- |
| `npm ci` | Pass. npm reported an install-script approval notice for optional `fsevents`. |
| `npm run typecheck` | Pass. |
| Targeted Quest, request, auth and lesson tests | 62 passed in 8 files. |
| `npm test` | 76 passed in 14 files. |
| `npm run build` | Pass. |

The follow-up run revalidates the fixture boundary and client build. The desktop captures above are from the earlier fixture run. [Quickstart commands](../../src/specs/006-fg07-quest-ui/quickstart.md#local-checks)
