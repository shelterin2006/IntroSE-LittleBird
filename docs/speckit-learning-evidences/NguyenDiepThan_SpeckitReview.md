# Learning Review Report: Develop Agents and Applications Using Agentic Programming Tools

Performed by: Nguyễn Diệp Thân | Reviewed by: Lê Trần Nguyên Ngọc | Edited by: Lê Trần Nguyên Ngọc

![Nguyễn Diệp Thân — Spec Kit learning completion evidence](../images/speckit-learning-evidences/NguyenDiepThan_SpeckitCerti.png)

**Course:** Introduction to Software Engineering (CS300 / CSC13002)<br>
**Learning resources:** Microsoft Learn, supplied Spec Kit tutorial notes, and the official Spec Kit command reference.<br>
**Learning path:** [Develop agents and applications using agentic programming tools](https://learn.microsoft.com/en-us/training/paths/create-embed-custom-code-agents/)<br>
**Prepared by:** Nguyễn Diệp Thân<br>
**Report date:** November 7, 2026<br>
**Purpose:** Personal knowledge review and reflection

## 1\. Introduction

Performed by: Nguyễn Diệp Thân | Reviewed by: Lê Trần Nguyên Ngọc | Edited by: Lê Trần Nguyên Ngọc

The learning path introduces a more structured way to work with AI in software development. Rather than treating AI as a tool that only answers questions or generates code, it
explains how developers can customize coding assistants, organize development around specifications, and build AI agents into applications. It contains four modules covering GitHub
Copilot customization, Spec-Driven Development (SDD) for new projects, SDD for existing projects, and the GitHub Copilot SDK.

My main takeaway is that **AI can assist with implementation, but developers must still define requirements, set boundaries, review outputs, and verify results**. A clear development process is especially important when several people and AI tools contribute to the same codebase.

The additional tutorial notes show how this approach works in a concrete project, while the official Agentic SDD reference clarifies the commands and review gates. Sections 3 and 4
connect those materials to the four-module learning path without treating a demonstration as evidence that I have completed the same implementation myself.

## 2\. Review of the Four Modules

Performed by: Nguyễn Diệp Thân | Reviewed by: Lê Trần Nguyên Ngọc | Edited by: Lê Trần Nguyên Ngọc

### 2.1. Configure GitHub Copilot Instructions and Create Custom Agents

Performed by: Nguyễn Diệp Thân | Reviewed by: Lê Trần Nguyên Ngọc | Edited by: Lê Trần Nguyên Ngọc

The first module explains how to adapt GitHub Copilot to the needs of a particular repository or development team. General-purpose AI suggestions may not follow a team's architectural decisions, naming conventions, preferred libraries, or security rules. Customization helps provide this missing context.

I learned to distinguish four related mechanisms:

- **Repository-wide instructions:** `.github/copilot-instructions.md` defines general project rules that GitHub Copilot Chat can use across the repository.
- **Path-specific instructions:** Files ending in `.instructions.md`, commonly stored under `.github/instructions/`, can apply specialized rules to selected paths using `applyTo` patterns.
- **Reusable prompts:** Files ending in `.prompt.md`, commonly stored under `.github/prompts/`, define repeatable tasks such as preparing test cases or reviewing code. These can be invoked through chat commands.
- **Custom agents:** Files ending in `.agent.md`, commonly stored under `.github/agents/`, define specialized roles, instructions, and permitted tools. For example, a planning agent may be allowed to read and search files while an implementation agent may also edit files and use the terminal.

Another important concept is **agent handoff**. A planner can produce an implementation plan and offer a transition to an implementer; a reviewer can examine the resulting changes afterward. Handoffs make multi-step work more organized and allow the developer to check each stage. I understood that this is different from automatically trusting an entire chain of agents: human supervision remains necessary.

**My reflection:** The most useful principle here is to keep instructions specific and concise. Instructions can influence AI behavior, but they do not guarantee compliance. Tests, code review, and explicit tool permissions remain necessary.

### 2.2. Get Started with Spec-Driven Development and GitHub Spec Kit

Performed by: Nguyễn Diệp Thân | Reviewed by: Lê Trần Nguyên Ngọc | Edited by: Lê Trần Nguyên Ngọc

The second module introduces **Spec-Driven Development (SDD)**, which starts by describing *what the software should accomplish* before deciding *how to implement it*. This reduces the risk of generating large amounts of code from incomplete or ambiguous prompts.

The learning path organizes the main development workflow into four connected stages:

1. **Specify:** Define user stories, functional and non-functional requirements, acceptance criteria, and edge cases.
2. **Plan:** Decide on the architecture, technology stack, integration approach, and implementation order.
3. **Tasks:** Break the technical plan into actionable, verifiable work items with clear dependencies.
4. **Implement:** Develop and test the software based on those tasks, updating earlier documents when requirements change.

GitHub Spec Kit is an open-source toolkit that supports this workflow through templates, persistent Markdown artifacts, and commands used with an AI coding assistant. The module identifies these core command-to-artifact relationships:

| Command | Main result | Purpose |
| :---- | :---- | :---- |
| `/speckit.constitution` | `constitution.md` | Define project principles and constraints. |
| `/speckit.specify` | `spec.md` | Describe the intended feature behavior. |
| `/speckit.plan` | `plan.md` | Describe the technical implementation approach. |
| `/speckit.tasks` | `tasks.md` | Break the plan into concrete tasks. |
| `/speckit.implement` | Source code changes | Implement tasks using the previous artifacts. |

I also learned the term **greenfield project**, which means developing a new application without an established codebase. In this situation, Spec Kit helps establish a consistent structure from the beginning. An especially useful insight is the distinction between `spec.md` and `plan.md`: a feature's expected behavior may stay the same even when the chosen framework or database changes.

**My reflection:** A specification is not merely documentation written after coding. In SDD, it actively guides development and becomes a reference for deciding whether an implementation is correct.

### 2.3. Implement Spec-Driven Development Using the GitHub Spec Kit

Performed by: Nguyễn Diệp Thân | Reviewed by: Lê Trần Nguyên Ngọc | Edited by: Lê Trần Nguyên Ngọc

The third module applies SDD to **brownfield projects**, which already have source code, architecture, dependencies, and existing users or workflows. Adding a feature to an existing system requires understanding these constraints before generating changes.

I learned that a project constitution can preserve important principles, such as architectural boundaries, security expectations, coding conventions, testing requirements, and measurable quality targets. The specification should then describe the requested behavior and its acceptance criteria, while the technical plan explains how the feature fits into the existing architecture.

A useful extension is to treat specifications as **living documents**. If implementation reveals an unhandled error case or a changed requirement, the team should update the relevant specification, plan, and tasks rather than allowing documentation and code to drift apart. The module also introduces optional workflows for clarifying requirements, checking consistency, and supporting collaboration.

The team-development sections connect SDD with version control and CI/CD. Developers can review specification changes through pull requests, trace tasks back to requirements, and design automated checks for document structure, tests, and important project constraints. These controls help prevent AI-generated code from being accepted merely because it compiles.

**My reflection:** SDD can support Scrum rather than replace it. Scrum organizes work into iterations and team events; specifications, plans, and tasks make the content of each feature clearer within those iterations.

### 2.4. Develop AI-Enabled Apps Using the GitHub Copilot SDK

Performed by: Nguyễn Diệp Thân | Reviewed by: Lê Trần Nguyên Ngọc | Edited by: Lê Trần Nguyên Ngọc

The final module shifts from **using AI to develop software** to **building AI-powered functionality into software**. Its stated learning objectives include explaining what makes an AI agent different from a conventional chatbot or fixed automation script, understanding the GitHub Copilot SDK, and designing agents with tools, memory, and guardrails.

My conceptual understanding is that an agent may use application-provided tools to perform steps toward a goal rather than only return a text response. For such an application, the
developer must define which tools the agent can access, what contextual information it may retain, and what restrictions protect users and systems from unsafe actions. The module
also covers implementation, extension for deployment, and an integration exercise.

**My reflection:** This module highlights a distinction I should remember: custom agents configured inside a development environment help the developer work, while an agent
integrated through an SDK is part of the application's functionality. I should not assume that learning the SDK automatically means an AI feature is production-ready. Tool
behavior, permissions, reliability, and deployment still require implementation and testing.

## 3. Additional Learning: The Spec Kit Video Walkthrough

Performed by: Nguyễn Diệp Thân | Reviewed by: Lê Trần Nguyên Ngọc | Edited by: Lê Trần Nguyên Ngọc

The supplied summary of a maintainer-led video introduces GitHub Spec Kit as a structured approach to AI-assisted development. Its central lesson is to replace loosely directed
“vibe coding” with explicit requirements, technical decisions, and verifiable tasks. The demonstration uses a `podsite` project to show the progression from an initial idea to a
working application. This section summarizes the supplied notes rather than claiming a separate hands-on implementation.

### 3.1. The Six-Step Demonstration

Performed by: Nguyễn Diệp Thân | Reviewed by: Lê Trần Nguyên Ngọc | Edited by: Lê Trần Nguyên Ngọc

1. **Bootstrap the project.** Use the Specify CLI, available through installation or `uvx`, to initialize the project and select an AI agent and script type. The notes also describe
   release ZIP templates as an alternative to installing the CLI. Supported examples include Copilot, Claude Code, Cursor, and Gemini CLI, with PowerShell for Windows and Bash for
   Linux, macOS, or WSL. Enter the generated project directory before opening the editor so the agent discovers the correct workspace and commands.
2. **Establish the constitution.** Record stable project principles before implementation. In the demonstrated static-site scenario, these include a static-first interface,
   minimal tooling, search-engine visibility, and accessibility. The constitution gives later specification and planning decisions a common reference.
3. **Specify the product.** Describe **what** users need and **why**, leaving framework choices for planning. The tutorial's `/specify` step creates a feature branch and a Markdown
   specification containing user stories, functional requirements, and an acceptance checklist. Resolve clarification markers before proceeding.
4. **Plan the implementation.** Use the tutorial's `/plan` step to introduce technical decisions, such as Next.js with static export, no database, and responsive layouts. Review
   the proposed architecture and design artifacts against the constitution, including the research and data-model decisions that support the implementation.
5. **Break the plan into tasks.** The tutorial's `/tasks` step generates an ordered `tasks.md`, covering scaffolding, tests, and individual pages. Its test-first sequence is a
   demonstrated project choice; Little Bird must follow its own constitution and applicable testing requirements rather than assume every generated task list uses TDD.
6. **Implement and test.** Ask the coding agent to execute the tasks and track progress, then build and run the application. The example commands `npm run build` and
   `npm run dev` help inspect the demonstrated application's build and behavior; they only apply when the project's package scripts provide them.

The bootstrap example in the notes is:

```text
specify init podsite
cd podsite
code .
```

These are learning examples for a new workspace. Little Bird already contains a configured Spec Kit installation under `src/`, so I should inspect that setup instead of
reinitializing it just to follow the video.

### 3.2. Reconciling Tutorial Conventions with Little Bird

Performed by: Nguyễn Diệp Thân | Reviewed by: Lê Trần Nguyên Ngọc | Edited by: Lê Trần Nguyên Ngọc

The video notes use abbreviated commands and simplified artifact paths. I should map those examples to the checked-in configuration described in
[the source setup guide](../../src/README.md), rather than copy every name literally.

| Tutorial notation | Little Bird's checked-in baseline |
| --- | --- |
| `/specify`, `/plan`, `/tasks` | The saved Antigravity integration uses `/speckit-specify`, `/speckit-plan`, and `/speckit-tasks`. |
| `memory/constitution.md` | `src/.specify/memory/constitution.md`, relative to the repository root. |
| `specs/spec.md` | Numbered feature directories: `src/specs/NNN-feature/spec.md`. |
| `research.mmd` in the supplied notes | The installed plan template lists `research.md` for research findings. |
| A static Next.js application | An example implementation choice, not approval of Little Bird's application stack. |

The setup guide identifies `src/` as the Spec Kit project root. Its paths are therefore relative to `src/` unless stated otherwise. I should also follow the team's task-branch
workflow through `staging`; a demonstration's automatic branch creation does not replace that policy.

### 3.3. What This Adds to My Understanding of SDD

Performed by: Nguyễn Diệp Thân | Reviewed by: Lê Trần Nguyên Ngọc | Edited by: Lê Trần Nguyên Ngọc

- **Separate intent from implementation.** Keeping expected behavior in the specification lets the team reconsider a framework or AI model without rewriting the underlying
  requirements. Any changed implementation approach still needs an updated plan and validation.
- **Keep experiments reviewable.** A feature branch isolates changes from the shared branch and provides a place to review the specification alongside the code. Branches alone
  do not establish correctness; tests and peer review remain necessary.
- **Retain control of the artifacts.** Specifications, plans, and tasks remain editable Markdown files. Developers can correct assumptions directly and keep decisions in version
  control instead of relying on chat history alone.

For me, the difference from an unstructured coding session is the explicit chain of decisions: explain the intended behavior, agree on constraints, plan the implementation,
perform manageable tasks, and verify the result. AI accelerates parts of this chain, while the developer remains responsible for its accuracy.

## 4. Official Agentic SDD Command Reference

Performed by: Nguyễn Diệp Thân | Reviewed by: Lê Trần Nguyên Ngọc | Edited by: Lê Trần Nguyên Ngọc

The [official Command Overview](https://github.github.io/spec-kit/reference/agentic-sdd.html#command-overview) lists nine commands in reference notation:

| Command | Role |
| --- | --- |
| `/speckit.constitution` | Set project principles. |
| `/speckit.specify` | Define requirements and user stories. |
| `/speckit.clarify` | Resolve unclear requirements. |
| `/speckit.plan` | Design the technical approach. |
| `/speckit.checklist` | Review requirements quality. |
| `/speckit.tasks` | Order actionable work by dependencies. |
| `/speckit.analyze` | Report inconsistencies across artifacts without editing them. |
| `/speckit.implement` | Execute the planned work. |
| `/speckit.converge` | Compare implementation with artifacts and append missing tasks. |

Clarify, checklist, and analyze are optional gates; analyze follows tasks. Custom checklist ticks record reviewer acceptance of requirements, not implemented code. Implement
reads those ticks. Converge follows implementation, preserves code, and may append tasks.

The documented sequence is:

```text
constitution → specify → clarify → plan → checklist → tasks → analyze → implement → converge
```

Implement appended tasks, then rerun convergence.

## 5. Application to the Little Bird TOEIC Journey Project

Performed by: Nguyễn Diệp Thân | Reviewed by: Lê Trần Nguyên Ngọc | Edited by: Lê Trần Nguyên Ngọc

Our team's Little Bird project is a web-based, story-driven environment for practicing TOEIC Listening and Reading. The course suggests a useful way to organize its development. The following are **proposed applications**, not claims that these activities have already been completed.

First, I would review the existing `src/.specify/memory/constitution.md` against the team's agreed engineering rules. This includes coding standards, protected branches and
pull-request reviews, test expectations, secure handling of credentials, and learning-content quality. Changes to those rules should follow the team's review process, giving
contributors and AI assistants a common reference.

Second, I would create a feature specification for **FG03 — Onboarding and Diagnostic Assessment**. Instead of asking an AI agent to “build the onboarding feature,” the
specification should describe what a learner enters, what happens during the diagnostic, and what result the learner receives. One example acceptance criterion could be: *After
submitting a diagnostic assessment, a learner can view an initial skill profile and a recommended starting activity.* The team would need to review and approve the exact criteria
before implementation.

Third, I would use the technical planning stage to decide how the user interface, assessment logic, and persistence layer interact. The task stage could then separate work into database structure, assessment endpoints, front-end interactions, validation, tests, and documentation. Those tasks should be reflected in Jira, with ownership and deadlines agreed during sprint planning.

Finally, I would align the AI-assisted workflow with our GitHub Flow process. An agent may help create a plan, implement a focused change, or review a pull request, but the
responsible team member should inspect the result, run appropriate tests, and obtain peer approval before merging. Because our PA2 assignment requires Spec Kit artifacts within
`/src`, the team must verify the generated file locations and move or initialize them according to the assignment rather than assuming the toolkit's default layout already
satisfies the rubric.

## 6. Benefits, Limitations, and Challenges

Performed by: Nguyễn Diệp Thân | Reviewed by: Lê Trần Nguyên Ngọc | Edited by: Lê Trần Nguyên Ngọc

The most significant benefit I see is **traceability**. When requirements are connected to plans, tasks, implementation, and tests, it becomes easier to explain why a feature exists and whether it is complete. Explicit project instructions and specialized agents may also improve consistency between developers.

However, there are limitations. AI-generated specifications can omit requirements or introduce assumptions. A long or contradictory instruction file may not guide the assistant
reliably. Multiple agents do not automatically create a trustworthy workflow; mistakes can propagate if developers accept handoffs without checking results. Writing and maintaining
artifacts also adds effort, so the documentation should stay proportional to the project's scope.

I therefore consider AI-generated output a **draft requiring human verification**, not a replacement for software engineering judgment. In practice, I would judge the process by observable results: clear acceptance criteria, reviewable code changes, passing tests, and documents that remain consistent with the application.

## 7. Personal Learning Outcomes and Next Steps

Performed by: Nguyễn Diệp Thân | Reviewed by: Lê Trần Nguyên Ngọc | Edited by: Lê Trần Nguyên Ngọc

After reviewing this learning path, the concepts I can explain are: how custom instructions differ from reusable prompts and custom agents; why an agent's tool permissions matter; how the SDD stages connect; what the four major Spec Kit artifacts represent; and why greenfield and brownfield development need different preparation.

To turn this understanding into verifiable practical skills, my next steps would be to:

1. Create and inspect a small set of project-wide and path-specific Copilot instructions.
2. Inspect the existing Spec Kit setup under `src/` and review its constitution and agent-specific commands.
3. Run a complete specify–plan–tasks–implement workflow for one narrowly scoped feature.
4. Link the feature's acceptance criteria to test cases and Jira tasks, then document the review result in a pull request.
5. Explore an SDK-based agent prototype separately, with limited tool permissions and explicit checks of its behavior.

These steps would provide concrete evidence of practical application. A written review alone does not prove that I completed the Microsoft Learn assessments or hands-on exercises. If this document is submitted as training evidence, the relevant account progress, screenshots, exercise outputs, or a separate training log should be attached where required.

## 8. Conclusion

Performed by: Nguyễn Diệp Thân | Reviewed by: Lê Trần Nguyên Ngọc | Edited by: Lê Trần Nguyên Ngọc

The learning path helped me organize AI-assisted software development into a clear progression: **customize the assistant, define the intended behavior, plan the implementation,
divide the work, verify the output, and only then consider integrating agents into applications**. The most valuable lesson is not a particular command but the need to make
requirements and constraints explicit before delegating work to AI.

For Little Bird, I expect these ideas to be especially useful for coordinating team members, keeping feature development aligned with agreed standards, and reducing confusion between requirements and implementation. My next priority is to validate this understanding through a small end-to-end implementation rather than relying on documentation alone.

The video notes make the workflow concrete, and the command reference shows where clarification, requirements review, consistency analysis, and convergence fit around the core
stages. My next practical exercise should preserve that traceable sequence and record actual results at each step.

## References

Performed by: Nguyễn Diệp Thân | Reviewed by: Lê Trần Nguyên Ngọc | Edited by: Lê Trần Nguyên Ngọc

1. Microsoft Learn. [Develop agents and applications using agentic programming tools](https://learn.microsoft.com/en-us/training/paths/create-embed-custom-code-agents/).
2. Microsoft Learn. [Configure GitHub Copilot instructions and create custom agents](https://learn.microsoft.com/en-us/training/modules/configure-customize-github-copilot-visual-studio-code/).
3. Microsoft Learn. [Get started with spec-driven development and GitHub Spec Kit](https://learn.microsoft.com/en-us/training/modules/spec-driven-development-github-spec-kit-greenfield-intro/).
4. Microsoft Learn. [Implement spec-driven development using the GitHub Spec Kit](https://learn.microsoft.com/en-us/training/modules/spec-driven-development-github-spec-kit-enterprise-developers/).
5. Microsoft Learn. [Develop AI-enabled apps using the GitHub Copilot SDK](https://learn.microsoft.com/en-us/training/modules/develop-ai-enabled-apps-using-github-copilot-sdk/).
6. Supplied learning notes on a Spec Kit maintainer's video walkthrough using the `podsite` example: bootstrap, constitution, specify, plan, tasks, implementation, and testing.
7. GitHub Spec Kit documentation. [Agentic SDD — Command Overview](https://github.github.io/spec-kit/reference/agentic-sdd.html#command-overview).
8. Little Bird repository. [Spec Kit and Matt Pocock Skills setup guide](../../src/README.md).

---

*Preparation note: This review was drafted with AI assistance using the linked Microsoft Learn materials, supplied video learning notes, official Spec Kit documentation, and the
team's project documents as context. The student should review the first-person statements, add genuine hands-on evidence where applicable, and record AI assistance in the
project's AI usage log before submission.*
