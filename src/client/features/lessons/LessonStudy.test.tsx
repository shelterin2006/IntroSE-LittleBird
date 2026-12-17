import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, describe, expect, it, vi } from "vitest";
import { MemoryRouter, Route, Routes } from "react-router";
import { LessonStudy } from "./LessonStudy";
import { defaultMediaLimits } from "./media-readiness";
import { QuestionGroup } from "./QuestionGroup";
import type { AnswerState, QuestionFormat, QuestionGroup as Group } from "./types";

const formats: QuestionFormat[] = [
  "PHOTO_DESCRIPTION", "QUESTION_RESPONSE", "CONVERSATION", "SHORT_TALK", "SENTENCE_COMPLETION",
  "TEXT_COMPLETION", "SINGLE_PASSAGE", "DOUBLE_PASSAGE", "TRIPLE_PASSAGE",
];

function group(format: QuestionFormat, part = format === "PHOTO_DESCRIPTION" ? 1 : format === "QUESTION_RESPONSE" ? 2 : 7): Group {
  const questionId = `question-${format}`;
  const resources: Group["resources"] = [];
  if (part <= 4) resources.push({ id: `audio-${format}`, version: 1, kind: "audio", role: "prompt audio", order: 1, accessRef: `/attempts/{attemptId}/resources/audio-${format}`, description: "Practice audio" });
  if (format === "PHOTO_DESCRIPTION") resources.push({ id: "photo", version: 1, kind: "photo", role: "photo", order: 2, accessRef: "/photo", description: "Office photo" });
  const docs = format === "TRIPLE_PASSAGE" ? 3 : format === "DOUBLE_PASSAGE" ? 2 : ["SINGLE_PASSAGE", "TEXT_COMPLETION"].includes(format) ? 1 : 0;
  for (let index = 0; index < docs; index++) resources.push({ id: `doc-${index}`, version: 1, kind: "document", role: `document ${index + 1}`, order: resources.length + 1, accessRef: `/doc-${index}`, description: `Document ${index + 1}` });
  return {
    id: `group-${format}`, version: 1, toeicPart: part, format, convention: "standard", position: 1,
    instructions: "Choose the best answer.", resources,
    questions: [{
      id: questionId, version: 1, groupId: `group-${format}`, position: 1,
      skill: part <= 4 ? "listening" : "reading", toeicPart: part, format, answerType: "SINGLE_CHOICE",
      level: 2, levelName: "Street Kid", topic: "work", skillTags: ["detail"],
      prompt: part >= 3 ? "Which answer is correct?" : undefined,
      blankRef: part === 5 || part === 6 ? "blank-1" : undefined,
      insertionPositions: part === 7 ? ["I", "II", "III", "IV"] : undefined,
      options: [
        { id: `${questionId}-a`, label: "A", text: part >= 3 ? "First visible answer" : undefined },
        { id: `${questionId}-b`, label: "B", text: part >= 3 ? "Second visible answer" : undefined },
        { id: `${questionId}-c`, label: "C", text: part >= 3 ? "Third visible answer" : undefined },
      ],
      resourceRefs: resources.map(({ id, version }) => ({ id, version })),
    }],
  };
}

afterEach(() => {
  vi.restoreAllMocks();
  vi.unstubAllGlobals();
});

