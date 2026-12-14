<style>
@media print {
  @page { size: A4 portrait; }

  .architecture-diagram {
    break-inside: avoid-page;
    page-break-inside: avoid;
  }

  h2 + p:has(+ .architecture-diagram) {
    break-after: auto;
    page-break-after: auto;
  }

  .architecture-diagram svg,
  .architecture-diagram img {
    display: block;
    width: 100% !important;
    height: auto !important;
    max-width: 100% !important;
    max-height: 119mm;
    margin-inline: auto;
    object-fit: contain;
  }

  .architecture-diagram--container svg,
  .architecture-diagram--container img {
    max-height: 154mm;
  }

  .architecture-diagram--deployment svg,
  .architecture-diagram--deployment img {
    max-height: 170mm;
  }

  .architecture-diagram--component svg,
  .architecture-diagram--component img {
    max-height: 210mm;
  }
}
</style>

# Little Bird TOEIC Journey — Software Architecture
*Performed by: Lê Trần Nguyên Ngọc, Nguyễn Diệp Thân, Sử Trường Giang | Reviewed by: Nguyễn Diệp Thân, Lê Trần Nguyên Ngọc | Edited by: Nguyễn Diệp Thân, Sử Trường Giang*

## 1. Purpose and Scope
*Performed by: Lê Trần Nguyên Ngọc | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân*

Little Bird TOEIC Journey is a web application for practising TOEIC Listening and Reading through an interactive map. Learners complete assessments and lessons, review feedback and track progress. Administrators manage accounts and publish learning content. This document describes the system context, application containers, software components and deployment.

The Project Plan defines ten functional groups. FG01 through FG08 cover the core product scope. The final-product scope also includes FG09, FG10 and advanced FG05 personalization. The Vision assigns account and content record management to FG02, lesson authoring and practice to FG04, and the Location catalog to FG06. Section 10 maps the functional groups to their application components and use cases.

Foundation covers the shared schema, contracts, build and delivery pipeline. PostgreSQL, media storage and deployment infrastructure support multiple functional groups.

## 2. Technology Stack
*Performed by: Lê Trần Nguyên Ngọc | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân*

| Layer | Technology | Responsibility |
|---|---|---|
| Browser | React 19.3.1, TypeScript 6.0.3, Vite 8.3.6, React Router 8.5.1, Phaser 4.2.1 | Serve the learning and administration UI, run the Phaser map, and call the same-origin API using Fetch. |
| API | Go 1.27, chi 5.5.0, argon2id 1.0.0 | Compose the modular monolith, hash passwords, resolve HTTP-only sessions, and enforce server-side permissions. |
| Data | PostgreSQL 18, pgx 5.13.0 | Persist accounts, content versions, placements, attempts, results, awards, and Birdie quota metadata. |
| Media | Cloudflare R2 and PostgreSQL media registry | Store audio and image bytes in R2 and keep metadata and question associations in PostgreSQL. |
| AI | Groq API | Serve Qwen `qwen/qwen3.8-27b` and the eligible text fallback `openai/gpt-oss-20b`. The models share the Groq provider boundary. |
| Delivery | Nginx, Docker, automated build pipeline, container registry, Coolify | Serve and proxy the web app, verify the build, publish container images and deploy the selected image. |

## 3. Architecture Overview
*Performed by: Lê Trần Nguyên Ngọc | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân*

Little Bird uses a browser SPA and one Go API process backed by PostgreSQL. The API owns authorization, content versioning, grading, and durable progress. R2 supplies approved public assets to the browser and media fetched by the API for same-origin preparation and protected attempt delivery. Birdie is a module in the API and calls Groq server-side. The API also owns notebook state and recall scheduling, and consumes persisted progress when deciding which maps are available.

The following views use Mermaid with the C4 system context, container and component scopes. Each view labels the element type, responsibility and directional dependencies at its level of detail.

## 4. C4 Level 1 — System Context Diagram
*Performed by: Nguyễn Diệp Thân | Reviewed by: Lê Trần Nguyên Ngọc | Edited by: Nguyễn Diệp Thân*

<div class="architecture-diagram">

