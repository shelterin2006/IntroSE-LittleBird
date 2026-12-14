# Little Bird TOEIC Journey - Use Case Model and Specifications
*Performed by: Le Tran Nguyen Ngoc | Reviewed by: Huynh Thanh Phuc | Edited by: Le Tran Nguyen Ngoc*

## 1. Purpose and Scope
*Performed by: Le Tran Nguyen Ngoc | Reviewed by: Huynh Thanh Phuc | Edited by: Le Tran Nguyen Ngoc*

This document defines the actor-goal Use Case Model and detailed Use Case Specifications for **Little Bird TOEIC Journey**, covering all ten functional groups (`FG01`–`FG10`) defined in [`Vision_Document_new.md`](Vision_Document_new.md) and [`Project_Plan_new.md`](Project_Plan_new.md). Following PA3 refinement and instructor feedback, the high-level functional groups have been decomposed into **22 actor-goal Use Cases** plus **2 shared system sub-flows** (`UC-SYS-01`, `UC-SYS-02`).

The **MVP** scope covers Foundation and core capabilities across `FG01`–`FG08` (including distraction-free TOEIC lessons supporting four question formats, structured map-to-lesson navigation, and post-submission Birdie AI explanations). Advanced personalization, `FG09` (Vocabulary Notebook and Spaced Review), and `FG10` (Timed Mock Test) are prioritized post-MVP and planned for final delivery. Official terminology distinguishes the initial **Placement Test** (`FG03`) from timed **Mock Tests** (`FG10`). Prototype screen tables are embedded under each specification for direct visual traceability.

## 2. Actors and Diagrams
*Performed by: Le Tran Nguyen Ngoc | Reviewed by: Huynh Thanh Phuc | Edited by: Le Tran Nguyen Ngoc*

| Actor | Type | Description |
|:---|:---|:---|
| **Guest** | Primary | An unauthenticated visitor who can register a new Learner account or log in. |
| **Learner** | Primary | An authenticated user who sets learning goals, takes the Placement Test, explores Featherport, completes lessons and quests, reviews progress and vocabulary, takes Mock Tests, and requests post-submission AI explanations. |
| **Administrator** | Primary | An authenticated user with administrative privileges who manages user accounts (roles and lock status only; never learner scores/levels) and curates Listening/Reading learning content. |
| **External AI Service** | Supporting | An external LLM API that receives stripped, permitted educational context strictly after attempt submission and returns contextual answer explanations (`UC-AI-01`). |

To maintain readability in Markdown and PDF exports, the Use Case Model is split into two Mermaid diagrams. Solid lines (`---`) represent actor participation, while dashed arrows (`-.->`) denote `<<include>>` (mandatory reused behavior) and `<<extend>>` (optional or conditional behavior) relationships.

### 2.1. Diagram 1 - Account, Administration, and Onboarding
*Performed by: Le Tran Nguyen Ngoc | Reviewed by: Huynh Thanh Phuc | Edited by: Le Tran Nguyen Ngoc*

```mermaid
flowchart LR
    Guest[Guest]
    Learner[Learner]
    Admin[Administrator]

    subgraph SYS[Little Bird TOEIC Journey]
        Register([UC-ACC-01 Register Account])
        Login([UC-ACC-02 Log In])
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
    Learner --- Logout
    Learner --- UpdateOwn
    Learner --- SetProfile
    Learner --- Placement
    Learner --- PlacementResult
    Admin --- Logout
    Admin --- UpdateOwn
    Admin --- ManageAccounts
    Admin --- ManageContent

    Logout -. "<<include>>" .-> Authenticate
    UpdateOwn -. "<<include>>" .-> Authenticate
    ManageAccounts -. "<<include>>" .-> Authenticate
    ManageContent -. "<<include>>" .-> Authenticate
    SetProfile -. "<<include>>" .-> Authenticate
    Placement -. "<<include>>" .-> Authenticate
    PlacementResult -. "<<extend>> after completed test" .-> Placement
```

### 2.2. Diagram 2 - Learning Journey and Support
*Performed by: Le Tran Nguyen Ngoc | Reviewed by: Huynh Thanh Phuc | Edited by: Le Tran Nguyen Ngoc*

```mermaid
flowchart LR
    Learner[Learner]
    AI[External AI Service]

    subgraph SYS[Little Bird TOEIC Journey]
        Explore([UC-MAP-01 Explore Learning Map])
        Location([UC-MAP-02 Select Learning Location])
        Lesson([UC-LES-01 Complete Lesson])
        Submit([UC-LES-02 Submit Lesson Attempt])
        Result([UC-LES-03 View Attempt Result])
        Progress([UC-PRG-01 View Progress and Study Plan])
        Recommend([UC-PRG-02 View Recommended Lessons])
        SaveWord([UC-VOC-01 Save Vocabulary])
        ReviewWord([UC-VOC-02 Review Saved Vocabulary])
        Quest([UC-QST-01 Complete Quest or Zone Trial])
        Explain([UC-AI-01 Ask AI to Explain Answers After Submission])
        Mock([UC-MCK-01 Take Mock Test])
        MockResult([UC-MCK-02 Review Mock Test Result])
        Persist([UC-SYS-02 Save Attempt and Update Progress])
    end

    Learner --- Explore
    Learner --- Location
    Learner --- Lesson
    Learner --- Result
    Learner --- Progress
    Learner --- Recommend
    Learner --- SaveWord
    Learner --- ReviewWord
    Learner --- Quest
    Learner --- Explain
    Learner --- Mock
    Learner --- MockResult
    AI --- Explain

    Location -. "<<extend>> selected from map" .-> Explore
    Lesson -. "<<extend>> available at location" .-> Location
    Lesson -. "<<include>>" .-> Submit
    Submit -. "<<include>>" .-> Persist
    Result -. "<<extend>> after successful submission" .-> Submit
    Explain -. "<<extend>> optional after result" .-> Result
    SaveWord -. "<<extend>> optional from eligible content" .-> Lesson
    Recommend -. "<<extend>> when recommendations are available" .-> Progress
    Quest -. "<<include>>" .-> Persist
    Mock -. "<<include>>" .-> Persist
    MockResult -. "<<extend>> after submitted mock" .-> Mock
    Explain -. "<<extend>> optional after mock review" .-> MockResult
```

## 3. Use Case Specifications
*Performed by: Le Tran Nguyen Ngoc | Reviewed by: Huynh Thanh Phuc | Edited by: Le Tran Nguyen Ngoc*

