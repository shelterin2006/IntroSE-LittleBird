# Group Formation Contract

**Group Name:** ??
**Date:** October 18, 2026  
**Course:** Introduction to Software Engineering (Intro SE)

---

## Main Contents

This document is the result of discussion and consensus among group members during the first meeting, establishing the group’s core values:

| No. | Student ID | Full Name | Email | Phone |
| :---: | :---: | :--- | :--- | :---: |
| 1 | 24127005 | Su Truong Giang | stgiang2422@clc.fitus.edu.vn | 0832392604 |
| 2 | 24127090 | Le Tran Nguyen Ngoc | ltnngoc2415@clc.fitus.edu.vn | 0931442716 |
| 3 | 24127105 | Huynh Thanh Phuc | htphuc2413@clc.fitus.edu.vn | 0902814207 |
| 4 | 24127120 | Nguyen Diep Than | ndthan2408@clc.fitus.edu.vn | 0366294347 |
| 5 | 24127171 | Tạ Đức Dũng | dungta386469@gmail.com | 0967353256 |

---

## 1. Group Information

**Group Name:** ??  

### Roles in Group

| No. | Student ID | Full Name | Role |
| :---: | :---: | :--- | :--- |
| 1 | 24127005 | Su Truong Giang | DevOps / Tester / Quality lead |
| 2 | 24127090 | Le Tran Nguyen Ngoc | Proposal / Documentation lead |
| 3 | 24127105 | Huynh Thanh Phuc | Technical lead |
| 4 | 24127120 | Nguyen Diep Than | Leader / Scrum Master |
| 5 | 24127171 | Tạ Đức Dũng | Survey lead / UI, UX lead |

---

## 2. Group Working Principles

### Must Follow (Mandatory)
- Attend meetings on time, submit deadlines on schedule (notify in advance for unexpected circumstances).
- Be serious during meeting hours and group activities.
- Respect everyone in meetings, always listen and contribute constructive opinions.
- Always support other members.

### Must Not Do (Prohibited)
- Absent from meetings or group activities without valid reason (if there is a reason, must notify at least 6 hours in advance).
- Distract during meetings (e.g., using phone, playing games, doing personal work).
- Criticize individuals without constructive intent or clear basis.
- Neglect assigned work, affecting overall group progress.

### Should Do (Recommended, Not Mandatory)
- Contribute creative ideas beyond assigned tasks.
- Proactively ask and update overall group progress to ensure everyone follows the plan.
- Maintain a learning attitude and listen to others’ opinions.

---

## 3. Group Communication Plan

- **Weekly meeting frequency:** 2 times
- **Time:**
  - Wednesday evenings: 8:00 PM – 10:00 PM
  - Sunday evenings: 8:00 PM – 10:00 PM
- **Location:** Online via Google Meet
- **Notification channels:** Discord, Messenger, Zalo, mobile phone
- **Minimum advance notice:** 24 hours (urgent: 6 hours)
- **Response requirement:** Members must reply to notifications to confirm receipt and reading.
- **Non-response protocol:** If a member does not respond to a meeting invitation or any notification, the group leader or secretary will call directly; if there is still no response, it will be assessed as affecting activity quality.

---

## 4. Work Schedule and Deadlines

### Sprint Cadence
Each project assignment (PA) is one Sprint of about 2–3 weeks, run with the Scrum process required by the course. The two weekly meeting slots in Section 3 are used for the following events. Minutes of every event are recorded in the weekly report, following the format of the "WeeklyReports" document.

| Event | When | Purpose and Output |
| :--- | :--- | :--- |
| **Sprint Planning** | First meeting after the PA is released | Read the assignment, split it into tasks, create and assign every task in Jira, agree on the internal deadline. |
| **Scrum Meeting 1** | About one week into the sprint | Each member reports what is done, what is next, and any blocker. Re-prioritize if needed. |
| **Scrum Meeting 2** | At least 3 days before the internal deadline | Same format as Scrum Meeting 1. Decide what to cut if the sprint is at risk. |
| **Sprint Review** | After all deliverables are ready, before the official deadline | Check deliverables against the assignment checklist, hold a short retrospective, and review this contract (Section 10). |