```mermaid
flowchart TB
    G["Guest<br/>［Person］<br/>Visitor seeking access"]:::person
    L["Learner<br/>［Person］<br/>Practises TOEIC Listening and Reading"]:::person
    A["Administrator<br/>［Person］<br/>Curates content and manages accounts"]:::person
    SYS["Little Bird TOEIC Journey<br/>［Software System］<br/>Delivers map-based practice, feedback and progress"]:::internal
    R2["Cloudflare R2<br/>［External Software System］<br/>Stores lesson audio and images"]:::external
    AI["Groq<br/>［External Software System］<br/>Generates approved Birdie responses"]:::external

    G -->|Registers or signs in| SYS
    L -->|Takes assessments, practises and reviews progress| SYS
    A -->|Manages users and publishes learning content| SYS
    SYS -->|Retrieves audio and images| R2
    SYS -.->|Requests Birdie responses when enabled| AI

    classDef person fill:#08427b,stroke:#06345f,color:#fff
    classDef internal fill:#1168bd,stroke:#0b4884,color:#fff
    classDef external fill:#e9edf1,stroke:#687583,color:#17263a
```

</div>

**Key.** Dark blue denotes a person, blue denotes Little Bird, and grey denotes an external software system. Arrows point from the initiator to the destination. A dotted arrow marks a configuration-dependent relationship.

Guests register or sign in. Learners traverse the map, take lessons and Placement, view progress, manage and review saved vocabulary, and ask Birdie in permitted contexts. Administrators manage accounts and curate and publish lessons and NEXUS assessment forms. Groq sees the approved educational context assembled by Birdie. Little Bird retains responsibility for permissions, results and output validation. The account recovery service in the Vision remains a planned dependency.

## 5. C4 Level 2 — Container Diagram
*Performed by: Nguyễn Diệp Thân | Reviewed by: Lê Trần Nguyên Ngọc | Edited by: Nguyễn Diệp Thân*

<div class="architecture-diagram architecture-diagram--container">

```mermaid
flowchart TB
    G["Guest<br/>［Person］<br/>Visitor seeking access"]:::person
    L["Learner<br/>［Person］<br/>Practises TOEIC"]:::person
    A["Administrator<br/>［Person］<br/>Manages users and content"]:::person

    subgraph SYS["Little Bird TOEIC Journey ［Software System Boundary］"]
        C1["C1 Browser App<br/>［Container · React, TypeScript, Phaser］<br/>Renders learning and administration screens"]:::container
        C2["C2 Application API<br/>［Container · Go, chi］<br/>Enforces access and runs feature workflows"]:::container
        C3[("C3 Application Database<br/>［Container · PostgreSQL］<br/>Stores accounts, content and learning records")]:::container
        C1 -->|Calls the same-origin API · HTTPS and session cookie| C2
        C2 -->|Reads and writes application data · PostgreSQL over TCP| C3
    end

    R2["Cloudflare R2<br/>［External Software System］<br/>Stores lesson audio and images"]:::external
    AI["Groq<br/>［External Software System］<br/>Generates Birdie responses"]:::external
    G -->|Registers or signs in · HTTPS| C1
    L -->|Practises and reviews · HTTPS| C1
    A -->|Manages accounts and content · HTTPS| C1
    C1 -->|Loads approved public media · HTTPS| R2
    C2 -->|Retrieves prepared and pinned media · HTTPS| R2
    C2 -.->|Requests inference when enabled · HTTPS and JSON| AI

    classDef person fill:#08427b,stroke:#06345f,color:#fff
    classDef container fill:#1168bd,stroke:#0b4884,color:#fff
    classDef external fill:#e9edf1,stroke:#687583,color:#17263a
    style SYS fill:#f4f8fc,stroke:#4e6580,stroke-dasharray:6 4
```

</div>

**Key.** Dark blue denotes people, blue denotes application containers, and grey denotes external systems. The dashed outline encloses Little Bird. The cylinder represents persistent storage. Arrows show directed calls and their protocols, with dotted arrows for configuration-dependent calls. HTTPS is secure web traffic and TCP is the transport for the PostgreSQL connection.

