# Feature Specification: FG04 Lessons, Questions, and Answer Validation
Performed by: OpenCode (original draft), Codex (requirements revision) | Reviewed by: Pending peer review | Edited by: Codex

**Owner:** Nguyễn Diệp Thân (THÂN) · **Created:** 2026-11-12 · **Status:** Draft

**Feature directory:** `004-fg04-lessons-validation` · **Git branch:** `docs/foundation-spec-plan`

**Input:** Build learner-facing lesson/question interfaces and shared authoritative answer validation, revised as a reusable TOEIC Listening and Reading Question Engine.

**Last revised:** 2026-11-18. Requirements proposal plus a database-free implementation slice; human approval, educational validation, database durability and release acceptance are not claimed.

## Feature Overview and Scope

Little Bird TOEIC Journey helps learners prepare toward a TOEIC Listening and Reading target of 650. FG04 provides published lesson discovery, all seven TOEIC Part structures, single-answer interactions, saved attempts, authoritative grading and feedback. Structural coverage requires neither an entire examination nor a large production bank and does not guarantee score improvement.

FG01 supplies identity/authorization. FG02 owns authoring, publication validation, educational review, rights and immutable published content. FG03 owns diagnostic selection, placement and starting-stage guidance. FG04 consumes content and owns learner presentation, attempts, answer persistence, shared base grading and feedback; it does not introduce another content-management system.

### Domain Reference and Classification