### Milestones and Deadlines for each PA
- Official deadlines are set by the instructors on Moodle.
- The group sets an **internal deadline 24 hours before the official deadline**; the last 48 hours are reserved for internal submission, and the last 24 hours are reserved for final review, PDF export, Git log export, and packaging.
- The lead of a deliverable is responsible for splitting it into tasks and making sure it is finished, but every member takes part in the work, as required for full-stack engineers.
- The submission package contains the original Markdown files, the PDF files converted from Markdown, the Git log, and is compressed as a zip file according to the instructors.

### Task Management Rules (Jira & GitHub)
- Every task related to the project is logged in Jira: report writing, coding, self-training, and design tasks.
- Each task is assigned to exactly one member (no shared tasks). Large work is split into smaller tasks.
- Each task has a creation date, an assignment date, and a completion date. Tasks are created and assigned before the work starts and marked done when the work is actually finished.
- Screenshots of all tasks are pasted into the weekly report.
- Pull requests, documents, CI/CD, and updates in the codebase require reports and notification to the leader of that part.

### Definition of Done
A task is done only when:
- The output matches the task description and the assignment requirements;
- It has been reviewed by at least one other member or the leader of the part (Section 6);
- Related tests pass and related documents are updated;
- The changes are merged into the `main` branch and the Jira task is marked completed.

### Availability
During Sprint Planning, each member announces known unavailable periods (exams, deadlines of other courses). The plan takes these into account so that workload is balanced. Later changes are announced at least 24 hours in advance (6 hours for emergencies), as in Section 2.

### Contingency Plans
1. **Early warning:** A member who cannot finish a task on time reports it in the group chat or at the next Scrum meeting as soon as the risk is known, not on the deadline day.
2. **Help first:** Other members help or take over part of the work. Any reassignment is updated in Jira before the new work starts.
3. **Cut scope, not quality:** If the sprint is still at risk, the group reduces optional content using the priorities Must, Should, Could. Mandatory items of the assignment and the submission format are never cut.
4. **Member leaves the course:** The remaining members continue the project and redistribute tasks in an extra planning meeting within one week. Expectations for scope and quality stay the same.
5. **Missed deadline without notice:** Handled by the penalty rules in Section 11.

---

## 5. Code and Documentation Standards

### Repository and Folder Structure
The group uses one private GitHub repository for both source code and documentation; instructors and TAs are invited when they request access. The folder structure follows the course suggestion:
- `/src`: source code
- `/docs/management/`: planning documents and reports (weekly reports, status reports, this contract)
- `/docs/requirements/`: vision document, use cases
- `/docs/analysis-and-design/`: architecture document, diagrams, UI design, decision records
- `/docs/test/`: test plan, test cases, test reports

### Secrets
API keys, passwords, and credentials are never committed. Local secrets live in a `.env` file listed in `.gitignore`; the repository only contains `.env.example` with placeholder values. If a secret is committed by mistake, the owner revokes or replaces it immediately and informs the DevOps / Tester / Quality lead.

### Git Workflow
The group follows GitHub Flow:
- `main` is always in a working state. Nobody pushes directly to `main`; branch protection requires a pull request with at least one approval.
- One short-lived branch per task, created from the latest `main`, named `type/short-description` (e.g., `feat/login-form`, `fix/search-filter`, `docs/team-contract`). Branches are deleted after merging.
- Commit messages follow Conventional Commits: `type(scope): followed by a short description` (e.g., `feat`, `fix`, `docs`, `refactor`, `test`, `chore`). Example: `docs(contract): add conflict resolution section`.
- Commits are small and frequent, and each member commits with their own account, so the Git log reflects real contributions.

### Coding Conventions and Tools
- The Technical lead proposes the technology stack, and the group decides it using Section 8. The choice is recorded in a decision record.
- The DevOps / Tester / Quality lead sets up one shared linter and formatter configuration. Every member runs it before opening a pull request.
- Code follows the standard style guide of the chosen language or framework. Identifiers are in English and descriptive. No unused code, no commented-out code, and no hard-coded configuration values.
- Comments explain *why*, not *what* the code does.
- UI design is done in Figma, and links to the designs are kept in `/docs/analysis-and-design/`.