| ID | Responsibility and interfaces |
|---|---|
| C1 | Runs in the browser. Calls `/api/v1/*` for learning, vocabulary, account and admin functions and `/api/birdie/*` for Birdie. Receives only the learner projection permitted for the current state. |
| C2 | Runs sessions, permissions, content and assessment workflows, progress reads, and approved AI generation. Resolves owned records and writes through pgx. |
| C3 | Stores the authoritative data, including content versions and result snapshots. The browser reaches these records through C2. |
| R2 / Groq | R2 delivers approved media via HTTPS. Groq receives eligible inference requests from C2 after policy and quota checks. |

## 6. C4 Level 3 — Frontend Component Diagram
*Performed by: Nguyễn Diệp Thân | Reviewed by: Lê Trần Nguyên Ngọc | Edited by: Nguyễn Diệp Thân*

<div class="architecture-diagram architecture-diagram--component">

```mermaid
flowchart TB
    U["Guest, Learner and Administrator<br/>［People］<br/>Use the roles shown in Levels 1 and 2"]:::person
    subgraph C1["C1 Browser App ［Container Boundary］"]
        F1["F1 Authentication and Routes<br/>［Component · React Router］<br/>Restores identity and routes by role"]:::component
        F2["F2 World Map<br/>［Component · React, Phaser］<br/>Shows map access and linked activities"]:::component
        F3["F3 Administration Views<br/>［Component · React］<br/>Manage accounts and author content"]:::component
        F4["F4 Assessment and Lesson Views<br/>［Component · React］<br/>Prepare, play and review attempts"]:::component
        F5["F5 Onboarding and Hero Profile<br/>［Component · React］<br/>Collects goals and displays progress"]:::component
        F6["F6 Birdie Widget<br/>［Component · React］<br/>Shows help in permitted contexts"]:::component
        F7["F7 Shared HTTP Client<br/>［Component · TypeScript, Fetch］<br/>Sends session-bearing requests"]:::component
        F8["F8 Vocabulary Views<br/>［Component · React］<br/>Save and review learner vocabulary"]:::component
        F1 -->|Opens learner map| F2
        F1 -->|Opens protected admin routes| F3
        F1 -->|Opens profile and onboarding routes| F5
        F1 -->|Opens notebook routes| F8
        F2 -->|Opens selected activities| F4
        F5 -->|Navigates to Placement or practice| F4
        F2 -->|Hosts study help| F6
        F4 -->|Hosts permitted attempt review help| F6
        F4 -->|Opens contextual word capture| F8
        F1 -->|Restores session| F7
        F2 -->|Reads map and availability| F7
        F3 -->|Manages users and content| F7
        F4 -->|Prepares and submits attempts| F7
        F5 -->|Saves goals and reads progress| F7
        F6 -->|Checks availability and sends questions| F7
        F8 -->|Saves and reviews entries| F7
    end
    C2["C2 Application API<br/>［Container · Go, chi］<br/>Provides authenticated application workflows"]:::container
    U -->|Opens the application · HTTPS| F1
    F7 -->|Calls application endpoints · HTTPS and JSON| C2

    classDef person fill:#08427b,stroke:#06345f,color:#fff
    classDef component fill:#d9ebf8,stroke:#2f6f9d,color:#142d42
    classDef container fill:#1168bd,stroke:#0b4884,color:#fff
    style C1 fill:#f4f8fc,stroke:#4e6580,stroke-dasharray:6 4
```

</div>

**Key.** The dashed outline contains only C1. Light blue denotes components within it, blue denotes the supporting API container, and dark blue denotes people. Arrows show navigation or calls. HTTPS carries inter-container requests and JSON carries structured application data.

| Component | Responsibility and collaboration |
|---|---|
| F1 / F7 | `src/client/app.tsx` and session guards select guest, learner and administrator screens. The shared HTTP client sends same-origin requests, carries the session cookie and handles API errors. |
| F2 | The Phaser bridge renders the map and applies the API's map availability. React sector screens resolve linked activities and navigate to prepared lessons or published practice. The map can open Birdie when available. |
| F3 | Account lifecycle, lesson editing and NEXUS form authoring are protected views. Location-scoped practice generation, review and publication are available through the administrator API. |
| F4 | Lesson and NEXUS preflight load required media before starting. The attempt screen saves answers, submits, and displays submitted review under the applicable assessment and playback policy. |
| F5 | Onboarding collects study goals and hands off to Placement. The Hero profile shows progress and Part accuracy or chip state. The map and learning views use eligible next activities and reward receipts. |
| F6 | Birdie shows availability, chat and submitted-review assistance. Conversation state stays in memory and clears on transition into restricted contexts. |
| F8 | Save Vocabulary appears in eligible lesson or review contexts. `/vocabulary` and `/vocabulary/review` open the owner-scoped notebook and spaced review. Requests use the vocabulary API. |

