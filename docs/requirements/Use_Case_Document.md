<style>
@page {
  @bottom-right {
    content: "Page " counter(page) " of " counter(pages);
    font-size: 9pt;
    color: #555555;
  }
}
</style>

# Little Bird TOEIC Journey - Use Case Model and Specifications
*Performed by: Lê Trần Nguyên Ngọc | Reviewed by: Huỳnh Thanh Phúc | Edited by: Lê Trần Nguyên Ngọc*

## 1. Purpose and Scope
*Performed by: Lê Trần Nguyên Ngọc | Reviewed by: Huỳnh Thanh Phúc | Edited by: Lê Trần Nguyên Ngọc*

This document defines the actor-goal Use Case Model and detailed Use Case Specifications for **Little Bird TOEIC Journey**, covering all ten functional groups (`FG01`–`FG10`) defined for the project. Following PA3 refinement, instructor UML feedback, and PA4 review alignment, the high-level functional groups have been decomposed into **23 actor-goal Use Cases** plus **2 shared system sub-flows** (`UC-SYS-01`, `UC-SYS-02`).

The core **MVP** scope covers Foundation and core capabilities across `FG01`–`FG08` (including distraction-free TOEIC lessons, structured map-to-lesson navigation, and Birdie AI post-submission explanations and permitted contextual support). The final-product scope also includes advanced personalization, `FG09` (Vocabulary Notebook and Spaced Review), and `FG10` (Timed Mock Test), phased across PA4 and PA5 delivery. Official terminology distinguishes the initial **Placement Test** (`FG03`) from timed **Mock Tests** (`FG10`), while **NEXUS** is the ten-question diagnostic currently supported by the assessed build. Section 4 records implementation status against all 149 atomic Vision requirements, and Prototype screen tables under each specification distinguish local-app captures from prototypes.

## 2. Actors and Diagrams
*Performed by: Lê Trần Nguyên Ngọc | Reviewed by: Huỳnh Thanh Phúc | Edited by: Lê Trần Nguyên Ngọc*

| Actor | Type | Description |
|:---|:---|:---|
| **Guest** | Primary | An unauthenticated visitor who can register a new Learner account, log in, or request account recovery (`UC-ACC-04`). |
| **Authenticated User** | Primary (Abstract) | Generalization of authenticated actors (`Learner` and `Administrator`) sharing common session and own-account management use cases (`UC-ACC-03`, `UC-ACC-05`). |
| **Learner** | Primary | An authenticated user (specializing `Authenticated User`) who sets learning goals, takes the Placement Test, explores Featherport, completes lessons and quests, reviews progress and vocabulary, takes Mock Tests, and requests Birdie AI explanations and permitted contextual study support. |
| **Administrator** | Primary | An authenticated user (specializing `Authenticated User`) with administrative privileges who manages user accounts (roles and lock status only; never learner scores/levels; assessment and progress workflows own learner scores and levels) and curates Listening and Reading learning content. |
| **External AI Service** | Supporting | An external LLM API that receives stripped, permitted educational context (strictly outside active assessments and restricted notebook/recall modes, per assessment and review policy) and returns contextual answer explanations, study help, or practice recommendations (`UC-AI-01`). |

To maintain readability and strict UML 2.5 compliance in Markdown and PDF exports, the Use Case Model is split into two Mermaid diagrams. Primary actors are placed on the left of the System Boundary and supporting actors on the right. Solid lines (`---`) represent actor associations, solid arrows (`-->`) denote actor generalization pointing to the parent actor, and dashed arrows (`-.->`) denote `<<include>>` (mandatory reused behavior from the calling/base UC to the included UC) and `<<extend>>` (optional behavior from the extending UC to the base UC, excluding sequential workflows).

### 2.1. Diagram 1 - Account, Administration, and Onboarding
*Performed by: Lê Trần Nguyên Ngọc | Reviewed by: Huỳnh Thanh Phúc | Edited by: Lê Trần Nguyên Ngọc*

```mermaid
flowchart LR
    Guest["&lt;&lt;Actor&gt;&gt;<br/>Guest"]
    AuthUser["&lt;&lt;Actor&gt;&gt;<br/>Authenticated User"]
    Learner["&lt;&lt;Actor&gt;&gt;<br/>Learner"]
    Admin["&lt;&lt;Actor&gt;&gt;<br/>Administrator"]

    Learner -->|"generalization"| AuthUser
    Admin -->|"generalization"| AuthUser

    subgraph SYS["Little Bird TOEIC Journey"]
        Register([UC-ACC-01 Register Account])
        Login([UC-ACC-02 Log In])
        Recover([UC-ACC-04 Recover Account])
        Logout([UC-ACC-03 Log Out])
        UpdateOwn([UC-ACC-05 Update Own Account Information])
        ManageAccounts([UC-ADM-01 Manage Accounts])
        ManageContent([UC-ADM-02 Manage Learning Content])
        SetProfile([UC-ONB-01 Set Learning Goal and Study Profile])
        Placement([UC-PLC-01 Take Placement Test])
        PlacementResult([UC-PLC-02 View Placement Result])
        Authenticate([UC-SYS-01 Authenticate User])
    end

    Guest --- Register
    Guest --- Login
    Guest --- Recover

    AuthUser --- Logout
    AuthUser --- UpdateOwn

    Learner --- SetProfile
    Learner --- Placement
    Learner --- PlacementResult

    Admin --- ManageAccounts
    Admin --- ManageContent

    UpdateOwn -. "&lt;&lt;include&gt;&gt;" .-> Authenticate
    ManageAccounts -. "&lt;&lt;include&gt;&gt;" .-> Authenticate
    ManageContent -. "&lt;&lt;include&gt;&gt;" .-> Authenticate
    SetProfile -. "&lt;&lt;include&gt;&gt;" .-> Authenticate
    Placement -. "&lt;&lt;include&gt;&gt;" .-> Authenticate
    PlacementResult -. "&lt;&lt;include&gt;&gt;" .-> Authenticate
```

### 2.2. Diagram 2 - Learning Journey and Support
*Performed by: Lê Trần Nguyên Ngọc | Reviewed by: Huỳnh Thanh Phúc | Edited by: Lê Trần Nguyên Ngọc*

```mermaid
flowchart LR
    Learner["&lt;&lt;Actor&gt;&gt;<br/>Learner"]

    subgraph SYS["Little Bird TOEIC Journey"]
        Explore([UC-MAP-01 Explore Learning Map])
        Location([UC-MAP-02 Select Learning Location])
        Lesson([UC-LES-01 Complete Lesson])
        Submit([UC-LES-02 Submit Lesson Attempt])
        Result([UC-LES-03 View Attempt Result])
        Progress([UC-PRG-01 View Progress and Study Plan])
        Recommend([UC-PRG-02 View Recommended Lessons])
        SaveWord([UC-VOC-01 Save and Manage Vocabulary])
        ReviewWord([UC-VOC-02 Review Saved Vocabulary])
        Quest([UC-QST-01 Complete Quest or Zone Trial])
        Explain([UC-AI-01 Ask Birdie AI for Explanations and Study Help])
        Mock([UC-MCK-01 Take Mock Test])
        MockResult([UC-MCK-02 Review Mock Test Result])
        Persist([UC-SYS-02 Save Attempt and Update Progress])
        Authenticate([UC-SYS-01 Authenticate User])
    end

    AI["&lt;&lt;Actor&gt;&gt;<br/>External AI Service<br/>(Supporting)"]

    Learner --- Explore
    Learner --- Location
    Learner --- Lesson
    Learner --- Result
    Learner --- Progress
    Learner --- SaveWord
    Learner --- ReviewWord
    Learner --- Quest
    Learner --- Explain
    Learner --- Mock
    Learner --- MockResult

    Explain --- AI

    Lesson -. "&lt;&lt;include&gt;&gt;" .-> Submit
    Submit -. "&lt;&lt;include&gt;&gt;" .-> Persist
    Quest -. "&lt;&lt;include&gt;&gt;" .-> Persist
    Mock -. "&lt;&lt;include&gt;&gt;" .-> Persist

    Explore -. "&lt;&lt;include&gt;&gt;" .-> Authenticate
    Location -. "&lt;&lt;include&gt;&gt;" .-> Authenticate
    Lesson -. "&lt;&lt;include&gt;&gt;" .-> Authenticate
    Submit -. "&lt;&lt;include&gt;&gt;" .-> Authenticate
    Result -. "&lt;&lt;include&gt;&gt;" .-> Authenticate
    Progress -. "&lt;&lt;include&gt;&gt;" .-> Authenticate
    Recommend -. "&lt;&lt;include&gt;&gt;" .-> Authenticate
    SaveWord -. "&lt;&lt;include&gt;&gt;" .-> Authenticate
    ReviewWord -. "&lt;&lt;include&gt;&gt;" .-> Authenticate
    Quest -. "&lt;&lt;include&gt;&gt;" .-> Authenticate
    Explain -. "&lt;&lt;include&gt;&gt;" .-> Authenticate
    Mock -. "&lt;&lt;include&gt;&gt;" .-> Authenticate
    MockResult -. "&lt;&lt;include&gt;&gt;" .-> Authenticate

    SaveWord -. "&lt;&lt;extend&gt;&gt; (contextual save)" .-> Lesson
    SaveWord -. "&lt;&lt;extend&gt;&gt; (contextual save)" .-> Result
    Recommend -. "&lt;&lt;extend&gt;&gt;" .-> Progress
    Explain -. "&lt;&lt;extend&gt;&gt;" .-> Result
    Explain -. "&lt;&lt;extend&gt;&gt; (planned)" .-> MockResult
```

## 3. Use Case Specifications
*Performed by: Lê Trần Nguyên Ngọc | Reviewed by: Huỳnh Thanh Phúc | Edited by: Lê Trần Nguyên Ngọc*

**Screenshot sources.** Local app images were captured in Edge from the integrated Little Bird client running with the Go API and an isolated PostgreSQL database seeded with development fixtures. Prototype and Design prototype images were captured from the repository's browser-based story screens or design mockups and illustrate specified states. The Description column preserves the specified design, while the Screenshot column describes the behavior visible in each capture. All 53 referenced `images/*.png` assets are packaged alongside this Markdown file in `PA4/submit/images/`.

## 3.1. Account and Administration (FG01, FG02)
*Performed by: Lê Trần Nguyên Ngọc | Reviewed by: Huỳnh Thanh Phúc | Edited by: Lê Trần Nguyên Ngọc*

---

### UC-ACC-01 - Register Account
*Performed by: Nguyễn Diệp Thân | Reviewed by: Lê Trần Nguyên Ngọc | Edited by: Nguyễn Diệp Thân*

**Implementation scope:** Registration creates a Learner account (`argon2id`) and initial profile in one transaction without issuing a session; the web client sends a separate sign-in request afterward (`FR-FG01-006`).

**Actors:** Guest  
**Description:** Allows a new user (Guest) to create a Learner account in the Little Bird TOEIC Journey platform so they can access onboarding, lessons, and progress tracking.  
**Trigger:** The Guest selects the "Sign Up" / "Register" option from the public landing or sign-in screen.

**Preconditions:**

1. The application and authentication service are available.
2. The Guest is not currently authenticated in an active session.

**Basic Flow:**

1. The Guest opens the registration screen.
2. The system displays the registration form requiring display name, email address and password.
3. The Guest enters valid registration details and submits the form.
4. The system validates the fields and checks the normalized email address for duplicates.
5. The system hashes the password and creates the Learner account and initial profile in one transaction.
6. The web client sends a separate sign-in request and opens onboarding on success. The Vision specifies that registration ends before sign-in.

**Alternative Flows:**

- **4a - Invalid or Missing Input:** The system highlights invalid required fields and preserves non-sensitive input for correction.
- **4b - Duplicate Account:** The system rejects registration with an already registered email address.
- **5a - Registration Service or Database Failure:** If the system cannot persist the new account due to a server or database error, the system aborts creation, displays an error message offering retry, and does not claim that an account was created.

**Postconditions:**

- **Success:** A new `Learner` account is persisted in the database with securely hashed credentials and an initial onboarding state.
- **Failure / Minimal Guarantee:** No partial or invalid account record is saved; existing accounts remain unaffected.

**Special Requirements:**

- Passwords must be securely hashed before storage and never logged or transmitted in plain text.
- Self-registration must strictly assign the `Learner` role; `Administrator` privileges cannot be granted through public registration.
- Server registration creates no session. The web client's sign-in step is separate.

**Prototype Screens:**

| Screen ID | Flow / Step | Description | Screenshot |
|:---|:---|:---|:---|
| SCR-ACC-01 | Basic 1–3 | Public registration form with email, password, and confirm password fields | **Local app** · Sign-up form with display name, email, and password.<br>![Registration Form](images/scr-acc-01.png) |
| SCR-ACC-02 | Alternative 4a–4b | Registration validation errors (invalid format, weak password, duplicate email) | **Local app** · Required display name and minimum password-length errors.<br>![Registration Validation Errors](images/scr-acc-02.png) |

---

### UC-ACC-02 - Log In
*Performed by: Nguyễn Diệp Thân | Reviewed by: Lê Trần Nguyên Ngọc | Edited by: Nguyễn Diệp Thân*

**Implementation scope:** Supported (`FR-FG01-007`–`010`, `017`). Sign-in validates normalized email/password credentials, enforces rate limits, returns a generic failure response for invalid/disabled accounts, and issues an opaque `HttpOnly` session cookie.

**Actors:** Guest  
**Description:** Authenticates an existing user (Learner or Administrator) and establishes a role-based session to access authorized features.  
**Trigger:** The Guest opens the sign-in screen and submits account credentials.

**Preconditions:**

1. The application and authentication service are available.
2. The user has an existing, active (unlocked) account in the system.

**Basic Flow:**

1. The Guest opens the sign-in screen.
2. The system displays the login form requesting account identifier (email/username) and password.
3. The Guest enters their credentials and submits the form.
4. The system validates the credentials against stored records and verifies that the account is active.
5. The system creates an authenticated session (e.g., secure session token/cookie) and identifies the user's role (`Learner` or `Administrator`).
6. The system redirects the authenticated user to the appropriate entry screen (Onboarding/Featherport Map for Learners, or Admin Dashboard for Administrators).

**Alternative Flows:**

- **3a - Missing Input:** If the identifier or password field is empty, the system prompts the user to complete the required fields without calling the authentication backend.
- **4a - Invalid Credentials:** If the identifier does not exist or the password does not match, the system denies access and displays a generic error message without disclosing whether the email exists.
- **4b - Locked or Inactive Account:** If the account has been locked by an Administrator or is not yet verified, the system refuses login and displays an appropriate status notice.
- **5a - Authentication Service Failure:** If the server or session store fails during login, the system reports temporary unavailability and does not establish an authenticated session.

**Postconditions:**

- **Success:** An authenticated session exists with the user's verified role, granting access only to permitted routes.
- **Failure / Minimal Guarantee:** No session is created and no protected resources are exposed.

**Special Requirements:**

- Protect authentication endpoints against brute-force attacks and injection vulnerabilities.
- Session tokens/cookies must use secure flags (`HttpOnly`, `Secure`, `SameSite`) and enforce role-based authorization on the server side.

**Prototype Screens:**

| Screen ID | Flow / Step | Description | Screenshot |
|:---|:---|:---|:---|
| SCR-ACC-03 | Basic 1–3 | Sign-in screen with credentials form | **Local app** · Sign-in form with email and password.<br>![Login Screen](images/scr-acc-03.png) |
| SCR-ACC-04 | Alternative 4a–4b | Login error states (invalid credentials, locked account notice) | **Local app** · Sign-in rejected for invalid credentials.<br>![Login Error States](images/scr-acc-04.png) |

---

### UC-ACC-03 - Log Out
*Performed by: Nguyễn Diệp Thân | Reviewed by: Lê Trần Nguyên Ngọc | Edited by: Nguyễn Diệp Thân*

**Implementation scope:** Supported (`FR-FG01-012`–`013`). Server logout revokes the active session and clears the session cookie; repeating logout without an active session succeeds safely.

**Actors:** Authenticated User (Learner, Administrator)  
**Description:** Terminates the currently authenticated user's active session and clears local session state to protect account security.  
**Trigger:** The authenticated Learner or Administrator selects the "Log Out" action from the navigation bar or account menu.

**Preconditions:**

1. The actor initiates sign-out. The request can be repeated after the session expires or is revoked.

**Basic Flow:**

1. The actor selects the "Log Out" option.
2. The system sends a logout request to invalidate the active session on the server.
3. The server expires the session cookie. The client clears its authenticated state after the request succeeds.
4. The system redirects the actor to the public sign-in or landing screen and confirms logout.

**Alternative Flows:**

- **2a - Session Already Expired:** If the session has already expired on the server before the request arrives, the system clears local session data and redirects the actor to the sign-in screen cleanly.
- **2b - Network or Server Failure:** The client reports the failed sign-out and allows retry. The server session may remain valid.

**Postconditions:**

- **Success:** The active session is invalidated on both server and client; subsequent requests to protected endpoints are rejected until the user logs in again.
- **Failure / Minimal Guarantee:** The client reports the failure and does not confirm that the session was revoked.

**Special Requirements:**

- Protected pages must not remain accessible via browser back-navigation after logout without re-authentication.

**Prototype Screens:**

| Screen ID | Flow / Step | Description | Screenshot |
|:---|:---|:---|:---|
| SCR-ACC-05 | Basic 1–4 | Account menu showing Log Out action and post-logout sign-in screen | **Local app** · Sign-in screen after selecting Log out.<br>![Logout Flow](images/scr-acc-05.png) |

---

### UC-ACC-04 - Recover Account
*Performed by: Lê Trần Nguyên Ngọc | Reviewed by: Huỳnh Thanh Phúc | Edited by: Lê Trần Nguyên Ngọc*

**Implementation scope:** Planned (`FR-FG01-019`). Recovery delivery provider and password-reset endpoints remain outside the assessed build; screens illustrate design prototypes.

