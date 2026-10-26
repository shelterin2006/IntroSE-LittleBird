## 1. Task Reference & Assignees
- **Jira Task:** `[SE-XXX]` (e.g., SE-12)
- **Deliverable Lead / Tagged Reviewer:** `@mention` *(Notice the leader of that part: Tech lead / Doc lead / DevOps lead / UI lead)*

---

## 2. Type of Change
- [ ] Feature (new functionality or deliverable)
- [ ] Bug fix (resolves a defect or issue)
- [ ] Documentation (updates or additions to Markdown/PDF)
- [ ] Refactor (code cleanup or restructuring without functional change)
- [ ] Test (unit, integration, or manual test cases)
- [ ] Chore / DevOps (tooling, CI/CD, or build configuration)

---

## 3. Description (Required by Team Contract Section 6)

### What Changed?
<!-- What did you implement, modify, or remove? -->
- 

### Why?
<!-- What is the motivation or requirement behind this change? -->
- 

### How Was It Tested?
<!-- Describe the tests run locally: unit tests, integration tests, or manual test cases in /docs/test/ -->
- 

---

## 4. Pre-Merge Self-Checklist (Definition of Done)
Please ensure all criteria from the **Group Formation Contract (Sections 4, 5 & 6)** are met before requesting review:

- [ ] **No Secrets:** No API keys, credentials, or passwords are hardcoded or tracked.
- [ ] **Environment Sync:** `.env.example` has been updated with placeholders if new variables were added.
- [ ] **Branch & Commit Standards:** Branch follows `type/short-description` and commits follow `type(scope): message`.
- [ ] **Code Hygiene:** Formatter and linter have been run locally; no dead code or leftover debugging prints.
- [ ] **Documentation Attribution:** If editing Markdown docs, the header line `Performed by: | Reviewed by: | Edited by:` is updated.
- [ ] **AI-Assisted Code Policy:** If AI coding tools were used, code was thoroughly reviewed, verified, tested, and tracked in `AI-LOG`.
- [ ] **Local Verification:** All related tests pass and the application builds/runs cleanly on local machine.

---

## 5. Reviewer Checklist
*(To be completed by the designated peer reviewer before approving)*
- [ ] Verified that output matches Jira task requirements.
- [ ] Code/documentation is clear, readable, and well-structured.
- [ ] Response submitted within the **48-hour SLA** (Section 6).
- [ ] *Disagreement Policy:* If review comments exceed 2 rounds without consensus, switch to a direct call / Technical Lead decision (Section 9).