import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { MemoryRouter, Route, Routes } from "react-router";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { ApiError } from "../../shared/api";
import { LessonEditorRoute } from "./lesson-editor-page";
import * as contentApi from "./content-api";
import type { LessonDetail, Teaching } from "./types";

vi.mock("./content-api", async (importOriginal) => {
  const actual = await importOriginal<typeof contentApi>();
  return {
    ...actual,
    getLesson: vi.fn(),
    listLessonTeachings: vi.fn(),
    getDraftDefinition: vi.fn(),
    patchDraftDefinition: vi.fn(),
    listDraftMedia: vi.fn(),
    listTrainingMaps: vi.fn(),
    publishLessonRevision: vi.fn(),
  };
});

function makeLesson(overrides: Partial<LessonDetail>): LessonDetail {
  return {
    id: "lesson-100",
    slug: "part-5-grammar",
    title: "Part 5 Grammar",
    description: "Core grammar drill",
    skill: "reading",
    toeicPart: 5,
    status: "published",
    version: 1,
    draftRevision: 10,
    createdBy: "admin-1",
    createdAt: "2026-01-01T00:00:00Z",
    updatedAt: "2026-01-01T00:00:00Z",
    questions: [
      {
        id: "q-1",
        lessonId: "lesson-100",
        position: 1,
        type: "single_choice",
        prompt: "Choose the best verb.",
        explanation: "Singular subject needs singular verb.",
        correctOptionId: "opt-a",
        correctOptionLabel: "A",
        createdAt: "2026-01-01T00:00:00Z",
        updatedAt: "2026-01-01T00:00:00Z",
        options: [
          { id: "opt-a", label: "A", text: "runs" },
          { id: "opt-b", label: "B", text: "run" },
        ],
      },
    ],
    ...overrides,
  };
}

const TEACHINGS: Teaching[] = [
  {
    id: "teach-1",
    lessonId: "lesson-100",
    kind: "grammar",
    title: "Singular Agreement Rule",
    body: "Match the main noun before a prepositional phrase.",
    displayPhase: "before",
    position: 1,
  },
];

function renderEditor(path = "/admin/lessons/lesson-100") {
  return render(
    <MemoryRouter initialEntries={[path]}>
      <Routes>
        <Route path="/admin/lessons/:id" element={<LessonEditorRoute />} />
      </Routes>
    </MemoryRouter>,
  );
}

