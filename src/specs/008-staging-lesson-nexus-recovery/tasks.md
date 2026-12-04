# Tasks for staging recovery and NEXUS

## Setup and foundation

- [x] T001 Verify the staging baseline, feature artifacts and repository ignores in src/specs/008-staging-lesson-nexus-recovery/.

## US1 · Media recovery

- [x] T002 [US1] Update src/specs/008-staging-lesson-nexus-recovery/ for same-origin prepare media with the existing R2 configuration.
- [ ] T003 [US1] Verify preparation in a signed-in staging browser after deployment using src/specs/008-staging-lesson-nexus-recovery/quickstart.md.
- [x] T011 [US1] Add transport and authorization tests for lesson, practice and diagnostic media preparation in src/server/modules/lessons/delivery/ and src/server/cmd/api/.
- [x] T012 [US1] Serve prepare media through the scoped Little Bird API and reuse the configured R2 reader in src/server/modules/lessons/delivery/ and src/server/cmd/api/.

## US2 · Ten-item NEXUS

- [x] T004 [US2] Test exact slots, duplicates and stale selections in src/server/modules/profile/nexus/pretest_test.go.
- [x] T005 [US2] Resolve versioned source subsets and validate the ten-item policy in src/server/modules/profile/nexus/.
- [ ] T006 [US2] Review the ten source items and publish the default after deployment using src/specs/008-staging-lesson-nexus-recovery/quickstart.md.

## US3 · Completion chips

- [x] T007 [US3] Verify zero-score, unassessed and legacy state in src/server/modules/lessons/progress/summary_http_test.go and src/client/features/diagnostic/DiagnosisPage.test.tsx.
- [x] T008 [US3] Expose server-owned progress and show chip state in src/server/modules/lessons/ and src/client/features/.

## Validation

- [x] T009 Run targeted Go tests, vet, the client suite and production build for the PR in .github/PULL_REQUEST_TEMPLATE.md.
- [x] T010 Run the PostgreSQL-backed publish and completion cases in src/server/cmd/api/repair_integration_test.go on an isolated database.
- [x] T013 Cover legacy form writes, source difficulty drift, missing stimulus, resumed media and NEXUS result selection in the Nexus, API and client regression tests.
- [ ] T014 [US2] Use the manifest learning progression level for NEXUS creation, publication and read-only audit, with stale-selection and legacy-manifest regression tests in src/server/modules/profile/nexus/ and src/server/cmd/api/.

US1 is independent. US2 and US3 can be implemented independently after setup. Publish after US1 and US2 and verify the full journey after US3.