### AI-Assisted Development
- Every member registers an account on an AI coding platform. The group agrees on one shared main AI skills, AI-LOG to keep results consistent.
- AI output is a draft. The member who uses it must read, understand, and test it, and it goes through the same review as any other contribution.
- Secrets, credentials, and personal data are never put into AI prompts.
- Spec Kit will be set up following the instructors’ guide and be used throughout the project.

### Documentation Standards
- All documents are written in English in Markdown. Diagrams use Mermaid whenever possible.
- The first line after each section header states who performed the work, who reviewed it, and who edited it:
  `Performed by: <Name> | Reviewed by: <Name> | Edited by: <Name>`
- Each Markdown file is also exported to PDF. Both formats are submitted.
- Documents are changed through pull requests, like code, so the history shows who wrote and who reviewed each change. A code change that affects a document updates that document in the same pull request.
- The repository `README.md` explains what the project is and how to run it.
- Writing should be clear and use short sentences. The author checks spelling and grammar before requesting a review.

---

## 6. Code Review and Testing Procedures

### Code and Document Review
- Every pull request, for code and for documents, is reviewed by at least one member who is not the author. The author merges only after approval and a passing check.
- The reviewer responds within **48 hours**, in line with the response rule in Section 3. If the reviewer cannot, they say so and name a replacement.
- Pull requests are small and focused on one task. The description states what changed, why, how it was tested, and links the task.
- Reviewers check: it works as the task describes, it is easy to read, it has tests, it contains no secrets, and related documents are updated.
- A pull request is approved when it clearly improves the project, even if it is not perfect. Comments are about the code or text, never about the person, and are polite and specific.
- Review comments are resolved in the pull request, so the reasons stay on record.

### Testing
- Each member writes tests for their own code: unit tests for business logic, and integration tests for important API or data flows.
- Key use cases are also checked by manual test cases written in `/docs/test/`, each with steps and expected results.
- Tests are run locally before opening a pull request. When automated checks (for example GitHub Actions) are set up by the DevOps / Tester / Quality lead, formatting, linting, and tests must pass before merging.
- Bugs are logged as tasks in Jira with steps to reproduce and are fixed by the author of the affected code unless the group reassigns them.
- The DevOps / Tester / Quality lead owns the test plan and test reports, with input from all members.

---

## 7. Accountability and Performance

### Criteria for Measuring Contribution
Contribution is measured by finished work that meets the Definition of Done, not by the number of lines of code or commits.

| Criterion | What is measured | Evidence |
| :--- | :--- | :--- |
| **Task completion** | Tasks finished by their due dates and meeting the Definition of Done | Jira history (creation, assignment, completion dates) |
| **Quality of work** | Little rework after review, few defects found later | Pull request history, test reports |
| **Participation** | Attendance, punctuality, response time to messages | Meeting minutes, weekly reports, chat |
| **Collaboration** | Reviews done on time, helping others, sharing knowledge | Pull request reviews, Scrum reports |
| **Documentation** | Complete, clear documents with performed/reviewed/edited lines | Files in `/docs` |

### Handling Underperformance or Lack of Participation
1. **Reminder:** The Scrum Master reminds the member in the next Scrum meeting or in the group chat, with the specific task or rule concerned.
2. **Private talk:** Within 48 hours, the Scrum Master or the leader responsible for that task talks privately with the member to find the cause and agree on a recovery plan with dates. If the Scrum Master is the one concerned, the leader of the part will hold this role.
3. **Group discussion and written warning:** If there is no improvement by the next meeting, the issue is discussed with the whole group and a written warning is recorded in the meeting minutes.
4. **Escalation:** If the problem continues, the group reports it to the TA or instructor with evidence from Jira, Git, and minutes.

Members who are blocked by someone else’s delay are not blamed for the delay. Honest mistakes are treated as chances to learn; hiding a problem is not.

### Consequences
Violations of this contract lead to the penalty rules in Section 11 and are reflected in the end-of-semester evaluation in Section 12. Serious or repeated cases are reported to the instructors.

---

## 8. Decision-Making Process

### Decision Levels

| Level | Examples | How it is decided |
| :--- | :--- | :--- |
| **Individual** | Details inside one’s own task: variable names, small UI details, order of work | The member who owns the task decides. |
| **Group** | Project scope and features, technology stack, architecture, database design, UI patterns, meeting schedule, changing the project | Discussion first, then consensus. If there is no consensus, a majority vote. |
| **Deadlock** | A vote that is tied or a disagreement that remains after discussion | Technical lead decides technical questions; Leader / Scrum Master decides all other questions. |

