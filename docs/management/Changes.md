# Little Bird TOEIC Journey - PA4 Changes Log
*Performed by: Lê Trần Nguyên Ngọc | Reviewed by: Huỳnh Thanh Phúc | Edited by: Lê Trần Nguyên Ngọc*

## 1. Overview
*Performed by: Lê Trần Nguyên Ngọc | Reviewed by: Huỳnh Thanh Phúc | Edited by: Lê Trần Nguyên Ngọc*

This document records all final revisions made to project documentation for the **PA4-2026** submission compared to the **PA3-2026** baseline. In accordance with PA4 submission guidelines, a single `Changes.md` file is maintained for the entire PA4 package, organized into dedicated sections for each revised document.

| Revised Document | PA3 Baseline | PA4 Revision Summary | Owner |
|:---|:---|:---|:---|
| `Use_Case_Document.md` | PA3 Submission (22 actor-goal use cases and 2 shared sub-flows) | Refined UML relationships, added account recovery and screen evidence, distinguished NEXUS and planned Placement behavior, and mapped the Vision requirements. | Le Tran Nguyen Ngoc |

## 2. Changes to Use-Case Model and Specifications (`Use_Case_Document.md`)
*Performed by: Lê Trần Nguyên Ngọc | Reviewed by: Huỳnh Thanh Phúc | Edited by: Lê Trần Nguyên Ngọc*

### 2.1. Summary of Changes vs. PA3 Version
*Performed by: Lê Trần Nguyên Ngọc | Reviewed by: Huỳnh Thanh Phúc | Edited by: Lê Trần Nguyên Ngọc*

