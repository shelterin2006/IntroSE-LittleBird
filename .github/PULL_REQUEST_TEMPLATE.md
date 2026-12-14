## 1. Task Reference & Assignees
- **Jira Task:** `[TASK-<number>]` (use the actual issue key)
- **Feature Spec (if FG01–FG10 / major change):** `src/specs/<NNN>-.../` *(or N/A for small fix/chore)*
- **Deliverable Lead / Tagged Reviewer:** `@mention` *(Tech lead / Doc lead / DevOps lead / UI lead)*

---

## 2. Type of Change
- [ ] Feature (new functionality or deliverable)
- [ ] Bug fix (resolves a defect or issue)
- [ ] Documentation (updates or additions to `docs/` Markdown/PDF)
- [ ] Refactor (code cleanup or restructuring without functional change)
- [ ] Test (unit, integration, or manual test cases)
- [ ] Chore / CI / Coolify (tooling, workflows, Docker, or build configuration)

---

## 3. Description (Required by Team Contract Section 6)

### What Changed?
<!-- Summarize what was modified or removed -->
- 

### Why?
<!-- Motivation, Jira requirement, or bug root cause -->
- 

---

## 4. Verification Evidence (Evidence Gate)

### Business Logic / API / CI Verification
<!-- List companion test files, positive + negative cases covered, and paste local command output -->
- **Test files / rules covered:** 
- **Positive case(s):** 
- **Negative / boundary case(s):** 
- **Commands & result:** 

### UI Verification (Desktop `>= 1024px`, Target `1280×800`)
<!-- Attach desktop screenshot/video for UI PRs; write N/A if no UI changes -->
- **Viewport & browser tested:** 
- **Console errors:** None / N/A
- **Screenshot / recording:** 

### AI Assistance Disclosure (Optional — replaces manual per-commit AI-LOG conflicts)
<!-- Tool/Model used, scope of assistance, and how you verified the output -->
- **AI Tool / Model:** None / `<tool & model>`
- **Verification performed by author:** 

---

## 5. Pre-Merge Self-Checklist (Definition of Done)
- [ ] **No Secrets:** No API keys, Coolify tokens, credentials, or passwords are hardcoded or tracked.
- [ ] **Environment Sync:** `.env.example` updated with placeholders if application env vars changed.
- [ ] **Branch & Commit Standards:** Branch follows `<type>/<short-description>` from `staging` and PR title follows Conventional Commits.
- [ ] **Mandatory Unit Tests:** Companion unit tests added/updated for all modified business logic (positive + negative cases).
- [ ] **Code Hygiene:** Linter/typecheck/build run locally; no dead code or leftover debug prints.
- [ ] **Docs & Attribution Scope:** Affected `docs/` updated with `Performed by: | Reviewed by: | Edited by:` and PDF export (exempt for code, workflows, `README.md`, `CONTRIBUTING.md`, and `src/.specify/`).

---

## 6. Reviewer Checklist
*(To be completed by the designated independent peer reviewer before approving)*
- [ ] Output matches Jira task and spec requirements.
- [ ] Business-logic changes include companion unit tests and passing evidence.
- [ ] Security controls and secret hygiene verified.
- [ ] Response submitted within the **48-hour SLA** (Section 6).
- [ ] *Disagreement Policy:* If review comments exceed 2 rounds without consensus, switch to a call / Technical Lead decision (Section 9).