describe("Lesson format renderers", () => {
  it.each(formats)("renders %s with ordered format structure", (format) => {
    const fixture = group(format);
    render(<QuestionGroup group={fixture} disabled />);
    expect(screen.getByRole("heading", { name: format.replaceAll("_", " ") })).toBeTruthy();
    expect(screen.getAllByRole("radio")).toHaveLength(3);
    if (fixture.toeicPart <= 2) {
      expect(screen.queryByText("First visible answer")).toBeNull();
      expect(screen.getByText("Listen, then choose the best answer.")).toBeTruthy();
    }
    if (format === "TRIPLE_PASSAGE") expect(screen.getAllByText("Document 3")).toHaveLength(2);
    if (fixture.toeicPart === 7) expect(screen.getByLabelText("Available sentence insertion positions")).toBeTruthy();
    expect(document.body.textContent).not.toContain("transcript");
    expect(document.body.textContent).not.toContain("correctOptionId");
  });

  it("supports keyboard answer selection and confirmed status", async () => {
    const fixture = group("SENTENCE_COMPLETION", 5);
    const questionId = fixture.questions[0]!.id;
    const optionId = fixture.questions[0]!.options[0]!.id;
    const answers: Record<string, AnswerState> = { [questionId]: { selectedOptionId: optionId, confirmedOptionId: optionId, status: "confirmed" } };
    const onAnswer = vi.fn();
    render(<QuestionGroup group={fixture} answers={answers} onAnswer={onAnswer} />);
    const second = screen.getAllByRole("radio")[1]!;
    second.focus();
    await userEvent.keyboard(" ");
    expect(onAnswer).toHaveBeenCalledWith(questionId, fixture.questions[0]!.options[1]!.id);
    expect(screen.getByText("Saved")).toBeTruthy();
  });

  it("reports a resource failure and retries successfully", async () => {
    const fixture = group("SINGLE_PASSAGE", 7);
    const fetchMock = vi.fn()
      .mockResolvedValueOnce({ ok: false, status: 503, json: vi.fn() })
      .mockResolvedValueOnce({ ok: true, status: 200, json: async () => ({ data: { id: "doc-0", version: 1, kind: "document", content: "Recovered passage" } }) });
    vi.stubGlobal("fetch", fetchMock);
    render(<QuestionGroup group={fixture} attemptId="attempt-1" disabled />);
    await screen.findByText(/Could not load document 1/);
    fireEvent.click(screen.getByRole("button", { name: "Retry" }));
    await waitFor(() => expect(screen.getByText("Recovered passage")).toBeTruthy());
    expect(fetchMock).toHaveBeenCalledTimes(2);
  });

  it("retries delivery when a photo URL fails to load", async () => {
    const fixture = group("PHOTO_DESCRIPTION", 1);
    fixture.resources = fixture.resources.filter((resource) => resource.kind === "photo");
    const fetchMock = vi.fn().mockResolvedValue({
      ok: true, json: async () => ({ data: { id: "photo", version: 1, kind: "photo", content: "/media/photo.png" } }),
    });
    vi.stubGlobal("fetch", fetchMock);
    render(<QuestionGroup group={fixture} attemptId="attempt-1" disabled />);
    const zoom = await screen.findByRole("button", { name: "Zoom Office photo" });
    fireEvent.error(zoom.querySelector("img")!);
    fireEvent.click(screen.getByRole("button", { name: "Retry" }));
    expect(await screen.findByRole("button", { name: "Zoom Office photo" })).toBeTruthy();
    expect(fetchMock).toHaveBeenCalledTimes(2);
  });

  it("puts a Part 1 photograph before its playback control", () => {
    const fixture = group("PHOTO_DESCRIPTION", 1);
    const { container } = render(<QuestionGroup group={fixture} />);
    const media = container.querySelector(".group-resources");
    expect(media?.firstElementChild?.getAttribute("aria-label")).toBe("Office photo");
    expect(media?.lastElementChild?.className).toBe("audio-resource");
  });

  it("loads an audio URL from the protected resource API and supports keyboard playback", async () => {
    const fixture = group("CONVERSATION", 3);
    const play = vi.spyOn(HTMLMediaElement.prototype, "play").mockResolvedValue();
    const pause = vi.spyOn(HTMLMediaElement.prototype, "pause").mockImplementation(() => undefined);
    vi.stubGlobal("fetch", vi.fn().mockResolvedValue({
      ok: true,
      status: 200,
      json: async () => ({ data: { id: `audio-CONVERSATION`, version: 1, kind: "audio", content: "/media/audio/conversation-1.mp3" } }),
    }));
    const { container } = render(<QuestionGroup group={fixture} attemptId="attempt-1" />);

    const player = await screen.findByRole("group", { name: "Practice audio" });
    const audio = container.querySelector("audio");
    expect(audio?.getAttribute("src")).toBe("/media/audio/conversation-1.mp3");
    await userEvent.click(screen.getByRole("button", { name: "Play audio" }));
    expect(play).toHaveBeenCalledOnce();
    expect(screen.getByText("Playing")).toBeTruthy();

    fireEvent.keyDown(player, { key: " " });
    expect(pause).toHaveBeenCalledOnce();
    expect(screen.getByText("Paused")).toBeTruthy();
    fireEvent.keyDown(player, { key: "r" });
    await waitFor(() => expect(play).toHaveBeenCalledTimes(2));
  });

  it("preserves restricted playback and retries a browser media failure", async () => {
    const fixture = group("SHORT_TALK", 4);
    const load = vi.spyOn(HTMLMediaElement.prototype, "load").mockImplementation(() => undefined);
    vi.spyOn(HTMLMediaElement.prototype, "play").mockResolvedValue();
    vi.stubGlobal("fetch", vi.fn().mockResolvedValue({
      ok: true,
      status: 200,
      json: async () => ({ data: { id: `audio-SHORT_TALK`, version: 1, kind: "audio", content: "https://media.example.org/talk.mp3" } }),
    }));
    const { container } = render(<QuestionGroup group={fixture} attemptId="attempt-1" playbackPolicy="restricted" />);
    await screen.findByRole("group", { name: "Practice audio" });
    const audio = container.querySelector("audio");
    if (!audio) throw new Error("audio element was not rendered");
    fireEvent.error(audio);
    expect(screen.getByText("Audio could not be played")).toBeTruthy();
    await userEvent.click(screen.getByRole("button", { name: "Retry audio" }));
    expect(load).toHaveBeenCalledOnce();
    expect(screen.queryByRole("button", { name: "Replay" })).toBeNull();
    expect(screen.getByText(/Replay is unavailable/)).toBeTruthy();
  });
});