| Change ID | Target Section | Category | Description of Change | Reason / Source |
|:---|:---|:---|:---|:---|
| `CHG-UC-01` | Section 2 (`Actors and Diagrams` — Actors Table & Notation) | UML Compliance Fix | Added abstract primary actor `Authenticated User` to the Actors table and updated the diagram notation summary to specify primary/supporting actor placement, actor generalization, and strict UML `<<include>>` / `<<extend>>` rules. | Instructor feedback identifying non-UML-compliant Use-Case Diagrams. |
| `CHG-UC-02` | Section 2.1 (`Diagram 1 - Account, Administration, and Onboarding`) | UML Compliance Fix & Vision Coverage | Added `<<Actor>>` stereotypes, introduced Actor Generalization (`Learner` and `Administrator` generalizing `Authenticated User` for `UC-ACC-03` and `UC-ACC-05`), restored `UC-ACC-04 Recover Account` for `Guest`, removed the invalid sequential `<<extend>>` arrow from `UC-PLC-02` to `UC-PLC-01`, and added `<<include>>` from `UC-PLC-02` to `UC-SYS-01`. | Instructor UML feedback and Vision coverage review (`FR-FG01-019`). |
| `CHG-UC-03` | Section 2.2 (`Diagram 2 - Learning Journey and Support`) | UML Compliance Fix | Added `<<Actor>>` stereotypes, repositioned `External AI Service` as a Supporting Actor on the right of the System Boundary with a solid association (`---`), and removed invalid `<<extend>>` arrows modeling sequential workflows (`UC-MAP-02` → `UC-MAP-01`, `UC-LES-01` → `UC-MAP-02`, `UC-LES-03` → `UC-LES-02`, `UC-MCK-02` → `UC-MCK-01`). Retained `<<extend>>` strictly for true optional extensions (`UC-VOC-01` → `UC-LES-01`, `UC-PRG-02` → `UC-PRG-01`, `UC-AI-01` → `UC-LES-03` and `UC-MCK-02`). | Instructor feedback identifying non-UML-compliant Use-Case Diagrams. |
| `CHG-UC-04` | Document Header (PDF Export Styling) | Formatting Enhancement | Added `@page` CSS print pagination rules (`Page X of Y` at bottom-right) so exported PDFs include automatic page numbering. | Improve readability and formatting quality of the exported PDF submission. |
| `CHG-UC-05` | Section 1, Section 2, Section 3.1 (`UC-ACC-04`) | Vision Coverage | Restored `UC-ACC-04 - Recover Account` (bringing the model to 23 actor-goal Use Cases + 2 shared sub-flows) with full 8-part specification and planned screens to cover `FR-FG01-019`. | PA4 review identifying missing account recovery coverage from `Vision_Document.md`. |
| `CHG-UC-06` | Section 3.4 (`UC-VOC-01`) | Vision Coverage | Expanded `UC-VOC-01 - Save and Manage Vocabulary` with Alternative Flows `1a` (Search/Filter), `1b` (Edit personal note/meaning), and `1c` (Delete saved entry) to fully cover `FR-FG09-005`. | PA4 review identifying incomplete vocabulary management flows. |
| `CHG-UC-07` | Section 3.4 (`UC-AI-01`) | Vision Coverage | Expanded `UC-AI-01 - Ask Birdie AI for Explanations and Study Help` with Alternative Flows `1a` (permitted non-assessment contextual study help) and `1b` (AI practice recommendations) to cover `FR-FG08-002`–`004` while keeping active-assessment restrictions intact. | PA4 review identifying missing Birdie AI contextual help and recommendation flows. |
| `CHG-UC-08` | Sections 3.1 to 3.3 | Codebase and Vision Alignment | Described the ten-item NEXUS flow, saved diagnostic outcome and assessment errors. Recorded the Vision's fifty-question scoring and immediate zero-result skip as planned. Clarified selectable-answer lesson delivery and the current draft editor. | Differences between Vision requirements and the assessed application. |
| `CHG-UC-09` | Section 4 | Traceability | Linked 25 use cases to their corresponding functional requirements and accounted for all 149 atomic Vision requirements, including cross-cutting UI behavior. Recorded source-level support, conditional support, partial scope, planned scope and verification gaps. | PA3 traceability and PA4 implementation consistency. |
| `CHG-UC-10` | Sections 2 and 3 | Model and Flow Consistency | Added the authentication sub-flow to Diagram 2, recorded the sign-up client behavior and retry-safe logout, scoped vocabulary extensions to contextual saving, and described idempotent vocabulary review and eligible lesson awards. | Match shared-use-case behavior and persistence rules. |
| `CHG-UC-11` | Section 3 and submission assets | Screen Evidence | Packaged the existing 44 images and added nine design captures for recovery, account management, the Notebook and Mock Test flows. Labeled prototype and local-build captures. | PA3 screen evidence and portable exports. |
| `CHG-UC-12` | Section 1 and submission package | Packaging | Linked the packaged Vision and Project Plan, used the required `Changes.md` filename, and exported the use-case Markdown to PDF. | PA4 submission guidelines. |
| `CHG-UC-13` | Sections 3.1 to 3.5 and Section 4.3 (`UC-ACC-01`–`04`, `UC-ADM-01`, `UC-MAP-01`–`02`, `UC-LES-01`–`03`, `UC-PRG-01`–`02`, `UC-VOC-02`, `UC-AI-01`, `UC-SYS-01`–`02`) | Specification Continuation | Appended uniform `Implementation scope` summaries to the remaining 14 use cases, added `UC-LES-03` `<<extend>> UC-VOC-01` handoff, `Groq`/Notebook-restriction continuation notes in `UC-AI-01`, `sm2-v1` notes in `UC-VOC-02`, 4-column `Prototype Screens` headers (`UC-ACC-04`, `UC-ADM-01`, `SCR-SYS-02`), and appended Section 4.3 readiness summary without removing prior text. | Complete unfinished per-UC alignment with `Software_Architecture.md` and `Use_Document_review.md`. |
| `CHG-UC-14` | Sections 1–3, `UC-PLC-01`–`02`, `UC-VOC-02`, `UC-SYS-02`, Section 4.1 | Draft Reconciliation & Restoration | Restored missing detailed sections from the prior `Use_Case_Document` draft into `Use_Case_Document.md`—Section 1 MVP/phased context, Section 2 strict UML 2.5 & Administrator scope notes, Section 3 Edge/PostgreSQL screenshot provenance, full 7-step `UC-PLC-01` & 5-step `UC-PLC-02` Placement/Skip flows harmonized with current NEXUS diagnostics, `UC-VOC-02` `Alt 5a` notification, `UC-SYS-02` generalized sub-flow wording, and Section 4.1 PA4 milestone status mapping—while retaining all 149 atomic Vision FRs and 53 local/prototype screenshots. | Reconcile earlier draft details with the PA4 review updates. |