**Actors:** Guest  
**Description:** Allows a Guest who has forgotten their password to request account recovery and set a new password using a time-limited, single-use recovery credential (`FR-FG01-019`). *(Planned for full email provider integration in PA5; not yet active in the PA4 runtime baseline.)*  
**Trigger:** The Guest selects the "Forgot Password" / "Recover Account" link on the sign-in screen.

**Preconditions:**

1. The application and configured recovery delivery mechanism are available.
2. The Guest is not currently authenticated.

**Basic Flow:**

1. The Guest opens the account recovery screen.
2. The system prompts the Guest to enter their registered account identifier (email address).
3. The Guest submits the identifier.
4. The system displays a non-disclosing confirmation message ("If an eligible account exists, recovery instructions have been sent").
5. If the account exists and is eligible, the system generates a time-limited, single-use recovery token and dispatches recovery instructions via the configured delivery provider.
6. The Guest opens the recovery link/screen, enters a valid new password and confirmation, and submits.
7. The system validates the recovery token and password rules, updates the stored password hash, invalidates the token, revokes active sessions, and confirms that the user may now log in.

**Alternative Flows:**

- **3a - Invalid Identifier Format:** If the email format is invalid or empty, the system prompts the Guest to correct it before submitting.
- **5a - Account Does Not Exist or Is Locked:** The system does not dispatch a recovery token while still displaying the non-disclosing message in step 4 to prevent account enumeration.
- **7a - Expired, Invalid, or Used Token:** If the recovery token is expired, malformed, or already consumed, the system rejects the password reset and offers a link to request a new token.
- **7b - Weak or Mismatched New Password:** If the new password fails security rules or does not match confirmation, the system displays validation errors and retains the reset form.
- **5b or 7c - Delivery or Persistence Failure:** If the recovery provider or database fails, the system reports that the request could not be completed and leaves the existing password unchanged.

**Postconditions:**

- **Success:** The account password is updated securely, the recovery token is invalidated, and prior sessions are revoked.
- **Failure / Minimal Guarantee:** The existing password remains unchanged and no unauthorized access is granted.

**Special Requirements:**

- Recovery responses must never disclose whether an email address is registered.
- Recovery tokens must be cryptographically secure, single-use, and short-lived.

**Prototype Screens:**

| Screen ID | Flow / Step | Description | Screenshot |
|:---|:---|:---|:---|
| SCR-ACC-06 | Basic 1–4 | Account recovery request and neutral acknowledgement (design prototype) | **Design prototype** · Recovery form and neutral acknowledgement.<br>![Account recovery request and acknowledgement](images/scr-acc-06.png) |
| SCR-ACC-07 | Basic 6, Alternative 7a | New-password form and expired-link recovery (design prototype) | **Design prototype** · New-password form and expired-link recovery.<br>![Password reset and expired link](images/scr-acc-07.png) |

---

### UC-ACC-05 - Update Own Account Information
*Performed by: Nguyễn Diệp Thân | Reviewed by: Lê Trần Nguyên Ngọc | Edited by: Nguyễn Diệp Thân*

**Implementation scope:** Learner profile changes are supported. Shared account credential changes are planned.

**Actors:** Authenticated User (Learner, Administrator)  
**Description:** Allows an authenticated user to view and update their own account details (such as display name, avatar, or password) without affecting role permissions or learning assessment scores.  
**Trigger:** The authenticated actor opens the Account Settings screen.

**Preconditions:**

1. The actor is authenticated in an active session (`<<include>> Authenticate User`).
2. The account service and database are available.

**Basic Flow:**

1. The actor navigates to the Account Settings screen.
2. The system retrieves and displays the actor's current editable account information.
3. The actor modifies one or more permitted fields (e.g., display name, contact details, or initiates a password change by supplying the current password and new password) and submits.
4. The system validates the updated fields and verifies the current password if a password change is requested.
5. The system persists the updated account information to the database.
6. The system displays a confirmation message reflecting the saved changes.

**Alternative Flows:**

- **4a - Invalid Input or Weak Password:** If any submitted field violates format or password rules, the system highlights the invalid fields and does not save the changes.
- **4b - Incorrect Current Password:** When changing the password, if the supplied current password does not match the stored hash, the system rejects the update and displays an error message.
- **4c - Duplicate Email/Username:** If the actor attempts to change their identifier to one already owned by another account, the system rejects the update and asks for a different value.
- **5a - Unauthorized Field Modification Attempt:** If a request attempts to alter restricted fields (such as `role`, `account_status`, TOEIC score, or XP), the server ignores or rejects the restricted fields.
- **5b - Save Failure:** If the database update fails, the system reports the failure, offers retry, and keeps the previous saved state intact.

**Postconditions:**

- **Success:** The actor's permitted account information is updated and persisted in the database.
- **Failure / Minimal Guarantee:** No invalid or unauthorized changes are saved; the previous account state remains authoritative.

**Special Requirements:**

- Users may only modify their own account record; server-side authorization must bind updates to the authenticated session user ID.
- Changing a password must require re-verification of the current password.

**Prototype Screens:**

| Screen ID | Flow / Step | Description | Screenshot |
|:---|:---|:---|:---|
| SCR-ACC-08 | Basic 1–3 | Account Settings form for profile details and password change | **Local app** · Hero profile with display name, occupation, and character selection.<br>![Update Account Settings](images/scr-acc-08.png) |
| SCR-ACC-09 | Alternative 4a–4b | Validation and incorrect-current-password error states | **Local app** · Display name validation error.<br>![Update Account Errors](images/scr-acc-09.png) |

---

### UC-ADM-01 - Manage Accounts
*Performed by: Lê Trần Nguyên Ngọc | Reviewed by: Huỳnh Thanh Phúc | Edited by: Lê Trần Nguyên Ngọc*

**Implementation scope:** The protected account screen and API support listing, creating and changing accounts, revoking sessions and restricted deletion. The screens illustrate the specified states.

**Actors:** Administrator  
**Description:** Allows an authorized Administrator to view, search, and manage user accounts—specifically inspecting account details, updating user roles/permissions, and locking or unlocking accounts. This use case strictly manages account-level data and does not permit modifying learner scores, proficiency levels, or learning history.  
**Trigger:** The Administrator navigates to the Account Management dashboard from the administrative interface.

**Preconditions:**

1. The Administrator is authenticated and holds an active session with administrative privileges (`<<include>> Authenticate User`).
2. The account management service and database are available.

**Basic Flow:**

1. The Administrator opens the Account Management interface.
2. The system retrieves and displays a paginated list of user accounts (showing account ID, email/username, role, and account status).
3. The Administrator optionally enters search keywords (e.g., email or username) or applies filters (by role or status) to locate a specific account.
4. The system displays the matching account records.
5. The Administrator selects a target account to view its account details.
6. The Administrator chooses an authorized management action:
   - **Update Role/Permissions:** Select a new valid role for the account according to system policy.
   - **Lock / Unlock Account:** Toggle the account's active/locked status and optionally provide a reason.
7. The Administrator confirms and submits the change.
8. The system validates the Administrator's authorization, checks business rules (e.g., ensuring at least one active Administrator remains), and persists the updated account state to the database.
9. The system records the administrative action in the audit log and displays a confirmation message with the updated account details.

**Alternative Flows:**

- **1a - Insufficient Permissions:** If a non-administrator or an unauthorized session attempts to access the Account Management interface or submit a management request, the system rejects the request via server-side authorization and displays an access-denied message.
- **3a - No Account Found:** If the search or filter criteria match no records, the system displays an empty-state message ("No matching accounts found") and allows the Administrator to clear or modify the search criteria.
- **6a - Attempt to Lock or Demote the Last Active Administrator:** If the Administrator attempts to lock or revoke the administrative role of the last remaining active Administrator account (including their own), the system blocks the action, displays a policy error message, and leaves the account unchanged.
- **7a - Administrator Cancels Action:** If the Administrator cancels the confirmation dialog before submission, the system discards the pending change and returns to the account details view without modifying any data.
- **8a - Concurrent Modification Conflict:** If the target account's state was modified by another Administrator between step 5 and step 8, the system detects the version conflict, rejects the stale update, prompts the Administrator to reload the latest account state, and does not overwrite the newer data.
- **8b - Persistence or Service Failure:** If the database or account service fails while saving the change, the system aborts the transaction, displays an error message offering retry, and does not claim the change was saved.

**Postconditions:**

- **Success:** The authorized account change (role update or lock/unlock status) is persisted in the database, immediately enforced on the target account's access rights, and recorded in the audit log.
- **Failure / Minimal Guarantee:** No unconfirmed or unauthorized account modification is persisted; the previous saved state of the target account remains authoritative, and at least one active Administrator account is preserved.

**Special Requirements:**

- **Data Separation:** Administrators must not be provided any UI controls or API permissions within this use case to edit learner scores, TOEIC proficiency levels, XP, or learning progress; those records are strictly governed by assessment and progress-tracking modules.
- **Security & Authorization:** All role and status updates must be validated on the server side; locking an active account must invalidate or block its active sessions.
- **Auditability:** Administrative changes to roles and account lock statuses must be logged with the acting Administrator ID, target account ID, action type, and timestamp.

**Prototype Screens:**

| Screen ID | Flow / Step | Description | Screenshot |
|:---|:---|:---|:---|
| SCR-ADM-01 | Basic 1–4 | Account directory with role and status columns (design prototype) | **Design prototype** · Account directory with role and status columns.<br>![Account management directory](images/scr-adm-01.png) |
| SCR-ADM-02 | Basic 5–7 | Account controls and lock confirmation (design prototype) | **Design prototype** · Account controls and lock confirmation.<br>![Account detail and lock confirmation](images/scr-adm-02.png) |
| SCR-ADM-03 | Alternative states | Empty search, last-administrator warning and conflict state (design prototype) | **Design prototype** · Empty search, last-administrator warning and conflict state.<br>![Account management alternative states](images/scr-adm-03.png) |

---

### UC-ADM-02 - Manage Learning Content
*Performed by: Lê Trần Nguyên Ngọc | Reviewed by: Huỳnh Thanh Phúc | Edited by: Lê Trần Nguyên Ngọc*

**Implementation scope:** The editor saves drafts and publishes single-choice lessons. Managed uploads, question-level Location assignment, and a temporary Posting Session discarded on confirmed exit are Vision requirements.

**Actors:** Administrator  
**Description:** Allows an authorized Administrator to create, edit, publish/unpublish, and remove/archive curated TOEIC Listening and Reading lessons, including media assets, passages, questions, answer keys, static explanations, score bands, and map location assignments.  
**Trigger:** The Administrator opens the Content Management interface from the administrative dashboard.

**Preconditions:**

1. The Administrator is authenticated and holds an active session with administrative privileges (`<<include>> Authenticate User`).
2. The content management service, database, and media storage/audio URL policy service are available.
3. Valid TOEIC score bands/levels and Featherport Map Locations/Buildings are configured in the system.

**Basic Flow - Create Learning Content:**

1. The Administrator opens the Content Management interface and selects "Create New Lesson".
2. The system displays the structured lesson authoring form.
3. The Administrator enters lesson metadata:
   - Lesson title and description.
   - Skill category (`Listening` or `Reading`).
   - TOEIC Part (e.g., Parts 1–4 for Listening; Parts 5–7 for Reading).
   - Target score band / proficiency level (e.g., 300–400, 400–500, 500–650).
   - Assigned Featherport Map Location / Building.
   - Publication status (`Draft` or `Published`).
4. The Administrator provides skill-specific learning material:
   - **For Listening lessons:** Supplies an allowlisted HTTPS audio URL (active in PA4) or uploads an audio file when managed upload is enabled, plus optional transcript/image.
   - **For Reading lessons:** Enters the reading passage or text content.
5. The Administrator adds one or more questions to the lesson, specifying for each question:
   - Question type (**Multiple Choice** is active in the current build; extended formats such as `Fill in the Blanks`, `Error Identification`, and `Matching` are planned for future rollout).
   - Question prompt/text.
   - Answer options (or structured blank/pair definitions for extended formats).
   - Correct answer key.
   - Static explanation text (used for post-submission review without requiring AI calls).
6. The Administrator submits the lesson form.
7. The system validates Administrative authorization, required fields, media/URL policy, score band and location references, and question-type structural integrity.
8. The system persists the lesson, media references, and questions to the database, and displays a confirmation message with the saved item in the content list.

**Alternative Flows:**

- **1a - Edit Existing Content:** The Administrator selects an existing lesson from the content list, modifies metadata, media, passage, questions, or status (`Draft` / `Published`), and submits; validation and persistence follow steps 7–8.
- **1b - Remove or Archive Content:** The Administrator selects an existing lesson and confirms removal. The system checks dependencies (e.g., active quests or historical learner attempts) and authorization, then archives or deletes the item according to system policy, or reports why removal is blocked.
- **1c - Non-Administrator Access:** If a non-administrator attempts to open Content Management or call content-mutation APIs, the system denies the request on the server side and displays an access-denied message.
- **7a - Missing Required Fields:** If lesson title, skill category, TOEIC Part, score band, location, or question text is missing, the system highlights the missing fields, retains entered data, and blocks submission.
- **7b - Invalid or Unapproved Audio URL / Oversized File:** If an audio URL violates the allowlist policy or an uploaded audio file has an unsupported format or exceeds the configured file-size limit, the system rejects it and displays the allowed rules.
- **7c - Listening Lesson Missing Audio:** If a `Listening` lesson is submitted (especially as `Published`) without a valid audio source, the system blocks submission and prompts the Administrator to provide audio.
- **7d - Reading Lesson Missing Passage:** If a `Reading` lesson requiring a passage is submitted without passage text, the system blocks submission and highlights the passage field.
- **7e - Question Missing Correct Answer or Invalid Structure:** If any question lacks a designated correct answer or has incomplete options/pairs, the system identifies the invalid question and blocks saving.
- **7f - Non-Existent Score Band or Location:** If the selected score band or Map Location/Building does not exist or has been deactivated, the system rejects the submission and prompts the Administrator to select a valid reference.
- **8a - Media or Database Save Failure:** If media storage or database persistence fails, the system rolls back any partial save, reports the failure with a retry option, and does not mark the lesson as saved or published.

**Postconditions:**

- **Success:** The created, updated, or archived lesson and its associated media, questions, and answer keys are persisted accurately. Published lessons become available at their assigned Map Location and score band; draft lessons remain hidden from Learners.
- **Failure / Minimal Guarantee:** No invalid, incomplete, or unconfirmed content is published or saved; the previous authoritative state remains unchanged.

**Special Requirements:**

- Answer keys and static explanations must be stored securely on the server and never exposed to Learners before attempt submission.
- Educational accuracy and usage rights (e.g., licensed/curated ETS-aligned material) must be verified before changing a lesson's status to `Published`.
- Deletion vs. archival behavior for lessons referenced by historical learner attempts must preserve past progress integrity.

**Prototype Screens:**

| Screen ID | Flow / Step | Description | Screenshot |
|:---|:---|:---|:---|
| SCR-ADM-04 | Basic 1, Alt 1a–1b | Content Management dashboard listing lessons with skill, part, score band, location, and status | **Local app** · Administrator lesson list with status filter.<br>![Content Management List](images/scr-adm-04.png) |
| SCR-ADM-05 | Basic 2–4 | Lesson metadata form with audio input (Listening) and passage editor (Reading) | **Local app** · New draft lesson metadata form.<br>![Lesson Metadata and Media Form](images/scr-adm-05.png) |
| SCR-ADM-06 | Basic 5–6 | Question builder supporting curated TOEIC question formats | **Local app** · Multiple-choice question editor for a draft Reading lesson.<br>![Question Builder](images/scr-adm-06.png) |
| SCR-ADM-07 | Alternative 7a–7f, 8a | Validation error alerts (missing audio/passage, invalid question structure, save failure) | **Local app** · Required draft metadata errors.<br>![Content Validation Errors](images/scr-adm-07.png) |

## 3.2. Onboarding and Placement Test (FG03, FG05)
*Performed by: Nguyễn Diệp Thân | Reviewed by: Lê Trần Nguyên Ngọc | Edited by: Nguyễn Diệp Thân*

---

### UC-ONB-01 - Set Learning Goal and Study Profile
*Performed by: Nguyễn Diệp Thân | Reviewed by: Lê Trần Nguyên Ngọc | Edited by: Nguyễn Diệp Thân*

**Implementation scope:** Onboarding saves a target from fixed score choices, study commitment, motivation and optional exam date. Profile fields can be edited separately. The full target-score selector is planned.

**Actors:** Learner  
**Description:** Allows a newly registered or existing Learner to set up or update their learning profile, including their target TOEIC score, daily/weekly study time commitment, and learning motivation, so the system can tailor their learning journey.  
**Trigger:** A newly authenticated Learner enters the onboarding flow for the first time, or an existing Learner chooses to update their study goals from their profile.

**Preconditions:**

1. The Learner is authenticated in an active session (`<<include>> Authenticate User`).
2. The learner profile service and database are available.

**Basic Flow:**

1. The system presents the onboarding profile setup screen requesting the Learner's display name/profile details, target TOEIC score (e.g., 650+), available study time commitment, and learning motivation.
2. The Learner enters or selects their goal and study profile preferences and submits the form.
3. The system validates the submitted inputs against allowed ranges and required-field rules.
4. The system persists the Learner's profile and study goals to the database.
5. The system confirms that the profile is saved and guides the Learner to the next step of the journey (taking the Placement Test or entering the Featherport Learning Map).

**Alternative Flows:**

- **2a - Invalid or Missing Input:** If any required field (such as target score or study time) is missing or outside valid ranges, the system highlights the affected fields with clear validation messages and allows correction before saving.
- **2b - Learner Exits Onboarding Early:** If the Learner closes the page or navigates away before submitting, the system does not mark onboarding as completed and prompts the Learner to complete profile setup on their next eligible visit.
- **4a - Save Failure:** If the database or profile service fails while saving, the system displays an error message offering a retry and does not indicate that onboarding was saved.

**Postconditions:**

- **Success:** The Learner's goal and study profile are stored in the database and made available to progress tracking and study-plan recommendations.
- **Failure / Minimal Guarantee:** No incomplete or invalid profile is marked as saved; onboarding status remains unchanged.