it("renders teaching-only content through LessonStudy without a Start control", async () => {
  vi.stubGlobal("fetch", vi.fn().mockResolvedValue({
    ok: true,
    status: 200,
    json: async () => ({ data: {
      available: true, knowledgeAvailable: true,
      id: "lesson", title: "Study notes", toeicPart: 5, skill: "reading", version: 1,
      groups: [], teachings: [
        { id: "t1", kind: "grammar", title: "First rule", body: "Learn this rule.", position: 1, displayPhase: "before" },
        { id: "t2", kind: "examples", title: "Second rule", body: "Read this example.", position: 2, displayPhase: "after" },
      ],
    } }),
  }));
  render(<MemoryRouter initialEntries={["/learn/lessons/lesson"]}>
    <Routes><Route path="/learn/lessons/:lessonId" element={<LessonStudy />} /></Routes>
  </MemoryRouter>);
  await screen.findByText("Read this example.");
  expect(screen.getAllByRole("heading", { level: 2 }).map((h) => h.textContent)).toEqual(["First rule", "Second rule"]);
  expect(screen.queryByRole("button", { name: "Accept gig" })).toBeNull();
  expect(screen.getByRole("button", { name: "Ask Birdie" })).toBeTruthy();
  fireEvent.click(screen.getByRole("button", { name: "Ask Birdie" }));
  expect(await screen.findByRole("button", { name: "Ask Birdie" })).toBeTruthy();
});