**Screenshot sources.** Local app images were captured in Edge from the integrated Little Bird client running with the Go API and an isolated PostgreSQL database seeded with development fixtures. Prototype images were captured from the repository's browser-based story screens and show illustrative states. The Description column preserves the specified design. The Screenshot column describes the behavior visible in each capture.

## 3.1. Account and Administration (FG01, FG02)
*Performed by: Le Tran Nguyen Ngoc | Reviewed by: Huynh Thanh Phuc | Edited by: Le Tran Nguyen Ngoc*

---

### UC-ACC-01 - Register Account
*Performed by: Nguyen Diep Than | Reviewed by: Le Tran Nguyen Ngoc | Edited by: Nguyen Diep Than*

**Actors:** Guest  
**Description:** Allows a new user (Guest) to create a Learner account in the Little Bird TOEIC Journey platform so they can access onboarding, lessons, and progress tracking.  
**Trigger:** The Guest selects the "Sign Up" / "Register" option from the public landing or sign-in screen.

**Preconditions:**

1. The application and authentication service are available.
2. The Guest is not currently authenticated in an active session.

**Basic Flow:**

1. The Guest opens the registration screen.
2. The system displays the registration form requiring email/username, password, password confirmation, and acceptance of terms.
3. The Guest enters valid registration details and submits the form.
4. The system validates the input format, password strength, and checks that the email/username is not already registered.
5. The system hashes the password, creates a new account with the default `Learner` role, and saves the record to the database.
6. The system displays a registration confirmation message and directs the user to log in (or initiates the configured account verification step).

**Alternative Flows:**

- **4a - Invalid or Missing Input:** If any required field is empty, the email format is invalid, the password does not meet security rules, or the password confirmation does not match, the system highlights the affected fields with specific validation messages and retains non-sensitive input for correction.
- **4b - Duplicate Account:** If the submitted email or username already exists in the system, the system rejects the registration and informs the Guest to use a different identifier or log in.
- **5a - Registration Service or Database Failure:** If the system cannot persist the new account due to a server or database error, the system aborts creation, displays an error message offering retry, and does not claim that an account was created.

**Postconditions:**

- **Success:** A new `Learner` account is persisted in the database with securely hashed credentials and an initial onboarding state.
- **Failure / Minimal Guarantee:** No partial or invalid account record is saved; existing accounts remain unaffected.

**Special Requirements:**

- Passwords must be securely hashed before storage and never logged or transmitted in plain text.
- Self-registration must strictly assign the `Learner` role; `Administrator` privileges cannot be granted through public registration.
- Account email verification behavior (immediate activation vs. verification link) must follow the agreed team configuration.

**Prototype Screens:**

| Screen ID | Flow / Step | Description | Screenshot |
|:---|:---|:---|:---|
| SCR-ACC-01 | Basic 1–3 | Public registration form with email, password, and confirm password fields | **Local app** · Sign-up form with display name, email, and password.<br>![Registration Form](images/scr-acc-01.png) |
| SCR-ACC-02 | Alternative 4a–4b | Registration validation errors (invalid format, weak password, duplicate email) | **Local app** · Required display name and minimum password-length errors.<br>![Registration Validation Errors](images/scr-acc-02.png) |

---

### UC-ACC-02 - Log In
*Performed by: Nguyen Diep Than | Reviewed by: Le Tran Nguyen Ngoc | Edited by: Nguyen Diep Than*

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
*Performed by: Nguyen Diep Than | Reviewed by: Le Tran Nguyen Ngoc | Edited by: Nguyen Diep Than*

**Actors:** Learner, Administrator  
**Description:** Terminates the currently authenticated user's active session and clears local session state to protect account security.  
**Trigger:** The authenticated Learner or Administrator selects the "Log Out" action from the navigation bar or account menu.

**Preconditions:**

1. The actor has an active authenticated session (`<<include>> Authenticate User`).

**Basic Flow:**

1. The actor selects the "Log Out" option.
2. The system sends a logout request to invalidate the active session on the server.
3. The system clears client-side authentication tokens/cookies and protected cached state.
4. The system redirects the actor to the public sign-in or landing screen and confirms logout.

**Alternative Flows:**

- **2a - Session Already Expired:** If the session has already expired on the server before the request arrives, the system clears local session data and redirects the actor to the sign-in screen cleanly.
- **2b - Network or Server Failure:** If the server cannot be reached to revoke the session, the system clears local credentials, notifies the actor of the connection issue, and redirects to the public entry screen.

**Postconditions:**

- **Success:** The active session is invalidated on both server and client; subsequent requests to protected endpoints are rejected until the user logs in again.
- **Failure / Minimal Guarantee:** Local authentication state is cleared so the browser cannot continue displaying protected screens.

**Special Requirements:**

- Protected pages must not remain accessible via browser back-navigation after logout without re-authentication.

**Prototype Screens:**

| Screen ID | Flow / Step | Description | Screenshot |
|:---|:---|:---|:---|
| SCR-ACC-05 | Basic 1–4 | Account menu showing Log Out action and post-logout sign-in screen | **Local app** · Sign-in screen after selecting Log out.<br>![Logout Flow](images/scr-acc-05.png) |

---

### UC-ACC-05 - Update Own Account Information
*Performed by: Nguyen Diep Than | Reviewed by: Le Tran Nguyen Ngoc | Edited by: Nguyen Diep Than*

**Actors:** Learner, Administrator  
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
*Performed by: Le Tran Nguyen Ngoc | Reviewed by: Huynh Thanh Phuc | Edited by: Le Tran Nguyen Ngoc*

**Actors:** Administrator  
**Description:** Allows an authorized Administrator to view, search, and manage user accounts-specifically inspecting account details, updating user roles/permissions, and locking or unlocking accounts. This use case strictly manages account-level data and does not permit modifying learner scores, proficiency levels, or learning history.  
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

**Planned Screens**

*Manage Accounts is not yet available in the current prototype.*

| Screen ID | Flow / Step | Description |
|:---|:---|:---|
| SCR-ADM-01 | Basic 1–4 | Account Management list view with search and role/status filters |
| SCR-ADM-02 | Basic 5–7 | Account detail panel with role selector and lock/unlock confirmation modal |
| SCR-ADM-03 | Alternative 3a, 6a, 8a | Error/empty states (no account found, last-admin protection warning, conflict alert) |

---

### UC-ADM-02 - Manage Learning Content
*Performed by: Le Tran Nguyen Ngoc | Reviewed by: Huynh Thanh Phuc | Edited by: Le Tran Nguyen Ngoc*

**Actors:** Administrator  
**Description:** Allows an authorized Administrator to create, edit, publish/unpublish, and remove/archive curated TOEIC Listening and Reading lessons, including media assets, passages, multi-format questions, answer keys, static explanations, score bands, and map location assignments.  
**Trigger:** The Administrator opens the Content Management interface from the administrative dashboard.

