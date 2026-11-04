# Decision Record – Frontend Technology Stack

> **Project:** Little Bird – Virtual World English Learning Platform
> **Status:** Proposed (needs group decision, Team Contract Section 8) · **Date:** 2026-10-27 · **Sprint:** 2
> **Related:** [UI Design](../ui-design/ui-design.md) · [Design System](../ui-design/design-system.md) · [Story and World](../story/story-and-world.md)

---

## 1. Context

Performed by: Tạ Đức Dũng | Reviewed by: | Edited by:

Sprint 2 – Scrum Meeting 1 (agenda item 2.1) agreed on **TypeScript + React** for the frontend, **Go** for the backend, **PostgreSQL** for data, and JSON APIs between them. This record turns that choice into a complete frontend stack: framework and build tool, UI libraries, and how the virtual world is built.

Inputs that constrain the choice:

- **The Sprint 1 design** (v0.6) is a web app with two layers: a pixel **world** layer (a neon Night City map, scenes and characters at ×3) and a dark **app shell** (pages, lists, tests). In the prototype all world art is drawn in code by `prototype/rpg/city.js` (no image files), and the design tokens exist as CSS variables in `prototype/rpg/story.css`.
- **Screens and routes** are already defined: 11 story screens and the route table in [Design System, Section 4.5](../ui-design/design-system.md#45-routes-proposal-for-the-technical-lead).
- **Build order** (Project Plan 2.3): Foundation → FG01 Auth → FG10 Content → FG05 Lessons → FG03 Progress → FG04 Virtual World → FG06 Quests → FG09 Birdie → … → FG10 Admin.
- **Team:** 5 students, 5 sprints of 2–3 weeks, most members new to React.
- **Hosting:** a VPS updated by `.github/workflows/deploy.yml` (currently `git pull` only).

Selection criteria from the meeting: **learning curve, maintainability, scalability, compatibility, development effort**.

---

## 2. Decision Summary

Performed by: Tạ Đức Dũng | Reviewed by: | Edited by:

| Concern | Choice | Notes |
| :--- | :--- | :--- |
| Language | **TypeScript** (`strict: true`) | Agreed in the meeting |
| UI framework | **React** | Agreed in the meeting |
| Build tool / app type | **Vite**, single-page app (SPA) | Static output, served by the VPS |
| Routing | **React Router** | Routes from Design System 4.5 |
| Server data (API calls, cache) | **TanStack Query** | Lessons, progress, quests from the Go API |
| Local UI state | **Zustand** (small stores only) | Current scene, audio state, HUD values |
| Forms and validation | **React Hook Form + Zod** | Auth, onboarding contract, admin CRUD |
| API types | **openapi-typescript** from the backend OpenAPI file | Depends on the API contract (Foundation) |
| Styling | **CSS Modules + CSS variables** ported from the prototype | No large component library |
| Accessible primitives | **Radix UI** (Dialog, Accordion, Tooltip only) | Leave/quit dialog, help accordion, unlock hints |
| Virtual world | **Phaser 4** (current release 4.2.1) inside one React component, maps made in **Tiled** | Section 4 |
| Audio | Native HTML `<audio>` wrapped in a React hook | Replay rules differ in exam mode |
| Unit / component tests | **Vitest + React Testing Library** | Set up with the DevOps / Quality lead |
| End-to-end tests | **Playwright** | First vertical slice and later |
| Lint / format | **ESLint + Prettier** | Shared config owned by the DevOps / Quality lead |

All package versions are pinned to exact versions in `package.json` when the project is created.

---

## 3. Framework and Libraries – Options Considered

Performed by: Tạ Đức Dũng | Reviewed by: | Edited by:

### 3.1 App framework

| Option | Learning curve | Maintainability | Scalability | Compatibility | Effort | Verdict |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| **React + Vite (SPA)** | Medium; one model (components + hooks) | Good with TypeScript and feature folders | Enough for our size; code-split per route | Static files, any server; works with a Go API | Low setup, fast dev server | **Chosen** |
| Next.js (React) | High: server/client components, server actions, caching rules | Good, but two runtimes to reason about | High | Needs a Node server, or static export that disables many features | Higher; overlaps with the Go backend | Rejected: we do not need server rendering or SEO beyond the landing page |
| Vue + Vite | Medium | Good | Enough | Same as React | Low | Rejected: the group already chose React |

### 3.2 Styling and UI components

| Option | Verdict | Reason |
| :--- | :--- | :--- |
| **CSS Modules + CSS variables** | **Chosen** | The tokens (`--sh-gold`, `--sh-cyan`, `--cut`, …) and frames (cut-corner cards and buttons, dark glass panels) already exist as CSS in `story.css` and can be moved almost unchanged. Scoped class names avoid conflicts between members. |
| Tailwind CSS | Rejected for now | Would need every token re-declared in the Tailwind config; the cut-corner `clip-path` and neon glow rules would become long arbitrary-value utility classes. |
| MUI / Ant Design / Chakra | Rejected | Their visual language (rounded, material) fights the pixel style; overriding it costs more than writing our ~15 components. |
| Radix UI primitives | **Chosen, limited** | Unstyled, so they take our look; they give keyboard and screen-reader support for the dialog, accordion and tooltip patterns in the design. |

### 3.3 State and data

- **TanStack Query** owns everything that comes from the server (lessons, questions, progress, quests). It handles loading, errors, caching and refetching, so components do not hand-write `fetch` + `useEffect`.
- **Zustand** holds only client state shared across distant components (current scene step, audio playing, HUD numbers updated by the world). Everything else stays in component state.
- **Zod** schemas validate forms and API responses at the boundary; types are inferred from the schemas, so there is one definition per shape.

---

## 4. Virtual World Implementation

Performed by: Tạ Đức Dũng | Reviewed by: | Edited by:

### 4.1 What the world must do

From the build order (FG04 Virtual World: Night City map, location navigation, interactive objects) and the design:

1. Draw the Night City map at one scale (×3), with locked sectors under the NEXUS lock overlay. The tile source is still open (Section 4.3).
2. Let the learner pick a zone, and click NPCs, the notice board and other interactive objects.
3. Show a small world view inside each scene (characters, idle animation) while the question and dialogue stay readable.
4. Leave room for a **walkable** world later (open question in UI Design, Section 9) without a rewrite.

### 4.2 Options

| Option | Learning curve | Maintainability | Scalability | Effort | Verdict |
| :--- | :--- | :--- | :--- | :--- | :--- |
| A. Hand-written Canvas 2D (what `prototype/rpg/city.js` does) | Low | Poor as features grow: hand-made hit tests, animation loop, camera | Low | Low at first, high later | Rejected for production; kept as the visual reference |
| B. PixiJS (+ `@pixi/react`) | Medium | Good | High | Medium: rendering only; tilemaps, input areas, scenes and audio must be built ourselves | Second choice |
| **C. Phaser 4 embedded in React** | Medium; many tutorials (most still written for Phaser 3, whose core API is close) | Good: world code is isolated in Phaser scenes | High: tilemaps, camera, sprite animation, pointer input, keyboard movement already built in | Medium; maps drawn in **Tiled**, not in code | **Chosen**. Proven in the prototype: `prototype/rpg/game.js` runs a walkable Night City on Phaser 4.2.1 (movement, collisions, camera follow, NPC dialogue, objects) |
| D. Three.js / React Three Fiber (3D) | High | Medium | High | Very high; no 3D assets | Rejected: the design is 2D pixel art |

### 4.3 How React and Phaser split the work

- **Phaser draws only the world**: the map, characters, lock overlay, highlights and animations. It runs in one React component (`<WorldCanvas />`) that creates the Phaser game on mount and destroys it on unmount.
- **React draws everything that must be read or typed**: top bar, HUD, dialogue box, questions, answers, explanations, Birdie chat, exams. This keeps TOEIC content in real DOM text (24 px Nunito, selectable, readable by screen readers, correct Vietnamese diacritics), as Design System principle 2 requires.
- **The two sides talk through a typed event bus** (`world-events.ts`). The world sends `zone:selected`, `npc:clicked`, `object:clicked`; React sends `zone:unlocked`, `scene:entered`, `hud:changed`. Neither side imports the other's code.
- **Maps** are made in the free **Tiled** editor and exported as JSON. Zone names, TOEIC parts and unlock state come from the API, not from the map file. **Open point:** the prototype has no tilesheet, because `city.js` draws the city in code. Tiled maps therefore need either a neon tileset exported from the code-drawn art, a CC0 neon tileset in the same style, or code-drawn tiles generated at load time (see [Graphic Assets, A8b](../ui-design/graphic-assets.md#2-asset-needs)). Not decided yet.

```mermaid
flowchart LR
    subgraph Browser
        subgraph React["React app (TypeScript)"]
            R[React Router pages] --> Q[TanStack Query]
            R --> S[Zustand stores]
            R --> UI[Shell UI: top bar, dialogue, questions, Birdie]
        end
        subgraph World["Phaser 4 (inside WorldCanvas)"]
            M[Map scene: Tiled JSON + neon tileset, source open]
            V[Scene view: characters, animation]
        end
        R <-->|typed event bus| World
    end
    Q <-->|JSON over HTTPS| API[Go backend API]
    API --> DB[(PostgreSQL)]
```

### 4.4 Fallback

If the group finds Phaser too heavy in the first world sprint, the map can ship as Option A (a canvas or plain DOM grid of tiles with clickable zones) behind the same `<WorldCanvas />` component and event names. React code does not change when the world is swapped.

---

## 5. Project Structure (proposal)

Performed by: Tạ Đức Dũng | Reviewed by: | Edited by:

The frontend lives in `src/frontend/` and the Go backend in `src/backend/` (to be confirmed with the Technical lead). Folders follow the feature groups, so module ownership in the build order maps to folders.

```text
src/frontend/
├── public/assets/          # Production tileset (source open), Tiled maps (JSON), audio placeholders
├── src/
│   ├── app/                # Router, providers (Query client), layout shells
│   ├── design-system/      # tokens.css, panel (dark glass), button and card (cut corners), dialog, …
│   ├── api/                # Generated API types + fetch client
│   ├── world/              # Phaser game, scenes, event bus (FG04)
│   ├── features/
│   │   ├── auth/           # FG01
│   │   ├── onboarding/     # FG02
│   │   ├── progress/       # FG03 – Hero sheet
│   │   ├── lessons/        # FG05 – Scene page, question player, result
│   │   ├── quests/         # FG06
│   │   ├── exam/           # FG07 – NEXUS Tower
│   │   ├── words/          # FG08 – Memory Chip (saved words)
│   │   ├── birdie/         # FG09 – AI tutor
│   │   └── admin/          # FG10 – Admin management
│   └── main.tsx
├── index.html
├── package.json
├── tsconfig.json
└── vite.config.ts
```

Naming: kebab-case file names, PascalCase component names, one component per file.

---

## 6. Non-Functional Targets for the Frontend

Performed by: Tạ Đức Dũng | Reviewed by: | Edited by:

The measurable targets (browsers, screen sizes, load time, frame rate, accessibility) are kept in one place: [Vision Document – UI/UX Input, Section 3](../../requirements/vision-ui-ux-input.md#3-non-functional-requirements--usability-accessibility-compatibility-performance-ux). The stack above was chosen to meet them; two frontend rules follow from them:

- World assets (Phaser, tilesheets, maps) are loaded only on `/map` and scene routes, so the landing page stays fast (NFR-P01).
- UI strings are kept in one file per feature, so a Vietnamese option can be added later without code changes.

---

## 7. Consequences and Dependencies

Performed by: Tạ Đức Dũng | Reviewed by: | Edited by:

**Consequences**

- Members learn React, TypeScript and TanStack Query first; only the world owner needs Phaser.
- A build step is added: `npm run build` produces static files in `dist/`.
- The pixel world and the learning UI can be built in parallel because they only meet at the event bus.

**Needs from other members**

| Item | Owner | Why |
| :--- | :--- | :--- |
| API contract as an OpenAPI file | Technical lead (Phúc) | Generate typed API client; start frontend with mock data from the same contract |
| Authentication method (Go sessions with httpOnly cookies, or Firebase Auth) | Technical lead (Phúc) | Decides whether the frontend uses the Firebase SDK or plain cookie requests (FG01) |
| Deploy workflow: add Node build and serve `dist/` with nginx | DevOps / Quality lead (Giang) | Current `deploy.yml` only runs `git pull` |
| Shared ESLint / Prettier config, Vitest and Playwright in CI | DevOps / Quality lead (Giang) | Contributing Guidelines, Section 4 |
| Answer: static map + scenes, or walkable world? | Group | Phaser covers both; affects effort of FG04 |

---

## 8. Open Questions

Performed by: Tạ Đức Dũng | Reviewed by: | Edited by:

1. Is the world a map with scene screens (current design) or walkable? Phaser supports both, but the walkable version adds roughly one sprint of work.
2. Monorepo layout: confirm `src/frontend/` and `src/backend/` with the Technical lead.
3. Auth provider: Go-issued session cookie or Firebase Auth?
4. Is a mobile layout required in this course, or only desktop?
5. Will the course instructor or Spec Kit require a specific frontend template?
6. Production world art: keep drawing the city in code (as `city.js` does), export it as a tilesheet for Tiled, or make or obtain a CC0 neon tileset? See [Graphic Assets, A8b](../ui-design/graphic-assets.md#2-asset-needs).
