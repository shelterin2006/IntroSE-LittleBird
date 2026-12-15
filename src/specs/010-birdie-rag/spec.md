# Birdie with lesson sources

Owner Nguyễn Diệp Thân · Branch `feat/birdie-rag` · Target `staging` · [Jira TASK-92](https://nguyendiepthan.atlassian.net/browse/TASK-92)

## User scenarios and acceptance

### Ask from a lesson teaching screen

A learner studying a lesson can ask Birdie to explain a concept using material from that lesson. If the learner can open the published lesson and it shows teaching, **Ask with sources** uses the title, description and visible teaching of that version. The answer shows the titles of the passages cited.

**AC-01.** Given two lessons that cover the same term, asking from lesson A cites only material from lesson A. In a mixed lesson, the retrieved material omits answer keys, question explanations and teaching reserved for after submission.

### Ask from a submitted lesson review

A learner reviewing a submitted lesson can ask about the selected question. Birdie uses the question, passage and explanation belonging to that submitted version, supplemented by relevant teaching from the same lesson version when available.

**AC-02.** Given an attempt made before a lesson is republished, asking about question 5 grounds the response in the submitted version of question 5. Teaching from the newer edition and material from another question are excluded. If the matching teaching version is unavailable, Birdie can answer from relevant material in the submitted question alone.

### Access and failure cases

- **AC-03.** A draft or locked lesson, another learner's attempt, a question outside the attempt, an in-progress attempt, and a Placement review cannot be used as grounding contexts. A direct API request must enforce the same rules as the UI, with zero provider calls on rejection.
- **AC-04.** An authorized question with no relevant, approved passage returns `INSUFFICIENT_CONTEXT`, with zero provider calls and zero token reservations. Opening the widget alone performs zero retrievals and zero provider calls.
- **AC-05.** A model response with missing, duplicated or out-of-scope citations is rejected. If access or approval is withdrawn before the answer is returned, Birdie withholds the answer.

## Functional requirements

| ID | Requirement |
| --- | --- |
| RAG-FR-01 | **Ask with sources** is enabled by a deployment flag that defaults to off. Its only entry points are a learner's authorized lesson with visible teaching and review of a selected question in their own submitted lesson. |
| RAG-FR-02 | The source corpus consists of lesson metadata, question text and teaching text belonging to the lesson in context. Teaching requests use the published learner-visible edition. Review requests use the pinned question edition and may use authorized, visible teaching from the matching lesson edition. |
| RAG-FR-03 | Retrieve at most two relevant excerpts for the current question. Each excerpt has a source identity and title that the server can verify against the retrieved content. If retrieval finds no eligible excerpt, apply AC-04. |
| RAG-FR-04 | Send only the approved excerpts needed to ground the answer, along with the permitted text of the conversation. Treat all excerpts and learner input as untrusted data. Keep learner identities, submitted answers, credentials and content from other lessons out of the grounding payload. |
| RAG-FR-05 | A grounded answer cites at least one distinct retrieved source. The server verifies the response and returns the titles from the source records. Provider usage is charged to Birdie's existing per-learner token budget and shared limits. |
| RAG-FR-06 | Free chat and ordinary answer explanations use their FG08 actions. The retired `SUGGEST_PRACTICE` action returns `400 INVALID_CONTEXT` before a provider call or quota reservation. |

## Data and trust boundaries

- **Lesson and teaching** identify the content the learner can see. Publication, display phase and lesson access determine visibility. Permission for external model processing is checked separately.
- **Question** identifies the selected item and its version in a submitted lesson. Attempt records establish ownership, submission and version. They supply no personal answers to the RAG corpus.
- **Source excerpt** is a small portion of authorized lesson, teaching or question content used for one request. The application persists usage counters and keeps conversation text and source excerpts out of logs and new storage.

## Success criteria

- Authorized teaching and review fixtures return an answer with at least one verifiable source from the intended lesson. A review fixture still uses the original question after the lesson is republished.
- Every access-denial and no-match fixture produces zero outbound model calls. A valid grounded response reduces the learner's remaining output-token budget based on provider usage.
- A reviewer can exercise both entry points against PostgreSQL fixtures with a mock provider, verify which excerpts were selected, and confirm that a citation to an unrelated source is rejected.
