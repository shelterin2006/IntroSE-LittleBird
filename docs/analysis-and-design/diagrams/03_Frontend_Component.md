# C4 Level 3 — Frontend Components

Performed by: TBD | Reviewed by: TBD | Edited by: TBD

## Scope and description

Performed by: TBD | Reviewed by: TBD | Edited by: TBD

Source-based view of the full-stack configuration at commit `0028c6775049b4fdeff5ecde536680118c65e422`. Boundaries match the overview in `../Software_Architecture.md`.

## Diagram

Performed by: TBD | Reviewed by: TBD | Edited by: TBD

```mermaid
flowchart LR
  API["C2 Backend API"]:::external
  subgraph C1["C1 Web application - React and TypeScript"]
    F1["F1 Shell and router<br/>Routes, role guards, layouts"]:::component
    F2["F2 Authentication<br/>Session context and forms"]:::component
    F3["F3 Content administration<br/>Lesson authoring"]:::component
    F4["F4 Learning and assessment<br/>Questions, audio, answers, feedback"]:::component
    F5["F5 Profile and onboarding<br/>Goals, character, diagnosis"]:::component
    F6["F6 World and progress<br/>Phaser map, sectors and HUD<br/>Partially implemented"]:::component
    F7["F7 Shared API client<br/>Fetch, errors and session events"]:::component
    F1 -->|"renders and guards"| F2
    F1 -->|"routes"| F3
    F1 -->|"routes"| F4
    F1 -->|"routes"| F5
    F1 -->|"routes"| F6
    F1 -->|"reads session"| F2
    F2 -->|"requests"| F7
    F3 -->|"requests"| F7
    F4 -->|"requests"| F7
    F5 -->|"requests"| F7
    F6 -->|"progress requests"| F7
    F6 -->|"lesson API calls"| F4
    F7 -->|"401 event"| F2
  end
  F7 -->|"HTTP JSON and cookies"| API
  classDef component fill:#d5ebfa,stroke:#2874a6,color:#111
  classDef external fill:#eeeeee,stroke:#666,color:#111
```

## Elements, relationships and evidence

Performed by: TBD | Reviewed by: TBD | Edited by: TBD

| ID | Component | Responsibility / FG | Evidence |
| --- | --- | --- | --- |
| F1 | Shell and router | Route tree, guards, shared layout / FG01–FG06 | `src/client/app.tsx`, `shared/route-guards.tsx`, `features/shell/AppShell.tsx` |
| F2 | Authentication | Forms, session context and stale identity / FG01 | `features/auth/auth-context.tsx`, `auth-api.ts` |
| F3 | Content administration | Lesson and question authoring / FG02 | `features/content/lesson-editor-page.tsx`, `content-api.ts` |
| F4 | Learning and assessment | Published lessons, question/audio rendering, saved answers and result feedback / FG03–FG04 | `features/lessons/LessonStudy.tsx`, `AttemptStudy.tsx`, `AudioPlayer.tsx`, `lesson-api.ts` |
| F5 | Profile and onboarding | Goals, character selection, sample diagnosis / FG03, FG05 partial | `features/onboarding/OnboardingPage.tsx`, `features/profile/ProfilePage.tsx`, `features/diagnostic/DiagnosisPage.tsx` |
| F6 | World and progress | Phaser map, sector navigation, progress HUD / FG05–FG06 partial | `features/world/WorldMap.tsx`, `night-city.ts`, `SectorPage.tsx`, `public/prototype/game.js` |
| F7 | Shared API client | Fetch, JSON errors, 401 event / shared | `src/client/shared/api.ts:request` |

Paths in this table below `features/` and `shared/` are relative to `src/client/`. F1 renders F2–F6 via `app.tsx`; F2–F6 call F7 directly or through feature API modules. F6 imports F4's lesson API and uses its own progress API. F7 emits a browser event consumed by F2 (`auth-context.tsx`). F7 calls C2; these calls do not imply every individual page directly contacts the server.

The map loads Phaser and `game.js` lazily through `night-city.ts`; `WorldMap` creates and destroys the world and passes callbacks for NPC dialogue and sector navigation. `game.js` renders a generated world and handles movement and proximity interactions; the React overlay and callbacks bridge UI and game. NPC answers are ephemeral scripted examples, not persisted quests; a sector leads to published lessons and the tower leads to a diagnostic, not FG10. Static fallback exists if game loading fails. There is no verified tilemap asset or quest/reward integration.

## Known limitations

Performed by: TBD | Reviewed by: TBD | Edited by: TBD

This view describes source and configuration, not a live deployment. Planned features and external integrations are excluded. Mermaid rendering has not been verified.