**Preconditions:**

1. The Administrator is authenticated and holds an active session with administrative privileges (`<<include>> Authenticate User`).
2. The content management service, database, and media storage service are available.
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
   - **For Listening lessons:** Uploads an audio file (e.g., MP3/WAV within size limits) and optional transcript/image.
   - **For Reading lessons:** Enters the reading passage or text content.
5. The Administrator adds one or more questions to the lesson, specifying for each question:
   - Question type (`Multiple Choice`, `Fill in the Blanks`, `Error Identification`, or `Matching`).
   - Question prompt/text.
   - Answer options (for Multiple Choice / Error Identification), blank definitions (for Fill in the Blanks), or matching pairs (for Matching).
   - Correct answer key.
   - Static explanation text (used for post-submission review without requiring AI calls).
6. The Administrator submits the lesson form.
7. The system validates Administrative authorization, required fields, media format/size, score band and location references, and question-type structural integrity.
8. The system uploads media assets to storage, persists the lesson and its questions to the database, and displays a confirmation message with the saved item in the content list.

**Alternative Flows:**

- **1a - Edit Existing Content:** The Administrator selects an existing lesson from the content list, modifies metadata, media, passage, questions, or status (`Draft` / `Published`), and submits; validation and persistence follow steps 7–8.
- **1b - Remove or Archive Content:** The Administrator selects an existing lesson and confirms removal. The system checks dependencies (e.g., active quests or historical learner attempts) and authorization, then archives or deletes the item according to system policy, or reports why removal is blocked.
- **1c - Non-Administrator Access:** If a non-administrator attempts to open Content Management or call content-mutation APIs, the system denies the request on the server side and displays an access-denied message.
- **7a - Missing Required Fields:** If lesson title, skill category, TOEIC Part, score band, location, or question text is missing, the system highlights the missing fields, retains entered data, and blocks submission.
- **7b - Invalid or Oversized Audio File:** If an uploaded audio file has an unsupported format or exceeds the configured file-size limit, the system rejects the upload and displays the allowed format and size rules.
- **7c - Listening Lesson Missing Audio:** If a `Listening` lesson is submitted (especially as `Published`) without a valid audio file, the system blocks submission and prompts the Administrator to upload audio.
- **7d - Reading Lesson Missing Passage:** If a `Reading` lesson requiring a passage is submitted without passage text, the system blocks submission and highlights the passage field.
- **7e - Question Missing Correct Answer or Invalid Matching Pairs:** If any question lacks a designated correct answer, or if a `Matching` question has unpaired, duplicate, or incomplete left/right items, the system identifies the invalid question and blocks saving.
- **7f - Non-Existent Score Band or Location:** If the selected score band or Map Location/Building does not exist or has been deactivated, the system rejects the submission and prompts the Administrator to select a valid reference.
- **8a - Media Upload or Database Save Failure:** If media storage or database persistence fails, the system rolls back any partial save, reports the failure with a retry option, and does not mark the lesson as saved or published.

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
| SCR-ADM-05 | Basic 2–4 | Lesson metadata form with audio uploader (Listening) and passage editor (Reading) | **Local app** · New draft lesson metadata form.<br>![Lesson Metadata and Media Form](images/scr-adm-05.png) |
| SCR-ADM-06 | Basic 5–6 | Question builder supporting Multiple Choice, Fill in the Blanks, Error Identification, and Matching | **Local app** · Multiple-choice question editor for a draft Reading lesson.<br>![Question Builder](images/scr-adm-06.png) |
| SCR-ADM-07 | Alternative 7a–7f, 8a | Validation error alerts (missing audio/passage, invalid matching pairs, upload failure) | **Local app** · Required draft metadata errors.<br>![Content Validation Errors](images/scr-adm-07.png) |

## 3.2. Onboarding and Placement Test (FG03, FG05)
*Performed by: Nguyen Diep Than | Reviewed by: Le Tran Nguyen Ngoc | Edited by: Nguyen Diep Than*

---

### UC-ONB-01 - Set Learning Goal and Study Profile
*Performed by: Nguyen Diep Than | Reviewed by: Le Tran Nguyen Ngoc | Edited by: Nguyen Diep Than*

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
*Performed by: Nguyen Diep Than | Reviewed by: Le Tran Nguyen Ngoc | Edited by: Nguyen Diep Than*

**Actors:** Learner  
**Description:** Allows a Learner to complete an initial Placement Test covering Listening and Reading skills so the system can evaluate their starting proficiency level, identify weak areas, and generate initial study-plan recommendations.  
**Trigger:** The Learner selects "Start Placement Test" during onboarding or from the assessment menu.

**Preconditions:**

1. The Learner is authenticated in an active session (`<<include>> Authenticate User`).
2. A curated Placement Test question bank (Listening audio and Reading items) and the assessment service are available.

**Basic Flow:**

1. The Learner initiates the Placement Test during onboarding.
2. The system displays static test instructions, question count, and rules without calling any external AI service.
3. The Learner starts the test; the system loads the Listening and Reading questions along with their required audio/passages and enforces a distraction-free assessment interface with AI assistance disabled.
4. The Learner listens to audio / reads passages, answers the presented questions, and selects "Submit".
5. The system validates the submission and grades the attempt against the stored answer keys using the agreed placement scoring rules.
6. The system persists the Placement Test attempt, evaluated starting score band/level, and weak-area summary to the database.
7. The system generates or updates the Learner's initial study-plan and lesson recommendations and offers access to view the Placement Result (`<<extend>> UC-PLC-02`).

**Alternative Flows:**

- **3a - Audio or Question Content Fails to Load:** If a Listening audio file or question asset fails to load, the system displays a clear error message with a retry option and does not mark the test as completed.
- **4a - Network Disconnection During Test:** If the Learner loses connectivity while answering questions, the system notifies the Learner of the connection loss and preserves local in-progress responses where supported until reconnection; no incomplete attempt is recorded as a finished Placement Test.
- **4b - Learner Exits Mid-Test:** If the Learner leaves or cancels before submitting, the system warns that the attempt is incomplete and does not record a completed Placement Test or invent a starting level.
- **4c - Submit with Missing Answers:** If the Learner attempts to submit with unanswered questions, the system highlights the unanswered items and asks for confirmation (or requires completion) according to the configured submission rule.
- **5a - Duplicate Submission:** If the Learner triggers submission more than once (e.g., double-click or network retry), the system detects the already-processed attempt and prevents duplicate grading or duplicate records.
- **5b or 6a - Grading or Result Save Failure:** If scoring or database persistence fails, the system reports the error, offers retry where possible, and does not present an unsaved result as recorded.
- **1a - Defer Placement Test (If Permitted):** If the Learner chooses to skip/defer the Placement Test, the system records that no placement result exists and ensures later recommendations do not fabricate a placement score.

