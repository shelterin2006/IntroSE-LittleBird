# Learning and Applying Spec Kit Through the Online Chess Project

Performed by: Huỳnh Thanh Phúc | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân

![Huỳnh Thanh Phúc — Spec Kit learning completion evidence](../images/speckit-learning-evidences/HuynhThanhPhuc_SpeckitCerti.png)

> This report summarizes how I used Spec Kit to turn initial requirements into specifications, a plan, and actionable tasks, then implement and test an online chess application.

**Project:** Online Chess — an invitation-based application for playing standard chess.
**Main technologies:** Go, PostgreSQL, React, TypeScript, Vite, WebSocket.
**Status:** The main gameplay flow and two UI improvement iterations have been implemented; usability research with real users is still pending.

## 1. The Product I Built

Performed by: Huỳnh Thanh Phúc | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân

The application allows two guest players to create and join a chess game through an invitation link. The server is the authoritative source for chess rules, moves, game state, and clocks. Players can choose 3+2, 5+0, or 10+0 time controls; games recover after a page reload or disconnection. The application also supports resignation, draw offers, and claimable draws.

After implementing the main gameplay flow, I added:

- **Move history** beside the board, including move numbers, piece colors, standard chess notation, and an empty state. The history synchronizes and recovers from the server state.
- **Latest-move highlighting** for the source square, destination square, and corresponding history entry in both browsers.
- **An invitation-link interface** with a copy button and success/failure feedback, along with checks that White/Black piece colors remain consistent with each player's side and board orientation.

## 2. The Spec Kit Workflow I Applied

Performed by: Huỳnh Thanh Phúc | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân

### Step 1 — Establish Project Principles

Performed by: Huỳnh Thanh Phúc | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân

I used the constitution to define the working approach before implementation: start with a failing test, prioritize correct chess rules, test integration between components, keep the design simple, and ensure the interface communicates state clearly. These principles gave technical decisions and test criteria a consistent reference throughout development.