The FG07 development UI uses a separate adapter to read quests and launch bound lesson attempts. Its build/runtime flags and dedicated local database restrict the entry point to development.

## 7. C4 Level 3 — Backend Component Diagram
*Performed by: Nguyễn Diệp Thân | Reviewed by: Lê Trần Nguyên Ngọc | Edited by: Nguyễn Diệp Thân*

<div class="architecture-diagram architecture-diagram--component">

```mermaid
flowchart TB
    C1["C1 Browser App<br/>［Container · React,<br/>TypeScript, Phaser］<br/>Runs learner and<br/>administrator screens"]:::container
    subgraph C2["C2 Application API ［Container Boundary］"]
        B1["B1 Routes<br/>and Sessions<br/>［Component · Go, chi］<br/>Authenticates and<br/>routes by role"]:::component
        B2["B2 Records and<br/>Publication<br/>［Component · Go, pgx］<br/>Manages accounts<br/>and versioned content"]:::component
        B3["B3 Attempts<br/>and Grading<br/>［Component · Go, pgx］<br/>Prepares, pins and<br/>grades attempts"]:::component
        B4["B4 Progress<br/>［Component · Go, pgx］<br/>Reads EXP, history<br/>and recommendations"]:::component
        B5["B5 Birdie<br/>［Component · Go］<br/>Checks assessment<br/>policy and quotas"]:::component
        B6["B6 Vocabulary<br/>［Component · Go, pgx］<br/>Persists entries<br/>and schedules review"]:::component
        B7["B7 Profile<br/>and Placement<br/>［Component · Go, pgx］<br/>Manages onboarding<br/>and NEXUS forms"]:::component
        B8["B8 World Catalog<br/>and Access<br/>［Component · Go, pgx］<br/>Lists Locations and<br/>reconciles unlocks"]:::component
        B1 -->|Routes protected<br/>administration| B2
        B1 -->|Routes lesson and<br/>assessment attempts| B3
        B1 -->|Routes owner progress<br/>reads| B4
        B1 -->|Routes requests for AI<br/>help| B5
        B1 -->|Routes notebook and<br/>review actions| B6
        B1 -->|Routes profile and<br/>Placement actions| B7
        B1 -->|Routes map and<br/>Location reads| B8
        B5 -->|Checks attempt state<br/>and submitted context| B3
        B8 -->|Reuses the attempt<br/>level thresholds| B3
    end
    C3[("C3 Application<br/>Database<br/>［Container · PostgreSQL］<br/>Persists authoritative<br/>application data")]:::container
    R2["Cloudflare R2<br/>［External Software<br/>System］<br/>Stores audio<br/>and images"]:::external
    AI["Groq<br/>［External Software<br/>System］<br/>Generates Birdie<br/>responses"]:::external
    C1 -->|Calls protected and<br/>public endpoints ·<br/>HTTPS| B1
    B1 -->|Verifies sessions ·<br/>PostgreSQL over TCP| C3
    B2 -->|Persists users and<br/>content ·<br/>PostgreSQL over TCP| C3
    B3 -->|Persists attempts and<br/>eligible awards ·<br/>PostgreSQL over TCP| C3
    B4 -->|Reads history and<br/>award data ·<br/>PostgreSQL over TCP| C3
    B5 -->|Reads context and<br/>reserves quota ·<br/>PostgreSQL over TCP| C3
    B6 -->|Persists entries and<br/>recall events ·<br/>PostgreSQL over TCP| C3
    B7 -->|Stores profiles and<br/>NEXUS forms ·<br/>PostgreSQL over TCP| C3
    B8 -->|Reads Locations and<br/>stores unlocks ·<br/>PostgreSQL over TCP| C3
    B3 -->|Fetches prepared and<br/>pinned media ·<br/>HTTPS| R2
    B7 -->|Fetches NEXUS<br/>preparation media ·<br/>HTTPS| R2
    B5 -.->|Requests inference<br/>when enabled ·<br/>HTTPS and JSON| AI

    classDef component fill:#d9ebf8,stroke:#2f6f9d,color:#142d42
    classDef container fill:#1168bd,stroke:#0b4884,color:#fff
    classDef external fill:#e9edf1,stroke:#687583,color:#17263a
    style C2 fill:#f4f8fc,stroke:#4e6580,stroke-dasharray:6 4
```