describe("LessonEditorRoute", () => {
  beforeEach(() => {
    vi.clearAllMocks();
  });

  it("renders Questions and ReadOnlyTeachingsPanel for a published lesson", async () => {
    vi.mocked(contentApi.getLesson).mockResolvedValue({ data: makeLesson({ status: "published" }) });
    vi.mocked(contentApi.listLessonTeachings).mockResolvedValue({ data: TEACHINGS });

    renderEditor();

    expect(await screen.findByRole("heading", { name: "Questions (1)" })).toBeTruthy();
    expect(await screen.findByRole("heading", { name: "Teachings (1)" })).toBeTruthy();
    expect(screen.getByText(/Singular Agreement Rule/)).toBeTruthy();
    expect(screen.getByText(/Archive this lesson to immediately remove these teachings/)).toBeTruthy();
    expect(screen.queryByRole("heading", { name: "Teaching, groups and placement" })).toBeNull();
  });

  it("renders ReadOnlyTeachingsPanel with archived guidance for an archived lesson", async () => {
    vi.mocked(contentApi.getLesson).mockResolvedValue({ data: makeLesson({ status: "archived" }) });
    vi.mocked(contentApi.listLessonTeachings).mockResolvedValue({ data: TEACHINGS });

    renderEditor();

    expect(await screen.findByRole("heading", { name: "Teachings (1)" })).toBeTruthy();
    expect(screen.getByText(/Archived teachings are read-only and excluded from learners and Birdie RAG/)).toBeTruthy();
  });

  it("keeps 'Draft saved.' visible after draftRevision increments and remounts DraftPublicationPanel", async () => {
    vi.mocked(contentApi.getLesson)
      .mockResolvedValueOnce({ data: makeLesson({ status: "draft", draftRevision: 10 }) })
      .mockResolvedValueOnce({ data: makeLesson({ status: "draft", draftRevision: 11 }) });

    vi.mocked(contentApi.getDraftDefinition)
      .mockResolvedValueOnce({
        data: { id: "lesson-100", revision: 10, composition: "PART_5_DRILL", toeicPart: 5, groups: [], teachings: [] },
      })
      .mockResolvedValueOnce({
        data: {
          id: "lesson-100",
          revision: 11,
          composition: "PART_5_DRILL",
          toeicPart: 5,
          groups: [],
          teachings: [{ id: "teach-2", kind: "grammar", title: "Saved Tip", body: "Remember tense", position: 1, displayPhase: "before" }],
        },
      });
    vi.mocked(contentApi.listDraftMedia).mockResolvedValue({ data: [] });
    vi.mocked(contentApi.listTrainingMaps).mockResolvedValue({ data: [] });
    vi.mocked(contentApi.patchDraftDefinition).mockResolvedValue({
      data: {
        id: "lesson-100",
        revision: 11,
        composition: "PART_5_DRILL",
        toeicPart: 5,
        groups: [],
        teachings: [{ id: "teach-2", kind: "grammar", title: "Saved Tip", body: "Remember tense", position: 1, displayPhase: "before" }],
      },
    });

    renderEditor();

    fireEvent.change(await screen.findByLabelText("Teaching title"), { target: { value: "Saved Tip" } });
    fireEvent.change(screen.getByLabelText("Teaching body"), { target: { value: "Remember tense" } });
    fireEvent.click(screen.getByRole("button", { name: "Add teaching" }));

    await waitFor(() => {
      expect(contentApi.getLesson).toHaveBeenCalledTimes(2);
    });
    expect(await screen.findByText("Draft saved.")).toBeTruthy();
    expect(await screen.findByText(/Saved Tip/)).toBeTruthy();
  });

  it("defaults new Part 1 questions to 4 options (A–D) and displays specific group publish errors", async () => {
    vi.mocked(contentApi.getLesson).mockResolvedValue({
      data: makeLesson({ status: "draft", toeicPart: 1, skill: "listening", draftRevision: 7, questions: [] }),
    });
    vi.mocked(contentApi.getDraftDefinition).mockResolvedValue({
      data: { id: "lesson-100", revision: 7, composition: "empty", toeicPart: 1, groups: [], teachings: [] },
    });
    vi.mocked(contentApi.listDraftMedia).mockResolvedValue({ data: [] });
    vi.mocked(contentApi.listTrainingMaps).mockResolvedValue({
      data: [{ id: "map-1", title: "Night City", slug: "night-city", locations: [{ id: "loc-1", title: "Street Market" }] }],
    });
    vi.mocked(contentApi.publishLessonRevision).mockRejectedValueOnce(
      new ApiError(422, "PUBLICATION_INVALID", "Fix the lesson content before publishing.", {
        "groups[0].questions[0].options": "Part 1 requires 4 options",
        "groups[0].resources": "format requires exactly 1 photo resource(s); format requires exactly 1 audio resource(s)",
      }),
    );

    renderEditor();

    // Step 2: Add question on Part 1 defaults to 4 options A-D.
    fireEvent.click(await screen.findByRole("button", { name: "Add question" }));
    expect(screen.getByText(/Part 1 requires 4 options A–D/)).toBeTruthy();
    expect(screen.getByRole("radio", { name: "Option D is correct" })).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Cancel" }));

    // Step 4: Failed publish shows formatted, specific group/question issues instead of opaque error.
    fireEvent.change(screen.getByLabelText("Training location"), { target: { value: "loc-1" } });
    fireEvent.click(screen.getByRole("button", { name: "Publish to location" }));

    expect(await screen.findByText("Group 1 · Question 1 · Options: Part 1 requires 4 options")).toBeTruthy();
    expect(screen.getByText(/Group 1 · Resources: format requires exactly 1 photo resource\(s\)/)).toBeTruthy();
  });
});