The standard examination has 200 questions and 120 minutes of answering time: approximately 45 minutes Listening and 75 minutes Reading, excluding administration. Counts below are examination context, not lesson sizes, fixture quantities or timer requirements. Sources checked 2026-11-16: [ETS format](https://www.ets.org/toeic/about/listening-reading.html), [IIBC format/content](https://www.iibc-global.org/english/toeic/test/lr/about/format.html).

| Skill | Part | Reference questions | Formats |
| --- | --- | --- | --- |
| Listening | 1 | 6 | PHOTO_DESCRIPTION |
| Listening | 2 | 25 | QUESTION_RESPONSE |
| Listening | 3 | 39 | CONVERSATION |
| Listening | 4 | 30 | SHORT_TALK |
| Reading | 5 | 30 | SENTENCE_COMPLETION |
| Reading | 6 | 16 | TEXT_COMPLETION |
| Reading | 7 | 54 | SINGLE_PASSAGE, DOUBLE_PASSAGE, TRIPLE_PASSAGE |

Skill identifies Listening/Reading; Part identifies the examination convention; question format describes presentation/resources; answer type describes interaction; skill tags identify assessed competencies. Every format uses SINGLE_CHOICE, exactly one best answer. Multiple-choice does not mean multiple-select. Completion/insertion use predefined options, never free text. Each question has one internal Question Level from Lv1-Lv10. Levels are learning-progression classifications, not official TOEIC levels or per-question score equivalents.

### Question Level and Experience Taxonomy

Performed by: Nguyễn Diệp Thân (with AI assistant) | Reviewed by: Huỳnh Thanh Phúc | Edited by: Nguyễn Diệp Thân (with AI assistant)

Experience is cumulative and reaches the final level at 7,500 EXP. The range has no gaps or overlaps; negative EXP is invalid and Lv10 has no upper bound. A question's level states its intended progression band. FG04 exposes and validates the classification but does not invent EXP-award amounts or persist learner EXP; those rules require the progress owner. Lv9/Lv10 references to a full mock are cross-feature goals owned by FG10, not permission for FG04 to implement a 200-question mock.

| Level | Name | Cumulative EXP | Learning focus |
| --- | --- | ---: | --- |
| Lv1 | New Arrival | 0-199 | Basic vocabulary, pronouns, verbs and simple sentences |
| Lv2 | Street Kid | 200-499 | Basic grammar, question-response and Listening Part 1 |
| Lv3 | Mercenary | 500-999 | Parts of speech, verb tenses, prepositions and Listening Part 2 |
| Lv4 | Afterlife Regular | 1,000-1,699 | Incomplete sentences and short passages |
| Lv5 | Netrunner | 1,700-2,499 | Keywords, grammar and reading comprehension |
| Lv6 | Solo | 2,500-3,499 | Listening Parts 3-4 and Reading Parts 6-7 |
| Lv7 | Elite Merc | 3,500-4,699 | Paraphrase, inference and time management |
| Lv8 | Legend | 4,700-5,999 | Advanced practice with improved accuracy and speed |
| Lv9 | Corpo Elite | 6,000-7,499 | Accuracy, speed and preparation for a full 200-question mock |
| Lv10 | Night City Legend | 7,500+ | Completion goal; target at least 650 on an approved full mock |

## User Scenarios & Testing

These are future acceptance cases, not executed results. Three P1 stories form one learning journey; no redundant story is added for each Part.

### User Story 1 - Open and study published TOEIC exercises (Priority: P1)

As a learner, I can use each published exercise's audio, images and passages without seeing answers prematurely.

**Why this priority:** Presentation makes practice possible. **Independent Test:** Open all nine format fixtures, inspect permitted/prohibited data, navigate groups and operate choices/playback by keyboard.

| ID | Given | When | Then |
| --- | --- | --- | --- |
| AC1-01 | Published, draft and archived lessons | Browsing by Part | Only matching published lessons appear in stable order; no matches gives an empty state. |
| AC1-02 | Part 1 | Opening | One photo, four-description audio and labels A-D appear; description text/transcript does not. |
| AC1-03 | Part 2 | Opening | Audio question/statement plus three responses and labels A-C appear; spoken question/option text/transcript does not. |
| AC1-04 | Part 3 with two or three speakers | Navigating three questions | Shared audio, textual prompts/options and referenced graphics remain accessible; transcript stays withheld. |
| AC1-05 | Standard Part 4 | Navigating three questions | Shared talk audio, textual prompts/four options and referenced graphics remain available without transcript. |
| AC1-06 | Part 5 | Answering | An identifiable blank and four predefined word/phrase choices appear; no free text is requested. |
| AC1-07 | Standard Part 6 | Navigating four questions | Four identifiable blanks map one-to-one to questions with word/phrase/sentence choices; layout/order is preserved. |
| AC1-08 | Single/double/triple Part 7 | Answering | All required documents remain accessible in declared order, with explicit question/resource links and cross-passage access. |
| AC1-09 | Insertion question | Selecting a location | Four distinct valid insertion markers map to four predefined choices; exactly one can be selected. |
| AC1-10 | Audio/image/graphic loading failure | Opening and retrying | Clear loading/error/retry states appear; confirmed answers stay intact; no false load success appears. |
| AC1-11 | Invalid/unsupported/partial content | Starting | Start fails without partial membership; validation errors are distinguished from transient loading failures. |
| AC1-12 | Keyboard user in untimed practice | Navigating/selecting and playing/pausing/resuming/replaying | Controls are reachable, focus visible, answers retained and status perceivable without colour alone. |
| AC1-13 | Diagnostic with approved stricter playback rules | Using playback | Diagnostic policy is retained; lesson replay cannot override it. |

### User Story 2 - Save and resume the original exercise (Priority: P1)

As a learner, I can save answers and resume the same exercise versions without losing confirmed selections.

**Why this priority:** Interruptions must retain confirmed input. **Independent Test:** Save/reload standalone, shared-audio, multiple-blank and multiple-passage answers, including after replacement/archival; compare exact membership/order/resource versions.

| ID | Given | When | Then |
| --- | --- | --- | --- |
| AC2-01 | Active owned attempt | Saving/navigating/reloading | Confirmed selections return for the same question versions and other answers are retained. |
| AC2-02 | Four Part 6 blanks | Changing one answer | Only its bound question answer changes; other answers and markers remain intact. |
| AC2-03 | Foreign owner/question/option | Reading/saving | Operation is rejected with no disclosure or mutation. |
| AC2-04 | Failed save/lost response/expired session | Retrying | No false confirmation; read/reauthentication/retry cannot overwrite newer confirmed selections. |
| AC2-05 | Existing attempt | Source replacement/archival | Original groups/questions/options/resources/keys/explanations remain; archived sources cannot start new attempts. |
| AC2-06 | Group-based assembly | Selecting exercises | Standard groups stay complete; instructional subsets are explicit and retain all required resources. |

### User Story 3 - Submit and understand feedback (Priority: P1)

As a learner, I can submit once logically and review stable item feedback, skill/Part breakdowns, transcripts and explanations for my original exercise.

**Why this priority:** Trustworthy feedback completes practice and supports shared diagnostic grading. **Independent Test:** Submit all-correct/all-incorrect/mixed/unanswered patterns across formats; verify counts, disclosure and unchanged replay/reload after rule/content changes.

| ID | Given | When | Then |
| --- | --- | --- | --- |
| AC3-01 | Correct/incorrect/unanswered answers | Submitting | One outcome per question; correct earns one, others zero; no group scoring/negative marking. |
| AC3-02 | Submitted owned attempt | Reviewing | Selected/correct answers, correctness, explanations, transcripts and available Reading evidence are released to owner only. |
| AC3-03 | Included skills/Parts | Reviewing | Correct + incorrect answered + unanswered = total overall/per skill/per Part; accuracy uses all included questions. |
| AC3-04 | Absent Part/skill | Reviewing | Not assessed, without numeric accuracy; included unanswered items remain in their category denominator. |
| AC3-05 | Concurrent/repeated submit and racing save | Requests finish | One complete stored result; save included before finalization or rejected after; replay returns same result. |
| AC3-06 | Submitted attempt | Editing/reloading after rule/content changes | Writes refused; original complete result/review resources return. |
| AC3-07 | Identical versions/answers in lesson and diagnostic | Grading | Base grades agree; FG03 separately supplies versioned placement; no official-score conversion. |
| AC3-08 | Result/placement persistence failure | Submitting/retrying | No partial result/submitted state; retry can finalize once completely. |
| AC3-09 | Approved assessment and versioned form-specific conversion tables | Submitting | FR-031 lookup yields per-skill practice estimates; total appears only with both skills; label and extrapolation disclosure are visible. Single-question/unapproved samples or missing tables yield an unavailable estimate without blocking normal feedback. Replay retains original values and versions. |

### Edge Cases

- **EC-01:** Empty content, unsupported classifications, wrong/duplicate/empty options, missing/inconsistent keys or review records prevent starts.
- **EC-02:** Missing resource/version, partial standard groups, duplicate order/membership or dangling references cannot create partial attempts. Later media outages allow retry without substituting versions/deleting answers.
- **EC-03:** Missing/duplicate Part 6 mappings or ambiguous/nonexistent Part 7 insertion positions are invalid.
- **EC-04:** Nested resources, caches, media metadata, alternative descriptions and unauthorized requests must not reveal protected text/keys/evidence.
- **EC-05:** Save/submit and archive/start races produce consistent complete outcomes or rejection.
- **EC-06:** All-unanswered means zero correct, zero incorrect answered, total unanswered; absent categories have no denominator.
- **EC-07:** Failed finalization, replay and changed placement rules cannot duplicate or reinterpret historical results.
- **EC-08:** Labels recur across questions but not within one question; Part 1/2 duplicate-choice validation checks protected spoken content, not just labels.

## Requirements

### Functional Requirements

- **FR-001:** List only published lessons, filter by Part and present ordered groups/questions with their format-specific resources and single-choice interactions.
- **FR-002:** Withhold correct options, correctness, explanations, answer-revealing evidence and Listening transcripts before submission; reject learner grades/keys and protect Part 1/2 spoken text according to the disclosure matrix.
- **FR-003:** Establish immutable group/question membership, order and content/resource versions at start; retain confirmed selections across navigation/reload/retry.
- **FR-004:** Accept answers only from the authorized owner of an active attempt, for an included original-version question and exactly one option belonging to it.
- **FR-005:** Grade every original question deterministically from its authoritative key: correct earns one correct item, incorrect/unanswered zero; one outcome per question, no group scoring or negative marking.
- **FR-006:** Finalize complete result and submitted state atomically; concurrent/repeated submission returns the same persisted result; submitted attempts reject modifications and racing saves have consistent ordering.
- **FR-007:** After submission show total/correct/incorrect answered/unanswered counts, accuracy, skill/Part breakdowns and item explanations/review resources.
- **FR-008:** Use identical base grading for identical versions/selections in lesson/diagnostic attempts; FG03 owns placement/starting-stage guidance, consistent with the finalized result.
- **FR-009:** Preserve original existing attempts/review after replacement/archival while refusing unavailable new starts; archive/start races must not leave partial membership.
- **FR-010:** Provide loading/empty/denied/invalid-content/input/failed-save/retry/resource-error/submitted states; keyboard-operable navigation/choices/playback, visible focus and non-colour-only status.
- **FR-011:** Distinguish skill, Part, format, answer type, Question Level and skill tags; accept only combinations in the format matrix and levels Lv1-Lv10.
- **FR-012:** Support all nine formats with SINGLE_CHOICE; reject multiple-select/free-text answers, including completion/insertion.
- **FR-013:** Require exactly three distinct ordered choices A-C in Part 2 and four A-D in Parts 1 and 3-7, with one authoritative best answer.
- **FR-014:** Present Part 1 photo/four-description audio with labels only before submission; release transcript/correct description/explanation afterward.
- **FR-015:** Present Part 2 spoken question/statement/three responses with labels only before submission; release transcript/correct response/explanation afterward.
- **FR-016:** Support Part 3 two/three-speaker conversations, standard three-question shared-audio groups, textual prompts/options and optional graphics; cover detail/main idea/intention/inference/audio-graphic comprehension without early transcripts.
- **FR-017:** Support Part 4 monologues, announcements, advertisements, voicemail, instructions or similar talks as standard three-question shared-audio groups with textual prompts/options and optional graphics; withhold transcripts until submission.
- **FR-018:** Present Part 5 sentences/identified blanks/predefined word or phrase choices for grammar, vocabulary, word forms, tenses, prepositions, conjunctions and collocations, without free text.
- **FR-019:** Present standard Part 6 passages with four distinct blanks each bound to one question with word/phrase/full-sentence choices; preserve layout/positions/order and isolate answer changes.
- **FR-020:** Support Part 7 single/double/triple groups of emails, messages, advertisements, announcements, letters, schedules, invoices, articles and tables; cover main idea/detail/inference/vocabulary-in-context/intention/cross-passage questions; insertion binds four valid distinct positions to predefined choices.
- **FR-021:** Represent groups with identity/version, Part/format, ordered questions, shared versioned resources, applicable instructions and stable resource links, without duplicating content per question.
- **FR-022:** Consume the logical content contract below, including Question Level/topic/tags, provenance/rights, publication state and FG02 educational-review evidence.
- **FR-023:** Require FG02 structural publication validation and human educational review; machine checks do not prove educational accuracy, transcript equivalence or rights validity.
- **FR-024:** Detect structurally incomplete/unsupported/inconsistent/known-unavailable content before start; refuse invalid starts without partial membership, distinguishing retryable resource outages.
- **FR-025:** Allow play/pause/resume/replay in untimed practice without clearing selections or creating another attempt.
- **FR-026:** Preserve FG03 diagnostic playback restrictions; lesson replay cannot override approved stricter policy; undefined diagnostic policy requires FG03 agreement before acceptance.
- **FR-027:** Support question/group navigation, answered/unanswered indicators, relevant resources and retained confirmed selections; distinguish pending/failed saves.
- **FR-028:** Preserve document layout/order/numbering/blank/insertion markers/resource links; keep all needed graphics/passages accessible without protected annotations.
- **FR-029:** Enforce disclosure in server-provided data/resource access, nested groups, caches, metadata and alternative descriptions; UI hiding alone is insufficient.
- **FR-030:** Retain original group/question/option identities/order, instructions, passages/markers, media versions, keys, explanations and evidence for existing attempts; never silently substitute current content.
- **FR-031:** Accuracy = correct x 100 / total, displayed to at most two decimals; use exact counts for grading/placement. Additionally support the versioned, test-form-specific lookup method below for an explicitly labelled estimated TOEIC practice score; never present it as an official score or assign a fixed TOEIC scaled-point value to an individual question.
- **FR-032:** Display mutually exclusive correct/incorrect answered/unanswered counts summing to total; unanswered earns zero without increasing incorrect answered.
- **FR-033:** Apply those counts/accuracy per skill/Part; categories absent from membership are not assessed with no numeric accuracy, not 0% proficiency.
- **FR-034:** Release owner-only post-submit selections/correctness/explanations/transcripts/available Reading evidence in original order; preserve complete feedback on later reads.
- **FR-035:** Preserve complete standard groups in assembly; instructional subsets require explicit distinction, stable membership/version and every needed resource.
- **FR-036:** Require representative original/licensed test content for all formats and positive/negative structural/disclosure/persistence/grading cases; distinguish fixture plans from execution evidence.

### FR-031 — Estimated TOEIC Practice Score Method

Use **raw-score lookup by test form and skill**, separate from authoritative per-question correctness and FG03 placement:

1. Each correct question contributes one raw point to its Listening or Reading section; incorrect/unanswered questions contribute zero. A single question has a correctness outcome, not an independently predictable TOEIC scaled score.
2. For an approved practice assessment containing the full 100-question section, use `raw100 = correctCount`. For a shorter lesson, extrapolation is permitted only when a recorded estimation policy explicitly approves that assessment's Part coverage, Question Level distribution and minimum sample size: `raw100 = floor(100 * correctCount / totalCount + 0.5)`. Include unanswered questions in `totalCount`. An ordinary single-question exercise or an unapproved short/subset lesson returns `not_available`, not a proficiency prediction.
3. Resolve `estimatedSectionScore = conversionTable[testFormId][skill][raw100]`. Require a reviewed, lawfully usable table associated with that practice form, with 101 entries for raw counts 0–100, nondecreasing values from 5–495 in increments of five. No table is supplied or approved by this specification. Do not invent a universal conversion, silently borrow another form's table or substitute `accuracy * 495`. If the required table/policy is unavailable, keep normal feedback and return estimation status `not_available` with a reason.
4. Produce `estimatedTotalScore = estimatedListeningScore + estimatedReadingScore` (10–990) only when both skill estimates are available for the same approved assessment/form. Otherwise show only the available skill estimate and omit the total; absent skills are not zero. Do not combine unrelated attempts or replace FG03's placement rules with this estimate.
5. Calculate only after submission on the server. Store available estimates together with `methodVersion`, `testFormId`, `conversionTableVersion`, `policyVersion`, per-skill sample/correct counts, extrapolation flags and availability reasons in the immutable result snapshot. Reads/replayed submissions return the original estimate/status even if tables or policies change. Missing estimation configuration must not block ordinary grading/submission. Final field names and serialization belong to contract review before implementation.
6. Display “Estimated TOEIC practice score — reference only”; disclose when a short sample was extrapolated. Example of lookup mechanics only: a full section with 70 correct answers reads entry `[70]` in that form's Listening table; its numeric scaled score depends on that table. Do not claim a validated prediction error or a fixed scaled-point contribution per question.

Official context: Listening and Reading each report 5–495, with a combined 10–990; raw correct counts are converted to scaled scores, and equating accounts for differences between forms. This supports the lookup approach, not a claim that any local table or short-sample extrapolation is ETS-validated. Sources checked 2026-11-16: [IIBC test results](https://www.iibc-global.org/english/toeic/test/lr/guide05.html), [IIBC scoring FAQ](https://www.iibc-global.org/english/toeic/test/lr/faq.html). The sample-eligibility policy and practice conversion tables remain local proposals requiring review.

## TOEIC Question Format and Resource Matrix

This is a domain contract, not a database schema. A graphic is required when referenced by a question. Instructional subsets must be explicitly distinguished from standard groups.

| Format / Part | Required resources | Options | Group convention | Before submission | After submission |
| --- | --- | --- | --- | --- | --- |
| PHOTO_DESCRIPTION / 1 | One photo; four-description audio | 4 | Standalone | Photo/audio, A-D labels, no description text | Transcript/correct description/explanation |
| QUESTION_RESPONSE / 2 | Spoken question/statement and three responses | 3 | Standalone | Audio, A-C labels, no spoken prompt/option text | Transcript/correct response/explanation |
| CONVERSATION / 3 | Two/three-speaker audio; textual questions; referenced graphics | 4 each | Standard: 3 shared-audio questions | Prompts/options/audio/graphics, no transcript | Transcript and item explanations/evidence |
| SHORT_TALK / 4 | Talk audio; textual questions; referenced graphics | 4 each | Standard: 3 shared-audio questions | Prompts/options/audio/graphics, no transcript | Transcript and item explanations/evidence |
| SENTENCE_COMPLETION / 5 | Sentence with identified blank | 4 | Standalone | Sentence and word/phrase choices | Correct completion/language explanation |
| TEXT_COMPLETION / 6 | Laid-out passage with mapped blanks | 4 each | Standard: 4 blanks/questions | Passage/markers and word/phrase/sentence choices | Choices/explanations/evidence |
| SINGLE_PASSAGE / 7 | One document; insertion markers if needed | 4 each | Ordered questions share document | Passage/prompts/options/markers | Choices and available evidence |
| DOUBLE_PASSAGE / 7 | Two ordered documents and resource links | 4 each | Ordered questions share documents | Both documents/prompts/options | Choices and cross-passage evidence |
| TRIPLE_PASSAGE / 7 | Three ordered documents and resource links | 4 each | Ordered questions share documents | All documents/prompts/options | Choices and cross-passage evidence |

## Logical Question Content Contract

Required information is available to its authorized consumer, not automatically public. Protected spoken options exist for validation/review even when learners see labels only.

| Information | Obligation | Constraint |
| --- | --- | --- |
| Question identity/version | Required | Immutable published reference |
| Skill, Part, format, answer type | Required | Matrix-compatible; SINGLE_CHOICE |
| Question Level, topic, skill tags | Required | Integer Lv1-Lv10 using the canonical taxonomy above; nonempty topic; at least one competency tag |
| Group/version and display order | Required | Unique ordered membership and unambiguous attempt order |
| Instructions | Conditional | Directions needed to interpret content, without protected answers |
| Prompt | Conditional | Textual question in Parts 3-7; Parts 1/2 use neutral directions with spoken text protected |
| Ordered option identities/labels/content | Required | Exact Part count; spoken text protected in Parts 1/2, written choices in Parts 3-7 |
| Correct option and explanation | Required, protected | One same-question/version option and nonempty educational rationale |
| Resource identities/versions/roles | Conditional | Every required audio/photo/graphic/passage dependency; shared by reference |
| Transcript | Required for Listening, protected | Matches spoken content, including descriptions/responses |
| Blank reference | Required for Parts 5/6 | Identified blank bound to question; standard Part 6 has four distinct question/blank pairs |
| Insertion positions | Required for insertion | Four distinct valid passage positions, one per choice |
| Answer evidence | Conditional, protected | Required where correctness depends on a passage/audio/graphic location; language-rule rationale otherwise |
| Document type/order/structure | Required for Parts 6/7 | Paragraphs/tables/messages, numbering and relationships |
| Speaker count | Required for Part 3 | Two or three; labels optional unless needed to interpret content |
| Group convention / subset provenance | Required; provenance conditional | Standard or instructional subset; subset identifies source group/version and members |
| Source and usage rights | Required, curator-controlled | Author/source, permission/license basis and restrictions, including media |
| Publication status and review reference | Required, FG02-owned | Lifecycle and recorded human educational review, not FG04 approval |
| Accessible resource description | Conditional | Non-answer-revealing navigation/visual description where needed; no transcript surrogate |
| Editorial notes | Optional, private | Not learner-facing by default |

## Content Integrity and Visibility Rules

### Structural Validation and Human Review

Machine checks cover classifications/counts, nonempty distinct labels/options, one same-version key, required resolvable resources/versions, unique ordered membership, skill/Part compatibility, standard-group completeness or labeled resource-complete subset, valid blank/insertion mappings and required transcript/explanation/rights/review records. Compare option content after trimming outer whitespace and case normalization; Parts 1/2 use protected spoken text. Supplied resource-readiness checks do not guarantee later network availability.

Human educational review belongs to FG02: exactly one defensible best answer, plausible distractors without equally valid alternatives, audio/transcript equivalence, accurate explanation/evidence, sensible Question Level/tags, clear resources and lawful usage. Record presence is machine-checkable; educational/legal validity is not. FG04 rejects invalid descriptors without silently repairing keys or granting publication/rights approval.

### Content Disclosure Matrix

| Content | Active attempt / published preview | Submitted owner | Unauthorized user |
| --- | --- | --- | --- |
| Permitted instructions and Part 3-7 prompts/options | Allowed | Original version | No private attempt material |
| Part 1 photo; referenced Part 3/4 graphic | Allowed, non-revealing descriptions | Original version | No private attempt material |
| Exercise audio | Allowed under mode policy | Original version | No private attempt resource access |
| Part 1 spoken description text | Not provided; labels only | Transcript/correct answer | Denied |
| Part 2 spoken question/response text | Not provided; labels only | Transcript/correct answer | Denied |
| Reading passages/blanks/insertion markers | Allowed without annotations | Original plus available evidence | No private attempt material |
| Saved selections | Owner only | Frozen owner selections | Denied |
| Keys/correctness/explanations/answer evidence | Not provided, including nested metadata | Owner only | Denied |
| Listening transcript | Not provided, including media metadata | Owner only | Denied |
| Private review/provenance notes | Not learner-facing | Only approved attribution | Denied |

Public lesson delivery always applies active restrictions, even if a caller submitted another attempt. Authorized results must not contaminate active-attempt caches. Guessing private attempt/resource IDs grants no access. Filenames, metadata, alt text and caches must not carry protected annotations. Hearing permitted audio is not textual transcript disclosure. Published public exercise resources can remain available under their learner access policy; private review access remains owner-scoped.

## Key Entities and Conceptual Relationships

- Lesson: FG02-published versioned collection of ordered groups, discoverable by Part.
- Question Group: Identity/version, Part/format, standard/subset convention, instructions, ordered questions and shared resources; standalone items also have a one-question group.
- Question: Versioned classifications, Question Level/topic/tags, order, choices and resource/marker links.
- Option / Answer Key: Ordered choice and single correct reference; protected spoken content is separate from visible labels.
- Resource: Versioned audio/photo/graphic/passage/structured document, visibility and rights; multiple questions share references.
- Blank / Insertion Position: Stable marker in a passage version; blank binds a question, insertion choice binds a position.
- Attempt: Owner/target/lifecycle and immutable original group/question/option/resource memberships and protected review content.
- Saved Answer: One confirmed selection per active attempt question; no selection means unanswered.
- Result / Item Feedback: Immutable overall/skill/Part counts and one outcome/review entry per question; diagnostic placement remains FG03-owned.
- Content Review / Provenance: FG02 review and original/licensed usage evidence for consumed versions.

A lesson/diagnostic selects groups; a group orders questions/shares resources; questions have ordered options and one key. Attempts retain these relationships/versions; results aggregate questions, not groups. No table, endpoint, framework or storage technology is mandated here.

## Non-Functional Requirements and Constraints

- NFR-001 - Access/privacy: Verify identity/ownership for every attempt/protected resource action. Test guests, nonlearner roles, two learners, direct/nested requests and cache separation; zero unauthorized disclosures/changes.
- NFR-002 - Reliability: Confirm accepted saves only; retain retryable failures; reject corrupt authority without invented grades. Demonstrate atomicity/idempotency under concurrency/failure and restart durability; memory tests do not prove persistence.
- NFR-003 - Accessibility: Keyboard-reachable choices/navigation/playback, visible focus, non-colour-only state, question/answer text at least 24 px and contrast at least 4.5:1. Alternative descriptions respect disclosure; accommodations conflicting with transcript restrictions require review.
- NFR-004 - Compatibility: Latest two desktop Chrome/Edge/Firefox/Safari versions where available; 1280 x 800 design frame, usability down to 1024 px without horizontal scrolling; preserved document reading order. Record untested platforms.
- NFR-005 - Performance: Constitution audio-start <2s, page-change <1s and API <500ms targets remain proposed budgets. Agree workload/percentile/device/network/data before acceptance; record actual latency/errors separately.
- NFR-006 - Evidence: Every business-logic module must have accompanying executable unit tests; critical APIs/data flows require integration tests. Apply the Testing Requirements and Verification section below, including browser/manual cases, human educational review, independent contribution review and local/CI execution evidence. Documented cases, generated test files and checked task boxes alone are not passing evidence.

## Testing Requirements and Verification

**Source and adaptation:** [Luồng code — testing through the Spec Kit workflow](https://shelterin.notion.site/code-sq?pvs=143), read on 2026-11-16, together with the Constitution's Testing and Validation section. The source's example feature numbering and Vue/Node/Jest stack are illustrative; FG04 retains this project's TOEIC domain and repository technology baseline. This section specifies required behavior and evidence, not installed tooling or executed tests. Its detailed FG04 cases are derived from the requirements above.

### Testing Throughout the Feature Workflow

Testing is part of feature delivery. Retain the existing AC/EC identifiers as the basis for executable tests; each business rule needs defined inputs, expected outputs, constraints and negative/boundary cases. Planning must select the actual test tools, tasks must include test implementation, and implementation must produce and run those tests. Cross-artifact analysis must identify missing test work; convergence must verify that the promised tests exist and exercise the required behavior. Neither review step substitutes for execution. Do not require a separate hand-written `test-plan.md`; keep requirements here, technical choices in `plan.md`, executable work in `tasks.md`, and commands/results in `quickstart.md` and the Constitution-required `docs/test/` evidence.

### Required Test Levels and Coverage

| Level | FG04 scope and required observable assertions | Requirement links |
| --- | --- | --- |
| Unit: content rules | All nine formats, exact option counts, one valid key, complete standard groups or declared resource-complete subsets, valid resource/version/blank/insertion links; invalid descriptors are refused. | FR-011-FR-024, FR-028, FR-035-FR-036; EC-01-EC-03, EC-08 |
| Unit: business services | Published-only discovery; owner/state/item/option checks for start/save/read; original memberships/versions retained; no partial state after injected failures. Use deterministic fixtures and controlled identity/clock/IDs. | FR-001, FR-003-FR-004, FR-006, FR-009, FR-030 |
| Unit: grading and estimates | Correct/incorrect/unanswered outcomes, overall/skill/Part arithmetic, absent categories, rounding, identical lesson/diagnostic grading and all FR-031 availability/table/policy rules. Expected results are independently specified, not calculated by calling the function under test. | FR-005, FR-007-FR-008, FR-031-FR-034; AC3-01-AC3-09 |
| API/contract integration | Actual request decoding and response/resource serialization; documented status codes; unknown/protected input rejection; owner/role checks; no protected fields in active/nested/media/cache responses; stable full result on replay. | FR-002-FR-004, FR-006-FR-008, FR-026, FR-029, FR-034; EC-04 |
| PostgreSQL/cross-feature integration | Real membership/option/uniqueness constraints, transactional start/archive and save/submit ordering, rollback including FG03 placement, immutable history, restart recovery and FG01 session/CSRF enforcement. Use isolated disposable databases and deterministic concurrency barriers. | FR-003-FR-004, FR-006, FR-008-FR-009, FR-030; EC-05, EC-07 |
| Browser/E2E and manual | Discover -> start -> select -> confirm save -> reload -> submit -> review for every format; shared audio/graphics/passages, keyboard/focus, loading/retry/denied states, pending saves, original feedback and estimated-score labels. Verify scoped disclosure beyond visible UI. | FR-010, FR-014-FR-020, FR-025-FR-029, FR-031-FR-034; NFR-001-NFR-004 |
| Performance and human review | Measure agreed workload/environment against NFR-005 budgets; separately review answer defensibility, distractors, transcript equivalence, explanations/evidence and media rights. Automated tests cannot certify educational or legal validity. | FR-023, FR-036; NFR-005-NFR-006; SC-009 |

### Minimum Concrete Regression Cases

These are planned test oracles, not execution results. Expand parameterized format and invalid-input variants from the acceptance cases; the table is not an exhaustive test count.

| ID | Input / action | Expected outcome | Traceability |
| --- | --- | --- | --- |
| VT-01 | A Part 2 question descriptor has four choices, or a Part 5 question has three choices. | Both descriptors are rejected; no attempt membership is created. | FR-013, FR-024; EC-01 |
| VT-02 | Three included items: one correct Listening, one incorrect Listening, one unanswered Reading. | Overall counts: total=3, correct=1, incorrect answered=1, unanswered=1, accuracy=33.33%; Listening=50%, Reading=0%. Each item has exactly one outcome. | FR-005, FR-031-FR-033; AC3-01, AC3-03 |
| VT-03 | A Reading-only attempt is submitted with every item unanswered. | Correct=0, incorrect answered=0, unanswered=total, Reading accuracy=0%; Listening and absent Parts are not assessed with accuracy=null. | FR-032-FR-033; AC3-04, EC-06 |
| VT-04 | Save one Part 6 blank, navigate away and reload; change a different blank. | Each confirmed selection returns for its original question; the other blank selections and markers are unchanged. | FR-003-FR-004, FR-019, FR-027; AC2-01-AC2-02 |
| VT-05 | Read active Part 1/2, their nested resources and review references before submission, then review as the owner after submission. | Active payloads omit protected spoken text/keys/transcripts/evidence; submitted review releases only the authorized original resources. | FR-002, FR-014-FR-015, FR-029, FR-034; AC1-02-AC1-03, AC3-02 |
| VT-06 | No principal; admin on a learner-only route; learnerB reads/saves learnerA's private attempt. | Respectively 401, 403 and 404, with no private disclosure or state change. Two concurrent fixture personas remain isolated. | FR-004, FR-029; NFR-001; AC2-03 |
| VT-07 | Save races submit; two submissions run concurrently; save is retried after submission. | One complete result; save is included before finalization or rejected afterward. Repeated submit returns that result; post-submit mutation is rejected. | FR-006; AC3-05, EC-05 |
| VT-08 | Inject a result/required diagnostic-placement write failure, then retry submission. | No partial final result or submitted state survives the failure; retry finalizes base grade and placement together once. | FR-006, FR-008; AC3-08, EC-07 |
| VT-09 | Confirm an answer, replace/archive its source, restart the SQL-backed service and resume/review. | Original versions and confirmed selections/results survive; the archived source rejects a new start. Memory-only execution cannot pass the restart assertion. | FR-003, FR-009, FR-030; AC2-05, AC3-06 |
| VT-10 | Synthetic approved full-section table has entry `[70]=350`; submit 70 correct of 100. Approved short-sample policy separately allows 8 correct of 20 and table entry `[40]=200`. | Estimates are 350 and 200 respectively; the second is disclosed as extrapolated. Persist source counts and method/form/table/policy versions. These numbers are synthetic test oracles, not a real TOEIC conversion table. | FR-031; AC3-09 |
| VT-11 | One-question lesson, unapproved subset, missing/wrong-form/malformed conversion table or absent skill; later change the policy/table and replay. | Normal grading succeeds; ineligible estimates carry an unavailable reason. An absent skill prevents a combined total. Existing results/status/versions remain unchanged on replay. | FR-031, FR-033; AC3-06, AC3-09 |
| VT-12 | Interrupt save/media loading; retry and reload; navigate and answer by keyboard, then submit after pending saves settle. | No false saved/loaded confirmation, no loss of confirmed selections, visible focus and usable retry; submission feedback matches the server's finalized selections. | FR-010, FR-025, FR-027; AC1-10, AC1-12, AC2-04 |

### Staged Execution Before and After FG01

1. **No FG01/database:** Use `switchTestIdentity(persona)` for fixed `learnerA`, `learnerB` and `admin` fixtures in isolated local/test wiring. Keep real server-side role/ownership decisions, including admin denial on learner-only routes. Exercise business logic, HTTP serializers and the memory-backed journey without waiting for login. Test unknown personas, no identity and request isolation. A development selector must not establish identities in deployed startup.
2. **Database and upstream integration:** Repeat relevant scenarios with PostgreSQL and approved FG02/FG03 adapters; demonstrate constraints, failure rollback, races and restart recovery. After FG01 is available, replace fixture middleware with real sessions and verify login identity, expiry/revocation, disabled accounts, role/ownership denial and CSRF. Missing upstreams are recorded as blocked; fixture success cannot satisfy these checks.
3. **Learner UI and complete journey:** Run browser/E2E/manual scenarios over the integrated application, including the reviewed diagnostic playback policy. Record each unavailable dependency or untested browser explicitly. Complete the applicable local and CI checks before claiming the feature is ready for acceptance.

### Execution Evidence and Completion Gate

Each executed case or parameterized case group records its VT/AC/EC and FR/NFR references, implementation/task link, fixture versions, environment and commit, command or manual steps, expected/actual result, pass/fail/blocked/not-run status, and log/report reference. Record defects in Jira and link the fix plus rerun evidence. Keep logs free of credentials and personal data. Coverage reports, where available, support review; this spec sets no arbitrary percentage threshold.

Every changed business rule must have an executable accompanying unit test file; critical flow tests and required manual cases must also exist and run. Test files belong with the implementation according to the reviewed plan. Frameworks and commands follow `plan.md` and the repository baseline; the Notion's illustrative `npm test` is not a substitute for Go backend tests. Run relevant tests/build and configured format/lint/type checks locally, then have the shared application-test CI workflow (the source suggests `.github/workflows/test.yml`, or an agreed equivalent) run the relevant checks on the same commit. Workflow provisioning belongs to the shared DevOps/QA work; this spec does not claim that an application-test workflow already exists.

Acceptance requires passing evidence for the applicable scenarios, resolution of blocking failures and independent reviewer confirmation. A test command that discovers no required tests, a skipped/blocked critical suite, or a successful deployment alone cannot meet this gate. CI cannot replace manual accessibility, educational review or human acceptance. Generated test code must be reviewed and executed; Spec Kit commands do not guarantee its completeness or correctness.

## Success Criteria

### Measurable Outcomes

- **SC-001:** Representative journeys for every format complete resource access, save, navigation/reload, submit and review.
- **SC-002:** All-correct/all-incorrect/mixed/unanswered fixtures yield exact outcomes/counts; identical lesson/diagnostic versions/selections agree.
- **SC-003:** Every repeated/concurrent-submit, save/submit and failed-finalization case yields one complete result or wholly retryable active attempt; post-submit writes fail.
- **SC-004:** Zero early key/explanation/evidence/transcript and cross-owner disclosures/changes across the matrix, including nested resources/caches/media metadata.
- **SC-005:** Positive fixtures cover every Part/format, all ten valid Question Levels, valid option counts, shared resources, Part 6 mappings and Part 7 insertion/cross-passage links; invalid levels and all other invalid structural fixtures fail without partial starts.
- **SC-006:** Every replacement/archive/restart case retains original membership/order/options/resources/results; start/archive races never leave partial attempts.
- **SC-007:** All overall/skill/Part counts reconcile; accuracy uses exact denominators before rounding and absent categories are not assessed. FR-031 estimates use only approved form-specific tables/policies, preserve their original versions on replay, omit unavailable totals and carry no official-score claim.
- **SC-008:** Defined keyboard/navigation/playback/resource-retry checks meet recorded accessibility/layout conditions; outages neither clear confirmed answers nor produce false success.
- **SC-009:** Every accepted fixture has reviewed rationale, matching Listening transcript and original/licensed rights evidence where applicable; missing records/structural errors fail the reviewed FG02 checks.

## Acceptance Traceability

Ranges below are inclusive.

| Requirement | Acceptance / edge cases | Success criteria |
| --- | --- | --- |
| FR-001 | AC1-01, AC1-04-AC1-08 | SC-001, SC-005 |
| FR-002 | AC1-02-AC1-05, AC3-02, EC-04 | SC-004 |
| FR-003 | AC2-01, AC2-05 | SC-001, SC-006 |
| FR-004 | AC2-02-AC2-04 | SC-004, SC-006 |
| FR-005 | AC3-01, EC-06 | SC-002, SC-007 |
| FR-006 | AC3-05-AC3-08, EC-05, EC-07 | SC-003 |
| FR-007 | AC3-02-AC3-04 | SC-001, SC-007 |
| FR-008 | AC3-07-AC3-08 | SC-002, SC-003 |
| FR-009 | AC2-05, EC-05 | SC-006 |
| FR-010 | AC1-10-AC1-12, AC2-04 | SC-008 |
| FR-011 | AC1-02-AC1-09, EC-01 | SC-005 |
| FR-012 | AC1-06-AC1-09, EC-01 | SC-002, SC-005 |
| FR-013 | AC1-02-AC1-09, EC-01, EC-08 | SC-005 |
| FR-014 | AC1-02, AC3-02 | SC-001, SC-004, SC-005 |
| FR-015 | AC1-03, AC3-02 | SC-001, SC-004, SC-005 |
| FR-016 | AC1-04, AC3-02 | SC-001, SC-004, SC-005 |
| FR-017 | AC1-05, AC3-02 | SC-001, SC-004, SC-005 |
| FR-018 | AC1-06 | SC-001, SC-005 |
| FR-019 | AC1-07, AC2-02, EC-03 | SC-001, SC-005 |
| FR-020 | AC1-08-AC1-09, EC-03 | SC-001, SC-005 |
| FR-021 | AC1-04-AC1-09, AC2-06, EC-02 | SC-005, SC-006 |
| FR-022 | AC1-11, EC-01-EC-03 | SC-005, SC-009 |
| FR-023 | AC1-11, EC-01 | SC-009 |
| FR-024 | AC1-10-AC1-11, EC-01-EC-03 | SC-005, SC-008 |
| FR-025 | AC1-10, AC1-12 | SC-001, SC-008 |
| FR-026 | AC1-13, AC3-07 | SC-002, SC-008 |
| FR-027 | AC1-12, AC2-01-AC2-04 | SC-001, SC-008 |
| FR-028 | AC1-07-AC1-10, EC-03-EC-04 | SC-005, SC-008 |
| FR-029 | AC3-02, EC-04 | SC-004 |
| FR-030 | AC2-05, AC3-06 | SC-006 |
| FR-031 | AC3-03-AC3-04, AC3-07, AC3-09 | SC-002, SC-007 |
| FR-032 | AC3-01, AC3-03, EC-06 | SC-002, SC-007 |
| FR-033 | AC3-03-AC3-04, EC-06 | SC-007 |
| FR-034 | AC3-02, AC3-06 | SC-001, SC-004, SC-006 |
| FR-035 | AC2-06, EC-02 | SC-005, SC-006 |
| FR-036 | All AC and EC cases | SC-001, SC-002, SC-003, SC-004, SC-005, SC-006, SC-007, SC-008, SC-009 |

NFR-005 needs an agreed performance protocol; diagnostic playback acceptance additionally requires the unresolved FG03 policy.

## Representative Content and Validation Plan

Keep FG03's two-lesson/six-question sample as a separate baseline, not all-format coverage. Proposed FG04 fixtures comprise at least nine groups/19 questions: Part 1 (1), Part 2 (1), Part 3 (3), Part 4 (3), Part 5 (1), Part 6 (4), and each Part 7 format (2 each). Double/triple two-question examples are explicitly instructional subsets, not claims about examination group size. Include insertion/cross-passage items, Part 6 word/phrase/full-sentence choices and graphics in both Parts 3/4. Add a second complete three-question Part 3 group to exercise the other speaker count: the full proposed speaker-count fixture set is ten groups/22 questions. Cover all named document types/competencies through additional variants. These are test-content quantities, not production-bank requirements.

Negative variants cover option counts/duplicates, keys, classifications, group/resource/blank/insertion references, missing/inaccessible media and missing review/rights records. Test all grading patterns, disclosure/ownership, save/submit/archive concurrency, actual persistence across restart, keyboard playback/navigation and audio/image/graphic retry. Separate expected outcomes, human educational review and actual commands/environment/results.

## Assumptions, Dependencies and Required Contract Changes

| Dependency | Current evidence/conflict | Required review; approval not implied |
| --- | --- | --- |
| FG01 | Identity/role/ownership/CSRF already defined | Apply unchanged to group/resource/review access; client input cannot establish identity |
| FG02 | FR-003 permits 3/4 options generally; flat QuestionWrite/public DTOs lack groups/protected spoken text | Review exact Part counts; format/answerType separation; groups/media versions; spoken text/transcripts; markers/evidence; Question Level/tags; rights/review records. Update FG02 separately |
| FG02 history | Published content immutable, replacement identities/versions | Extend retained history to groups/media/passages/options/protected review resources; agree readiness and consumer validation |
| FG03 grouping | Six-question diagnostic currently references individual questions | Review whole-group assembly/resource versions; no silent sample increase; subsets explicitly declared |
| FG03 playback | No replay/pause restriction found in current spec/contracts/research | Agree mode policy and retain any approved stricter restrictions; no claim of existing one-play enforcement |
| FG03 results | skillResults already belongs to diagnostic extension | Agree additive common count/breakdown naming, exact ratios and one finalized placement/result; no conflicting duplicate aggregates |
| Source rights | Vision mentions ETS extraction; public samples are copyrighted | Use original/licensed fixtures; public access is not reproduction permission; FG02 reviews rights |
| FG04 designs | Old flat model/DTOs and six-question sample insufficient | FG04 Markdown proposals synchronized by explicit user request; upstream contracts remain separate review items |
| Implementation order | No database currently available; backend-first requested | Storage-independent domain/services and memory-backed tests first, then database/migrations/seed, then UI; early memory checks do not establish durability |
| Delivery | Jira, approved dependencies/interfaces and independent review not evidenced | Record actual decisions/Figma/tests/AI/release evidence; documents do not grant clearance |

Canonical FG04 is TOEIC lessons, not older proposal world numbering. The user-approved ten-level taxonomy in this revision replaces the earlier EASY/MEDIUM/HARD editorial labels. Multiple lesson attempts remain permitted; replaying submit is not a new attempt. Diagnostic playback, EXP-award rules, final content quantities and performance conditions remain open review items.

## Out-of-Scope Items

Full 200-question mocks, examination timers/official simulation, large production banks, official score conversion, runtime AI question generation, automatic TTS, Speaking/Writing assessment, multiple-answer/free-text/dictation grading, AI tutoring/hints, EXP award/persistence rules, rewards, personalized recommendations, quests/world implementation and FG02 administrator interfaces. Valid manually authored or externally generated content must use the same reviewed consumer contract; runtime generation is not required. FG10 owns mocks and FG03 owns placement; other groups retain their progress/reward responsibilities. FG04 owns only the Question Level classification and canonical EXP thresholds described above.

## Consistency Check

All seven Parts map to nine formats, one SINGLE_CHOICE interaction and one per-question grader. Groups/resources define presentation; immutable references preserve original content/options; each saved answer identifies one original question option; finalized owner-only feedback releases protected content. The model can represent, present, answer, persist, grade and review every Part without free-text grading or a timed engine. This is a documentary conclusion; upstream agreement, educational review, implementation and runtime acceptance remain unverified.