**Special Requirements:**

- Onboarding instructions and prompts must use static system text and must not invoke external AI APIs.
- The order between goal setting and the Placement Test must remain consistent with the agreed team onboarding flow.

**Prototype Screens:**

| Screen ID | Flow / Step | Description | Screenshot |
|:---|:---|:---|:---|
| SCR-ONB-01 | Basic 1–2 | Onboarding profile setup form (target TOEIC score, study time commitment, motivation) | **Local app** · Study pact with target score, daily study time, and motivation.<br>![Onboarding Profile Setup](images/scr-onb-01.png) |
| SCR-ONB-02 | Alternative 2a, 4a | Validation error alerts and save-failure retry banner | **Local app** · Save error after blocking the onboarding request in the browser.<br>![Onboarding Validation Errors](images/scr-onb-02.png) |

---

### UC-PLC-01 - Take Placement Test
*Performed by: Nguyễn Diệp Thân | Reviewed by: Lê Trần Nguyên Ngọc | Edited by: Lê Trần Nguyên Ngọc*

**Implementation scope:** The assessed build supports **NEXUS**, a ten-question version-pinned diagnostic across TOEIC Parts 1 through 7 (`FR-FG03-004`–`005`). The full Vision specification—a 50-question Placement Test, `Initial EXP` conversion (`correct × 50`), `Assigned Level` (`Lv1`–`Lv6`), and immediate zero-result skip (`Score 0`, `Initial EXP 0`, `Lv1`, `New Arrival`)—is preserved below and tracked as planned parity extensions.

**Actors:** Learner  
**Description:** Allows a Learner to complete an initial Placement Test (or NEXUS diagnostic in the current build) covering Listening and Reading skills so the system can evaluate their starting proficiency level/stage, identify weak areas, and generate initial study-plan recommendations.  
**Trigger:** The Learner selects "Start Placement Test" / "NEXUS Diagnosis" during onboarding or from the assessment menu.

**Preconditions:**

1. The Learner is authenticated in an active session (`<<include>> Authenticate User`).
2. A published Placement/NEXUS question bank or default diagnostic form (Listening audio and Reading items) and the assessment service are available.

**Basic Flow:**

1. The Learner initiates the Placement Test / NEXUS diagnostic during onboarding or from the assessment entry point.
2. The system displays static test instructions, question count, and rules without calling any external AI service; in NEXUS, preparing the assessment loads the published default form and verifies required media before starting.
3. The Learner starts the version-pinned Listening and Reading attempt; Listening playback is restricted, answer keys remain hidden, and Birdie AI assistance is strictly disabled in a distraction-free interface.
4. The Learner listens to audio / reads passages, answers the presented questions, and selects "Submit".
5. The system validates the submission and grades the pinned questions on the server against authoritative answer keys using the agreed placement/diagnostic scoring rules.
6. The system saves the attempt and skill feedback. NEXUS stores an internal starting stage. The Vision Placement flow requires the Initial EXP conversion and Assigned Level.
7. The learner opens the result (`UC-PLC-02`) and can continue to practice. Progress recommendations are available through `UC-PRG-02`.

**Alternative Flows:**

- **1a - Skip / Defer Placement Test (Vision Target):** Under the Vision Placement specification, if the Learner chooses to skip the Placement Test during onboarding, the system must immediately record the baseline default placement state (**Placement Score = `0`**, **Initial EXP = `0`**, **Assigned Level = `Lv1`**, **Rank = `New Arrival`**) without confirmation and route the Learner to the starter learning path without fabricating a tested score. *(Current NEXUS build note: the NEXUS onboarding flow does not yet offer this immediate zero-result skip action.)*
- **2a - Form or Media Unavailable:** When the published default form or required media cannot be prepared during preflight, the system reports the failure and keeps Start unavailable.
- **3a - Audio or Question Content Fails to Load / Resume Unfinished Attempt:** If a Listening audio file or question asset fails to load, the system displays a clear error message with a retry option and does not mark the test as completed. When reopening a retained unfinished attempt, the system restores saved answers and resolves pinned media.
- **4a - Network Disconnection or Uncertain Submission:** If the Learner loses connectivity while answering questions or submits with uncertain network status, the system notifies the Learner, preserves saved/local in-progress responses where supported until reconnection, and lets the Learner check saved status; incomplete attempts are never recorded as completed.
- **4b - Learner Exits Mid-Test:** If the Learner leaves or cancels before submitting, the system warns that the attempt is incomplete and does not record a completed Placement Test or invent a starting level.
- **4c - Submit with Missing Answers:** If the Learner attempts to submit with unanswered questions, the system highlights the unanswered items and asks for confirmation (or requires completion) according to the configured submission rule.
- **5a - Duplicate / Repeated Submission:** If the Learner triggers submission more than once (e.g., double-click or network retry), the system detects the already-submitted attempt and returns the saved outcome without duplicate grading or duplicate records.
- **5b or 6a - Grading or Result Save Failure:** If scoring or database persistence fails, the system reports the error, offers retry where possible, and does not present an unsaved or incomplete result as recorded.

**Postconditions:**

- **Success:** The graded diagnostic result and skill feedback are available to the attempt owner. The Vision Placement result also carries Initial EXP and Assigned Level, including the zero result when skipped.
- **Failure / Minimal Guarantee:** No incomplete, interrupted, or unsaved attempt is marked as a completed Placement Test; existing profile data remains intact.

**Special Requirements:**

- **AI Restriction:** Birdie AI Assistant must be strictly disabled during the Placement Test / NEXUS diagnostic; no in-test hints or answer-revealing assistance may be requested.
- **No Unnecessary AI Calls:** Test instructions and standard UI prompts must be served from static data, not AI APIs.
- **Distraction-Free UI:** Story elements and gamification animations must not obscure audio controls, passages, questions, or answer inputs.
- **Internal Assessment Labeling:** Placement results represent an internal starting estimate and must not be presented as an official TOEIC score.

**Prototype Screens:**

| Screen ID | Flow / Step | Description | Screenshot |
|:---|:---|:---|:---|
| SCR-PLC-01 | Basic 1–2 | Placement Test start screen with static instructions | **Local app** · NEXUS Diagnosis entry screen and sample scan instructions.<br>![Placement Test Start](images/scr-plc-01.png) |
| SCR-PLC-02 | Basic 3–4 | Distraction-free Listening and Reading question interface (AI disabled) | **Local app** · Active diagnostic attempt with restricted Listening playback policy.<br>![Placement Test Interface](images/scr-plc-02.png) |
| SCR-PLC-03 | Alternative 4b | Exit confirmation during a diagnostic | **Prototype** · Placement scan exit confirmation.<br>![Placement exit confirmation](images/scr-plc-03.png) |

---

### UC-PLC-02 - View Placement Result
*Performed by: Nguyễn Diệp Thân | Reviewed by: Lê Trần Nguyên Ngọc | Edited by: Lê Trần Nguyên Ngọc*

**Implementation scope:** The assessed build reports **NEXUS** accuracy, starting stage, and weak skills. Full Vision result fields (`correct/50`, `Initial EXP`, `Assigned Level`, `Rank Title`) and the immediate zero result on skip remain planned extensions (`FR-FG03-006`–`013`, `016`).

**Actors:** Learner  
**Description:** Allows a Learner who has completed (or skipped under Vision rules) the Placement Test / NEXUS diagnostic to view their evaluated starting stage/score band/level, Listening and Reading weak-area breakdown, and initial recommended learning path.  
**Trigger:** Opened after a successful Placement/NEXUS submission (`UC-PLC-01`), or triggered when the Learner opens Diagnosis or their saved placement summary from the Hero Profile / Progress screen.

**Preconditions:**

1. The Learner is authenticated in an active session (`<<include>> Authenticate User`).
2. A persisted NEXUS diagnostic or Placement Test result (or skipped baseline state under Vision rules) exists for the authenticated Learner on the success path.

**Basic Flow:**

1. The Learner opens the Placement / Diagnostic Result screen (immediately after submission or from their Hero profile).
2. The system verifies ownership and retrieves the Learner's persisted result: NEXUS accuracy, starting stage, and weak skills in the current build (and `correct/50`, `Initial EXP`, `Assigned Level`, `Rank Title`, and internal score band under full Vision parity).
3. The system displays the starting stage/level, performance breakdown across Listening and Reading areas, and an explicit label clarifying that the result is internal learning guidance rather than an official TOEIC score.
4. The Learner reviews the summary. The Hero and Progress views can show available practice recommendations (`UC-PRG-02`).
5. The Learner returns to the map or chooses another activity.

**Alternative Flows:**

- **2a - No Submitted Diagnostic / Skipped Placement State:** When no NEXUS diagnostic has been completed yet, Diagnosis shows an empty state and offers assessment preparation. Under full Vision skip parity (`UC-PLC-01` Alternative `1a`), skipping produces the standard result view with `Score: 0`, `Initial EXP: 0`, `Assigned Level: Lv1`, and `Rank: New Arrival` alongside an option to take the Placement Test later.
- **2b - Unauthorized Access Attempt:** If a request attempts to retrieve a Placement or NEXUS Result belonging to another user, the system denies access via server-side authorization.
- **2c - Result Retrieval Failure:** If the system cannot fetch the saved placement result due to a server or network error, the system displays an error message with a retry option and does not display fabricated scores.
- **2d - Vision Placement Result (Planned):** Full Vision parity expands the result card to display `correct/50`, `Initial EXP` (`correct × 50`, capped at `2,500`), `Assigned Level` (`Lv1`–`Lv6`), and `Rank Title`, governing EXP eligibility on content at or below `Assigned Level`.

**Postconditions:**

- **Success:** The Learner views their authorized internal diagnostic/placement result and initial learning guidance without modifying stored assessment data.
- **Failure / Minimal Guarantee:** No unauthorized, unsaved, or fabricated placement data is displayed.

**Special Requirements:**

- Internal placement stages, levels, and score bands represent internal learning guidance and must be clearly distinguished from official ETS TOEIC scores.
- Only the authenticated owner of the Placement/NEXUS attempt may view its private result.

**Prototype Screens:**

| Screen ID | Flow / Step | Description | Screenshot |
|:---|:---|:---|:---|
| SCR-PLC-04 | Basic 1–3 | Diagnostic accuracy, internal starting stage and focus skill | **Local app** · Submitted NEXUS result.<br>![Diagnostic result summary](images/scr-plc-04.png) |
| SCR-PLC-05 | Alternative 2a | Empty state before the first submitted diagnostic | **Local app** · No completed diagnostic warning.<br>![Diagnostic empty state](images/scr-plc-05.png) |

## 3.3. Map, Lesson, and Progress (FG04, FG05, FG06)
*Performed by: Lê Trần Nguyên Ngọc | Reviewed by: Huỳnh Thanh Phúc | Edited by: Lê Trần Nguyên Ngọc*

---

### UC-MAP-01 - Explore Learning Map
*Performed by: Tạ Đức Dũng | Reviewed by: Lê Trần Nguyên Ngọc | Edited by: Tạ Đức Dũng*

**Implementation scope:** Phaser renders the Night City / Featherport 2D map backed by the `B8` predefined `Location` catalog and server-enforced EXP/level unlocks (`FR-FG06-001`–`004`). Release quest unlocks (`FR-FG06-010`) and delivery-build verification of interactive object return context (`FR-FG06-008`–`009`) remain open.

**Actors:** Learner  
**Description:** Allows an authenticated Learner to view and navigate the interactive 2D Featherport Learning Map, inspect zones and learning buildings/locations, and see which areas are unlocked or locked based on their learning progress.  
**Trigger:** The Learner opens the Featherport World Map after login, onboarding, or returning from an activity.

**Preconditions:**

1. The Learner is authenticated in an active session (`<<include>> Authenticate User`).
2. The map configuration, 2D graphic assets, and the Learner's zone unlock state are available.

**Basic Flow:**

1. The Learner navigates to the Featherport Learning Map screen.
2. The system retrieves the map structure, available Locations/Buildings (mapped to TOEIC skills, parts, or score bands), and the Learner's current unlock status.
3. The system renders the interactive 2D map highlighting unlocked locations, locked locations with unlock indicators, and the Learner's current recommended area.
4. The Learner pans, zooms, or moves their avatar across the map to inspect different buildings, zones, or interactive landmarks.
5. The system displays concise hover/focus tooltips showing each location's name, associated TOEIC focus/score band, and completion status.
6. The Learner may choose to select an available location (`UC-MAP-02`).

**Alternative Flows:**

- **2a - Map Data or Assets Fail to Load:** If map metadata or 2D visual assets fail to load due to a network or storage error, the system displays a clear error state with a retry button and provides a fallback list-based navigation view so the Learner can still access available lessons.
- **3a - Progress State Unavailable:** If the Learner's unlock progress cannot be retrieved, the system reports the issue and does not display fabricated unlocks or completions.

**Postconditions:**

- **Success:** The Learner views an accurate representation of Featherport and their accessible learning locations.
- **Failure / Minimal Guarantee:** No false zone unlocks or completions are recorded; the Learner can retry loading or use fallback navigation.

**Special Requirements:**

- The Featherport Map must serve as a structured learning navigation layer (clearly connecting buildings/locations to TOEIC Parts or score bands), not merely decorative visuals.
- Map rendering should remain responsive on standard desktop and laptop web browsers.

**Prototype Screens:**

| Screen ID | Flow / Step | Description | Screenshot |
|:---|:---|:---|:---|
| SCR-MAP-01 | Basic 1–5 | Interactive 2D Featherport Learning Map showing unlocked/locked locations and tooltips | **Local app** · Interactive Night City training map with sector markers and mission panel.<br>![Featherport Learning Map](images/scr-map-01.png) |
| SCR-MAP-02 | Alternative 2a | Map load failure state with retry button and fallback lesson list | **Local app** · Map data loading error with Retry after blocking requests in the browser.<br>![Map Load Error Fallback](images/scr-map-02.png) |

---

### UC-MAP-02 - Select Learning Location
*Performed by: Tạ Đức Dũng | Reviewed by: Lê Trần Nguyên Ngọc | Edited by: Tạ Đức Dũng*

**Implementation scope:** Selecting an available Location opens its linked published/prepared FG04 lessons (`FR-FG06-006`–`007`). Release quests, scenes, and Zone Trials (`FR-FG06-005`) remain open.

**Actors:** Learner  
**Description:** Allows a Learner to select a specific Location or Building on the Featherport Map to view the curated TOEIC lessons and quests assigned to that location and launch an available lesson.  
**Trigger:** The Learner clicks or interacts with a Location/Building on the Learning Map (`UC-MAP-01`).

**Preconditions:**

1. The Learner is authenticated and viewing the Learning Map (`UC-MAP-01`).
2. Location metadata and associated published lesson records are available.

**Basic Flow:**

1. The Learner selects a Location/Building on the Featherport Map.
2. The system checks whether the selected location is unlocked for the Learner according to configured unlock rules.
3. The system retrieves the published lessons assigned to that location (filtered/tagged by TOEIC Part and target score band) along with the Learner's completion status for each lesson.
4. The system displays the Location detail panel listing available lessons, difficulty/score band tags, estimated duration, and interactive characters/quests if present.
5. The Learner selects an available lesson to begin practicing (`UC-LES-01`).

**Alternative Flows:**

- **2a - Locked Location:** If the Learner selects a locked location, the system denies entry, displays the exact configured unlock condition (e.g., completing a prerequisite zone trial or reaching a target milestone), and keeps the Learner on the map.
- **3a - No Published Lessons Available:** If the location currently has no published lessons assigned, the system displays an empty-state message and allows the Learner to return to the map.
- **5a - Linked Lesson Unavailable:** If a selected lesson cannot be opened (e.g., recently unpublished or missing required media), the system reports the issue and returns the Learner to the location panel without recording an attempt.

**Postconditions:**

- **Success:** The Learner views the location's authorized lessons and transitions into an available lesson or returns cleanly to the map.
- **Failure / Minimal Guarantee:** Locked locations cannot be bypassed; no unearned unlock or lesson completion is recorded.

**Special Requirements:**

- Only `Published` lessons may be displayed to Learners; `Draft` or archived lessons must remain hidden.
- Unlock rules displayed in the UI must match server-side authorization checks.

**Prototype Screens:**

| Screen ID | Flow / Step | Description | Screenshot |
|:---|:---|:---|:---|
| SCR-MAP-03 | Basic 1–5 | Location/Building detail drawer listing assigned lessons, score bands, and completion badges | **Local app** · Pixel Alley sector page with assigned lesson and progress.<br>![Location Lesson List](images/scr-map-03.png) |
| SCR-MAP-04 | Alternative 2a, 3a | Locked location modal showing unlock criteria and empty location notice | **Prototype** · Locked Media Tower and its level requirement.<br>![Locked Location Modal](images/scr-map-04.png) |

---

### UC-LES-01 - Complete Lesson
*Performed by: Lê Trần Nguyên Ngọc | Reviewed by: Huỳnh Thanh Phúc | Edited by: Lê Trần Nguyên Ngọc*

**Implementation scope:** Supported for single-choice Listening and Reading lessons (`FG04`), including R2/same-origin media preflight, protected attempt media routes, saved responses, and active-attempt Birdie restriction. Free-text extended question formats remain planned.

**Actors:** Learner  
**Description:** Allows a Learner to practice a curated TOEIC Listening or Reading lesson in a distraction-free interface and then submit their attempt for grading.  
**Trigger:** The Learner selects an available lesson from a Map Location (`UC-MAP-02`), Study Plan, or Recommended Lessons list.

**Preconditions:**

1. The Learner is authenticated in an active session (`<<include>> Authenticate User`).
2. The selected lesson is `Published`, accessible to the Learner, and its required questions and media assets (audio or reading passage) are available.

**Basic Flow:**

