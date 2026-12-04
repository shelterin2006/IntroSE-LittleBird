# Tasks for staging recovery and NEXUS

## Setup and foundation

- [x] T001 Verify the staging baseline, feature artifacts and repository ignores in src/specs/008-staging-lesson-nexus-recovery/.

## US1 · Media recovery

- [x] T002 [US1] Record the staging CORS correction, exact object probes and rollback in src/specs/008-staging-lesson-nexus-recovery/quickstart.md.
- [ ] T003 [US1] Apply and verify the R2 staging policy using src/specs/008-staging-lesson-nexus-recovery/quickstart.md after operator access is available.

## US2 · Ten-item NEXUS

- [x] T004 [US2] Test exact slots, duplicates and stale selections in src/server/modules/profile/nexus/pretest_test.go.
- [x] T005 [US2] Resolve versioned source subsets and validate the ten-item policy in src/server/modules/profile/nexus/.
- [ ] T006 [US2] Review the ten source items and publish the default after deployment using src/specs/008-staging-lesson-nexus-recovery/quickstart.md.

## US3 · Completion chips

- [x] T007 [US3] Verify zero-score, unassessed and legacy state in src/server/modules/lessons/progress/summary_http_test.go and src/client/features/diagnostic/DiagnosisPage.test.tsx.
- [x] T008 [US3] Expose server-owned progress and show chip state in src/server/modules/lessons/ and src/client/features/.

## Validation

- [x] T009 Run targeted Go tests, vet, the client suite and production build for the PR in .github/PULL_REQUEST_TEMPLATE.md.
- [ ] T010 Run the PostgreSQL-backed publish and completion cases in src/server/cmd/api/repair_integration_test.go on an isolated database.

US1 is independent. US2 and US3 can be implemented independently after setup. Publish after US1 and US2 and verify the full journey after US3.