</div>

**Key.** The dashed outline contains only C2. Light blue denotes components within it, blue denotes supporting containers, and grey denotes external systems. The cylinder denotes persistent storage. Arrows show directed calls, and the dotted arrow requires configuration. EXP means experience points. HTTPS carries web calls, JSON carries structured data, and TCP carries the PostgreSQL connection.

| Component | Responsibility and source evidence |
|---|---|
| B1 | `src/server/cmd/api/main.go` composes the API. The session middleware in `modules/auth` handles identity and server-side role checks. The API applies cross-origin protection to mutations. |
| B2 | The administrator account handlers in `modules/auth`, `modules/content` and world admin registration manage account lifecycle, validated content records and location-scoped practice publication. Listening completeness gates grouped practice publication. |
| B3 | `modules/lessons/delivery`, `attempts` and `grading` prepare and start versioned activities, enforce owned attempts and placement access, persist answers, and grade server-side. The active learner projection omits answer keys. Prepared media routes and attempt media routes support controlled same-origin reads from the configured R2 origin. |
| B4 | `modules/lessons/progress` reads the submitted history and aggregates results, experience and recommendations. The attempt reward route exposes stored award receipts. |
| B5 | `modules/birdie` serves `GET /api/birdie/availability` and `POST /api/birdie/chat`. The API resolves approved and owned context, reserves quota in PostgreSQL, calls Groq, validates the response, and rechecks delivery policy. The client hides Birdie on active answering screens. Other supported tutoring pages remain available, and submitted review requires an eligible owned result. Notebook/recall contexts are disabled. |
| B6 | `modules/vocabulary` serves `/api/v1/vocabulary` and its detail, delete, due-queue and review routes. It persists owner-scoped entries and context snapshots, soft-deletes cards, and records a review event and new `sm2-v1` schedule in one transaction. A repeated review event ID can replay the stored outcome. |
| B7 | `modules/profile`, `modules/profile/nexus` and the NEXUS preflight route manage learner goals, diagnostic readback and versioned form publication and preparation. B3 runs and grades the prepared attempt. |
| B8 | `modules/world` supplies the predefined catalog, available maps and linked activities. It reconciles persistent unlocks using committed EXP and shared level thresholds. Protected content paths enforce the availability decision. |

An administrator selects ten versioned questions from published lesson manifests according to the Part and learning progression level slots. Publication locks and revalidates the source rows against the draft snapshot, including required media and reading context. A stale selection returns a conflict, and existing attempts retain their versions.

When a default NEXUS form is published, the learner prepares it through `/api/v1/diagnostics/nexus/preflight` and starts a version-pinned attempt. Restricted Listening playback and the shared grader produce an internal starting stage and skill feedback under `foundation-v1`. Submitting a NEXUS attempt sets `nexusCompleted` and all seven Part chip flags. The profile reports sample diagnostics separately.

FG05 routes under `/api/v1` include `/progress/me`, `/progress/me/history`, `/progress/me/recommendations`, and `/attempts/{attemptID}/reward`. Submit persists the result and eligible lesson EXP in one transaction. The award ledger limits awards to one per learner and lesson. Repeated submission returns the saved result.

## 8. Deployment Diagram
*Performed by: Sử Trường Giang | Reviewed by: Nguyễn Diệp Thân | Edited by: Sử Trường Giang*