1. The Learner opens an available lesson.
2. The system loads the lesson's static instructions, media/passage content, and question set in a clean, distraction-free Lesson Player interface, strictly disabling Birdie AI assistance.
3. For each question, the Learner reviews the audio (Listening) or passage (Reading) and interacts with the appropriate answer control:
   - **Multiple Choice / Selectable Answers (Implemented in current build):** Selects one option (e.g., A, B, C, or D), covering Listening Parts 1–4 and Reading Parts 5–7 (including Part 5 sentence completion as shown in `SCR-LES-02`).
   - **Extended Formats (Planned / Optional Rollout):** Free-text **Fill in the Blanks**, **Error Identification**, and **Matching** interactions where enabled by the lesson schema.
4. The Learner navigates between questions and reviews their entered responses.
5. When finished, the Learner initiates submission (`<<include>> UC-LES-02 - Submit Lesson Attempt`).

**Alternative Flows:**

- **2a - Audio or Content Fails to Load:** If a Listening audio file, passage, or question payload fails to load, the system displays an error notice with a retry or exit option and does not mark the lesson as completed.
- **3a - Save Vocabulary During Eligible Practice:** During an eligible non-restricted practice lesson, the Learner may optionally highlight/select a word to save it to their vocabulary notebook (`<<extend>> UC-VOC-01`).
- **4a - Learner Leaves Before Submission:** If the Learner navigates away or closes the lesson before submitting, the system prompts for confirmation; no completed attempt is recorded (draft/resume behavior follows team configuration).
- **4b - Attempt to Access AI During Active Lesson:** Birdie AI controls are hidden/disabled during the active attempt; any unauthorized client request to the AI explanation endpoint for an unsubmitted attempt is rejected by the server.

**Postconditions:**

- **Success:** All responses are prepared and handed off to `UC-LES-02 - Submit Lesson Attempt` for grading and persistence.
- **Failure / Minimal Guarantee:** Opening or exiting a lesson early does not falsely record completion or grant XP.

**Special Requirements:**

- **Distraction-Free Learning UI:** Learning content (audio player, reading passage, question text, and answer controls) must take visual priority; story text and gamification animations must never obscure or interfere with answering questions.
- **AI Disabled During Active Attempt:** Birdie AI must not appear or accept requests while the Learner is actively answering lesson questions.
- **Static Instructions:** Lesson instructions and question-type prompts must be rendered from static data without calling AI APIs.

**Prototype Screens:**

| Screen ID | Flow / Step | Description | Screenshot |
|:---|:---|:---|:---|
| SCR-LES-01 | Basic 1–3 | Lesson Player showing Multiple Choice & Listening audio controls (distraction-free, AI disabled) | **Local app** · Part 2 Listening question with multiple-choice options. This fixture has no playable audio URL.<br>![Lesson Player Multiple Choice](images/scr-les-01.png) |
| SCR-LES-02 | Basic 3 | Lesson Player UI for Reading Part 5 sentence completion (selectable options in current build) | **Local app** · Part 5 sentence completion using selectable answers.<br>![Lesson Player Multi-Format](images/scr-les-02.png) |
| SCR-LES-03 | Alternative 2a, 4a | Audio/media load failure state and exit-without-submitting confirmation modal | **Prototype** · Lesson exit confirmation.<br>![Lesson Load Error and Exit](images/scr-les-03.png) |

---

### UC-LES-02 - Submit Lesson Attempt
*Performed by: Lê Trần Nguyên Ngọc | Reviewed by: Huỳnh Thanh Phúc | Edited by: Lê Trần Nguyên Ngọc*

**Implementation scope:** Supported (`FG04`, `FG05`). Submit grades pinned attempt answers server-side and stores the result and eligible lesson EXP award (capped at one per learner and lesson) in one transaction; repeated submissions return the saved result without duplicating EXP.

**Actors:** Learner  
**Description:** Validates a Learner's lesson responses, grades the attempt on the server against stored answer keys, persists the attempt, and updates lesson completion and progress metrics.  
**Trigger:** Included automatically when the Learner clicks "Submit" at the end of `UC-LES-01 - Complete Lesson`.

**Preconditions:**

1. The Learner is authenticated and has an active lesson attempt in progress.
2. The assessment grading service and database are available.

**Basic Flow:**

1. The Learner clicks "Submit" to finalize their lesson responses.
2. The system checks whether all questions have been answered according to the configured submission rule.
3. The system sends the Learner's responses to the server for grading against the securely stored answer keys.
4. The system calculates the attempt score, item-level correctness, and eligible XP/progress updates.
5. The system persists the submitted attempt, graded breakdown, and updated learner progress (`<<include>> Save Attempt and Update Progress`).
6. The system confirms successful submission and transitions the Learner to view the attempt result (`UC-LES-03`).

**Alternative Flows:**

- **2a - Incomplete Answers:** If one or more questions are unanswered, the system highlights the unanswered items and either requests completion or asks the Learner to confirm partial submission according to the agreed submission rule.
- **3a - Duplicate Submission:** If the Learner triggers submission multiple times (e.g., double-click or network retry), the system detects the duplicate request using an attempt/idempotency key and avoids duplicate grading or duplicate XP awards.
- **5a - Grading or Persistence Failure:** If server grading or database persistence fails, the system preserves the Learner's entered answers on the client where possible, displays an error message offering retry, and does not claim the attempt was saved.

**Postconditions:**

- **Success:** The graded attempt is marked as `Submitted`, stored in the database, linked to the Learner's progress/XP, and unlocked for post-submission review.
- **Failure / Minimal Guarantee:** No partial or unsaved attempt is marked as completed, and no duplicate XP or progress records are created.

**Special Requirements:**

- Answer grading must occur strictly on the server side; correct answer keys must never be exposed in client-side payloads prior to submission.
- Submission endpoints must be idempotent to prevent duplicate XP or progress corruption.

**Prototype Screens:**

| Screen ID | Flow / Step | Description | Screenshot |
|:---|:---|:---|:---|
| SCR-LES-04 | Basic 1–2, Alt 2a | Submit confirmation modal with unanswered-questions warning | **Local app** · Final question and submission button with the unanswered count when applicable.<br>![Submit Lesson Confirmation](images/scr-les-04.png) |
| SCR-LES-05 | Alternative 5a | Submission/save failure error banner with retry button | **Local app** · Uncertain submission and Check server status after blocking the submit request in the browser.<br>![Submit Failure Retry](images/scr-les-05.png) |

---

### UC-LES-03 - View Attempt Result
*Performed by: Lê Trần Nguyên Ngọc | Reviewed by: Huỳnh Thanh Phúc | Edited by: Lê Trần Nguyên Ngọc*

**Implementation scope:** Supported (`FG04`). Submitted result review, static explanations, attempt reward receipts, and contextual vocabulary saving (`UC-VOC-01`) are active; Birdie AI assistance (`UC-AI-01`) is available when provider and quota settings are valid.

**Actors:** Learner  
**Description:** Allows a Learner to review their graded lesson attempt after submission, inspect correct/incorrect answers alongside curated static explanations, and optionally request contextual AI explanation for specific questions.  
**Trigger:** Displayed after a successful lesson submission (`UC-LES-02`), or opened later by the Learner from their Progress/Attempt History.

**Preconditions:**

1. The Learner is authenticated in an active session (`<<include>> Authenticate User`).
2. The target lesson attempt has been successfully submitted and persisted, and belongs to the authenticated Learner.

**Basic Flow:**