**Postconditions:**

- **Success:** The completed Placement Test attempt, internal starting level/score band, weak-area breakdown, and initial study-plan recommendations are persisted in the database.
- **Failure / Minimal Guarantee:** No incomplete, interrupted, or unsaved attempt is marked as a completed Placement Test; existing profile data remains intact.

**Special Requirements:**

- **AI Restriction:** Birdie AI Assistant must be strictly disabled during the Placement Test; no in-test hints or answer-revealing assistance may be requested.
- **No Unnecessary AI Calls:** Test instructions and standard UI prompts must be served from static data, not AI APIs.
- **Distraction-Free UI:** Story elements and gamification animations must not obscure audio controls, passages, questions, or answer inputs.
- **Internal Assessment Labeling:** Placement results represent an internal starting estimate and must not be presented as an official TOEIC score.

**Prototype Screens:**

| Screen ID | Flow / Step | Description | Screenshot |
|:---|:---|:---|:---|
| SCR-PLC-01 | Basic 1–2 | Placement Test start screen with static instructions | **Local app** · NEXUS Diagnosis entry screen and sample scan instructions.<br>![Placement Test Start](images/scr-plc-01.png) |
| SCR-PLC-02 | Basic 3–4 | Distraction-free Listening and Reading question interface (AI disabled) | **Local app** · Active diagnostic attempt with restricted Listening playback policy.<br>![Placement Test Interface](images/scr-plc-02.png) |
| SCR-PLC-03 | Alternative 3a, 4a–4c | Error and confirmation states (media load failure, unanswered items warning, exit confirmation) | **Prototype** · Placement scan exit confirmation.<br>![Placement Test Errors](images/scr-plc-03.png) |

---

### UC-PLC-02 - View Placement Result
*Performed by: Nguyen Diep Than | Reviewed by: Le Tran Nguyen Ngoc | Edited by: Nguyen Diep Than*

**Actors:** Learner  
**Description:** Allows a Learner who has completed the Placement Test to view their evaluated starting score band/level, Listening and Reading weak-area breakdown, and initial recommended learning path.  
**Trigger:** Automatically offered after a successful Placement Test submission (`<<extend>> UC-PLC-01`), or triggered when the Learner opens their saved placement summary from the Profile/Progress screen.

**Preconditions:**

1. The Learner is authenticated in an active session (`<<include>> Authenticate User`).
2. A successfully submitted and persisted Placement Test result exists for the authenticated Learner.

**Basic Flow:**

1. The Learner opens the Placement Result screen (immediately after submission or from their profile).
2. The system verifies ownership and retrieves the Learner's persisted Placement Test result, internal starting score band (e.g., 300–400, 400–500), and skill/part-level weak-area summary.
3. The system displays the starting level, performance breakdown across Listening and Reading areas, and an explicit label clarifying that this is an internal estimate rather than an official TOEIC score.
4. The system presents the initial recommended lessons or Featherport starting zone based on the placement result and the Learner's goal.
5. The Learner reviews the summary and selects an action to proceed to the Learning Map or a recommended lesson.

**Alternative Flows:**

- **2a - No Placement Result Available:** If the Learner has not yet completed a Placement Test (e.g., deferred or interrupted), the system displays an empty state explaining that no placement result exists and offers a button to take the Placement Test.
- **2b - Unauthorized Access Attempt:** If a request attempts to retrieve a Placement Result belonging to another user, the system denies access via server-side authorization.
- **2c - Result Retrieval Failure:** If the system cannot fetch the saved placement result due to a server or network error, the system displays an error message with a retry option and does not display fabricated scores.

**Postconditions:**

- **Success:** The Learner has viewed their authorized internal placement result and initial learning recommendations; viewing the result does not modify stored assessment data.
- **Failure / Minimal Guarantee:** No unauthorized or fabricated placement data is displayed.

**Special Requirements:**

- Internal placement levels and score bands must be clearly distinguished from official ETS TOEIC scores.
- Only the authenticated owner of the Placement Test attempt may view its result.

**Prototype Screens:**

| Screen ID | Flow / Step | Description | Screenshot |
|:---|:---|:---|:---|
| SCR-PLC-04 | Basic 1–5 | Placement Result summary showing internal score band, weak areas, and recommended starting path | **Local app** · Submitted diagnostic with accuracy, starting stage, and focus skill.<br>![Placement Result Summary](images/scr-plc-04.png) |
| SCR-PLC-05 | Alternative 2a, 2c | Empty state (test not yet taken) and retrieval error state | **Local app** · No completed diagnostic warning before the first attempt.<br>![Placement Result Empty and Error](images/scr-plc-05.png) |

## 3.3. Map, Lesson, and Progress (FG04, FG05, FG06)
*Performed by: Le Tran Nguyen Ngoc | Reviewed by: Huynh Thanh Phuc | Edited by: Le Tran Nguyen Ngoc*

---

### UC-MAP-01 - Explore Learning Map
*Performed by: Ta Duc Dung | Reviewed by: Le Tran Nguyen Ngoc | Edited by: Ta Duc Dung*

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
6. The Learner may choose to select an available location (`<<extend>> UC-MAP-02`).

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
*Performed by: Ta Duc Dung | Reviewed by: Le Tran Nguyen Ngoc | Edited by: Ta Duc Dung*

**Actors:** Learner  
**Description:** Allows a Learner to select a specific Location or Building on the Featherport Map to view the curated TOEIC lessons and quests assigned to that location and launch an available lesson.  
**Trigger:** The Learner clicks or interacts with a Location/Building on the Learning Map (`<<extend>> UC-MAP-01`).

**Preconditions:**

1. The Learner is authenticated and viewing the Learning Map (`UC-MAP-01`).
2. Location metadata and associated published lesson records are available.

**Basic Flow:**

1. The Learner selects a Location/Building on the Featherport Map.
2. The system checks whether the selected location is unlocked for the Learner according to configured unlock rules.
3. The system retrieves the published lessons assigned to that location (filtered/tagged by TOEIC Part and target score band) along with the Learner's completion status for each lesson.
4. The system displays the Location detail panel listing available lessons, difficulty/score band tags, estimated duration, and interactive characters/quests if present.
5. The Learner selects an available lesson to begin practicing (`<<extend>> UC-LES-01`).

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
*Performed by: Le Tran Nguyen Ngoc | Reviewed by: Huynh Thanh Phuc | Edited by: Le Tran Nguyen Ngoc*

