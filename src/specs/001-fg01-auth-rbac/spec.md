# Feature Specification: FG01 Authentication and Role-Based Access
Performed by: OpenCode (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: OpenCode

**Owner:** Huỳnh Thanh Phúc (PHÚC) · **Created:** 2026-11-12 · **Status:** Draft

**Feature directory:** `001-fg01-auth-rbac` · **Git branch:** `docs/foundation-spec-plan`

**Input:** Build the Foundation for registration, login, logout, protected access, and administrator authorization.

## User Scenarios & Testing
Performed by: OpenCode (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: OpenCode

### User Story 1 — Register and sign in (Priority: P1)

As a learner, I can create an account and sign in to save my learning journey.

**Why this priority:** Persistent learner identity enables the other packages.

**Independent Test:** Register a fresh identity, sign in, reload, and confirm the same identity remains active.

**Acceptance Scenarios:**

1. **Given** an unused valid email, **when** registration succeeds, **then** exactly one learner account and initial profile exist; sign-in is still required.
2. **Given** an existing email with different casing or outer whitespace, **when** it is registered again, **then** the system rejects the duplicate without another account.
3. **Given** valid credentials for an active account, **when** the learner signs in, **then** protected learner pages are available after reload.
4. **Given** invalid credentials or a disabled account, **when** sign-in is attempted, **then** access is denied with the same generic credential-failure message.

### User Story 2 — Enforce role and ownership boundaries (Priority: P1)

As a content administrator, I can access management functions that learners cannot use.

**Why this priority:** Hidden navigation alone must not protect management operations.

**Independent Test:** Try a management action as guest, learner, and administrator, including a direct request bypassing the UI.

**Acceptance Scenarios:**

1. **Given** a learner account, **when** a management action is invoked, **then** it is denied even if the learner supplied an administrator role during registration.
2. **Given** two learners, **when** one requests the other's profile or learning attempt, **then** no private record is disclosed or changed.
3. **Given** a valid administrator, **when** a content-management action is invoked, **then** role authorization succeeds; all action-specific validation still applies.

### User Story 3 — End access safely (Priority: P2)

As a learner, I can sign out and know the ended session cannot be reused.

**Why this priority:** Shared devices must not retain usable access after sign-out.

**Independent Test:** Sign out, reload a protected page, and retry the former session.

**Acceptance Scenarios:**

1. **Given** an active session, **when** logout succeeds, **then** reuse is denied; repeating logout is safe.
2. **Given** an expired or revoked session, **when** a protected action is requested, **then** the user is asked to sign in again without displaying false save success.

### Edge Cases

- Concurrent registration for one normalized email creates only one identity.
- Excessive authentication attempts receive a retry-later response.
- Untrusted sites cannot trigger authenticated state changes on the user's behalf.
- A network failure leaves the form retryable and does not report successful sign-in.

## Requirements
Performed by: OpenCode (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: OpenCode

### Functional Requirements

- **FR-001:** Accept email, password, and display name; always assign the learner role during self-registration.
- **FR-002:** Normalize email by trimming outer whitespace and lowercasing; reject duplicates atomically.
- **FR-003:** Require passwords of 12–128 characters and display names of 1–80 characters; never disclose passwords.
- **FR-004:** Permit sign-in only for active accounts; use a generic message for invalid credentials and disabled accounts.
- **FR-005:** Restore the active identity on reload, expire sessions, revoke the current session at logout, and support safe repeated logout.
- **FR-006:** Enforce administrator role checks and learner resource ownership on every protected operation.
- **FR-007:** Reject user-supplied privileged identity fields and protect state changes against cross-site request forgery.
- **FR-008:** Limit repeated login/registration attempts and report validation, pending, denied, and network-failure states clearly.

### Key Entities

- **Account:** Email, protected credential, role, active/disabled status; owns one initial profile.
- **Session:** An account's time-limited access, with expiry and revocation state.
- **Principal:** Verified identity and role used when deciding access to a resource.

## Success Criteria
Performed by: OpenCode (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: OpenCode

### Measurable Outcomes

- **SC-001:** All registration/sign-in/logout acceptance scenarios pass, including reload and duplicate registration.
- **SC-002:** Every guest/learner/administrator permission case and every cross-learner ownership case in the test matrix produces the expected result, with zero unauthorized disclosures or changes.
- **SC-003:** Former sessions fail every protected-operation retry after logout or expiry.
- **SC-004:** All authentication forms are keyboard-operable and display a visible result for each pending, validation, denied, and failed-network scenario.

## Assumptions
Performed by: OpenCode (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: OpenCode

- Canonical FG01 in the Constitution/Project Plan/Vision is Authentication and RBAC; the older proposal also uses FG01 for this capability.
- Password recovery, OAuth, MFA, administrator account-management UI, and email verification are deferred, not silently supported. The broader product's recovery requirement remains outstanding.
- Administrators are provisioned through an explicitly approved process, never through public role selection.
- Other packages consume the verified identity and enforce their own resource-specific ownership.
- Draft thresholds and scope require human review. Jira assignment and independent PR approval remain release gates.