### 2.2. Detailed Breakdown of Revisions
*Performed by: Lê Trần Nguyên Ngọc | Reviewed by: Huỳnh Thanh Phúc | Edited by: Lê Trần Nguyên Ngọc*

1. **UML 2.5 Use-Case Diagram Corrections (`CHG-UC-01` – `CHG-UC-03`):**
   - Removed invalid sequential `<<extend>>` arrows across both diagrams, keeping `<<extend>>` exclusively for genuine optional behavioral extensions.
   - Introduced `Authenticated User` generalization for `Learner` and `Administrator` sharing `UC-ACC-03` and `UC-ACC-05`.
   - Standardized `<<Actor>>` labels, left/right placement for Primary vs. Supporting actors, and solid associations (`---`).

2. **Vision Coverage & Behavioral Alignment (`CHG-UC-05` – `CHG-UC-08`):**
   - Added `UC-ACC-04` (`FR-FG01-019`), expanded `UC-VOC-01` with search/edit/delete (`FR-FG09-005`), and expanded `UC-AI-01` with permitted non-assessment contextual help and practice recommendations (`FR-FG08-002`–`004`).
   - Documented the zero-result skip as a Vision requirement and the ten-question NEXUS diagnostic as the supported flow. Clarified single-choice lesson interactions.

3. **Traceability, Formatting, and Packaging (`CHG-UC-04`, `CHG-UC-09`):**
   - Finalized Section 4 Traceability Matrix with real PA4 statuses and Vision FR mappings, embedded PDF `@page` numbering, and renamed the changelog file to `Changes.md` per PA4 submission guidelines.

4. **Non-Destructive Use-Case Continuation & Draft Restoration (`CHG-UC-13`, `CHG-UC-14`):**
   - Completed `Implementation scope` annotations across all 25 use cases, aligned `UC-AI-01` (`Groq` conditional status and Notebook/recall restrictions), `UC-LES-03` (`UC-VOC-01` extension), `UC-PRG-01`–`02`, `UC-MAP-01`–`02`, and `UC-VOC-02` (`sm2-v1`), standardized 4-column `Prototype Screens` tables (`UC-ACC-04`, `UC-ADM-01`, `SCR-SYS-02`), and appended Section 4.3.
   - Restored missing detailed sections from the earlier `Use_Case_Document` draft (`UC-PLC-01` and `UC-PLC-02` full Placement/Skip flows alongside NEXUS diagnostics, Sections 1–3 UML/Edge-capture provenance, `UC-SYS-02` full sub-flow wording, and Section 4.1 milestone status mapping) without losing any atomic Vision FRs or screenshot evidence.

## 3. Submission Materials
*Performed by: Nguyễn Diệp Thân | Reviewed by: Lê Trần Nguyên Ngọc | Edited by: Nguyễn Diệp Thân*

| Material | PA4 scope |
|---|---|
| Software architecture and use cases | Scope Birdie availability to the page used for tutoring or active assessment and require owned submitted evidence for review. |
| Sprint planning and demonstration | Document the Sprint 4 backlog and cross-reference the FG08 and FG09 demonstration deliverables. |