it("shows the gig's tutorial sections in order on the briefing page", async () => {
  vi.stubGlobal("fetch", vi.fn().mockResolvedValue({
    ok: true,
    status: 200,
    json: async () => ({ data: {
      id: "gig", title: "ETS 2024 — Test 3 · Part 5", toeicPart: 5, skill: "reading", version: 1,
      groups: [group("SENTENCE_COMPLETION", 5)],
      tutorial: {
        id: "tutorial", title: "Tutorial · Part 5 · Word forms", description: "Pick the right word form.",
        teachings: [
          { id: "s1", kind: "strategy", title: "1 · Goal & game plan", body: "Read the blank first.", position: 1, displayPhase: "before" },
          { id: "s2", kind: "grammar", title: "2 · Key grammar", body: "• -tion — noun", position: 2, displayPhase: "before" },
          { id: "s4", kind: "tips_tricks", title: "4 · Tips & traps", body: "• Check the article.", position: 3, displayPhase: "both" },
        ],
      },
    } }),
  }));
  render(<MemoryRouter initialEntries={["/learn/lessons/gig"]}>
    <Routes><Route path="/learn/lessons/:lessonId" element={<LessonStudy />} /></Routes>
  </MemoryRouter>);
  const tutorial = await screen.findByRole("region", { name: "Tutorial · Part 5 · Word forms" });
  expect(tutorial.textContent).toContain("Pick the right word form.");
  expect([...tutorial.querySelectorAll("h3")].map((h) => h.textContent)).toEqual(["1 · Goal & game plan", "2 · Key grammar", "4 · Tips & traps"]);
  expect(tutorial.textContent).toContain("• Check the article.");
});

it("uses lesson-scoped RAG during preparation and clears an in-flight chat when the attempt starts", async () => {
  let chat: RequestInit | undefined;
  const fetchMock = vi.fn(async (url: string, options?: RequestInit) => {
    switch (url) {
      case "/api/v1/lessons/lesson":
        return Response.json({ data: {
          id: "lesson", title: "Practice", toeicPart: 5, skill: "reading", version: 1,
          groups: [group("SENTENCE_COMPLETION", 5)],
        } });
      case "/api/v1/lessons/lesson/preflight":
        return Response.json({ data: {
          target: { id: "lesson", version: 1, kind: "lesson" }, activityKind: "question",
          resources: [], limits: defaultMediaLimits,
        } });
      case "/api/birdie/availability":
        return Response.json({ data: { available: true, knowledgeAvailable: true } });
      case "/api/birdie/chat":
        chat = options;
        return new Promise<Response>((_, reject) => {
          options?.signal?.addEventListener("abort", () => reject(options.signal?.reason), { once: true });
        });
      case "/api/v1/lessons/lesson/prepared-attempts":
        return new Promise<Response>(() => {});
      default:
        throw new Error(`unexpected request: ${url}`);
    }
  });
  vi.stubGlobal("fetch", fetchMock);
  render(<MemoryRouter initialEntries={["/learn/lessons/lesson"]}>
    <Routes><Route path="/learn/lessons/:lessonId" element={<LessonStudy />} /></Routes>
  </MemoryRouter>);
  fireEvent.click(await screen.findByRole("button", { name: "Ask Birdie" }));
  const textbox = screen.getByRole("textbox") as HTMLTextAreaElement;
  await waitFor(() => expect(textbox.disabled).toBe(false));
  expect(screen.queryByRole("button", { name: "Ask with sources" })).toBeNull();
  fireEvent.change(textbox, { target: { value: "What does review mean?" } });
  fireEvent.click(screen.getByRole("button", { name: "Ask Birdie" }));
  expect(JSON.parse(String(chat?.body))).toEqual({
    action: "EXPLAIN_WITH_SOURCES", context: { type: "LESSON_TEACHING", id: "lesson" }, message: "What does review mean?", history: [],
  });
  fireEvent.click(screen.getByRole("button", { name: "Accept gig" }));
  expect(screen.queryByRole("region", { name: "Birdie" })).toBeNull();
  expect(chat?.signal?.aborted).toBe(true);
});