File: [Constitution](https://github.com/fazeisfaze/chess-clone-speckit/blob/main/.specify/memory/constitution.md).

### Step 2 — Turn Requirements into Specifications (Specify)

Performed by: Huỳnh Thanh Phúc | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân

Starting from the initial request, I identified users, goals, and usage scenarios; divided requirements into prioritized user stories; and wrote verifiable Given/When/Then conditions, functional requirements, and success criteria. I also documented assumptions and scope boundaries instead of allowing ambiguity to carry over into coding.

Specifications:

- [001 — Online Chess](https://github.com/fazeisfaze/chess-clone-speckit/blob/main/specs/001-online-chess/spec.md).
- [002 — Move History Panel](https://github.com/fazeisfaze/chess-clone-speckit/blob/main/specs/002-move-history-panel/spec.md).
- [003 — Chess UI Polish](https://github.com/fazeisfaze/chess-clone-speckit/blob/main/specs/003-chess-ui-polish/spec.md).

### Step 3 — Clarify the Scope (Clarify)

Performed by: Huỳnh Thanh Phúc | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân

When an invitation-link token requirement appeared alongside UI requirements, I clarified that it was a separate security change and should not be included in the move-history feature. I recorded this decision in specification 002 to prevent unintended scope growth and give each change its own acceptance criteria.

### Step 4 — Research and Plan (Plan)

Performed by: Huỳnh Thanh Phúc | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân

During planning, I defined the stack and each component's responsibilities: Go manages authoritative rules and state; PostgreSQL stores state and moves; React/TypeScript presents the interface; and WebSocket synchronizes live events. The design documents clarify the data model, communication contracts, and end-to-end feature validation.

Examples: [Online Chess Plan](https://github.com/fazeisfaze/chess-clone-speckit/blob/main/specs/001-online-chess/plan.md), [Data Model](https://github.com/fazeisfaze/chess-clone-speckit/blob/main/specs/001-online-chess/data-model.md), [HTTP Contract](https://github.com/fazeisfaze/chess-clone-speckit/blob/main/specs/001-online-chess/contracts/http-api.md), and [WebSocket Contract](https://github.com/fazeisfaze/chess-clone-speckit/blob/main/specs/001-online-chess/contracts/websocket-events.md).

### Step 5 — Turn the Design into Tasks (Tasks)

Performed by: Huỳnh Thanh Phúc | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân

I organized work by user story rather than creating a generic technical checklist. Each task has an ID, file path, story label, dependency order, and a `[P]` marker when it can run in parallel. This makes it possible to assign or complete individual parts independently and test them before moving to the next story.

- [Online Chess Task List](https://github.com/fazeisfaze/chess-clone-speckit/blob/main/specs/001-online-chess/tasks.md).
- [Move History Task List](https://github.com/fazeisfaze/chess-clone-speckit/blob/main/specs/002-move-history-panel/tasks.md) — 20 tasks, all completed.
- [UI Polish Task List](https://github.com/fazeisfaze/chess-clone-speckit/blob/main/specs/003-chess-ui-polish/tasks.md).

### Step 6 — Implement with TDD and Validate

Performed by: Huỳnh Thanh Phúc | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân

I wrote tests first and ran them to observe failures caused by missing behavior (RED), implemented the minimum change needed to pass (GREEN), and then ran regression tests. For changes spanning multiple layers, I added integration tests and used two browsers to check actual behavior rather than only internal structure.

Evidence is recorded in:

- [Online Chess Test Evidence](https://github.com/fazeisfaze/chess-clone-speckit/blob/main/specs/001-online-chess/test-evidence.md).
- [Move History Test Evidence](https://github.com/fazeisfaze/chess-clone-speckit/blob/main/specs/002-move-history-panel/test-evidence.md).
- [UI Polish Test Evidence](https://github.com/fazeisfaze/chess-clone-speckit/blob/main/specs/003-chess-ui-polish/test-evidence.md).

## 3. What I Learned from Spec Kit

Performed by: Huỳnh Thanh Phúc | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân

- **A good specification must be testable:** A request to “display a nice move history” became explicit requirements for move order, move numbers, piece colors, notation, empty states, and small-screen behavior.
- **User stories help divide the product into useful slices:** History and highlighting were prioritized and tested as separately valuable increments instead of waiting for the entire interface to be finished.
- **Early scope clarification prevents unrelated changes from mixing:** URL-token security was separated from UI work so their acceptance criteria remained distinct.
- **Plans and contracts connect the layers:** History must travel from PostgreSQL through HTTP/recovery and WebSocket to the reducer before appearing in the interface; changing React alone is insufficient.
- **TDD produces evidence instead of guesses:** A failing test demonstrates that the check can detect the problem; passing and regression tests show that the change preserves existing flows.
- **Tasks should be independent and specific:** File paths, dependencies, and parallel work opportunities make tasks easier for both people and AI tools to execute.
- **User-study results must not be invented:** Automated tests cannot replace usability research with real people; results that have not been collected must remain pending.

## 4. Current Test Results

Performed by: Huỳnh Thanh Phúc | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân

In the latest validation run:

- Frontend: **25 tests passed**; TypeScript checks and the production build passed.
- Backend: `go test ./...` passed with `DATABASE_URL` configured, including PostgreSQL integration tests.
- Playwright: **8/8 scenarios passed**, covering the two-player flow, move/highlight synchronization, recovery, clocks, and responsive layout.
- `git diff --check`: passed.

Commands and feature-specific evidence are available in the linked `test-evidence.md` files above.

## 5. Remaining Work and Improvements

Performed by: Huỳnh Thanh Phúc | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân

- **Usability research:** Task T059 in the Online Chess feature is awaiting sessions with 10 first-time users. It should only be marked complete after all sessions have taken place and actual results are recorded in the [protocol/results](http://specs/001-online-chess/usability-validation.md).
- **Complete the plan artifacts for feature 002:** `specs/002-move-history-panel/plan.md` is still a template. I implemented the feature using the specification and existing source structure. Next time, I will complete the plan and design artifacts before Tasks/Implement to preserve the full Spec Kit sequence.
- **Invitation-link security:** Handle this separately through an independent security specification; it is not a completed part of the UI features above.

## 6. GitHub Repository

Performed by: Huỳnh Thanh Phúc | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân

```text
https://github.com/fazeisfaze/chess-clone-speckit
```