**Actors:** Learner  
**Description:** Allows a Learner to practice a curated TOEIC Listening or Reading lesson in a distraction-free interface supporting multiple question formats, and then submit their attempt for grading.  
**Trigger:** The Learner selects an available lesson from a Map Location (`<<extend>> UC-MAP-02`), Study Plan, or Recommended Lessons list.

**Preconditions:**

1. The Learner is authenticated in an active session (`<<include>> Authenticate User`).
2. The selected lesson is `Published`, accessible to the Learner, and its required questions and media assets (audio or reading passage) are available.

**Basic Flow:**

1. The Learner opens an available lesson.
2. The system loads the lesson's static instructions, media/passage content, and question set in a clean, distraction-free Lesson Player interface, strictly disabling Birdie AI assistance.
3. For each question, the Learner reviews the audio (Listening) or passage (Reading) and interacts with the appropriate answer control:
   - **Multiple Choice:** Selects one option (e.g., A, B, C, or D).
   - **Fill in the Blanks:** Types the missing word or phrase into the designated text input field(s).
   - **Error Identification:** Selects the underlined/highlighted segment of the sentence that contains the grammatical or usage error.
   - **Matching:** Pairs items from the left set with their corresponding items in the right set.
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
| SCR-LES-02 | Basic 3 | Lesson Player UI for Fill in the Blanks, Error Identification, and Matching question types | **Local app** · Part 5 sentence completion using selectable answers.<br>![Lesson Player Multi-Format](images/scr-les-02.png) |
| SCR-LES-03 | Alternative 2a, 4a | Audio/media load failure state and exit-without-submitting confirmation modal | **Prototype** · Lesson exit confirmation.<br>![Lesson Load Error and Exit](images/scr-les-03.png) |

---

### UC-LES-02 - Submit Lesson Attempt
*Performed by: Le Tran Nguyen Ngoc | Reviewed by: Huynh Thanh Phuc | Edited by: Le Tran Nguyen Ngoc*

**Actors:** Learner  
**Description:** Validates a Learner's lesson responses, grades the attempt on the server against stored answer keys, persists the attempt, and updates lesson completion and progress metrics.  
**Trigger:** Included automatically when the Learner clicks "Submit" at the end of `UC-LES-01 - Complete Lesson`.

**Preconditions:**

1. The Learner is authenticated and has an active lesson attempt in progress.
2. The assessment grading service and database are available.

**Basic Flow:**

1. The Learner clicks "Submit" to finalize their lesson responses.
2. The system checks whether all questions have been answered according to the configured submission rule.
3. The system sends the Learner's responses to the server for grading against the securely stored answer keys (handling exact/normalized matching for Fill in the Blanks and pair validation for Matching).
4. The system calculates the attempt score, item-level correctness, and eligible XP/progress updates.
5. The system persists the submitted attempt, graded breakdown, and updated learner progress (`<<include>> Save Attempt and Update Progress`).
6. The system confirms successful submission and transitions the Learner to view the attempt result (`<<extend>> UC-LES-03`).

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
*Performed by: Le Tran Nguyen Ngoc | Reviewed by: Huynh Thanh Phuc | Edited by: Le Tran Nguyen Ngoc*

**Actors:** Learner  
**Description:** Allows a Learner to review their graded lesson attempt after submission, inspect correct/incorrect answers alongside curated static explanations, and optionally request contextual AI explanation for specific questions.  
**Trigger:** Automatically displayed after a successful lesson submission (`<<extend>> UC-LES-02`), or opened later by the Learner from their Progress/Attempt History.

**Preconditions:**

1. The Learner is authenticated in an active session (`<<include>> Authenticate User`).
2. The target lesson attempt has been successfully submitted and persisted, and belongs to the authenticated Learner.

**Basic Flow:**