Coolify runs on an Azure VPS and deploys staging and production as separate application and PostgreSQL containers. The diagram maps C1 to the user's browser, C2 to the Go process inside each application container, and C3 to that environment's dedicated PostgreSQL container.

<div class="architecture-diagram architecture-diagram--deployment">

```mermaid
flowchart TB
    U["Browser · C1 React SPA"]
    E["Cloudflare Access · Email OTP"]
    R["Cloudflare R2 · Two buckets"]
    G["Groq API"]

    subgraph AZ["Azure VPS · Coolify and Docker"]
        T["Traefik · HTTPS reverse proxy"]
        subgraph ST["Staging"]
            direction LR
            AS["App container · Nginx + C2 Go"]
            DS[("C3 PostgreSQL 18 · Staging")]
            AD["Adminer · Staging DB access"]
            AS -->|TCP 5432| DS
            AD -->|TCP 5432| DS
        end
        subgraph PR["Production"]
            direction LR
            AP["App container · Nginx + C2 Go"]
            DP[("C3 PostgreSQL 18 · Production")]
            AP -->|TCP 5432| DP
        end
        T -->|HTTP · App and Adminer| ST
        T -->|HTTP 80 · App| PR
    end

    U -->|HTTPS · Staging and Adminer| E
    E -->|HTTPS| T
    U -->|HTTPS · Production| T
    U -->|HTTPS · Approved public assets| R
    AZ -->|HTTPS · App media| R
    AZ -.->|HTTPS · Go inference| G
```

</div>

| Node | Hosted components and communication |
|---|---|
| User device and Cloudflare Access | C1 runs in the browser. Browser traffic uses HTTPS. Cloudflare Access protects the staging site and the Adminer route with email OTP. The production application is reached through the public HTTPS route to Traefik. |
| Azure VPS and Traefik | Azure hosts Coolify and the Docker workloads. Traefik handles incoming HTTPS and routes each site's traffic to its application container, whose Nginx listener uses HTTP on port 80. |
| Application containers | Each environment runs an image containing Nginx, the compiled SPA assets, the Go API (C2), and the database migrator. Nginx serves the SPA and forwards `/api/`, `/media/`, and the health check to Go over loopback HTTP. Startup applies the embedded migrations and waits for a healthy API. Without `DATABASE_URL`, the image serves the static client with API-unavailable responses. |
| PostgreSQL and Adminer containers | Staging and production each run a separate PostgreSQL 18 container (C3) on the Azure VPS. Coolify supplies the environment-specific `DATABASE_URL`. Go pools connections with pgx and reaches its own database over TCP port 5432 on the private Docker network. The protected Adminer route gives the team access to staging PostgreSQL over the same database protocol. |
| Cloudflare R2 and Groq | R2 uses separate `littlebird-staging` and `littlebird-prod` buckets. Each application fetches media from its environment's bucket over HTTPS. The browser can read approved public assets over HTTPS, while protected attempt media is served through C2. C2 calls Groq over HTTPS when Birdie is configured. |
| GitHub Actions and GHCR | GitHub Actions verifies, builds, and scans the image, publishes it to GitHub Container Registry (GHCR) over HTTPS, and calls the Coolify deployment webhook over HTTPS. Coolify pulls the selected image from GHCR. The `staging` branch deploys to staging. A `main` release validates and promotes R2 assets before promoting the image and deploying production. |

The infrastructure mapping follows the team's *Luồng code* deployment notes. The application routing and release flow follow `source/docker/entrypoint.sh` and `source/.github/workflows/deploy.yml` in this submission.

## 9. Significant Architectural Decisions
*Performed by: Sử Trường Giang | Reviewed by: Nguyễn Diệp Thân | Edited by: Sử Trường Giang*

1. Keep feature modules in a single API process so that the graded result and eligible EXP can be stored in one transaction.
2. Pin assessment content and media references to each attempt. Publication changes apply to future starts while saved results retain their original context.
3. Reuse session authorization and owner checks for progress, practice and Birdie. Keep model output outside authoritative scoring and rewards.
4. Store media bytes in R2, references in PostgreSQL and quota accounting as content-free metadata. Keep Birdie conversation data transient.
5. Keep learner-owned vocabulary snapshots and review schedules in PostgreSQL. A review event ID makes retries safe.
6. Enforce persistent map unlocks through the API and isolate the U06 quest adapter behind development flags and its dedicated database.