### Voting Rules
- Each member has one vote. Group decisions need at least 4 of 5 members taking part.
- Votes may be held in a meeting or in the group chat. A vote in the chat stays open for at most 48 hours. A member who does not reply by then is counted as abstaining.
- Changing the project idea or project name needs at least 4 of 5 votes and a consultation with the TA. Changing the project after PA2 is not recommended.

### Recording and Commitment
- Group decisions are recorded in the meeting minutes. Important technical decisions (stack, architecture, database) also get a short decision record in `/docs/analysis-and-design/`, stating the context, the options, the decision, and the date.
- Everyone can state a different opinion before the decision. After the decision, the whole group follows it, and the different opinion can be raised again at the next retrospective.

---

## 9. Conflict Resolution

### Principles
- Talk about the problem, not the person. Use facts, evidence, and the rules of this contract instead of personal preferences.
- Personal conflicts are not discussed in public channels or with people outside the group, except when escalating to the TA or instructor.

### Steps
1. **Direct talk:** The people involved talk directly and respectfully, preferably within 48 hours.
2. **Mediation:** If not solved, the Scrum Master mediates in the next scheduled meeting for about 30 minutes, and the outcome is written in the minutes. If the Scrum Master is involved, the Technical lead mediates.
3. **Group decision:** If still not solved, the group decides using Section 8, and everyone follows the decision.
4. **Escalation:** If the conflict continues for more than one week, or involves serious misconduct, the group informs the TA or instructor, with a short timeline and evidence.

### Disagreements in Code Review
If a review discussion is not settled after two rounds of comments, the people involved switch to a short call or face-to-face talk and write the conclusion in the pull request. If they still disagree, the Technical lead decides, as in Section 8.

---

## 10. Review and Update Process

- **When:** The contract is reviewed in every Sprint Review, together with the retrospective, and at any time when a member requests it in writing. The review asks which rules are not followed, and which rules are no longer suitable.
- **How:** Changes are proposed as a pull request to the contract file in the repository (under `/docs/management/`). A change takes effect when at least 4 of 5 members approve it.
- **Record:** Each approved change is added to the change log below. After each update, every member confirms that they have read and agree to the new version.
- **Flexibility:** Rules may be adjusted as the project progresses, but a rule is never changed to excuse a violation that has already happened.

---

## 11. Reward and Penalty Rules

### Reward Rules
- For members who complete work ahead of deadline or actively contribute ideas and solutions.
- For members who complete assigned group tasks well and help others complete their work.
- "Outstanding Performer of the Year" award.

### Penalty Rules
- Deduct final evaluation points for members absent 3 consecutive times without valid reason.
- Double workload penalty for missing deadlines without prior notice.
- Reprimand and deduct evaluation points (depending on severity) for refusing to do assigned work.

---

## 12. End-of-Semester Member Evaluation Criteria

Members will evaluate each other using a predefined template, answering two questions:
- *How many points do I rate this person?*
- The group has 5 members; each person will evaluate the other 4 members in turn.

### Proposed Grading Scale
Final scores will be cross-evaluated by members based on criteria:
- **Excellent:** +10 points
- **Good:** +9 points
- **Average:** +8 points
- **Poor:** +6 points
- Penalty points for rule violations will be deducted from the final score.

### Criteria Formulas
$$\text{Individual Evaluation Score} = \sum (\text{Activity scores rated by other members})$$

$$\text{Final Score} = \frac{\sum \text{All individual evaluation scores}}{5}$$

### Performance Classification
- **Final Score >= 90:** Outstanding member, excellently meets all criteria
- **80 <= Final Score < 90:** Good member, meets criteria well
- **60 <= Final Score < 80:** Average member, meets criteria at average level
- **Final Score < 60:** Poor member, fails to meet established criteria

---

## Change Log

| Date | Version | Summary of Changes | Approved By |
| :---: | :---: | :--- | :--- |
| 2026-10-18 | 1.0.0 | Initial contract established based on first group meeting consensus | All members (5/5) |