it("waits for scoped preparation, retries an outage, and starts with the prepared lesson version", async () => {
  const practice = "/api/v1/map-locations/zone-5/practice-sets/placement-5";
  const calls: string[] = [];
  const startBodies: string[] = [];
  let attempts = 0;
  vi.stubGlobal("fetch", vi.fn(async (url: string, opts: RequestInit) => {
    calls.push(`${opts.method} ${url}`);
    if (url === practice) return Response.json({ data: {
      id: "grammar", title: "Scoped grammar", toeicPart: 5, skill: "reading", version: 4,
      groups: [group("SENTENCE_COMPLETION", 5)],
    } });
    if (url === practice + "/preflight") {
      if (++attempts === 1) return Response.json({ error: { code: "MEDIA_UNAVAILABLE", message: "Practice media is unavailable." } }, { status: 503 });
      return Response.json({ data: {
        target: { id: "grammar", version: 4, kind: "lesson" }, activityKind: "question", resources: [], limits: {},
      } });
    }
    if (url === practice + "/prepared-attempts") {
      startBodies.push(opts.body as string);
      return Response.json({ data: { id: "practice-attempt" } }, { status: 201 });
    }
    throw new Error(`Unexpected request ${url}`);
  }));
  render(<MemoryRouter initialEntries={["/learn/practice-sets/zone-5/placement-5"]}>
    <Routes>
      <Route path="/learn/practice-sets/:locationId/:practicePlacementId" element={<LessonStudy />} />
      <Route path="/learn/attempts/:attemptId" element={<p>Practice attempt opened</p>} />
    </Routes>
  </MemoryRouter>);

  const retry = await screen.findByRole("button", { name: "Retry preparation" });
  const start = screen.getByRole("button", { name: "Accept gig" });
  expect((start as HTMLButtonElement).disabled).toBe(true);
  expect(calls.some((call) => call.startsWith("POST"))).toBe(false);

  fireEvent.click(retry);
  await waitFor(() => expect((start as HTMLButtonElement).disabled).toBe(false));
  fireEvent.click(start);
  expect(await screen.findByText("Practice attempt opened")).toBeTruthy();
  expect(startBodies.map((body) => JSON.parse(body))).toEqual([{ targetId: "grammar", version: 4 }]);
});

it("preserves Lv 2+ district mapId, locationId, and zone title on the LessonStudy back link", async () => {
  vi.stubGlobal("fetch", vi.fn(async (url: string) => {
    if (url === "/api/v1/lessons/lesson-1?placementId=p1") {
      return Response.json({
        data: {
          id: "lesson-1",
          title: "Dockside Photo Drill",
          description: "Inspect the pier.",
          toeicPart: 1,
          skill: "listening",
          version: 1,
          groups: [],
          teachings: [
            { id: "t1", kind: "grammar", title: "Dock Focus", body: "Notice harbor details.", position: 1, displayPhase: "before" },
          ],
        },
      });
    }
    if (url === "/api/birdie/availability") {
      return Response.json({ data: { available: false } });
    }
    throw new Error(`Unexpected request ${url}`);
  }));

  render(
    <MemoryRouter initialEntries={["/learn/lessons/lesson-1?placementId=p1&mapId=neon-docks&locationId=neon-docks-loc-1"]}>
      <Routes>
        <Route path="/learn/lessons/:lessonId" element={<LessonStudy />} />
      </Routes>
    </MemoryRouter>,
  );

  const backLink = await screen.findByRole("link", { name: /Back to Pier Watch/i });
  const backUrl = new URL(backLink.getAttribute("href") ?? "", "http://localhost");
  expect(backUrl.pathname).toBe("/learn/sectors/1");
  expect(backUrl.searchParams.get("mapId")).toBe("neon-docks");
  expect(backUrl.searchParams.get("locationId")).toBe("neon-docks-loc-1");
});