## 10. Functional Group Traceability
*Performed by: Sử Trường Giang | Reviewed by: Nguyễn Diệp Thân | Edited by: Sử Trường Giang*

The component IDs refer to the Browser App and Application API views in Sections 6 and 7. PostgreSQL stores application state, R2 supplies lesson and Placement media, and Groq supports FG08. The table describes how each functional group is implemented or planned and identifies its corresponding use cases.

| Functional group | Application components | Supported and planned capabilities | Use cases |
|---|---|---|---|
| **FG01 Authentication and Role-Based Access** | F1, B1 | Registration, login, session restore, logout and role checks are wired. Account recovery and shared self-service password change remain open. | ACC-01–05, SYS-01 |
| **FG02 Account and Learning Data Management** | F3, B2 | Administrator account lifecycle and protected storage and publication of lesson, answer key and placement records are wired. Full managed uploads and question-level Location assignments require further evidence. FG04 uses these records from its authoring and practice flows. | ADM-01 and record management for ADM-02 |
| **FG03 Learner Onboarding and Placement** | F5, F4, B7, B3. F3 supports NEXUS form authoring. | Goals, the ten-item NEXUS form policy, versioned attempts and owned result readback are wired. The Vision requires 50 questions, Initial EXP conversion and immediate skip with a zero result. Default-form publication is a separate deployment step. | ONB-01, PLC-01–02 |
| **FG04 Lesson Authoring and TOEIC Learning** | F3, F4, B2, B3 | The admin lesson editor stores drafts. Single-choice Listening and Reading practice supports preflight, protected media, grading and submitted feedback. The Vision specifies managed uploads through FG02, assignments to the FG06 catalog and a temporary Posting Session discarded on confirmed exit. | Lesson authoring in ADM-02, LES-01–03, SYS-02 |
| **FG05 Personalized Study Plan and Progress Tracking** | F5, B4, B3. F2 surfaces the next activity. | Eligible lesson awards, Cumulative EXP, level, history, Part accuracy and recommendations are integrated. Advanced personalized-plan generation is outside the plan's core MVP. | PRG-01–02, SYS-02 |
| **FG06 Story-Driven Virtual World Exploration** | F2, B8. F4 opens the linked activity. | Phaser renders the map and its linked activities. B8 supplies the Location catalog and persists server-enforced map unlocks based on progression. FG02 records validated placement references and FG04 uses them to open activities. | MAP-01–02 |
| **FG07 Quests, Scene Assessments, and Zone Trials** | Development quest adapter with F4 and B3 | Local U06 quests can bind lesson attempts to objectives. Release quest, scene and trial coverage with rewards and unlocks remains open. | QST-01 |
| **FG08 Birdie AI Learning Assistant** | F6, B5, Groq. F2 and F4 host the widget. | Birdie supports approved study help, submitted mistake explanations and targeted suggestions. Availability depends on context and runtime configuration. Notebook and recall contexts are restricted. | AI-01 |
| **FG09 Vocabulary Notebook and Spaced Review** | F8, B6. F4 supplies eligible source context. | Learner-owned save, list, search, detail, delete, due queue and idempotent recall events are wired. Editing existing entries remains open. | VOC-01–02 |
| **FG10 Tower Mock Examination** | Planned reuse of FG02 content, FG04 grading and FG05 history | The planned workflow includes timed start, an authoritative deadline with auto-submit, and mock-specific results and review. | MCK-01–02 |

## 11. Runtime Requirements
*Performed by: Sử Trường Giang | Reviewed by: Nguyễn Diệp Thân | Edited by: Sử Trường Giang*

- **Database.** Full-stack startup requires a PostgreSQL connection. The migration runner applies the embedded schema for accounts, content, practice, progress, vocabulary and Birdie quotas. The migration ledger identifies each migration by the full filename stem.
- **Placement and media.** Learner access to NEXUS requires a published default form with usable media. The API checks the version and availability of the form and its resources when preparing an attempt.
- **Optional services.** Birdie requires valid provider and quota configuration. The quest adapter requires development flags and its own local database.

