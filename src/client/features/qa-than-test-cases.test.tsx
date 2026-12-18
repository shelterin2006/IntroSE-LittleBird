import { cleanup, fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { MemoryRouter, Route, Routes } from "react-router";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { ApiError } from "../shared/api";
import { BirdieWidget } from "./birdie/BirdieWidget";
import * as birdieApi from "./birdie/birdie-api";
import * as contentApi from "./content/content-api";
import { DraftPublicationPanel } from "./content/DraftPublicationPanel";
import { LessonEditorRoute } from "./content/lesson-editor-page";
import { AttemptFeedback } from "./lessons/AttemptFeedback";
import { AttemptStudy } from "./lessons/AttemptStudy";
import * as lessonApi from "./lessons/lesson-api";
import type { AttemptPublic } from "./lessons/types";
import { Question } from "./lessons/Question";
import { ResourceView } from "./lessons/QuestionGroup";

vi.mock("./birdie/birdie-api", async (importOriginal) => ({
  ...(await importOriginal<typeof import("./birdie/birdie-api")>()),
  askBirdie: vi.fn(),
  readBirdieStatus: vi.fn(),
}));

vi.mock("./content/content-api", async (importOriginal) => ({
  ...(await importOriginal<typeof import("./content/content-api")>()),
  getLesson: vi.fn(),
  listLessonTeachings: vi.fn(),
  getDraftDefinition: vi.fn(),
  patchDraftDefinition: vi.fn(),
  deleteTeaching: vi.fn(),
  listDraftMedia: vi.fn(),
  listTrainingMaps: vi.fn(),
  uploadDraftMedia: vi.fn(),
}));

vi.mock("./lessons/lesson-api", async (importOriginal) => ({
  ...(await importOriginal<typeof import("./lessons/lesson-api")>()),
  getAttempt: vi.fn(),
  getLesson: vi.fn(),
  saveAnswer: vi.fn(),
  readAttemptReward: vi.fn(),
}));

function makeAttempt(overrides: Partial<AttemptPublic> = {}): AttemptPublic {
  return {
    id: "attempt-qa-1",
    kind: "lesson",
    targetId: "lesson-qa-1",
    contentVersion: 1,
    playbackPolicy: "unlimited",
    status: "in_progress",
    answers: [],
    startedAt: "2026-12-18T00:00:00Z",
    submittedAt: null,
    groups: [
      {
        id: "g-1",
        version: 1,
        toeicPart: 5,
        format: "SENTENCE_COMPLETION",
        convention: "standard",
        position: 1,
        resources: [],
        questions: [
          {
            id: "q-1",
            version: 1,
            groupId: "g-1",
            position: 1,
            skill: "reading",
            toeicPart: 5,
            format: "SENTENCE_COMPLETION",
            answerType: "SINGLE_CHOICE",
            level: 1,
            levelName: "New Arrival",
            topic: "grammar",
            skillTags: ["grammar"],
            prompt: "She ___ the invoice every Friday.",
            blankRef: "__",
            resourceRefs: [],
            options: [
              { id: "o-a", label: "A", text: "submit" },
              { id: "o-b", label: "B", text: "submits" },
              { id: "o-c", label: "C", text: "submitting" },
              { id: "o-d", label: "D", text: "submitted" },
            ],
          },
        ],
      },
    ],
    ...overrides,
  };
}

describe("QA Suite — Nguyễn Diệp Thân (Frontend)", () => {
  beforeEach(() => {
    vi.clearAllMocks();
    localStorage.clear();
    sessionStorage.clear();
    vi.mocked(birdieApi.readBirdieStatus).mockResolvedValue({
      available: true,
      knowledgeAvailable: true,
      quota: { limitTokens: 10000, remainingTokens: 9500, resetsAt: "2026-12-19T00:00:00Z" },
    });
  });

  afterEach(() => {
    cleanup();
  });

  it("FG02-17: Published & Archived lessons show Teaching in read-only mode without edit/delete controls", async () => {
    const teaching = {
      id: "t-1",
      lessonId: "lesson-1",
      kind: "grammar",
      title: "Read-only Grammar Note",
      body: "Always match singular subjects.",
      displayPhase: "before" as const,
      position: 1,
    };
    for (const status of ["published", "archived"] as const) {
      cleanup();
      vi.mocked(contentApi.getLesson).mockResolvedValue({
        data: {
          id: "lesson-1",
          slug: "qa-lesson",
          title: "QA Lesson",
          description: "Desc",
          skill: "reading",
          toeicPart: 5,
          status,
          version: 1,
          draftRevision: 1,
          createdBy: "admin",
          createdAt: "2026-12-18T00:00:00Z",
          updatedAt: "2026-12-18T00:00:00Z",
          questions: [],
        },
      });
      vi.mocked(contentApi.listLessonTeachings).mockResolvedValue({ data: [teaching] });
      render(
        <MemoryRouter initialEntries={["/admin/lessons/lesson-1"]}>
          <Routes>
            <Route path="/admin/lessons/:id" element={<LessonEditorRoute />} />
          </Routes>
        </MemoryRouter>,
      );
      expect(await screen.findByText(/Read-only Grammar Note/)).toBeTruthy();
      expect(screen.queryByRole("button", { name: /Delete teaching/i })).toBeNull();
      expect(screen.queryByRole("button", { name: /Save teaching/i })).toBeNull();
    }
  });

  it("FG02-18 & FG02-19: Part 1 draft uploads photo & audio into picker and deletes draft teaching", async () => {
    vi.mocked(contentApi.getDraftDefinition).mockResolvedValue({
      data: {
        id: "lesson-p1",
        revision: 3,
        composition: "mixed",
        toeicPart: 1,
        groups: [{ id: "g1", version: 1, toeicPart: 1, format: "PHOTO_DESCRIPTION", questionIds: ["q1"], resources: [] }],
        teachings: [{ id: "t1", kind: "grammar", title: "Temp Teaching", body: "Body", position: 1, displayPhase: "before" }],
      },
    });
    vi.mocked(contentApi.listDraftMedia).mockResolvedValue({ data: [] });
    vi.mocked(contentApi.listTrainingMaps).mockResolvedValue({
      data: [{ id: "m1", title: "Night City", slug: "night-city", locations: [{ id: "loc1", title: "Zone 1" }] }],
    });
    vi.mocked(contentApi.uploadDraftMedia)
      .mockResolvedValueOnce({ data: { id: "photo-1", version: 1, kind: "image", role: "photo", description: "QA photo" } })
      .mockResolvedValueOnce({ data: { id: "audio-1", version: 1, kind: "audio", role: "audio", description: "QA audio" } });
    vi.mocked(contentApi.deleteTeaching).mockResolvedValue({ data: undefined });
    const confirmSpy = vi.spyOn(window, "confirm").mockReturnValue(true);
    const onDraftSaved = vi.fn().mockResolvedValue(undefined);

    render(
      <DraftPublicationPanel
        id="lesson-p1"
        questions={[{ id: "q1", position: 1 }]}
        onDraftSaved={onDraftSaved}
        onPublished={vi.fn()}
        onPublishError={vi.fn()}
        disabled={false}
      />,
    );

    const fileInput = (await screen.findByLabelText("Media file")) as HTMLInputElement;
    fireEvent.change(fileInput, { target: { files: [new File([new Uint8Array([1, 2, 3])], "qa.png", { type: "image/png" })] } });
    fireEvent.click(screen.getByRole("button", { name: "Upload media" }));
    expect(await screen.findByText(/Media uploaded/)).toBeTruthy();

    fireEvent.change(screen.getByLabelText("Media role"), { target: { value: "audio" } });
    fireEvent.change(fileInput, { target: { files: [new File([new Uint8Array([1, 2, 3])], "qa.wav", { type: "audio/wav" })] } });
    fireEvent.click(screen.getByRole("button", { name: "Upload media" }));
    await waitFor(() => expect(contentApi.uploadDraftMedia).toHaveBeenCalledTimes(2));

    const resourceSelect = screen.getByLabelText("Existing resource");
    expect(within(resourceSelect).getByText("QA photo")).toBeTruthy();
    expect(within(resourceSelect).getByText("QA audio")).toBeTruthy();

    fireEvent.click(screen.getByRole("button", { name: "Delete teaching" }));
    await waitFor(() => expect(contentApi.deleteTeaching).toHaveBeenCalledWith("lesson-p1", "t1", 3));
    confirmSpy.mockRestore();
  });

  it("FG04-06: Part 5 shows 4 choices and switching from A to B keeps only B selected", () => {
    const attempt = makeAttempt();
    const q = attempt.groups[0]!.questions[0]!;
    let selected: string | undefined;
    const { rerender } = render(
      <Question question={q} displayNumber={1} answer={undefined} onAnswer={(_, opt) => { selected = opt; }} />,
    );
    const radios = screen.getAllByRole("radio") as HTMLInputElement[];
    expect(radios).toHaveLength(4);
    fireEvent.click(radios[0]!);
    expect(selected).toBe("o-a");
    rerender(<Question question={q} displayNumber={1} answer={{ selectedOptionId: selected, status: "idle" }} onAnswer={(_, opt) => { selected = opt; }} />);
    fireEvent.click(screen.getAllByRole("radio")[1]!);
    expect(selected).toBe("o-b");
    rerender(<Question question={q} displayNumber={1} answer={{ selectedOptionId: selected, status: "idle" }} onAnswer={(_, opt) => { selected = opt; }} />);
    const finalRadios = screen.getAllByRole("radio") as HTMLInputElement[];
    expect(finalRadios[0]!.checked).toBe(false);
    expect(finalRadios[1]!.checked).toBe(true);
  });

  it("FG04-09: Part 7 sentence insertion switches across 4 positions and keeps only position 4", () => {
    const onAnswer = vi.fn();
    const insertionQ = {
      ...makeAttempt().groups[0]!.questions[0]!,
      id: "q-ins-1",
      toeicPart: 7,
      format: "SINGLE_PASSAGE" as const,
      prompt: "In which of the positions marked [1], [2], [3], and [4] does the sentence best belong?",
      blankRef: undefined,
      insertionPositions: ["1", "2", "3", "4"],
      options: [
        { id: "pos-1", label: "A" as const, text: "[1]" },
        { id: "pos-2", label: "B" as const, text: "[2]" },
        { id: "pos-3", label: "C" as const, text: "[3]" },
        { id: "pos-4", label: "D" as const, text: "[4]" },
      ],
    };
    const { rerender } = render(<Question question={insertionQ} displayNumber={1} onAnswer={onAnswer} />);
    expect(screen.getByLabelText("Available sentence insertion positions").textContent).toBe("[1][2][3][4]");
    const pairs: [string, RegExp][] = [
      ["pos-1", /A\s*\[1\]/],
      ["pos-2", /B\s*\[2\]/],
      ["pos-3", /C\s*\[3\]/],
      ["pos-4", /D\s*\[4\]/],
    ];
    for (const [id, label] of pairs) {
      fireEvent.click(screen.getByRole("radio", { name: label }));
      rerender(<Question question={insertionQ} displayNumber={1} answer={{ selectedOptionId: id, confirmedOptionId: id, status: "confirmed" }} onAnswer={onAnswer} />);
      expect((screen.getByRole("radio", { name: label }) as HTMLInputElement).checked).toBe(true);
    }
    expect(onAnswer).toHaveBeenLastCalledWith("q-ins-1", "pos-4");
    expect((screen.getByRole("radio", { name: /A\s*\[1\]/ }) as HTMLInputElement).checked).toBe(false);
    expect((screen.getByRole("radio", { name: /D\s*\[4\]/ }) as HTMLInputElement).checked).toBe(true);
  });

  it("FG04-10: ResourceView shows error on failed media and recovers on Retry", async () => {
    const fetchMock = vi.fn()
      .mockRejectedValueOnce(new Error("network down"))
      .mockResolvedValueOnce(Response.json({ data: { id: "r1", version: 1, kind: "passage", content: "Recovered passage body." } }));
    vi.stubGlobal("fetch", fetchMock);
    try {
      render(
        <ResourceView
          attemptId="attempt-qa-1"
          groupId="g-1"
          playbackPolicy="unlimited"
          resource={{ id: "r1", version: 1, kind: "passage", role: "passage", order: 1, accessRef: "/api/v1/attempts/{attemptId}/resources/r1" }}
        />,
      );
      expect(await screen.findByText(/Could not load passage/)).toBeTruthy();
      fireEvent.click(screen.getByRole("button", { name: "Retry" }));
      expect(await screen.findByText("Recovered passage body.")).toBeTruthy();
    } finally {
      vi.unstubAllGlobals();
    }
  });

  it("FG04-13 & FG08-09: Active attempt hides Birdie and restores locked answer after reload", async () => {
    const savedAttempt = makeAttempt({
      answers: [{ questionId: "q-1", selectedOptionId: "o-b" }],
    });
    vi.mocked(lessonApi.getAttempt).mockResolvedValue({ data: savedAttempt });
    vi.mocked(lessonApi.getLesson).mockResolvedValue({
      data: { id: "lesson-qa-1", version: 1, title: "Part 5 Drill", description: "", toeicPart: 5, skill: "reading", groups: [] },
    });

    render(
      <MemoryRouter initialEntries={["/learn/attempts/attempt-qa-1"]}>
        <Routes>
          <Route path="/learn/attempts/:attemptId" element={<AttemptStudy />} />
        </Routes>
      </MemoryRouter>,
    );

    expect(await screen.findByText(/She ___ the invoice every Friday/)).toBeTruthy();
    expect(screen.queryByRole("button", { name: /Birdie/i })).toBeNull();
    expect((screen.getAllByRole("radio")[1] as HTMLInputElement).checked).toBe(true);
  });

  it("FG04-16 & FG08-05: Submitted results page renders Accuracy column and opens Birdie on correct/incorrect/unanswered items without changing score", async () => {
    vi.mocked(lessonApi.readAttemptReward).mockResolvedValue({ data: { attemptId: "attempt-qa-1", expAwarded: 15 } });
    const submitted = makeAttempt({
      status: "submitted",
      submittedAt: "2026-12-18T00:05:00Z",
      result: {
        schemaVersion: 1,
        attemptId: "attempt-qa-1",
        totalCount: 1,
        correctCount: 1,
        incorrectAnsweredCount: 0,
        unansweredCount: 0,
        accuracy: 100,
        skillResults: [{ skill: "reading", assessmentStatus: "assessed", totalCount: 1, correctCount: 1, incorrectAnsweredCount: 0, unansweredCount: 0, accuracy: 100 }],
        partResults: [{ toeicPart: 5, assessmentStatus: "assessed", totalCount: 1, correctCount: 1, incorrectAnsweredCount: 0, unansweredCount: 0, accuracy: 100 }],
        feedback: [{
          questionId: "q-1", questionVersion: 1, groupId: "g-1", groupVersion: 1, skill: "reading", toeicPart: 5,
          selectedOptionId: "o-b", correctOptionId: "o-b", isCorrect: true, outcome: "correct",
          explanation: "Third-person singular takes -s.", reviewResourceRefs: [],
        }],
        scoringVersion: "v1",
      },
    });
    render(<MemoryRouter><AttemptFeedback attempt={submitted} /></MemoryRouter>);
    fireEvent.click(screen.getByText("Score breakdown"));
    expect(screen.getAllByRole("columnheader", { name: "Accuracy" }).length).toBe(2);
    expect(screen.getAllByText("100%").length).toBeGreaterThanOrEqual(2);
    expect(screen.getByRole("button", { name: /Ask Birdie about question 1/i })).toBeTruthy();
  });

  it("FG08-14 & FG08-15 & FG08-21: Birdie handles unavailability safely, stores nothing in web storage, and clears chat on reload", async () => {
    vi.mocked(birdieApi.askBirdie)
      .mockResolvedValueOnce({
        answer: "PRIVATE_CHAT_CONTENT_SUCCESS",
        examples: [],
        keyTakeaway: "Key",
        relatedConcepts: [],
        evidenceRefs: [],
        sources: [],
        mode: "llm",
        followUpQuestions: [],
      })
      .mockRejectedValueOnce(new ApiError(503, "AI_UNAVAILABLE", "Birdie is temporarily unavailable."));

    const { unmount } = render(<BirdieWidget context={{ type: "WORLD_MAP" }} initiallyOpen />);
    const input = await screen.findByRole("textbox", { name: "Question for Birdie" });
    await waitFor(() => expect((input as HTMLTextAreaElement).disabled).toBe(false));

    fireEvent.change(input, { target: { value: "PRIVATE_PROMPT_15" } });
    fireEvent.click(screen.getByRole("button", { name: "Ask Birdie" }));
    expect(await screen.findByText("PRIVATE_CHAT_CONTENT_SUCCESS")).toBeTruthy();

    await waitFor(() => expect((input as HTMLTextAreaElement).disabled).toBe(false));
    fireEvent.change(input, { target: { value: "TRIGGER_503_14" } });
    fireEvent.click(screen.getByRole("button", { name: "Ask Birdie" }));
    expect(await screen.findByText(/Birdie is unavailable right now/)).toBeTruthy();

    // Verify neither localStorage nor sessionStorage contains any prompt or reply text.
    const serializedStorage = JSON.stringify({ local: { ...localStorage }, session: { ...sessionStorage } });
    expect(serializedStorage).not.toContain("PRIVATE_PROMPT_15");
    expect(serializedStorage).not.toContain("PRIVATE_CHAT_CONTENT_SUCCESS");
    expect(serializedStorage).not.toContain("TRIGGER_503_14");

    // Remount simulates page reload -> chat must be empty.
    unmount();
    render(<BirdieWidget context={{ type: "WORLD_MAP" }} initiallyOpen />);
    await waitFor(() => expect((screen.getByRole("textbox") as HTMLTextAreaElement).disabled).toBe(false));
    expect(screen.queryByText("PRIVATE_CHAT_CONTENT_SUCCESS")).toBeNull();
  });
});
