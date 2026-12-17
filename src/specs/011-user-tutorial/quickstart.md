# Quickstart & Verification Guide: Interactive User Tutorial (TASK-93)

## Automated Verification
```bash
npm --prefix src/client run typecheck
npm --prefix src/client test
npm --prefix src/client run build
```

## Manual Verification Scenarios
1. **First-visit auto-open**: Sign in as a learner in a fresh browser profile (or clear `localStorage` key `littlebird.tutorial.v1.<userId>`). Land on `/learn/map` → Tutorial opens at Step 1 of 5.
2. **Navigation & completion**: Step through Steps 1–5 with `Next`, `Back`, step dots, and `ArrowRight`/`ArrowLeft`, then click `Finish`. Reload `/learn/map` → Tutorial does not auto-open.
3. **Replay & quick-jump**: Click `Tutorial` in the top navigation bar from any learner page → Tutorial opens at Step 1. Click a step's quick-jump button (e.g., `Open NEXUS Scan`) → Modal closes and navigates to `/learn/diagnosis`.
4. **Role & exam boundaries**: Sign in as `admin` → No `Tutorial` button and no auto-open. Open `/learn/onboarding` or an active exam attempt → Tutorial never auto-opens.