1. The Learner opens the Attempt Result / Review screen for a submitted lesson attempt.
2. The system verifies ownership and confirms that the attempt status is `Submitted`.
3. The system retrieves the attempt summary (score, accuracy, XP earned) and item-level breakdown (question text, Learner's selected/entered answer, correct answer, and curated static explanation).
4. The system displays the result overview and allows the Learner to inspect each question's feedback.
5. For any reviewed question, the Learner may optionally select "Ask Birdie AI to Explain" (`<<extend>> UC-AI-01`) or save an unfamiliar word/phrase to the Vocabulary Notebook (`<<extend>> UC-VOC-01`, matching Diagram 2).
6. The Learner may return to the Featherport Map, retry the lesson, or proceed to the next recommended activity.

**Alternative Flows:**

- **2a - Attempt Not Yet Submitted or Unauthorized:** If a request attempts to view results for an unsubmitted attempt or an attempt belonging to another user, the system denies access on the server side and does not expose answer keys.
- **3a - Result Retrieval Failure:** If the system fails to load the saved attempt breakdown due to a server or network error, the system displays an error notice with a retry option.
- **4a - Static Explanation Missing:** If a question does not have a static explanation authored, the system still displays the Learner's answer and the correct answer cleanly without breaking the review layout.

**Postconditions:**

- **Success:** The Learner reviews their graded performance and static explanations; viewing results does not alter past attempt scores or XP.
- **Failure / Minimal Guarantee:** Answer keys are never disclosed for unsubmitted or unauthorized attempts.

**Special Requirements:**

- Static explanations must be displayed directly from the database without invoking external AI APIs.
- The "Ask Birdie AI to Explain" option must only be enabled on this post-submission review screen.

**Prototype Screens:**

| Screen ID | Flow / Step | Description | Screenshot |
|:---|:---|:---|:---|
| SCR-LES-06 | Basic 1–5 | Attempt Result & Review screen showing score, answer comparison, static explanation, and "Ask AI" button | **Local app** · Graded lesson result, answer review, and static feedback.<br>![Attempt Result Review](images/scr-les-06.png) |
| SCR-LES-07 | Alternative 2a, 3a | Unauthorized/unsubmitted access error and result retrieval failure state | **Local app** · Attempt lookup error with Retry for a missing attempt.<br>![Attempt Result Errors](images/scr-les-07.png) |

---

### UC-PRG-01 - View Progress and Study Plan
*Performed by: Tạ Đức Dũng | Reviewed by: Lê Trần Nguyên Ngọc | Edited by: Tạ Đức Dũng*

**Implementation scope:** Cumulative EXP, Journey Level (`Lv1` at 0 EXP through `7,500 EXP`), rank, submitted attempt history (`/progress/me/history`), attempt reward receipts (`/attempts/{attemptID}/reward`), and TOEIC Part accuracy/chip state are supported (`FG05`). Vision `Assigned Level` EXP gating depends on full Placement parity (`FR-FG05-007`), streak persistence requires verification (`FR-FG05-014`), and advanced personalized-plan generation is outside core MVP.

**Actors:** Learner  
**Description:** Allows an authenticated Learner to track their completed lessons, XP, skill/part-level performance, and overall study plan progress toward their target TOEIC score.  
**Trigger:** The Learner opens the Progress Dashboard or Profile view from the main navigation bar.

**Preconditions:**

1. The Learner is authenticated in an active session (`<<include>> Authenticate User`).
2. Only progress and attempt records belonging to the authenticated Learner may be retrieved.

**Basic Flow:**

1. The Learner opens the Progress and Study Plan view.
2. The system retrieves the Learner's profile goals, saved lesson/assessment attempts, completion history, XP, and skill/part-level statistics.
3. The system displays the Learner's progress summary (completed lessons, XP, Listening vs. Reading accuracy, and current internal level/score band) along with their study-plan milestones.
4. When study-plan recommendations are available, the system presents a section or link to view recommended next lessons (`<<extend>> UC-PRG-02`).
5. The Learner may inspect past attempt records to open their detailed review (`UC-LES-03`) or navigate back to the Learning Map.

**Alternative Flows:**

- **2a - No Learning History:** If the Learner has not yet completed any lessons or assessments, the system displays a clear empty state ("No completed activities yet") rather than fabricated progress data, and offers a shortcut to start learning.
- **2b - Retrieval Failure:** If the progress service or database fails to load records, the system reports the error with a retry option and does not present stale cached data as current without clear indication.
- **4a - Insufficient Information for Study Plan:** If the Learner has not completed the Placement Test or enough lessons to compute personalized insights, the system explains that detailed recommendations are limited and does not invent diagnostic results.

**Postconditions:**

- **Success:** The Learner views only their own authorized progress metrics and study plan; viewing progress does not modify any historical scores or XP.
- **Failure / Minimal Guarantee:** No unauthorized, fabricated, or silently stale progress data is displayed.

**Special Requirements:**

- Internal proficiency levels, XP, and estimated score bands must be clearly labeled as internal progress indicators, not official TOEIC scores.
- Progress calculations (part-level accuracy, streaks, XP totals) must be derived strictly from verified submitted attempts—never manually edited by Administrators.

**Prototype Screens:**

| Screen ID | Flow / Step | Description | Screenshot |
|:---|:---|:---|:---|
| SCR-PRG-01 | Basic 1–5 | Progress Dashboard showing XP, skill/part breakdown, study plan, and recent attempt history | **Local app** · Hero dashboard with diagnostic result, study goal, and part-level accuracy after submission.<br>![Progress and Study Plan](images/scr-prg-01.png) |
| SCR-PRG-02 | Alternative 2a–2b | Empty progress state for new learners and data retrieval error banner | **Local app** · New learner dashboard before any diagnostic or graded practice.<br>![Progress Empty and Error](images/scr-prg-02.png) |

---

### UC-PRG-02 - View Recommended Lessons
*Performed by: Tạ Đức Dũng | Reviewed by: Lê Trần Nguyên Ngọc | Edited by: Tạ Đức Dũng*

**Implementation scope:** Basic deterministic recommendations (`/progress/me/recommendations`, surfaced in `F5` and `F2` Current Gig) and starter fallback states are supported (`FR-FG05-012`–`013`). Full personalization incorporating study availability remains partial (`FR-FG05-011`).

**Actors:** Learner  
**Description:** Presents a prioritized list of recommended TOEIC lessons tailored to the Learner's evaluated score band, weak areas from the Placement Test or recent attempts, and target goal.  
**Trigger:** Triggered from the Progress and Study Plan view (`<<extend>> UC-PRG-01`) when recommendation data is available, or from the Learner's home/dashboard shortcut.

**Preconditions:**

1. The Learner is authenticated in an active session (`<<include>> Authenticate User`).
2. Published lessons tagged with score bands and TOEIC Parts exist in the system.

**Basic Flow:**

1. The Learner opens or views the Recommended Lessons section within the Progress/Study Plan screen.
2. The system evaluates available learner signals (Placement Test weak areas, current score band, recent lesson accuracy, and target goal) using the agreed recommendation rules.
3. The system selects matching published lessons and displays each recommendation with its title, TOEIC Part, score band, associated Featherport Location, and a brief reason (e.g., "Recommended to improve Part 5 Grammar").
4. The Learner selects a recommended lesson to launch it directly (`UC-LES-01`).

**Alternative Flows:**

- **2a - Insufficient Learner Data:** If the Learner has neither a Placement Test result nor prior lesson attempts, the system displays starter/default recommendations aligned with their stated goal (or prompts them to take the Placement Test) without claiming a diagnostic result exists.
- **2b - Recommendation Service Failure:** If the recommendation calculation or data fetch fails, the system reports temporary unavailability and allows the Learner to browse lessons manually via the Featherport Map (`UC-MAP-01`).
- **4a - Recommended Lesson Unavailable:** If a listed lesson becomes unpublished or unavailable before the Learner clicks it, the system notifies the Learner, refreshes the recommendation list, and returns them to the Progress view.

**Postconditions:**

- **Success:** The Learner views relevant, available lesson recommendations and can launch a selected lesson directly.
- **Failure / Minimal Guarantee:** No fabricated diagnostic rationale is shown, and unavailable lessons cannot be launched.

**Special Requirements:**

- Recommendation logic must rely on transparent, deterministic rules (score band + weak areas) rather than unnecessary AI API calls.
- Recommended lessons must strictly reference `Published` content.

**Prototype Screens:**

| Screen ID | Flow / Step | Description | Screenshot |
|:---|:---|:---|:---|
| SCR-PRG-03 | Basic 1–4 | Recommended Lessons card list with score band tags, Map Location badge, and "Start Lesson" CTA | **Local app** · Current Gig recommendation in the map mission panel.<br>![Recommended Lessons](images/scr-prg-03.png) |
| SCR-PRG-04 | Alternative 2a, 4a | Starter fallback state (no placement data yet) and unavailable-lesson refresh notice | **Local app** · Starter learner sees a suggested training gig before diagnosis.<br>![Recommended Lessons Fallback](images/scr-prg-04.png) |

## 3.4. Vocabulary, Quest, AI, and Mock Test (FG07–FG10)
*Performed by: Tạ Đức Dũng | Reviewed by: Lê Trần Nguyên Ngọc | Edited by: Lê Trần Nguyên Ngọc*

---

### UC-VOC-01 - Save and Manage Vocabulary
*Performed by: Tạ Đức Dũng | Reviewed by: Lê Trần Nguyên Ngọc | Edited by: Lê Trần Nguyên Ngọc*

**Implementation scope:** Learners can save, search, view and delete entries. The Notebook exposes keyword search and the API supports source-lesson filtering. Editing existing entries is planned.

**Actors:** Learner  
**Description:** Allows an authenticated Learner to save an unfamiliar English word or phrase encountered during an eligible learning activity or post-submission review into their personal vocabulary notebook, and to search, filter, inspect, edit personal notes, and delete saved vocabulary entries (`FR-FG09-005`).  
**Trigger:** The Learner selects a word/phrase and clicks "Save to Vocabulary" during an eligible lesson (`<<extend>> UC-LES-01`) or post-submission review, or opens the Vocabulary Notebook (`/vocabulary`) to search, edit, or delete saved entries.

**Preconditions:**

1. The Learner is authenticated in an active session (`<<include>> Authenticate User`).
2. The vocabulary service and database are available.
3. For saving from learning content, the Learner is in an eligible practice lesson or post-submission review screen (not an active restricted assessment such as Placement Test, Zone Trial, or Mock Test).

**Basic Flow - Save Vocabulary:**

1. The Learner highlights or selects a word/phrase from the learning content and chooses "Save Vocabulary".
2. The system displays a compact save form pre-filled with the word/phrase, static dictionary meaning (from local/static data, without calling AI), source sentence/context, and lesson reference.
3. The Learner optionally edits or adds a personal study note and confirms saving.
4. The system validates the word data and checks whether the normalized word already exists in the Learner's notebook.
5. The system saves the vocabulary entry with its initial spaced-repetition review state to the Learner's personal notebook.
6. The system displays a confirmation toast/indicator showing the word has been saved.

**Alternative Flows:**

- **1a - Search and Filter Saved Vocabulary (`FR-FG09-005`):** From the Vocabulary Notebook, the Learner enters search keywords (word or meaning) or filters by source lesson. The system queries only the authenticated Learner's active entries and displays matching results (or an empty-search state if none match).
- **1b - Edit Saved Vocabulary Entry (Planned, `FR-FG09-005`):** From the Vocabulary Notebook detail view, the Learner edits the personal study note or custom meaning/context of an existing entry and submits. The system validates ownership and input length, persists the updated entry, and displays a confirmation message.
- **1c - Delete Saved Vocabulary Entry (`FR-FG09-005`):** From the Vocabulary Notebook list or detail view, the Learner selects "Delete" on an entry and confirms removal. The system verifies ownership, removes (or soft-deletes, preserving historical review logs) the entry from the active notebook, and updates the list immediately.
- **4a - Duplicate Word Already Saved:** If the normalized word/phrase already exists in the Learner's notebook, the system rejects duplicate creation (`409 Conflict`), notifies the Learner, and offers to view or update the existing entry instead.
- **4b - Invalid or Empty Data:** If the word/phrase is empty, exceeds length limits, or contains invalid characters, the system blocks saving/editing and displays a validation message.
- **5a - Save, Edit, or Delete Failure:** If the database or vocabulary service fails to persist the operation, the system displays an error message offering a retry and leaves the previous saved state intact.

**Postconditions:**

- **Success:** Saved, edited, or deleted vocabulary entries are accurately persisted and owned exclusively by the authenticated Learner.
- **Failure / Minimal Guarantee:** No corrupted, duplicate, or unauthorized vocabulary change is persisted.

**Special Requirements:**

- Basic dictionary lookup and definitions must use static/curated dictionary data and must not invoke external AI APIs.
- All create, search, edit, and delete operations must strictly enforce server-side learner ownership.
- Saving and managing vocabulary is independent from spaced-repetition review (`UC-VOC-02`).

**Prototype Screens:**

| Screen ID | Flow / Step | Description | Screenshot |
|:---|:---|:---|:---|
| SCR-VOC-01 | Basic 1–3 | Save Vocabulary popover/modal showing pre-filled word, static meaning, context, and note input | **Prototype** · Vocabulary phrase card inside the lesson with meaning and context.<br>![Save Vocabulary Modal](images/scr-voc-01.png) |
| SCR-VOC-02 | Alternative 1a–1c, 4a, 5a | Search, removal, duplicate notice and editing design | **Design prototype** · Includes the planned note editor and retry state.<br>![Notebook search and planned editing](images/scr-voc-02.png) |

---

### UC-VOC-02 - Review Saved Vocabulary
*Performed by: Tạ Đức Dũng | Reviewed by: Lê Trần Nguyên Ngọc | Edited by: Tạ Đức Dũng*

**Implementation scope:** Supported (`FG09`, `FR-FG09-006`–`010`). Due-queue lookup, flashcard reveal, deterministic `sm2-v1` scheduling, transactional review history persistence, and review-event-ID replay are active (`/vocabulary/review`).

**Actors:** Learner  
**Description:** Allows an authenticated Learner to revisit words saved in their personal vocabulary notebook using flashcards or recall prompts, record their recall difficulty, and automatically update their next spaced-repetition review schedule.  
**Trigger:** The Learner opens the Vocabulary Notebook and selects "Start Review".

**Preconditions:**

1. The Learner is authenticated in an active session (`<<include>> Authenticate User`).
2. The vocabulary review service and database are available.

**Basic Flow:**

1. The Learner opens the Vocabulary Review screen.
2. The system queries the Learner's notebook and loads the queue of vocabulary items currently due for review.
3. The system presents the first due word as a flashcard / recall prompt (showing the word and optional source context, hiding the meaning until revealed).
4. The Learner reveals the meaning/note and selects a recall difficulty rating (e.g., Again, Hard, Good, Easy).
5. The system computes the next review interval deterministically (`sm2-v1`) according to the agreed spaced-repetition scheduling rule and stores a review event and the updated due date in one transaction, using the request's review event ID.
6. The system advances to the next due item and repeats steps 3–5 until the review queue is completed.
7. The system displays a session completion summary showing the number of reviewed words.

**Alternative Flows:**

- **2a - Empty Review Queue:** If the Learner has no saved words or no words currently due for review, the system displays an appropriate empty state (e.g., "All caught up for today" or "No saved words yet") and offers an option to browse saved words or return to lessons.
- **3a - Missing Context or Audio:** If a saved word's optional context snippet or audio pronunciation is unavailable, the system indicates the missing asset cleanly and still allows the Learner to review the word and meaning.
- **4a - Review Session Interrupted:** If the Learner exits or loses connection mid-session, only the items already submitted and persisted in step 5 remain recorded; remaining items stay in the due queue for later review.
- **5a - Save Failure:** If the system fails to persist a recall rating, it notifies the Learner, offers a retry, and does not claim the review state was updated.
- **5b - Replayed Rating:** A retry for the same rating reuses its review event ID. The API returns the recorded outcome without advancing the schedule twice (`FR-FG09-010`).

**Postconditions:**

- **Success:** Each completed recall rating is persisted, and each reviewed word's next due date is updated accurately according to the spaced-repetition rule.
- **Failure / Minimal Guarantee:** Unsaved or interrupted review actions do not corrupt existing vocabulary records or falsely mark unreviewed words as completed.

**Special Requirements:**

- Spaced-repetition interval calculations must be deterministic and computed by system logic without calling AI APIs.
- Only vocabulary items belonging to the authenticated Learner may be retrieved or updated.

**Prototype Screens:**

| Screen ID | Flow / Step | Description | Screenshot |
|:---|:---|:---|:---|
| SCR-VOC-03 | Basic 1–4 | Vocabulary flashcard review screen with reveal button and recall difficulty ratings | **Prototype** · Memory Chip flashcard and recall rating controls.<br>![Vocabulary Flashcard Review](images/scr-voc-03.png) |
| SCR-VOC-04 | Alternative 2a, 5a | Empty review queue state and save-failure retry alert | **Prototype** · Empty review queue after rating all nine sample flashcards.<br>![Vocabulary Review Empty and Error](images/scr-voc-04.png) |

---

### UC-QST-01 - Complete Quest or Zone Trial
*Performed by: Tạ Đức Dũng | Reviewed by: Lê Trần Nguyên Ngọc | Edited by: Tạ Đức Dũng*

**Implementation scope:** The U06 quest adapter requires development flags and its own local database. Release quest and trial flows with rewards and unlocks are planned.

**Actors:** Learner  
**Description:** Allows a Learner to accept and complete an educational quest or zone checkpoint trial in Featherport to earn XP rewards and unlock new map locations or zones.  
**Trigger:** The Learner selects an available quest or zone trial from a Featherport Location/NPC or the Quest Log.

**Preconditions:**

1. The Learner is authenticated in an active session (`<<include>> Authenticate User`).
2. The quest or zone trial is unlocked/eligible for the Learner, and its required learning activity and completion rules are available.

**Basic Flow:**

1. The Learner opens an available quest or zone trial and views its educational objective, pass criteria, and eligible rewards/unlocks.
2. The Learner launches the linked learning activity or zone checkpoint trial.
3. The Learner completes and submits the required activity (with Birdie AI disabled during active checkpoint trials).
4. The system evaluates the verified attempt result against the quest's configured completion and pass criteria.
5. The system persists the quest completion, awards eligible XP, and unlocks any associated map zone/location (`<<include>> Save Attempt and Update Progress`).
6. The system displays the quest completion outcome, earned rewards, and newly unlocked locations.

**Alternative Flows:**

- **3a - Activity Incomplete or Unsuccessful:** If the Learner exits early or does not meet the pass threshold for the quest/trial, the system displays the current status/feedback, does not grant completion rewards or unlocks, and allows retry according to configured retry rules.
- **4a - Result Cannot Be Verified:** If the system cannot verify the underlying attempt result from the server, it reports the issue and does not mark the quest as complete.
- **5a - Save or Reward Update Failure:** If persisting quest progress or applying rewards/unlocks fails, the system rolls back the transaction to preserve a consistent state, reports the failure, and ensures retries do not duplicate rewards.
- **5b - Repeated Submission:** If the Learner submits an already completed quest or triggers a duplicate completion request, the system recognizes the prior completion and does not issue duplicate XP or rewards.

**Postconditions:**

- **Success:** The quest/trial is marked as completed, eligible XP and zone unlocks are persisted exactly once, and the Featherport Map reflects the new unlock state.
- **Failure / Minimal Guarantee:** No unearned reward or zone unlock is granted, and duplicate reward issuance is prevented.

**Special Requirements:**

- Quest completion checks and reward grants must be executed transactionally and idempotently on the server side.
- Zone trials that act as checkpoints must enforce distraction-free UI and disable AI assistance during the attempt.

**Prototype Screens:**

| Screen ID | Flow / Step | Description | Screenshot |
|:---|:---|:---|:---|
| SCR-QST-01 | Basic 1–2 | Quest / Zone Trial objective panel showing pass criteria and rewards | **Prototype** · Sector Trial entry in the Corpo Plaza timeline with question coverage and prerequisites.<br>![Quest Objective Panel](images/scr-qst-01.png) |
| SCR-QST-02 | Basic 6, Alt 3a | Quest completion reward modal and unsuccessful-attempt retry notice | **Prototype** · Locked trial notice requiring completion of all five gigs.<br>![Quest Outcome States](images/scr-qst-02.png) |

---

### UC-AI-01 - Ask Birdie AI for Explanations and Study Help
*Performed by: Tạ Đức Dũng | Reviewed by: Lê Trần Nguyên Ngọc | Edited by: Lê Trần Nguyên Ngọc*

**Implementation scope:** Birdie supports permitted study help, mistake explanations and suggestions when provider and quota settings are valid. The answering screen hides Birdie during an active lesson or Placement attempt. Supported tutoring pages remain usable, and the API accepts review requests only for eligible submitted records. Notebook and recall contexts are restricted.

**Actors:** Learner (Primary), External AI Service (Supporting)  
**Description:** Allows an authenticated Learner to interact with Birdie AI in permitted non-assessment contexts—specifically (1) requesting post-submission answer explanations for a reviewed question (`UC-LES-03` or `UC-MCK-02`), (2) asking permitted contextual TOEIC study/grammar questions outside active assessments (`FR-FG08-002`–`003`), and (3) receiving contextual practice recommendations based on recent mistakes (`FR-FG08-004`).  
**Trigger:** The Learner clicks "Ask Birdie AI to Explain" on a post-submission review screen (`<<extend>> UC-LES-03` or `<<extend>> UC-MCK-02`), or opens Birdie AI from an eligible non-assessment screen (e.g., World Map or Progress Dashboard).

**Preconditions:**

1. The Learner is authenticated in an active session (`<<include>> Authenticate User`).
2. The Learner is **not** currently in an active Placement Test, Lesson, Zone Trial, or Mock Test.
3. For post-submission explanations, the target attempt has `Submitted` status, belongs to the authenticated Learner, and contains the selected question.
4. The External AI Service integration is configured and available (scheduled for PA5 runtime delivery). *(Codebase continuation note: conditional `Groq` integration is wired in `B5` and `F6` behind `/api/birdie/availability` provider and quota configuration; see `Implementation scope` above.)*

**Basic Flow - Post-Submission Answer Explanation:**

1. The Learner opens the post-submission review screen for a submitted lesson (`UC-LES-03`) or mock test (`UC-MCK-02`).
2. The Learner selects a specific question and clicks "Ask Birdie AI to Explain" (optionally choosing a focused follow-up prompt such as "Why is my answer wrong?").
3. The system validates on the server side that the attempt belongs to the authenticated Learner and has `Submitted` status.
4. The system retrieves the permitted question context from the database: question prompt, answer options, correct answer key, the Learner's submitted answer, and any curated static explanation.
5. The system strips unnecessary personal data (PII) and sends only the permitted educational context to the External AI Service.
6. The External AI Service generates and returns a contextual explanation.
7. The system validates the response format/safety, displays the explanation in the review panel clearly labeled as **AI-generated**, and logs the request status according to privacy policy.

**Alternative Flows:**

- **1a - Permitted Contextual Study Help (`FR-FG08-002`–`003`):** Outside active assessments (e.g., on the World Map or Progress Dashboard), the Learner asks Birdie AI a TOEIC grammar, listening strategy, or study question. The system verifies no active assessment lock applies, strips PII, forwards the permitted study prompt to the External AI Service, and displays the **AI-generated** guidance.
- **1b - AI Practice Recommendation (`FR-FG08-004`):** From a post-submission review or Progress screen, the Learner asks Birdie AI what to practice next. The system passes only permitted summary context (recent mistake categories and available published lesson tags) to the External AI Service and displays labeled **AI-generated** practice suggestions referencing existing published lessons.
- **3a - Active Assessment or Attempt Not Yet Submitted:** If a request originates during an active assessment or references an unsubmitted attempt, the system rejects the request on the server side, does not call the External AI Service, and displays a policy notice stating that Birdie AI is disabled during active assessments.
- **3b - Unauthorized Attempt Ownership:** If the Learner attempts to request an AI explanation for another user's attempt, the system denies access via server-side authorization without calling the External AI Service.
- **4a - Incomplete Question Context:** If required question data or attempt details are missing or corrupted, the system does not call the External AI Service and informs the Learner that an AI explanation cannot be generated for this item.
- **6a - AI Service Timeout, Quota Exhausted, or Provider Error:** If the External AI Service times out, reaches its rate/quota limit, or returns an error, the system reports temporary AI unavailability, displays the curated static explanation as a fallback (if available), and does not count the failure as a successful AI response.
- **7a - Unsafe or Malformed AI Response:** If the returned content fails safety moderation or format validation, the system withholds the raw response, displays a safe fallback message along with the static explanation, and logs the incident.

**Postconditions:**

- **Success:** A contextual, clearly labeled AI-generated explanation, study tip, or practice recommendation is displayed to the Learner; the AI never alters attempt scores, answer keys, or learner progress.
- **Failure / Minimal Guarantee:** Restricted or unsubmitted answers are never leaked; fallback static explanations remain accessible if the AI provider fails.

**Special Requirements:**

- **Strict Assessment Guard:** Birdie AI must never operate or accept requests while a Learner is actively taking a Placement Test, Lesson, Zone Trial, or Mock Test.
- **Notebook and Recall Context Restriction (Codebase Alignment):** Birdie AI is also restricted inside Vocabulary Notebook and recall review contexts (`FR-FG08-002`, `Software_Architecture.md` `B5`), and conversation state clears upon entering restricted modes.
- **API Cost Optimization:** External AI APIs must not be invoked for fixed/static tasks such as dictionary lookups, test instructions, or standard system notifications.
- **Privacy & Security:** Strip unnecessary personal data before calling external providers, protect API credentials on the server side, and ensure AI responses cannot modify database scores or progress.
- **Observability:** Log AI request status (success, timeout, rejected, moderated) in compliance with privacy policies.

**Prototype Screens:**

| Screen ID | Flow / Step | Description | Screenshot |
|:---|:---|:---|:---|
| SCR-AI-01 | Basic 1–2, 7; Alt 1a–1b | Birdie AI explanation and contextual study help drawer with "AI-generated" label | **Prototype** · Birdie chat with scripted sample explanations.<br>![AI Explanation Drawer](images/scr-ai-01.png) |
| SCR-AI-02 | Alternative 3a, 6a, 7a | AI unavailable / quota fallback state displaying curated static explanation | **Prototype** · Birdie chat with scripted battery depletion response.<br>![AI Fallback and Error States](images/scr-ai-02.png) |

---

### UC-MCK-01 - Take Mock Test
*Performed by: Tạ Đức Dũng | Reviewed by: Lê Trần Nguyên Ngọc | Edited by: Tạ Đức Dũng*

**Implementation scope:** The timed Mock Test is planned. The sample screens illustrate the required workflow.

**Actors:** Learner  
**Description:** Allows an authenticated Learner to take a timed TOEIC-style Mock Test (distinct from the initial Placement Test) under exam-like conditions with AI assistance strictly disabled, and submit the attempt for grading.  
**Trigger:** The Learner selects an available Mock Test from the Mock Test menu.

**Preconditions:**

1. The Learner is authenticated in an active session (`<<include>> Authenticate User`).
2. A reviewed Mock Test question bank (Listening audio and Reading passages/questions) and the assessment service are available.
3. The actual coverage of the Mock Test (full 200-question or partial mock scope) is explicitly stated.

**Basic Flow:**

1. The Learner selects an available Mock Test.
2. The system displays static exam instructions, explicit scope/coverage (e.g., partial or full TOEIC L&R), question count, and time limit without calling AI APIs.
3. The Learner starts the Mock Test; the system initializes the countdown timer, loads questions and media in a distraction-free exam layout, and strictly disables Birdie AI and in-exam hints.
4. The Learner listens to audio, reads passages, answers questions, and navigates across available items within the time limit.
5. The Learner clicks "Submit Mock Test" and confirms submission.
6. The system grades the attempt on the server using the agreed TOEIC-style internal scoring rules and persists the attempt and score breakdown (`<<include>> Save Attempt and Update Progress`).
7. The system confirms submission and offers immediate transition to review the Mock Test result (`UC-MCK-02`).

**Alternative Flows:**

- **4a - Time Expires:** When the countdown timer reaches zero, the system automatically ends the timed session and submits recorded answers according to the agreed timeout rule; unanswered items are scored according to the documented scoring rule.
- **4b - Learner Attempts to Request Hint or AI:** All hint and Birdie AI controls are disabled during the Mock Test; any unauthorized API call attempting to retrieve answers or AI help for an active Mock Test is blocked on the server.
- **4c - Audio, Network, or Session Interruption:** If audio fails to load or network connectivity drops during the exam, the system notifies the Learner and applies the agreed pause/resume/reconnection policy; no corrupted or unsubmitted session is falsely marked as completed.
- **5a - Unanswered Questions on Submit:** If the Learner submits with unanswered items before time expires, the system displays a summary of unanswered question numbers and asks for confirmation without fabricating answers.
- **6a - Grading or Save Failure:** If server grading or database persistence fails, the system reports the error, retains local responses for retry where possible, and does not present an unsaved result as recorded.

**Postconditions:**

- **Success:** The timed Mock Test attempt and its internal score breakdown are persisted in the database as `Submitted` and unlocked for post-submission review.
- **Failure / Minimal Guarantee:** No in-exam hint or answer key is disclosed, and no unsaved attempt is reported as recorded.

**Special Requirements:**

- **Terminology Consistency:** Always refer to timed TOEIC practice exams as `Mock Test`, strictly distinct from the onboarding `Placement Test`.
- **Internal Score Labeling:** Mock Test scores (whether partial or full) must be clearly labeled as internal practice estimates, not official ETS TOEIC scores.
- **Distraction-Free Exam Mode:** Gamification animations and story elements must be suppressed during the Mock Test.

**Prototype Screens:**

| Screen ID | Flow / Step | Description | Screenshot |
|:---|:---|:---|:---|
| SCR-MCK-01 | Basic 1–2 | Lobby with coverage, question count and timing rules | **Design prototype** · Clearly marked partial mock with illustrative coverage and duration.<br>![Mock Test lobby](images/scr-mck-01.png) |
| SCR-MCK-02 | Basic 3–4 | Distraction-free timed Mock Test interface with countdown timer and question navigator (AI disabled) | **Prototype** · Sample Listening exam with countdown and question navigator.<br>![Mock Test Active Exam](images/scr-mck-02.png) |
| SCR-MCK-03 | Alternative 4a, 4c, 5a | Timeout auto-submit notice, unanswered-items confirmation modal, and connection-loss alert | **Prototype** · Quit test confirmation in the timed sample.<br>![Mock Test Alerts](images/scr-mck-03.png) |

---

### UC-MCK-02 - Review Mock Test Result
*Performed by: Tạ Đức Dũng | Reviewed by: Lê Trần Nguyên Ngọc | Edited by: Tạ Đức Dũng*

**Implementation scope:** The mock result and review workflow is planned.

**Actors:** Learner (Primary), External AI Service (Supporting, if AI explanation is requested via `UC-AI-01`)  
**Description:** Allows a Learner to review their submitted Mock Test performance, inspect internal Listening and Reading score breakdowns by TOEIC Part, study mistakes with curated static explanations, and optionally request AI explanations.  
**Trigger:** Offered automatically after submitting a Mock Test (`UC-MCK-01`), or opened later from the Learner's Progress/Mock Test History.

**Preconditions:**

1. The Learner is authenticated in an active session (`<<include>> Authenticate User`).
2. A submitted and persisted Mock Test attempt belonging to the authenticated Learner exists.

**Basic Flow:**

1. The Learner opens the Mock Test Result & Review screen for a submitted attempt.
2. The system verifies ownership and confirms that the attempt status is `Submitted`.
3. The system retrieves the internal score summary (Listening score, Reading score, total internal estimate, and accuracy per TOEIC Part) along with explicit coverage labeling (full vs. partial mock).
4. The system displays the performance dashboard and an item-by-item review list highlighting incorrect and unanswered questions alongside correct answers and static explanations.
5. The Learner filters or selects specific questions to review mistakes and study static explanations.
6. For any question, the Learner may optionally request a deeper contextual explanation from Birdie AI (`<<extend>> UC-AI-01`) or save an unfamiliar word (`UC-VOC-01`).

**Alternative Flows:**

- **2a - Unsubmitted or Unauthorized Attempt:** If a request attempts to access results for an in-progress Mock Test or another user's attempt, the system denies access on the server side and protects answer keys.
- **3a - Result Retrieval Failure:** If the system cannot retrieve the stored Mock Test breakdown due to a server or network error, it reports the error with a retry option and does not fabricate scores.
- **4a - Partial Mock Coverage:** If the reviewed attempt was a partial Mock Test, the system prominently labels the actual tested parts/question count and reiterates that the score is an internal estimate rather than an official TOEIC score.

**Postconditions:**

- **Success:** The Learner reviews their authorized Mock Test breakdown and static/AI explanations; reviewing does not alter stored scores or attempt records.
- **Failure / Minimal Guarantee:** Answer keys and results of unsubmitted or unauthorized attempts are never exposed.

**Special Requirements:**

- Static explanations and score breakdowns must load directly from the database without calling external AI APIs.
- AI explanation is strictly optional and triggered only per question after submission via `UC-AI-01`.

**Prototype Screens:**

| Screen ID | Flow / Step | Description | Screenshot |
|:---|:---|:---|:---|
| SCR-MCK-04 | Basic 1–4 | Internal score, answered and unanswered counts, with covered-Part breakdown | **Design prototype** · Sample partial result and review link.<br>![Mock Test result](images/scr-mck-04.png) |
| SCR-MCK-05 | Basic 5–6 | Mistake review with the selected answer, correct answer and explanation | **Design prototype** · Submitted question review.<br>![Mock Test mistake review](images/scr-mck-05.png) |

---

## 3.5. Shared Included Use Cases (System Sub-Flows)
*Performed by: Lê Trần Nguyên Ngọc | Reviewed by: Huỳnh Thanh Phúc | Edited by: Lê Trần Nguyên Ngọc*

*(Included to ensure 100% consistency between the Mermaid Use-Case Diagrams and the Specification list.)*

---

### UC-SYS-01 - Authenticate User
*Performed by: Lê Trần Nguyên Ngọc | Reviewed by: Huỳnh Thanh Phúc | Edited by: Lê Trần Nguyên Ngọc*

**Implementation scope:** Supported (`FR-FG01-011`, `014`–`016`). Server middleware (`B1`) verifies opaque session cookies, active account status, role permissions, record ownership, and cross-origin mutation rules.

**Actors:** Authenticated User (Learner, Administrator — via calling use cases)  
**Description:** Reusable security sub-flow (`<<include>>`) that verifies an actor's active session token/cookie and role-based permissions on the server before permitting access to any protected use case.  
**Trigger:** Invoked automatically whenever a user initiates a protected use case (`UC-ACC-05`, `UC-ADM-01`, `UC-ADM-02`, `UC-ONB-01`, `UC-PLC-01`, `UC-PLC-02`, etc.).

**Preconditions:**

1. The actor initiates a request to a protected route or API endpoint.
2. The authentication and session validation middleware is operational.

**Basic Flow:**

1. The system receives a request containing the actor's session credential (cookie/token).
2. The system resolves the opaque session credential, verifies expiration and revocation, and checks that the account is active.
3. The system checks that the authenticated user's role (`Learner` or `Administrator`) has permission for the requested action.
4. The system attaches the verified user identity and role to the request context and allows the calling use case to proceed.

**Alternative Flows:**

- **2a - Missing, Invalid, or Expired Session:** The system rejects the request (`401 Unauthorized`), clears stale client session state, and redirects the user to `UC-ACC-02 - Log In`.
- **2b - Account Locked Mid-Session:** If the account was locked by an Administrator since login, the system immediately invalidates the session, denies access, and notifies the user.
- **3a - Insufficient Role Permission:** If the authenticated user's role is not authorized for the target action (e.g., a Learner calling an Admin endpoint), the system returns `403 Forbidden` and blocks execution.

**Postconditions:**

- **Success:** The actor's identity and role authorization are verified for the current request.
- **Failure / Minimal Guarantee:** Protected operations and data remain inaccessible to unauthenticated or unauthorized requests.

**Special Requirements:**

- All authorization checks must be enforced on the server side; client-side route guards alone are insufficient.

**Prototype Screens:**

| Screen ID | Flow / Step | Description | Screenshot |
|:---|:---|:---|:---|
| SCR-SYS-01 | Alternative 2a, 3a | Session-expired redirect banner and `403 Access Denied` screen | **Local app** · A protected page opened as a guest redirects to sign-in.<br>![Auth Guard Error States](images/scr-sys-01.png) |

---

### UC-SYS-02 - Save Attempt and Update Progress
*Performed by: Lê Trần Nguyên Ngọc | Reviewed by: Huỳnh Thanh Phúc | Edited by: Lê Trần Nguyên Ngọc*

**Implementation scope:** Supported for lesson submission (`FG04`, `FG05`). Persists graded results and eligible lesson EXP awards atomically in one PostgreSQL transaction; Quest (`FG07`) and Mock Test (`FG10`) reuse remains planned.

**Actors:** Learner (via calling use cases)  
**Description:** Reusable persistence sub-flow (`<<include>>`) that atomically stores a graded attempt (from a Lesson, or planned Quest/Zone Trial and Mock Test callers) and updates the Learner's completion history, eligible EXP award, Part performance reads, and unlock eligibility in the database.  
**Trigger:** Invoked automatically after server-side grading in `UC-LES-02`, `UC-QST-01`, and `UC-MCK-01`.

**Preconditions:**

1. The Learner is authenticated and the attempt has been graded on the server.
2. The database service is available and supports transactional updates.

**Basic Flow:**

1. The system receives the graded attempt payload (attempt ID, user ID, score, item-level responses, and eligible XP/unlock deltas).
2. The system checks the idempotency/attempt key to ensure this submission has not already been recorded.
3. Within a database transaction, the system inserts the submitted attempt record and item-level results.
4. Within the same transaction, the system records the eligible lesson EXP award (and updates cumulative progress metrics, part-level statistics, and eligible zone unlocks for calling flows; progress reads derive activity and Part performance from saved results, and map access uses persisted progression).
5. The system commits the transaction and returns confirmation to the calling use case.

**Alternative Flows:**

- **2a - Duplicate Submission Detected:** If the attempt ID has already been persisted, the system skips re-inserting and returns the existing saved result without duplicating XP or unlocks.
- **3a or 4a - Transaction or Database Failure:** If any write step fails, the system rolls back the entire transaction so attempt records and progress metrics remain consistent, and returns a persistence error to the calling use case.

**Postconditions:**

- **Success:** Both the submitted attempt/graded result and the corresponding eligible lesson EXP award / progress updates are atomically persisted.
- **Failure / Minimal Guarantee:** No partial writes, inconsistent progress totals, or duplicate XP rewards occur.

**Special Requirements:**

- Must execute atomically (all-or-nothing transaction) and idempotently to guarantee progress data integrity.

**Prototype Screens:**

*(Shared backend persistence sub-flow; UI confirmation and save-failure retry screens are represented in the calling use cases `SCR-LES-05`, `SCR-QST-02`, and `SCR-MCK-03`.)*

| Screen ID | Flow / Step | Description | Screenshot |
|:---|:---|:---|:---|
| SCR-SYS-02 | Basic 4–5 | Submitted lesson persisted and displayed in sector with Review link after fresh sign-in | **Local app** · The submitted lesson appears as completed in the sector with a Review link after a fresh sign-in.<br>![Completed lesson available for review](images/scr-sys-02.png) |

---

## 4. Requirements-to-Use-Case Traceability Matrix
*Performed by: Lê Trần Nguyên Ngọc | Reviewed by: Huỳnh Thanh Phúc | Edited by: Lê Trần Nguyên Ngọc*

### 4.1 Use Case Coverage
*Performed by: Lê Trần Nguyên Ngọc | Reviewed by: Huỳnh Thanh Phúc | Edited by: Lê Trần Nguyên Ngọc*

Status describes the assessed source. **Supported** indicates a corresponding application path. **Partial** identifies a gap against the Vision. **Conditional** requires valid runtime configuration. **Development only** requires the development adapter. **Planned** describes a specified path outside the assessed build. **Evidence pending** requires a targeted check. Source support is distinct from deployment acceptance. *(In PA4 milestone terms, `Supported` maps to Implemented / Implemented (PA4), `Partial` and `Development only` map to Partially Implemented, `Conditional` reflects configuration-gated integration, and `Planned` maps to Planned (PA5).)*

| Group | Vision requirement family | Capability | Use case | Diagram | Screens | Status |
|---|---|---|---|---|---|---|
| `FG01` | `FR-FG01-*` | Guest can register a Learner account | `UC-ACC-01` | Diagram 1 | `SCR-ACC-01`, `SCR-ACC-02` | Partial |
| `FG01` | `FR-FG01-*` | User can log in with role-based session | `UC-ACC-02` | Diagram 1 | `SCR-ACC-03`, `SCR-ACC-04` | Supported |
| `FG01` | `FR-FG01-*` | Authenticated user can log out securely | `UC-ACC-03` | Diagram 1 | `SCR-ACC-05` | Supported |
| `FG01` | `FR-FG01-*` | Guest can recover a forgotten password | `UC-ACC-04` | Diagram 1 | `SCR-ACC-06`, `SCR-ACC-07` (prototype) | Planned |
| `FG01` | `FR-FG01-*`, `FR-FG03-*` | User can update own account info/password | `UC-ACC-05` | Diagram 1 | `SCR-ACC-08`, `SCR-ACC-09` | Partial |
| `FG02` | `FR-FG02-*` | Admin manages accounts (roles, lock/unlock; no score edits) | `UC-ADM-01` | Diagram 1 | `SCR-ADM-01`–`SCR-ADM-03` (prototype) | Supported |
| `FG02` | `FR-FG02-*`, `FR-FG04-*` | Admin creates/edits/publishes curated Listening & Reading lessons | `UC-ADM-02` | Diagram 1 | `SCR-ADM-04`–`SCR-ADM-07` | Partial |
| `FG03` | `FR-FG03-*` | Learner sets study goal, time commitment, and profile | `UC-ONB-01` | Diagram 1 | `SCR-ONB-01`, `SCR-ONB-02` | Partial |
| `FG03` | `FR-FG03-*`, `FR-FG08-*` | Prepare and submit NEXUS. The Vision also specifies Placement skip and scoring. | `UC-PLC-01` | Diagram 1 | `SCR-PLC-01`–`SCR-PLC-03` | Partial |
| `FG03` | `FR-FG03-*`, `FR-FG05-*` | View NEXUS accuracy, starting stage and weak skills. | `UC-PLC-02` | Diagram 1 | `SCR-PLC-04`, `SCR-PLC-05` | Partial |
| `FG06` | `FR-FG06-*` | Learner explores 2D Featherport Learning Map | `UC-MAP-01` | Diagram 2 | `SCR-MAP-01`, `SCR-MAP-02` | Partial |
| `FG06` | `FR-FG02-*`, `FR-FG04-*`, `FR-FG06-*` | Learner selects a Location/Building to view assigned lessons | `UC-MAP-02` | Diagram 2 | `SCR-MAP-03`, `SCR-MAP-04` | Supported for lesson and practice |
| `FG04` | `FR-FG02-*`, `FR-FG04-*`, `FR-FG06-*`, `FR-FG08-*` | Learner completes distraction-free lessons (AI disabled) | `UC-LES-01` | Diagram 2 | `SCR-LES-01`–`SCR-LES-03` | Supported |
| `FG04` | `FR-FG04-*`, `FR-FG05-*` | System grades and persists submitted lesson attempts | `UC-LES-02` | Diagram 2 | `SCR-LES-04`, `SCR-LES-05` | Supported |
| `FG04` | `FR-FG02-*`, `FR-FG04-*`, `FR-FG08-*` | Learner reviews submitted attempt results and static explanations | `UC-LES-03` | Diagram 2 | `SCR-LES-06`, `SCR-LES-07` | Supported |
| `FG05` | `FR-FG03-*`, `FR-FG05-*`, `FR-FG06-*` | Learner views progress dashboard, XP, and study plan | `UC-PRG-01` | Diagram 2 | `SCR-PRG-01`, `SCR-PRG-02` | Partial |
| `FG05` | `FR-FG05-*` | Learner views recommended lessons based on score band/weak areas | `UC-PRG-02` | Diagram 2 | `SCR-PRG-03`, `SCR-PRG-04` | Partial |
| `FG09` | `FR-FG08-*`, `FR-FG09-*` | Save, search, view and remove vocabulary. Existing-entry editing is planned. | `UC-VOC-01` | Diagram 2 | `SCR-VOC-01`, `SCR-VOC-02` | Partial |
| `FG09` | `FR-FG09-*` | Learner reviews saved vocabulary via spaced repetition | `UC-VOC-02` | Diagram 2 | `SCR-VOC-03`, `SCR-VOC-04` | Supported |
| `FG07` | `FR-FG06-*`, `FR-FG07-*`, `FR-FG08-*` | Learner completes quests and zone trials for rewards/unlocks | `UC-QST-01` | Diagram 2 | `SCR-QST-01`, `SCR-QST-02` | Development only |
| `FG08` | `FR-FG08-*` | Learner asks Birdie AI for post-submission explanations, contextual help, and practice recommendations | `UC-AI-01` | Diagram 2 | `SCR-AI-01`, `SCR-AI-02` | Conditional |
| `FG10` | `FR-FG08-*`, `FR-FG10-*` | Learner takes timed TOEIC Mock Test (AI disabled) | `UC-MCK-01` | Diagram 2 | `SCR-MCK-01`–`SCR-MCK-03` | Planned |
| `FG10` | `FR-FG10-*` | Learner reviews Mock Test breakdown and mistakes | `UC-MCK-02` | Diagram 2 | `SCR-MCK-04`, `SCR-MCK-05` | Planned |
| `FG01` | `FR-FG01-*`, `FR-FG02-*`, `FR-FG03-*`, `FR-FG05-*` | Server-side authentication and RBAC enforcement | `UC-SYS-01` | Diagrams 1 and 2 | `SCR-SYS-01` | Supported |
| `FG04`/`FG05` | `FR-FG05-*`, `FR-FG07-*`, `FR-FG10-*` | Persist the graded lesson result and any eligible award atomically. | `UC-SYS-02` | Diagram 2 | *(Via calling UCs)* | Supported for lesson submission |

### 4.2 Atomic Vision Requirements
*Performed by: Lê Trần Nguyên Ngọc | Reviewed by: Huỳnh Thanh Phúc | Edited by: Lê Trần Nguyên Ngọc*

Every functional requirement in Vision Section 5.4 has a row. The use case identifies the governing specification and the status captures any implementation gap.

#### FG01
*Performed by: Lê Trần Nguyên Ngọc | Reviewed by: Huỳnh Thanh Phúc | Edited by: Lê Trần Nguyên Ngọc*

| Requirement | Vision behavior | Use case | Status and scope |
|---|---|---|---|
| `FR-FG01-001` | A visitor can register with an email address, password, and display name. | `UC-ACC-01` | Supported |
| `FR-FG01-002` | Self-registration always creates a Learner account and rejects any client-supplied privileged role or account status. | `UC-ACC-01` | Supported |
| `FR-FG01-003` | Registration trims and lowercases the email address and atomically rejects an already registered normalized email. | `UC-ACC-01` | Supported |
| `FR-FG01-004` | Registration accepts passwords from 12 to 128 characters and display names from 1 to 80 characters. | `UC-ACC-01` | Supported |
| `FR-FG01-005` | Successful registration creates exactly one initial Learner profile in the same transaction; failure of either creation leaves neither record committed. | `UC-ACC-01` | Supported |
| `FR-FG01-006` | Registration does not automatically sign the new Learner in. | `UC-ACC-01` | Partial. The registration endpoint creates no session. The web form calls sign-in after successful registration. |
| `FR-FG01-007` | An active account can sign in with valid normalized email and password credentials. | `UC-ACC-02` | Supported. The server rate limit also applies to registration. |
| `FR-FG01-008` | Invalid credentials, unknown accounts, and disabled accounts produce the same generic sign-in failure response. | `UC-ACC-02` | Supported. The server rate limit also applies to registration. |
| `FR-FG01-009` | Successful sign-in creates a time-limited server-side session and returns an opaque session cookie without exposing the session token in JSON or browser storage. | `UC-ACC-02` | Supported. The server rate limit also applies to registration. |
| `FR-FG01-010` | A signed-in user can restore the current verified identity and role after a page reload while the account and session remain active. | `UC-ACC-02` | Supported. The server rate limit also applies to registration. |
| `FR-FG01-011` | Every protected request rejects missing, malformed, expired, or revoked sessions and rechecks that the related account is active. | `UC-SYS-01` | Supported. Check verified role, record ownership and request origin as applicable. |
| `FR-FG01-012` | A signed-in user can log out, after which the current session is revoked and its cookie is cleared. | `UC-ACC-03` | Supported |
| `FR-FG01-013` | Repeating logout without an active session is safe and does not restore or create access. | `UC-ACC-03` | Supported |
| `FR-FG01-014` | Server-side authorization permits protected Administrator operations only for a verified Administrator principal. | `UC-SYS-01` | Supported. Check verified role, record ownership and request origin as applicable. |
| `FR-FG01-015` | A Learner can access only that Learner's private profile, attempts, results, and progress unless an explicitly authorized Administrator operation applies. | `UC-SYS-01` | Supported. Check verified role, record ownership and request origin as applicable. |
| `FR-FG01-016` | Authenticated state-changing requests are rejected when they originate from an untrusted cross-site context. | `UC-SYS-01` | Supported. Check verified role, record ownership and request origin as applicable. |
| `FR-FG01-017` | Repeated registration and sign-in requests are rate-limited and receive a retry-later response when the configured limit is exceeded. | `UC-ACC-02` | Supported. The server rate limit also applies to registration. |
| `FR-FG01-018` | Authentication forms report validation, pending, denied, throttled, and network-failure states without displaying a false success state. | `UC-ACC-01`, `UC-ACC-02` | Supported |
| `FR-FG01-019` | A registered user can initiate account recovery and establish a new credential through a verified, time-limited recovery flow without revealing whether an email address is registered. | `UC-ACC-04` | Planned. Recovery delivery and reset endpoints remain open. |

#### FG02
*Performed by: Lê Trần Nguyên Ngọc | Reviewed by: Huỳnh Thanh Phúc | Edited by: Lê Trần Nguyên Ngọc*

| Requirement | Vision behavior | Use case | Status and scope |
|---|---|---|---|
| `FR-FG02-001` | Only authenticated Administrators can access account-management and protected learning-data operations. | `UC-ADM-01`, `UC-SYS-01` | Supported. Protected account actions manage account state and leave assessment records to learning workflows. |
| `FR-FG02-002` | An Administrator can list and search account records. | `UC-ADM-01`, `UC-SYS-01` | Supported. Protected account actions manage account state and leave assessment records to learning workflows. |
| `FR-FG02-003` | An Administrator can view account identity, role, permission, and lock status. | `UC-ADM-01`, `UC-SYS-01` | Supported. Protected account actions manage account state and leave assessment records to learning workflows. |
| `FR-FG02-004` | An authorized Administrator can change an account's role or permitted administrative access. | `UC-ADM-01`, `UC-SYS-01` | Supported. Protected account actions manage account state and leave assessment records to learning workflows. |
| `FR-FG02-005` | An authorized Administrator can lock or unlock an account. | `UC-ADM-01`, `UC-SYS-01` | Supported. Protected account actions manage account state and leave assessment records to learning workflows. |
| `FR-FG02-006` | Account management cannot directly change learner scores, Initial EXP, Assigned/Journey Level, Cumulative EXP, results, or progress history. | `UC-ADM-01`, `UC-SYS-01` | Supported. Protected account actions manage account state and leave assessment records to learning workflows. |
| `FR-FG02-007` | The system persists lesson and Single-Choice Question records submitted through FG04. | `UC-ADM-02` | Supported |
| `FR-FG02-008` | The system enforces content identity, ordering, options, correct-answer, explanation, Part, skill, media, and location constraints before learner availability. | `UC-ADM-02` | Partial. The editor validates publication. Full per-question Location and managed-media authoring require separate coverage. |
| `FR-FG02-009` | Answer keys and explanations remain restricted before related attempt submission. | `UC-LES-01`, `UC-LES-03` | Supported |
| `FR-FG02-010` | Protected interfaces provide stored content to FG04 for Administrator authoring and Learner delivery. | `UC-ADM-02` | Supported |
| `FR-FG02-011` | Through FG04, an Administrator manually assigns every question to one predefined World Map Location. | `UC-ADM-02`, `UC-MAP-02` | Partial. Published placement links are present. The specified manual assignment for every question requires further work. |
| `FR-FG02-012` | Missing, unknown, or unavailable question-location references are rejected. | `UC-ADM-02`, `UC-MAP-02` | Partial. Published placement links are present. The specified manual assignment for every question requires further work. |
| `FR-FG02-013` | Posted content remains available at assigned Locations until explicit Administrator removal. | `UC-ADM-02`, `UC-MAP-02` | Partial. Published placement links are present. The specified manual assignment for every question requires further work. |
| `FR-FG02-014` | Removed content cannot start new attempts, while records needed by existing attempts/results remain available. | `UC-ADM-02`, `UC-LES-03` | Supported. Versioned attempts preserve their saved content. |
| `FR-FG02-015` | Lesson, question, and media records are physically deleted only when no retained record references them. | `UC-ADM-02` | Evidence pending. The full managed resource lifecycle and upload audit fields need verification. |
| `FR-FG02-016` | Accepted uploads record uploader, media type, original filename, stored identifier, size, and upload time. | `UC-ADM-02` | Evidence pending. The full managed resource lifecycle and upload audit fields need verification. |
| `FR-FG02-017` | Through FG04, an Administrator can upload a Reading resource for managed system storage. | `UC-ADM-02` | Planned. Managed uploads and the temporary discard workflow are separate from the draft editor. |
| `FR-FG02-018` | Reading uploads are validated against approved format and size rules before storage. | `UC-ADM-02` | Planned. Managed uploads and the temporary discard workflow are separate from the draft editor. |
| `FR-FG02-019` | Through FG04, an Administrator can upload Listening audio for managed system storage. | `UC-ADM-02` | Planned. Managed uploads and the temporary discard workflow are separate from the draft editor. |
| `FR-FG02-020` | Listening audio is validated against approved format and size rules before storage. | `UC-ADM-02` | Planned. Managed uploads and the temporary discard workflow are separate from the draft editor. |
| `FR-FG02-021` | FG02 removes an unposted temporary lesson and its temporary uploads after FG04 reports confirmed exit. | `UC-ADM-02` | Planned. Managed uploads and the temporary discard workflow are separate from the draft editor. |

#### FG03
*Performed by: Lê Trần Nguyên Ngọc | Reviewed by: Huỳnh Thanh Phúc | Edited by: Lê Trần Nguyên Ngọc*

| Requirement | Vision behavior | Use case | Status and scope |
|---|---|---|---|
| `FR-FG03-001` | Only a signed-in Learner can read or update that Learner's onboarding information. | `UC-ONB-01`, `UC-SYS-01` | Supported |
| `FR-FG03-002` | A Learner can enter a display name, optional occupation, daily study commitment, and supported motivation. | `UC-ONB-01`, `UC-ACC-05` | Partial. Profile names and occupation are edited separately from study onboarding. |
| `FR-FG03-003` | A Learner can take a 50-question Placement Test containing Listening and Reading questions. | `UC-PLC-01` | Partial. NEXUS grades ten items. The Vision requires fifty. |
| `FR-FG03-004` | Correct answers are not exposed while Placement is active. | `UC-PLC-01` | Supported. Protected answers and retained-attempt recovery apply to NEXUS. |
| `FR-FG03-005` | Valid unfinished Placement selections can be restored. | `UC-PLC-01` | Supported. Protected answers and retained-attempt recovery apply to NEXUS. |
| `FR-FG03-006` | Skip immediately assigns 0 correct, 0 Initial EXP, Lv1, and New Arrival without confirmation. | `UC-PLC-01`, `UC-PLC-02` | Planned. Immediate zero-result skip and the Vision Initial EXP conversion remain open. |
| `FR-FG03-007` | Skip is treated as a zero Placement Result; progression has no separate skipped/completed branch. | `UC-PLC-01`, `UC-PLC-02` | Planned. Immediate zero-result skip and the Vision Initial EXP conversion remain open. |
| `FR-FG03-008` | Authoritative answer keys determine correct answers out of 50. | `UC-PLC-01` | Partial. NEXUS grades ten items. The Vision requires fifty. |
| `FR-FG03-009` | Initial EXP equals correct answers multiplied by 50. | `UC-PLC-01`, `UC-PLC-02` | Planned. Immediate zero-result skip and the Vision Initial EXP conversion remain open. |
| `FR-FG03-010` | Placement assigns Lv1 for 0–199 EXP, Lv2 for 200–499, Lv3 for 500–999, Lv4 for 1,000–1,699, Lv5 for 1,700–2,499, and Lv6 for 2,500 EXP. | `UC-PLC-01`, `UC-PLC-02` | Planned. Immediate zero-result skip and the Vision Initial EXP conversion remain open. |
| `FR-FG03-011` | Placement is capped at 2,500 Initial EXP and Lv6. | `UC-PLC-01`, `UC-PLC-02` | Planned. Immediate zero-result skip and the Vision Initial EXP conversion remain open. |
| `FR-FG03-012` | Correct count, Initial EXP, Assigned Level, Rank Title, and progression-rule version are persisted. | `UC-PLC-02` | Partial. NEXUS stores an internal stage and skill feedback. The Vision result includes Initial EXP, Assigned Level and Rank Title. |
| `FR-FG03-013` | Content at or below Assigned Level remains reviewable without granting progression EXP. | `UC-PLC-02`, `UC-PRG-01` | Partial. Lesson EXP rules exist. Their dependency on the Vision Assigned Level requires the full Placement workflow. |
| `FR-FG03-014` | Eligible content above Assigned Level can grant progression EXP under the ordinary reward rule. | `UC-PLC-02`, `UC-PRG-01` | Partial. Lesson EXP rules exist. Their dependency on the Vision Assigned Level requires the full Placement workflow. |
| `FR-FG03-015` | A Learner can choose a Target TOEIC L&R Score from 10–990 in steps of 5. | `UC-ONB-01` | Partial. API validation accepts the range. The interface presents preset choices. |
| `FR-FG03-016` | Assigned Level, EXP, rank, and TOEIC bands are labeled as internal guidance rather than official results. | `UC-PLC-02` | Partial. NEXUS stores an internal stage and skill feedback. The Vision result includes Initial EXP, Assigned Level and Rank Title. |
| `FR-FG03-017` | Journey Level thresholds run from Lv1 at 0 EXP through completion at 7,500 EXP. | `UC-PRG-01` | Supported. Journey progression thresholds are defined independently of NEXUS grading. |

#### FG04
*Performed by: Lê Trần Nguyên Ngọc | Reviewed by: Huỳnh Thanh Phúc | Edited by: Lê Trần Nguyên Ngọc*

| Requirement | Vision behavior | Use case | Status and scope |
|---|---|---|---|
| `FR-FG04-A01` | The system provides an Administrator Posting Menu for composing one lesson and its questions. | `UC-ADM-02` | Supported. Versioned draft authoring and validated publication. |
| `FR-FG04-A02` | The Posting Menu uploads Reading resources and Listening audio through FG02. | `UC-ADM-02` | Planned. The temporary Posting Session, per-question assignment and managed upload path describe Vision behavior. |
| `FR-FG04-A03` | The Posting Menu lets the Administrator manually select a predefined Location for every question. | `UC-ADM-02` | Planned. The temporary Posting Session, per-question assignment and managed upload path describe Vision behavior. |
| `FR-FG04-A04` | Requesting exit before posting warns that the temporary lesson, questions, and uploads will be discarded. | `UC-ADM-02` | Planned. The temporary Posting Session, per-question assignment and managed upload path describe Vision behavior. |
| `FR-FG04-A05` | Confirming exit discards the Posting Session and provides no resumable draft. | `UC-ADM-02` | Planned. The temporary Posting Session, per-question assignment and managed upload path describe Vision behavior. |
| `FR-FG04-A06` | Canceling exit returns to the Posting Menu with current input unchanged. | `UC-ADM-02` | Planned. The temporary Posting Session, per-question assignment and managed upload path describe Vision behavior. |
| `FR-FG04-A07` | Posting shows success only after FG02 storage and validation succeed. | `UC-ADM-02` | Supported. Versioned draft authoring and validated publication. |
| `FR-FG04-L01` | A Learner can open available content from its World Map Location. | `UC-MAP-02`, `UC-LES-01` | Supported |
| `FR-FG04-L02` | A Learner can answer and submit lesson questions without receiving answer keys beforehand. | `UC-LES-01`, `UC-LES-02` | Supported |
| `FR-FG04-L03` | Grading feedback and permitted explanations appear only after submission. | `UC-LES-03` | Supported |

#### FG05
*Performed by: Lê Trần Nguyên Ngọc | Reviewed by: Huỳnh Thanh Phúc | Edited by: Lê Trần Nguyên Ngọc*

| Requirement | Vision behavior | Use case | Status and scope |
|---|---|---|---|
| `FR-FG05-001` | Only a signed-in Learner can view that Learner's progress, history, recommendations, and Hero profile. | `UC-PRG-01`, `UC-PRG-02`, `UC-SYS-01` | Supported |
| `FR-FG05-002` | The system records a submitted learning activity at most once for progress purposes. | `UC-LES-02`, `UC-SYS-02`, `UC-PRG-01` | Supported. Applies to persisted and eligible lesson activity. |
| `FR-FG05-003` | The system stores the activity identifier, completion time, result, skill or Part, and progression eligibility needed for learning history. | `UC-LES-02`, `UC-SYS-02`, `UC-PRG-01` | Supported. Applies to persisted and eligible lesson activity. |
| `FR-FG05-004` | A Learner can view completed activities and their recorded results in learning history. | `UC-PRG-01` | Supported. History and progress APIs report saved results and progression data. |
| `FR-FG05-005` | Eligible activities update Cumulative EXP according to the active reward rule. | `UC-LES-02`, `UC-SYS-02`, `UC-PRG-01` | Supported. Applies to persisted and eligible lesson activity. |
| `FR-FG05-006` | Repeating, reloading, or resubmitting the same completed activity cannot duplicate EXP or another progression reward. | `UC-LES-02`, `UC-SYS-02`, `UC-PRG-01` | Supported. Applies to persisted and eligible lesson activity. |
| `FR-FG05-007` | Content at or below Assigned Level remains reviewable but grants no progression EXP. | `UC-PRG-01`, `UC-PLC-02` | Partial. The full no-reward decision based on Vision Assigned Level depends on Placement parity. |
| `FR-FG05-008` | The system derives Journey Level and rank from Cumulative EXP using the versioned progression thresholds. | `UC-PRG-01` | Supported. History and progress APIs report saved results and progression data. |
| `FR-FG05-009` | The Hero profile displays current Cumulative EXP, Journey Level, rank, and progress toward the next threshold. | `UC-PRG-01` | Supported. History and progress APIs report saved results and progression data. |
| `FR-FG05-010` | The system summarizes performance by available TOEIC skill or Part using persisted attempt results. | `UC-PRG-01` | Supported. History and progress APIs report saved results and progression data. |
| `FR-FG05-011` | The system recommends learning activities using available results, weak areas, learner goals, and study availability. | `UC-PRG-02` | Partial. Basic recommendations and fallback exist. Full personalization needs evidence. |
| `FR-FG05-012` | Every recommendation identifies an available activity and presents a learner-understandable reason for the recommendation. | `UC-PRG-02` | Supported |
| `FR-FG05-013` | When evidence is insufficient for a personalized recommendation, the system presents a valid general next activity rather than an unsupported weak-area claim. | `UC-PRG-02` | Supported |
| `FR-FG05-014` | Any displayed streak is calculated from persisted qualifying activity dates and is not advanced more than once for the same day. | `UC-PRG-01` | Evidence pending. Verify a displayed streak against persisted, distinct qualifying dates. |

#### FG06
*Performed by: Lê Trần Nguyên Ngọc | Reviewed by: Huỳnh Thanh Phúc | Edited by: Lê Trần Nguyên Ngọc*

| Requirement | Vision behavior | Use case | Status and scope |
|---|---|---|---|
| `FR-FG06-001` | A signed-in Learner can open the Featherport World Map and view predefined Locations available to that Learner. | `UC-MAP-01`, `UC-MAP-02` | Supported. Server-enforced level gates and catalog-backed routes are available. |
| `FR-FG06-002` | The system renders each Location from the authoritative Location catalog with a stable identity, name, map position, and availability state. | `UC-MAP-01`, `UC-MAP-02` | Supported. Server-enforced level gates and catalog-backed routes are available. |
| `FR-FG06-003` | A Learner can navigate to an available Location through its map interaction. | `UC-MAP-01`, `UC-MAP-02` | Supported. Server-enforced level gates and catalog-backed routes are available. |
| `FR-FG06-004` | Selecting an unavailable Location shows its locked state and does not bypass its unlock condition. | `UC-MAP-01`, `UC-MAP-02` | Supported. Server-enforced level gates and catalog-backed routes are available. |
| `FR-FG06-005` | A Location can expose its linked lessons, questions, quests, scenes, or trials. | `UC-MAP-02`, `UC-QST-01` | Partial. Linked lessons and practice are available. Release quests, scenes and trials remain open. |
| `FR-FG06-006` | Selecting a linked learning activity opens the actual FG04 activity identified by the stored reference. | `UC-MAP-02`, `UC-LES-01` | Supported |
| `FR-FG06-007` | Missing or unavailable linked content produces an unavailable state without routing the Learner to unrelated content. | `UC-MAP-02`, `UC-LES-01` | Supported |
| `FR-FG06-008` | Interactive world objects provide their configured educational or narrative interaction. | `UC-MAP-01`, `UC-MAP-02` | Evidence pending. Verify the configured interactive objects and return behavior on the delivery build. |
| `FR-FG06-009` | Returning from an activity restores a valid world or Location context for the Learner. | `UC-MAP-01`, `UC-MAP-02` | Evidence pending. Verify the configured interactive objects and return behavior on the delivery build. |
| `FR-FG06-010` | FG06 consumes unlock decisions from the applicable progress or quest rule and does not award EXP or independently redefine completion. | `UC-MAP-01`, `UC-PRG-01`, `UC-QST-01` | Partial. EXP-based map gates are available. Quest unlock integration is a release requirement. |

#### FG07
*Performed by: Lê Trần Nguyên Ngọc | Reviewed by: Huỳnh Thanh Phúc | Edited by: Lê Trần Nguyên Ngọc*

| Requirement | Vision behavior | Use case | Status and scope |
|---|---|---|---|
| `FR-FG07-001` | A signed-in Learner can view available quests and their objectives, prerequisites, and completion state. | `UC-QST-01` | Development only. The local adapter binds lesson attempts. Release coverage requires separate verification. |
| `FR-FG07-002` | The system assigns or activates a quest only when its configured prerequisites are satisfied. | `UC-QST-01` | Development only. The local adapter binds lesson attempts. Release coverage requires separate verification. |
| `FR-FG07-003` | A quest objective can reference a valid lesson, story scene, checkpoint, or Zone Trial. | `UC-QST-01` | Development only. The local adapter binds lesson attempts. Release coverage requires separate verification. |
| `FR-FG07-004` | Completing a referenced activity updates the related quest objective from the authoritative activity result. | `UC-QST-01` | Development only. The local adapter binds lesson attempts. Release coverage requires separate verification. |
| `FR-FG07-005` | The system marks a quest complete only when all required completion rules are satisfied. | `UC-QST-01` | Development only. The local adapter binds lesson attempts. Release coverage requires separate verification. |
| `FR-FG07-006` | A Learner can enter an available scene assessment or Zone Trial and submit answers without receiving answer-revealing assistance during the active assessment. | `UC-QST-01`, `UC-SYS-02` | Planned. Release scene or trial assessments and their rewards and unlocks need an end-to-end implementation. |
| `FR-FG07-007` | After submission, the Learner can view the checkpoint or trial result and permitted feedback. | `UC-QST-01` | Development only. The local adapter binds lesson attempts. Release coverage requires separate verification. |
| `FR-FG07-008` | Eligible quest, checkpoint, and trial completion can grant the configured progress reward or Location unlock. | `UC-QST-01`, `UC-SYS-02` | Planned. Release scene or trial assessments and their rewards and unlocks need an end-to-end implementation. |
| `FR-FG07-009` | A reward or unlock is applied at most once for the same qualifying completion, including after retries or reloads. | `UC-QST-01` | Development only. The local adapter binds lesson attempts. Release coverage requires separate verification. |
| `FR-FG07-010` | Replaying completed content follows its configured replay policy without duplicating one-time rewards. | `UC-QST-01` | Development only. The local adapter binds lesson attempts. Release coverage requires separate verification. |
| `FR-FG07-011` | Quest state, objective state, rewards, and unlocks persist for the owning Learner. | `UC-QST-01` | Development only. The local adapter binds lesson attempts. Release coverage requires separate verification. |

#### FG08
*Performed by: Lê Trần Nguyên Ngọc | Reviewed by: Huỳnh Thanh Phúc | Edited by: Lê Trần Nguyên Ngọc*

| Requirement | Vision behavior | Use case | Status and scope |
|---|---|---|---|
| `FR-FG08-001` | A signed-in Learner can request Birdie assistance only in a context where assistance is permitted. | `UC-AI-01` | Conditional. Requires provider and quota configuration and a permitted context. Live provider was outside this check. |
| `FR-FG08-002` | Birdie generates contextual help from the selected lesson, question, vocabulary, or submitted-attempt context. | `UC-AI-01`, `UC-VOC-01`, `UC-LES-03` | Partial. Configured lesson and submitted-attempt help are supported. Notebook and recall contexts remain restricted. |
| `FR-FG08-003` | After submission, Birdie can generate an explanation of a Learner's mistake using the authoritative answer and permitted explanation context. | `UC-AI-01` | Conditional. Requires provider and quota configuration and a permitted context. Live provider was outside this check. |
| `FR-FG08-004` | Birdie can generate targeted practice suggestions using available attempt and progress evidence. | `UC-AI-01` | Conditional. Requires provider and quota configuration and a permitted context. Live provider was outside this check. |
| `FR-FG08-005` | Birdie's required contextual help, mistake explanation, and practice suggestion capabilities use an actual configured AI model rather than only fixed scripts, an FAQ, or rule-only responses. | `UC-AI-01` | Conditional. Requires provider and quota configuration and a permitted context. Live provider was outside this check. |
| `FR-FG08-006` | Birdie is unavailable while a Placement Test, lesson attempt, scene assessment, Zone Trial, or Mock Test is active. | `UC-AI-01`, `UC-PLC-01`, `UC-LES-01`, `UC-QST-01`, `UC-MCK-01` | Partial. Active lesson and NEXUS answering screens hide Birdie. The restriction is page-scoped. Release quest and mock modes remain outside the verified flow. |
| `FR-FG08-007` | Birdie's server-side context excludes locked answer keys and other answer-revealing data whenever assistance is restricted. | `UC-AI-01` | Conditional. Requires provider and quota configuration and a permitted context. Live provider was outside this check. |
| `FR-FG08-008` | A Birdie response is shown as AI-generated guidance and does not present an internal estimate as an official TOEIC result. | `UC-AI-01` | Conditional. Requires provider and quota configuration and a permitted context. Live provider was outside this check. |
| `FR-FG08-009` | If the AI service times out, exceeds its allowed usage, or fails, the system shows a temporary unavailable state while non-AI learning and saved progress remain usable. | `UC-AI-01` | Conditional. Requires provider and quota configuration and a permitted context. Live provider was outside this check. |
| `FR-FG08-010` | A failed AI request does not create a false successful response or modify an authoritative answer, score, result, reward, or unlock. | `UC-AI-01` | Conditional. Requires provider and quota configuration and a permitted context. Live provider was outside this check. |
| `FR-FG08-011` | Dictionary lookup, fixed instructions, and system notices can operate without invoking the AI model. | `UC-AI-01`, `UC-VOC-01` | Supported. Ordinary UI prompts and dictionary handling do not require generation. |

#### FG09
*Performed by: Lê Trần Nguyên Ngọc | Reviewed by: Huỳnh Thanh Phúc | Edited by: Lê Trần Nguyên Ngọc*

| Requirement | Vision behavior | Use case | Status and scope |
|---|---|---|---|
| `FR-FG09-001` | Only a signed-in Learner can view or modify that Learner's Vocabulary Notebook and review history. | `UC-VOC-01` | Supported. Entries are owner-scoped and retain source context snapshots. |
| `FR-FG09-002` | A Learner can save a vocabulary item from a learning context without starting a review session. | `UC-VOC-01` | Supported. Entries are owner-scoped and retain source context snapshots. |
| `FR-FG09-003` | A saved item retains the word or phrase, meaning or note, source context, and source activity reference when available. | `UC-VOC-01` | Supported. Entries are owner-scoped and retain source context snapshots. |
| `FR-FG09-004` | Saving the same normalized vocabulary from the same context does not create uncontrolled duplicate entries. | `UC-VOC-01` | Supported. Entries are owner-scoped and retain source context snapshots. |
| `FR-FG09-005` | A Learner can list, search, view, edit, and remove saved vocabulary items. | `UC-VOC-01` | Partial. List, search, detail and removal are available. An existing entry cannot be edited. |
| `FR-FG09-006` | The system identifies vocabulary items due for review from their persisted review state. | `UC-VOC-02` | Supported. Due queue, recall, review persistence and event replay. |
| `FR-FG09-007` | A Learner can start a review session containing due saved vocabulary. | `UC-VOC-02` | Supported. Due queue, recall, review persistence and event replay. |
| `FR-FG09-008` | During review, the Learner can reveal the answer and record a supported recall result. | `UC-VOC-02` | Supported. Due queue, recall, review persistence and event replay. |
| `FR-FG09-009` | Each recall result is appended to review history with its time and updates the item's next-review state according to the active scheduling rule. | `UC-VOC-02` | Supported. Due queue, recall, review persistence and event replay. |
| `FR-FG09-010` | Repeating the same review submission cannot create duplicate review events or advance the schedule twice. | `UC-VOC-02` | Supported. Due queue, recall, review persistence and event replay. |
| `FR-FG09-011` | Notebook entries remain available independently of whether the source lesson is later removed from new attempts. | `UC-VOC-01` | Supported. Entries are owner-scoped and retain source context snapshots. |

#### FG10
*Performed by: Lê Trần Nguyên Ngọc | Reviewed by: Huỳnh Thanh Phúc | Edited by: Lê Trần Nguyên Ngọc*

| Requirement | Vision behavior | Use case | Status and scope |
|---|---|---|---|
| `FR-FG10-001` | A signed-in Learner can start an available Tower Mock Test whose actual Listening/Reading coverage and question count are stated before confirmation. | `UC-MCK-01`, `UC-SYS-02` | Planned. Timed Mock Test runtime is absent. |
| `FR-FG10-002` | A partial Mock Test is explicitly labeled as partial and is not represented as a complete 200-question TOEIC examination. | `UC-MCK-01`, `UC-SYS-02` | Planned. Timed Mock Test runtime is absent. |
| `FR-FG10-003` | Starting a Mock Test creates one timed attempt with a fixed question set and authoritative time limit. | `UC-MCK-01`, `UC-SYS-02` | Planned. Timed Mock Test runtime is absent. |
| `FR-FG10-004` | During an active attempt, the Learner can navigate among permitted questions and change answers before submission or time expiry. | `UC-MCK-01`, `UC-SYS-02` | Planned. Timed Mock Test runtime is absent. |
| `FR-FG10-005` | The system preserves valid answers and navigation state during the active Mock Test. | `UC-MCK-01`, `UC-SYS-02` | Planned. Timed Mock Test runtime is absent. |
| `FR-FG10-006` | The active Mock Test does not expose correct answers, explanations, Birdie assistance, or other answer-revealing hints. | `UC-MCK-01`, `UC-SYS-02` | Planned. Timed Mock Test runtime is absent. |
| `FR-FG10-007` | The system displays remaining time from the authoritative attempt deadline and automatically submits when that deadline is reached. | `UC-MCK-01`, `UC-SYS-02` | Planned. Timed Mock Test runtime is absent. |
| `FR-FG10-008` | Manual submission requests confirmation when unanswered questions remain. | `UC-MCK-01`, `UC-SYS-02` | Planned. Timed Mock Test runtime is absent. |
| `FR-FG10-009` | Submission is idempotent and grades the fixed attempt against authoritative answer keys. | `UC-MCK-01`, `UC-SYS-02` | Planned. Timed Mock Test runtime is absent. |
| `FR-FG10-010` | After submission, the Learner can view the result, Listening/Reading or covered-Part breakdown, answered/unanswered counts, and permitted mistake review. | `UC-MCK-02` | Planned. Mock result and mistake review are specified. |
| `FR-FG10-011` | A Mock Test result is labeled as an internal practice result and not an official TOEIC score. | `UC-MCK-02` | Planned. Mock result and mistake review are specified. |
| `FR-FG10-012` | The system persists the completed attempt and result in the owning Learner's history. | `UC-MCK-01`, `UC-SYS-02` | Planned. Timed Mock Test runtime is absent. |

#### UI
*Performed by: Lê Trần Nguyên Ngọc | Reviewed by: Huỳnh Thanh Phúc | Edited by: Lê Trần Nguyên Ngọc*

| Requirement | Vision behavior | Use case | Status and scope |
|---|---|---|---|
| `FR-UI-001` | Onboarding shows the current and completed steps. | `UC-ONB-01`, `UC-PLC-01` | Partial. The onboarding and diagnostic screens use separate entry points and guided actions. |
| `FR-UI-002` | Each onboarding/test screen has one visually dominant primary action. | `UC-ONB-01`, `UC-PLC-01` | Partial. The onboarding and diagnostic screens use separate entry points and guided actions. |
| `FR-UI-003` | Forms show field errors, preserve valid input, and focus the first invalid field. | `UC-ACC-01`, `UC-ACC-02`, `UC-ONB-01`, `UC-ADM-02` | Evidence pending. Verify focus and input preservation for each applicable form. |
| `FR-UI-004` | Exiting the Posting Menu warns that temporary lesson, question, and upload data will be discarded. | `UC-ADM-02` | Planned. Applies to the temporary Posting Session. |
| `FR-UI-005` | Active Placement uses a reduced header without hub navigation, Birdie, EXP, streak, or hearts. | `UC-PLC-01`, `UC-LES-01`, `UC-MCK-01` | Partial. The reviewed lesson and NEXUS flows are available. Mock remains planned. |
| `FR-UI-006` | Active learning/test screens prioritize prompt, audio/passage, answer controls, and progress over story decoration. | `UC-PLC-01`, `UC-LES-01`, `UC-MCK-01` | Partial. The reviewed lesson and NEXUS flows are available. Mock remains planned. |
| `FR-UI-007` | Listening questions show an audio control or an unavailable-audio state. | `UC-PLC-01`, `UC-LES-01`, `UC-LES-03` | Supported |
| `FR-UI-008` | Answer selection/review uses visible state plus text or icon, not color alone. | `UC-PLC-01`, `UC-LES-01`, `UC-LES-03` | Supported |
| `FR-UI-009` | Birdie provides explanations only after submission and does not assist during an active attempt. | `UC-AI-01`, `UC-PLC-01`, `UC-LES-01`, `UC-MCK-01` | Partial. Birdie policy protects existing assessed modes. Mock is planned. |
| `FR-UI-010` | Authoring screens show loading, empty, validation, permission, upload, network, success, and retry states without losing current input. | `UC-ADM-02` | Partial. Authoring feedback exists. Managed upload and complete failure-state coverage remain open. |
| `FR-UI-011` | Each question form shows its selected Location and uploaded resource. | `UC-ADM-02` | Planned. Applies to the temporary Posting Session. |
| `FR-UI-012` | Placement Skip continues immediately with the zero result and no confirmation dialog. | `UC-PLC-01`, `UC-PLC-02` | Planned. Vision skip and result fields require Placement parity. |
| `FR-UI-013` | Placement Result shows correct/50, Initial EXP, Assigned Level, Rank Title, and an internal-guidance disclaimer. | `UC-PLC-01`, `UC-PLC-02` | Planned. Vision skip and result fields require Placement parity. |


### 4.3 Verification and Submission Readiness Summary
*Performed by: Lê Trần Nguyên Ngọc | Reviewed by: Huỳnh Thanh Phúc | Edited by: Lê Trần Nguyên Ngọc*

The following table summarizes submission readiness against the [software architecture](Software_Architecture.md) and [revision log](Changes.md).

| Checklist Area | Current Submission State | Remaining Action (If Targeting Full Vision / PA5) |
|:---|:---|:---|
| **Use Case Coverage & Scope** | All 25 use cases (`23` actor-goal + `2` shared sub-flows) match across Diagram 1, Diagram 2, Section 3 (`Implementation scope` completed across all 25 UCs), and Section 4.1. | Keep `Use_Case_Document.md` synchronized if additional PA5 features merge later. |
| **Atomic Vision Traceability (§4.2)** | All **149** atomic Vision requirements (`FR-FG01`–`FR-FG10` + `FR-UI`) are mapped with explicit `Supported`, `Partial`, `Conditional`, `Development only`, `Planned`, or `Evidence pending` statuses. | Close open product gaps (50-question Placement & zero-result skip, vocabulary entry editing, managed uploads / Posting Session, release quests, timed Mock Tests). |
| **Screenshot Evidence (`images/`)** | All **53** referenced PNG paths (`SCR-ACC-01` through `SCR-SYS-02`) exist locally in `PA4/submit/images/` and distinguish `Local app`, `Prototype`, and `Design prototype`. | Capture remaining alternate/error states and live staging evidence once behind-Cloudflare access checks run. |
| **Revision Log & Export Readiness** | The revision log is [Changes.md](Changes.md). The use-case PDF includes all referenced figures and the atomic Vision matrix. | The submission package includes the [change log PDF](Changes.pdf) and the [A4 architecture PDF](Software_Architecture.pdf). |