1. The Learner opens the Attempt Result / Review screen for a submitted lesson attempt.
2. The system verifies ownership and confirms that the attempt status is `Submitted`.
3. The system retrieves the attempt summary (score, accuracy, XP earned) and item-level breakdown (question text, Learner's selected/entered answer, correct answer, and curated static explanation).
4. The system displays the result overview and allows the Learner to inspect each question's feedback.
5. For any reviewed question, the Learner may optionally select "Ask Birdie AI to Explain" (`<<extend>> UC-AI-01 - Ask AI to Explain Answers After Submission`).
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
*Performed by: Ta Duc Dung | Reviewed by: Le Tran Nguyen Ngoc | Edited by: Ta Duc Dung*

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
- Progress calculations (part-level accuracy, streaks, XP totals) must be derived strictly from verified submitted attempts-never manually edited by Administrators.

**Prototype Screens:**

| Screen ID | Flow / Step | Description | Screenshot |
|:---|:---|:---|:---|
| SCR-PRG-01 | Basic 1–5 | Progress Dashboard showing XP, skill/part breakdown, study plan, and recent attempt history | **Local app** · Hero dashboard with diagnostic result, study goal, and part-level accuracy after submission.<br>![Progress and Study Plan](images/scr-prg-01.png) |
| SCR-PRG-02 | Alternative 2a–2b | Empty progress state for new learners and data retrieval error banner | **Local app** · New learner dashboard before any diagnostic or graded practice.<br>![Progress Empty and Error](images/scr-prg-02.png) |

---

### UC-PRG-02 - View Recommended Lessons
*Performed by: Ta Duc Dung | Reviewed by: Le Tran Nguyen Ngoc | Edited by: Ta Duc Dung*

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
*Performed by: Ta Duc Dung | Reviewed by: Le Tran Nguyen Ngoc | Edited by: Ta Duc Dung*

---

### UC-VOC-01 - Save Vocabulary
*Performed by: Ta Duc Dung | Reviewed by: Le Tran Nguyen Ngoc | Edited by: Ta Duc Dung*

**Actors:** Learner  
**Description:** Allows an authenticated Learner to save an unfamiliar English word or phrase encountered during an eligible learning activity or post-submission review into their personal vocabulary notebook, along with its meaning/note, source context, and lesson reference.  
**Trigger:** The Learner selects a word/phrase and clicks "Save to Vocabulary" during an eligible lesson (`<<extend>> UC-LES-01`) or post-submission review.

**Preconditions:**

1. The Learner is authenticated in an active session (`<<include>> Authenticate User`).
2. The vocabulary service and database are available.
3. The Learner is in an eligible practice lesson or post-submission review screen (not an active restricted assessment).

**Basic Flow:**

1. The Learner highlights or selects a word/phrase from the learning content and chooses "Save Vocabulary".
2. The system displays a compact save form pre-filled with the word/phrase, static dictionary meaning (from local/static data, without calling AI), source sentence/context, and lesson reference.
3. The Learner optionally edits or adds a personal study note and confirms saving.
4. The system validates the word data and checks whether the word already exists in the Learner's notebook.
5. The system saves the vocabulary entry with its initial spaced-repetition review state to the Learner's personal notebook.
6. The system displays a confirmation toast/indicator showing the word has been saved.

**Alternative Flows:**

- **4a - Duplicate Word Already Saved:** If the word/phrase already exists in the Learner's notebook, the system applies the agreed duplicate-handling rule (e.g., notifies the Learner and offers to update the existing note or attach the new context without creating a duplicate record).
- **4b - Invalid or Empty Data:** If the word/phrase is empty, exceeds length limits, or contains invalid characters, the system blocks saving and displays a validation message.
- **5a - Save Failure:** If the database or vocabulary service fails to persist the entry, the system displays an error message offering a retry and does not mark the word as saved.

**Postconditions:**

- **Success:** The vocabulary entry (word/phrase, meaning/note, source context, lesson reference, and initial review schedule) is persisted and owned exclusively by the Learner.
- **Failure / Minimal Guarantee:** No corrupted, duplicate, or unconfirmed vocabulary entry is saved.

**Special Requirements:**

- Basic dictionary lookup and definitions must use static/curated dictionary data and must not invoke external AI APIs.
- Saving vocabulary is an independent action separate from reviewing saved vocabulary (`UC-VOC-02`).

**Prototype Screens:**

| Screen ID | Flow / Step | Description | Screenshot |
|:---|:---|:---|:---|
| SCR-VOC-01 | Basic 1–3 | Save Vocabulary popover/modal showing pre-filled word, static meaning, context, and note input | **Prototype** · Vocabulary phrase card inside the lesson with meaning and context.<br>![Save Vocabulary Modal](images/scr-voc-01.png) |
| SCR-VOC-02 | Alternative 4a, 5a | Duplicate-word notice and save-failure error toast | *No capture.* No duplicate-save or failed-save screen in the available interfaces. |

---

### UC-VOC-02 - Review Saved Vocabulary
*Performed by: Ta Duc Dung | Reviewed by: Le Tran Nguyen Ngoc | Edited by: Ta Duc Dung*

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
5. The system computes the next review interval according to the agreed spaced-repetition scheduling rule and persists the updated review state.
6. The system advances to the next due item and repeats steps 3–5 until the review queue is completed.
7. The system displays a session completion summary showing the number of reviewed words.

**Alternative Flows:**

- **2a - Empty Review Queue:** If the Learner has no saved words or no words currently due for review, the system displays an appropriate empty state (e.g., "All caught up for today" or "No saved words yet") and offers an option to browse saved words or return to lessons.
- **3a - Missing Context or Audio:** If a saved word's optional context snippet or audio pronunciation is unavailable, the system indicates the missing asset cleanly and still allows the Learner to review the word and meaning.
- **4a - Review Session Interrupted:** If the Learner exits or loses connection mid-session, only the items already submitted and persisted in step 5 remain recorded; remaining items stay in the due queue for later review.
- **5a - Save Failure:** If the system fails to persist a recall rating, it notifies the Learner, offers a retry, and does not claim the review state was updated.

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
*Performed by: Ta Duc Dung | Reviewed by: Le Tran Nguyen Ngoc | Edited by: Ta Duc Dung*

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

### UC-AI-01 - Ask AI to Explain Answers After Submission
*Performed by: Ta Duc Dung | Reviewed by: Le Tran Nguyen Ngoc | Edited by: Ta Duc Dung*

**Actors:** Learner (Primary), External AI Service (Supporting)  
**Description:** Allows a Learner who has already submitted a lesson or mock test attempt to request a contextual, AI-generated explanation for a specific reviewed question (explaining why the correct answer is right, why the Learner's choice was wrong, and clarifying related grammar/listening points).  
**Trigger:** The Learner clicks "Ask Birdie AI to Explain" on a specific question within a post-submission review screen (`<<extend>> UC-LES-03` or `<<extend>> UC-MCK-02`).

**Preconditions:**

1. The Learner is authenticated in an active session (`<<include>> Authenticate User`).
2. The target lesson or mock test attempt has been successfully submitted and persisted (`Submitted` status).
3. The attempt result and review record exist and belong to the authenticated Learner.
4. The selected question belongs to that submitted attempt.
5. The External AI Service integration is configured and available.

**Basic Flow:**

1. The Learner opens the post-submission review screen for a submitted lesson (`UC-LES-03`) or mock test (`UC-MCK-02`).
2. The Learner selects a specific question and clicks "Ask Birdie AI to Explain" (optionally choosing a focused follow-up prompt such as "Why is my answer wrong?").
3. The system validates on the server side that the attempt belongs to the authenticated Learner and has `Submitted` status.
4. The system retrieves the permitted question context from the database: question prompt, answer options, correct answer key, the Learner's submitted answer, and any curated static explanation.
5. The system strips unnecessary personal data (PII) and sends only the permitted educational context to the External AI Service.
6. The External AI Service generates and returns a contextual explanation.
7. The system validates the response format/safety, displays the explanation in the review panel clearly labeled as **AI-generated**, and logs the request status according to privacy policy.

**Alternative Flows:**

- **3a - Attempt Not Yet Submitted:** If a request references an active or unsubmitted attempt, the system rejects the request on the server side, does not call the External AI Service, and displays a policy notice stating that AI explanations are only available after submission.
- **3b - Unauthorized Attempt Ownership:** If the Learner attempts to request an AI explanation for another user's attempt, the system denies access via server-side authorization without calling the External AI Service.
- **4a - Incomplete Question Context:** If required question data or attempt details are missing or corrupted, the system does not call the External AI Service and informs the Learner that an AI explanation cannot be generated for this item.
- **6a - AI Service Timeout, Quota Exhausted, or Provider Error:** If the External AI Service times out, reaches its rate/quota limit, or returns an error, the system reports temporary AI unavailability, displays the curated static explanation as a fallback (if available), and does not count the failure as a successful AI response.
- **7a - Unsafe or Malformed AI Response:** If the returned content fails safety moderation or format validation, the system withholds the raw response, displays a safe fallback message along with the static explanation, and logs the incident.

**Postconditions:**

- **Success:** A contextual, clearly labeled AI-generated explanation is displayed to the Learner for the reviewed question; the AI never alters attempt scores, answer keys, or learner progress.
- **Failure / Minimal Guarantee:** Restricted or unsubmitted answers are never leaked; fallback static explanations remain accessible if the AI provider fails.

**Special Requirements:**

- **Strict Post-Submission Scope:** Birdie AI must never operate or accept requests while a Learner is actively taking a Placement Test, Lesson, Zone Trial, or Mock Test.
- **API Cost Optimization:** External AI APIs must not be invoked for fixed/static tasks such as dictionary lookups, test instructions, or standard system notifications.
- **Privacy & Security:** Strip unnecessary personal data before calling external providers, protect API credentials on the server side, and ensure AI responses cannot modify database scores or progress.
- **Observability:** Log AI request status (success, timeout, rejected, moderated) in compliance with privacy policies.

**Prototype Screens:**

| Screen ID | Flow / Step | Description | Screenshot |
|:---|:---|:---|:---|
| SCR-AI-01 | Basic 1–2, 7 | Post-submission Review screen showing Birdie AI explanation drawer with "AI-generated" label | **Prototype** · Birdie chat with scripted sample explanations.<br>![AI Explanation Drawer](images/scr-ai-01.png) |
| SCR-AI-02 | Alternative 3a, 6a, 7a | AI unavailable / quota fallback state displaying curated static explanation | **Prototype** · Birdie chat with scripted battery depletion response.<br>![AI Fallback and Error States](images/scr-ai-02.png) |

---

### UC-MCK-01 - Take Mock Test
*Performed by: Ta Duc Dung | Reviewed by: Le Tran Nguyen Ngoc | Edited by: Ta Duc Dung*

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
7. The system confirms submission and offers immediate transition to review the Mock Test result (`<<extend>> UC-MCK-02`).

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
| SCR-MCK-01 | Basic 1–2 | Mock Test lobby displaying explicit exam coverage, question count, and timer rules | *No capture.* The available mock prototype opens directly in a sample Listening session. |
| SCR-MCK-02 | Basic 3–4 | Distraction-free timed Mock Test interface with countdown timer and question navigator (AI disabled) | **Prototype** · Sample Listening exam with countdown and question navigator.<br>![Mock Test Active Exam](images/scr-mck-02.png) |
| SCR-MCK-03 | Alternative 4a, 4c, 5a | Timeout auto-submit notice, unanswered-items confirmation modal, and connection-loss alert | **Prototype** · Quit test confirmation in the timed sample.<br>![Mock Test Alerts](images/scr-mck-03.png) |

---

### UC-MCK-02 - Review Mock Test Result
*Performed by: Ta Duc Dung | Reviewed by: Le Tran Nguyen Ngoc | Edited by: Ta Duc Dung*

**Actors:** Learner (Primary), External AI Service (Supporting, if AI explanation is requested via `UC-AI-01`)  
**Description:** Allows a Learner to review their submitted Mock Test performance, inspect internal Listening and Reading score breakdowns by TOEIC Part, study mistakes with curated static explanations, and optionally request AI explanations.  
**Trigger:** Offered automatically after submitting a Mock Test (`<<extend>> UC-MCK-01`), or opened later from the Learner's Progress/Mock Test History.

**Preconditions:**

1. The Learner is authenticated in an active session (`<<include>> Authenticate User`).
2. A submitted and persisted Mock Test attempt belonging to the authenticated Learner exists.

**Basic Flow:**

1. The Learner opens the Mock Test Result & Review screen for a submitted attempt.
2. The system verifies ownership and confirms that the attempt status is `Submitted`.
3. The system retrieves the internal score summary (Listening score, Reading score, total internal estimate, and accuracy per TOEIC Part) along with explicit coverage labeling (full vs. partial mock).
4. The system displays the performance dashboard and an item-by-item review list highlighting incorrect and unanswered questions alongside correct answers and static explanations.
5. The Learner filters or selects specific questions to review mistakes and study static explanations.
6. For any question, the Learner may optionally request a deeper contextual explanation from Birdie AI (`<<extend>> UC-AI-01 - Ask AI to Explain Answers After Submission`) or save an unfamiliar word (`UC-VOC-01`).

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
| SCR-MCK-04 | Basic 1–4, Alt 4a | Mock Test Result dashboard showing internal L&R breakdown, coverage badge, and part-level chart | *No capture.* No submitted Mock Test score dashboard in the available interfaces. |
| SCR-MCK-05 | Basic 5–6 | Question-by-question Mistake Review screen with static explanation and "Ask Birdie AI" trigger | *No capture.* No Mock Test mistake review in the available interfaces. |

---

## 3.5. Shared Included Use Cases (System Sub-Flows)
*Performed by: Le Tran Nguyen Ngoc | Reviewed by: Huynh Thanh Phuc | Edited by: Le Tran Nguyen Ngoc*

*(Included to ensure 100% consistency between the Mermaid Use-Case Diagrams and the Specification list.)*

---

### UC-SYS-01 - Authenticate User
*Performed by: Le Tran Nguyen Ngoc | Reviewed by: Huynh Thanh Phuc | Edited by: Le Tran Nguyen Ngoc*

**Actors:** Learner, Administrator (via calling use cases)  
**Description:** Reusable security sub-flow (`<<include>>`) that verifies an actor's active session token/cookie and role-based permissions on the server before permitting access to any protected use case.  
**Trigger:** Invoked automatically whenever a user initiates a protected use case (`UC-ACC-05`, `UC-ADM-01`, `UC-ADM-02`, `UC-ONB-01`, `UC-PLC-01`, etc.).

**Preconditions:**

1. The actor initiates a request to a protected route or API endpoint.
2. The authentication and session validation middleware is operational.

**Basic Flow:**

1. The system receives a request containing the actor's session credential (cookie/token).
2. The system verifies the token signature, expiration timestamp, and active account status (confirming the account is not locked).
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
*Performed by: Le Tran Nguyen Ngoc | Reviewed by: Huynh Thanh Phuc | Edited by: Le Tran Nguyen Ngoc*

**Actors:** Learner (via calling use cases)  
**Description:** Reusable persistence sub-flow (`<<include>>`) that atomically stores a graded attempt (from a Lesson, Quest/Zone Trial, or Mock Test) and updates the Learner's completion history, XP, and unlock eligibility in the database.  
**Trigger:** Invoked automatically after server-side grading in `UC-LES-02`, `UC-QST-01`, and `UC-MCK-01`.

**Preconditions:**

1. The Learner is authenticated and the attempt has been graded on the server.
2. The database service is available and supports transactional updates.

**Basic Flow:**

1. The system receives the graded attempt payload (attempt ID, user ID, score, item-level responses, and eligible XP/unlock deltas).
2. The system checks the idempotency/attempt key to ensure this submission has not already been recorded.
3. Within a database transaction, the system inserts the submitted attempt record and item-level results.
4. Within the same transaction, the system updates the Learner's cumulative progress metrics (completed activities, XP total, part-level statistics, and eligible zone unlocks).
5. The system commits the transaction and returns confirmation to the calling use case.

**Alternative Flows:**

- **2a - Duplicate Submission Detected:** If the attempt ID has already been persisted, the system skips re-inserting and returns the existing saved result without duplicating XP or unlocks.
- **3a or 4a - Transaction or Database Failure:** If any write step fails, the system rolls back the entire transaction so attempt records and progress metrics remain consistent, and returns a persistence error to the calling use case.

**Postconditions:**

- **Success:** Both the submitted attempt and the corresponding learner progress/XP updates are atomically persisted.
- **Failure / Minimal Guarantee:** No partial writes, inconsistent progress totals, or duplicate XP rewards occur.

**Special Requirements:**

- Must execute atomically (all-or-nothing transaction) and idempotently to guarantee progress data integrity.

**Prototype Screens:**

*(Shared backend persistence sub-flow; UI confirmation and save-failure retry screens are represented in the calling use cases `SCR-LES-05`, `SCR-QST-02`, and `SCR-MCK-03`.)*

**Local app** · The submitted lesson appears as completed in the sector with a Review link after a fresh sign-in.

![Completed lesson available for review](images/scr-sys-02.png)

---

## 4. Requirements-to-Use-Case Traceability Matrix
*Performed by: Le Tran Nguyen Ngoc | Reviewed by: Huynh Thanh Phuc | Edited by: Le Tran Nguyen Ngoc*

*(Replace `[FR-XXX-XX]` placeholders with the exact finalized Functional Requirement IDs from `vision_document.md` before final PDF export.)*

| Vision FR ID | Functional Requirement Summary | Use Case ID | Diagram | Prototype Screens | Status |
|:---|:---|:---|:---|:---|:---|
| `FR-ACC-01` | Guest can register a Learner account | `UC-ACC-01` | Diagram 1 | `SCR-ACC-01`, `SCR-ACC-02` | Draft |
| `FR-ACC-02` | User can log in with role-based session | `UC-ACC-02` | Diagram 1 | `SCR-ACC-03`, `SCR-ACC-04` | Draft |
| `FR-ACC-03` | Authenticated user can log out securely | `UC-ACC-03` | Diagram 1 | `SCR-ACC-05` | Draft |
| `FR-ACC-05` | User can update own account info/password | `UC-ACC-05` | Diagram 1 | `SCR-ACC-08`, `SCR-ACC-09` | Draft |
| `FR-ADM-01` | Admin manages accounts (roles, lock/unlock; no score edits) | `UC-ADM-01` | Diagram 1 | `SCR-ADM-01`–`SCR-ADM-03` (planned) | Draft |
| `FR-ADM-02` | Admin creates/edits/publishes curated Listening & Reading lessons | `UC-ADM-02` | Diagram 1 | `SCR-ADM-04`–`SCR-ADM-07` | Draft |
| `FR-ONB-01` | Learner sets study goal, time commitment, and profile | `UC-ONB-01` | Diagram 1 | `SCR-ONB-01`, `SCR-ONB-02` | Draft |
| `FR-PLC-01` | Learner takes initial Placement Test (AI disabled) | `UC-PLC-01` | Diagram 1 | `SCR-PLC-01`–`SCR-PLC-03` | Draft |
| `FR-PLC-02` | Learner views internal Placement Result and weak areas | `UC-PLC-02` | Diagram 1 | `SCR-PLC-04`, `SCR-PLC-05` | Draft |
| `FR-MAP-01` | Learner explores 2D Featherport Learning Map | `UC-MAP-01` | Diagram 2 | `SCR-MAP-01`, `SCR-MAP-02` | Draft |
| `FR-MAP-02` | Learner selects a Location/Building to view assigned lessons | `UC-MAP-02` | Diagram 2 | `SCR-MAP-03`, `SCR-MAP-04` | Draft |
| `FR-LES-01` | Learner completes distraction-free lessons (4 question types) | `UC-LES-01` | Diagram 2 | `SCR-LES-01`–`SCR-LES-03` | Draft |
| `FR-LES-02` | System grades and persists submitted lesson attempts | `UC-LES-02` | Diagram 2 | `SCR-LES-04`, `SCR-LES-05` | Draft |
| `FR-LES-03` | Learner reviews submitted attempt results and static explanations | `UC-LES-03` | Diagram 2 | `SCR-LES-06`, `SCR-LES-07` | Draft |
| `FR-PRG-01` | Learner views progress dashboard, XP, and study plan | `UC-PRG-01` | Diagram 2 | `SCR-PRG-01`, `SCR-PRG-02` | Draft |
| `FR-PRG-02` | Learner views recommended lessons based on score band/weak areas | `UC-PRG-02` | Diagram 2 | `SCR-PRG-03`, `SCR-PRG-04` | Draft |
| `FR-VOC-01` | Learner saves vocabulary with context to notebook | `UC-VOC-01` | Diagram 2 | `SCR-VOC-01`, `SCR-VOC-02` | Draft |
| `FR-VOC-02` | Learner reviews saved vocabulary via spaced repetition | `UC-VOC-02` | Diagram 2 | `SCR-VOC-03`, `SCR-VOC-04` | Draft |
| `FR-QST-01` | Learner completes quests and zone trials for rewards/unlocks | `UC-QST-01` | Diagram 2 | `SCR-QST-01`, `SCR-QST-02` | Draft |
| `FR-AI-01` | Learner asks Birdie AI to explain answers strictly after submission | `UC-AI-01` | Diagram 2 | `SCR-AI-01`, `SCR-AI-02` | Draft |
| `FR-MCK-01` | Learner takes timed TOEIC Mock Test (AI disabled) | `UC-MCK-01` | Diagram 2 | `SCR-MCK-01`–`SCR-MCK-03` | Draft |
| `FR-MCK-02` | Learner reviews Mock Test breakdown and mistakes | `UC-MCK-02` | Diagram 2 | `SCR-MCK-04`, `SCR-MCK-05` | Draft |
| `FR-SEC-01` | Server-side authentication and RBAC enforcement | `UC-SYS-01` | Diagram 1 | `SCR-SYS-01` | Draft |
| `FR-PRG-03` | Atomic attempt persistence and progress/XP updates | `UC-SYS-02` | Diagram 2 | *(Via calling UCs)* | Draft |