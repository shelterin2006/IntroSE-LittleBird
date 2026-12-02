import { fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { MemoryRouter, Route, Routes } from "react-router";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { ApiError } from "../../../shared/api";
import { AttemptFeedback } from "../../lessons/AttemptFeedback";
import { AttemptStudy } from "../../lessons/AttemptStudy";
import * as lessonApi from "../../lessons/lesson-api";
import type { AttemptPublic } from "../../lessons/types";
import * as vocabApi from "../api";
import { SaveVocabularyModal } from "../SaveVocabularyModal";
import type { VocabularyItem } from "../types";
import { canSaveVocabularyInContext, normalizeWord, validateSaveVocabularyForm } from "../validation";
import { VocabularyNotebookPage } from "../VocabularyNotebookPage";

vi.mock("../../lessons/lesson-api", async () => {
  const actual = await vi.importActual<typeof import("../../lessons/lesson-api")>("../../lessons/lesson-api");
  return {
    ...actual,
    getAttempt: vi.fn(),
    getLesson: vi.fn(),
  };
});

vi.mock("../api", async () => {
  const actual = await vi.importActual<typeof import("../api")>("../api");
  return {
    ...actual,
    saveVocabulary: vi.fn(),
    listVocabulary: vi.fn(),
    getVocabularyDetail: vi.fn(),
    deleteVocabulary: vi.fn(),
  };
});

const sampleItem: VocabularyItem = {
  vocabularyId: "10000000-0000-4000-8000-000000000001",
  word: "invoice",
  normalizedWord: "invoice",
  partOfSpeech: "noun",
  senseKey: "",
  meaningVi: "hóa đơn",
  definitionEn: "A bill listing goods or services provided.",
  ipa: "/ˈɪn.vɔɪs/",
  exampleEn: "Please pay the invoice within 30 days.",
  exampleVi: "Vui lòng thanh toán hóa đơn trong 30 ngày.",
  note: "Hay gặp trong Part 7",
  state: "new",
  savedAt: "2026-12-02T14:00:00Z",
  context: {
    id: "20000000-0000-4000-8000-000000000001",
    lessonId: "30000000-0000-4000-8000-000000000001",
    sourceType: "lesson",
    contextText: "The vendor attached the revised invoice to the email.",
    lessonTitle: "Office Billing & Orders",
    toeicPart: 7,
    createdAt: "2026-12-02T14:00:00Z",
  },
};

function makeSubmittedAttempt(kind: "lesson" | "diagnostic"): AttemptPublic {
  return {
    id: `attempt-${kind}`,
    kind,
    targetId: "30000000-0000-4000-8000-000000000001",
    contentVersion: 1,
    playbackPolicy: kind === "lesson" ? "unlimited" : "restricted",
    status: "submitted",
    answers: [],
    startedAt: "2026-12-02T13:00:00Z",
    submittedAt: "2026-12-02T13:05:00Z",
    groups: [{
      id: "group-1", version: 1, toeicPart: 7, format: "SINGLE_PASSAGE", convention: "standard", position: 1,
      resources: [],
      questions: [{
        id: "q-1", version: 1, groupId: "group-1", position: 1, skill: "reading", toeicPart: 7,
        format: "SINGLE_PASSAGE", answerType: "SINGLE_CHOICE", level: 2, levelName: "Street Kid",
        topic: "billing", skillTags: ["detail"], prompt: "Please check the revised invoice.", resourceRefs: [],
        options: [{ id: "opt-a", label: "A", text: "invoice" }, { id: "opt-b", label: "B", text: "schedule" }],
      }],
    }],
    result: {
      schemaVersion: 1,
      attemptId: `attempt-${kind}`,
      totalCount: 1,
      correctCount: 0,
      incorrectAnsweredCount: 1,
      unansweredCount: 0,
      accuracy: 0,
      skillResults: [],
      partResults: [],
      feedback: [{
        questionId: "q-1",
        questionVersion: 1,
        groupId: "group-1",
        groupVersion: 1,
        skill: "reading",
        toeicPart: 7,
        selectedOptionId: "opt-b",
        correctOptionId: "opt-a",
        isCorrect: false,
        outcome: "incorrect_answered",
        explanation: "The passage mentions an invoice.",
        reviewResourceRefs: [],
        evidence: "The vendor attached the revised invoice.",
      }],
    },
  };
}

describe("FG09 Vocabulary validation & assessment eligibility", () => {
  it("normalizes words with trim + lowercase and validates required fields", () => {
    expect(normalizeWord("  Invoice  ")).toBe("invoice");
    const errors = validateSaveVocabularyForm({ word: "  ", partOfSpeech: "", meaningVi: " " });
    expect(errors.word).toBeTruthy();
    expect(errors.partOfSpeech).toBeTruthy();
    expect(errors.meaningVi).toBeTruthy();
  });

  it("enforces BR-004: allows only practice lessons and post-submission reviews", () => {
    expect(canSaveVocabularyInContext("practice_lesson")).toBe(true);
    expect(canSaveVocabularyInContext("attempt_review")).toBe(true);
    expect(canSaveVocabularyInContext("placement_test")).toBe(false);
    expect(canSaveVocabularyInContext("diagnostic")).toBe(false);
    expect(canSaveVocabularyInContext("zone_trial")).toBe(false);
    expect(canSaveVocabularyInContext("mock_test")).toBe(false);
  });

  it("shows Save Word in lesson review and hides it in diagnostic/placement assessment review", () => {
    const { rerender } = render(<AttemptFeedback attempt={makeSubmittedAttempt("lesson")} title="Office Billing & Orders" />);
    expect(screen.getByRole("button", { name: "Save Word" })).toBeTruthy();

    rerender(<AttemptFeedback attempt={makeSubmittedAttempt("diagnostic")} title="Placement Test" />);
    expect(screen.queryByRole("button", { name: "Save Word" })).toBeNull();
  });

  it("renders Save Word in active AttemptStudy practice lesson and omits it in diagnostic placement test", async () => {
    const activeLesson: AttemptPublic = {
      ...makeSubmittedAttempt("lesson"),
      status: "in_progress",
      submittedAt: null,
      result: undefined,
    };
    vi.mocked(lessonApi.getAttempt).mockResolvedValueOnce({ data: activeLesson });
    vi.mocked(lessonApi.getLesson).mockResolvedValueOnce({
      data: {
        id: activeLesson.targetId,
        version: 1,
        title: "Office Billing & Orders",
        description: "Practice Part 7 invoices",
        toeicPart: 7,
        skill: "reading",
        groups: activeLesson.groups,
      },
    });

    const { unmount } = render(
      <MemoryRouter initialEntries={[`/learn/attempts/${activeLesson.id}`]}>
        <Routes>
          <Route path="/learn/attempts/:attemptId" element={<AttemptStudy />} />
        </Routes>
      </MemoryRouter>,
    );
    expect(await screen.findByRole("button", { name: "Save Word" })).toBeTruthy();
    unmount();

    const activeDiagnostic: AttemptPublic = {
      ...makeSubmittedAttempt("diagnostic"),
      status: "in_progress",
      submittedAt: null,
      result: undefined,
    };
    vi.mocked(lessonApi.getAttempt).mockResolvedValueOnce({ data: activeDiagnostic });

    render(
      <MemoryRouter initialEntries={[`/learn/attempts/${activeDiagnostic.id}`]}>
        <Routes>
          <Route path="/learn/attempts/:attemptId" element={<AttemptStudy />} />
        </Routes>
      </MemoryRouter>,
    );
    expect(await screen.findByText(/Please check the revised invoice/i)).toBeTruthy();
    expect(screen.queryByRole("button", { name: "Save Word" })).toBeNull();
  });
});

describe("SaveVocabularyModal", () => {
  beforeEach(() => {
    vi.mocked(vocabApi.saveVocabulary).mockReset();
  });

  it("pre-fills static glossary meaning and validates blank inputs", async () => {
    const onClose = vi.fn();
    render(
      <SaveVocabularyModal
        open={true}
        prefill={{
          lessonId: "30000000-0000-4000-8000-000000000001",
          lessonTitle: "Office Billing & Orders",
          toeicPart: 7,
          contextText: "The vendor attached the revised invoice to the email.",
        }}
        onClose={onClose}
      />,
    );

    const wordInput = screen.getByLabelText(/Word \/ Phrase/i) as HTMLInputElement;
    const meaningInput = screen.getByLabelText(/Vietnamese Meaning/i) as HTMLInputElement;
    expect(wordInput.value).toBe("invoice");
    expect(meaningInput.value).toBe("hóa đơn");

    fireEvent.change(wordInput, { target: { value: "   " } });
    fireEvent.change(meaningInput, { target: { value: "" } });
    fireEvent.click(screen.getByRole("button", { name: "Save to Notebook" }));

    expect(await screen.findByText("Please enter a word or phrase.")).toBeTruthy();
    expect(screen.getByText("Please provide a Vietnamese meaning.")).toBeTruthy();
    expect(vocabApi.saveVocabulary).not.toHaveBeenCalled();
  });

  it("shows 409 Conflict duplicate info without closing modal", async () => {
    const onClose = vi.fn();
    const onSaved = vi.fn();
    vi.mocked(vocabApi.saveVocabulary).mockRejectedValueOnce(
      new ApiError(409, "VOCABULARY_ALREADY_SAVED", "This word is already saved in your Vocabulary Notebook.", {
        vocabularyId: sampleItem.vocabularyId,
        word: "invoice",
        meaningVi: "hóa đơn",
      }),
    );

    render(
      <SaveVocabularyModal
        open={true}
        prefill={{
          word: "invoice",
          lessonTitle: "Office Billing & Orders",
          toeicPart: 7,
          contextText: "The vendor attached the revised invoice.",
        }}
        onClose={onClose}
        onSaved={onSaved}
      />,
    );

    fireEvent.click(screen.getByRole("button", { name: "Save to Notebook" }));
    expect(await screen.findByText(/already saved in your Vocabulary Notebook/i)).toBeTruthy();
    expect(screen.getByText(/Existing entry:/i)).toBeTruthy();
    expect(onClose).not.toHaveBeenCalled();
    expect(onSaved).not.toHaveBeenCalled();
  });

  it("saves successfully and notifies callbacks", async () => {
    const onClose = vi.fn();
    const onSaved = vi.fn();
    vi.mocked(vocabApi.saveVocabulary).mockResolvedValueOnce({ data: sampleItem });

    render(
      <SaveVocabularyModal
        open={true}
        prefill={{
          word: "invoice",
          lessonId: "30000000-0000-4000-8000-000000000001",
          lessonTitle: "Office Billing & Orders",
          toeicPart: 7,
          contextText: "The vendor attached the revised invoice.",
        }}
        onClose={onClose}
        onSaved={onSaved}
      />,
    );

    fireEvent.change(screen.getByLabelText(/Personal Note/i), { target: { value: "Hay gặp trong Part 7" } });
    fireEvent.click(screen.getByRole("button", { name: "Save to Notebook" }));

    await waitFor(() => expect(onSaved).toHaveBeenCalledWith(sampleItem));
    expect(onClose).toHaveBeenCalledOnce();
  });
});

describe("VocabularyNotebookPage", () => {
  beforeEach(() => {
    vi.mocked(vocabApi.listVocabulary).mockReset();
    vi.mocked(vocabApi.getVocabularyDetail).mockReset();
    vi.mocked(vocabApi.deleteVocabulary).mockReset();
  });

  it("renders Loading, Error with Retry recovery, and Empty state with Map CTA", async () => {
    vi.mocked(vocabApi.listVocabulary)
      .mockRejectedValueOnce(new ApiError(500, "INTERNAL_ERROR", "Temporary server error"))
      .mockResolvedValueOnce({ data: { items: [] } });

    render(<MemoryRouter><VocabularyNotebookPage /></MemoryRouter>);
    expect(screen.getByText(/Loading your Vocabulary Notebook/i)).toBeTruthy();

    expect(await screen.findByText(/Temporary server error/i)).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Retry" }));

    expect(await screen.findByText("No saved words yet")).toBeTruthy();
    const mapCta = screen.getByRole("link", { name: /Explore Map/i }) as HTMLAnchorElement;
    expect(mapCta.getAttribute("href")).toBe("/learn/map");
  });

  it("renders list items, opens full details, and deletes an entry into Empty state", async () => {
    vi.mocked(vocabApi.listVocabulary).mockResolvedValueOnce({ data: { items: [sampleItem] } });
    vi.mocked(vocabApi.getVocabularyDetail).mockResolvedValueOnce({ data: sampleItem });
    vi.mocked(vocabApi.deleteVocabulary).mockResolvedValueOnce({ data: undefined });

    render(<MemoryRouter><VocabularyNotebookPage /></MemoryRouter>);

    expect(await screen.findByText("invoice")).toBeTruthy();
    expect(screen.getByText("hóa đơn")).toBeTruthy();
    expect(screen.getByText(/Part 7 · Office Billing & Orders/)).toBeTruthy();
    expect(screen.getByText(/Note: Hay gặp trong Part 7/)).toBeTruthy();

    fireEvent.click(screen.getByRole("button", { name: "View Details" }));
    expect(await screen.findByText(/The vendor attached the revised invoice to the email/)).toBeTruthy();

    fireEvent.click(screen.getByRole("button", { name: "Delete" }));
    fireEvent.click(screen.getByRole("button", { name: "Confirm Delete" }));

    await waitFor(() => expect(vocabApi.deleteVocabulary).toHaveBeenCalledWith(sampleItem.vocabularyId));
    expect(await screen.findByText("No saved words yet")).toBeTruthy();
  });

  it("keeps item visible and shows error when delete fails", async () => {
    vi.mocked(vocabApi.listVocabulary).mockResolvedValueOnce({ data: { items: [sampleItem] } });
    vi.mocked(vocabApi.deleteVocabulary).mockRejectedValueOnce(new ApiError(0, "NETWORK_ERROR", "Cannot reach the server."));

    render(<MemoryRouter><VocabularyNotebookPage /></MemoryRouter>);
    expect(await screen.findByText("invoice")).toBeTruthy();

    fireEvent.click(screen.getByRole("button", { name: "Delete" }));
    fireEvent.click(screen.getByRole("button", { name: "Confirm Delete" }));

    expect(await screen.findByText(/Cannot reach the server/i)).toBeTruthy();
    expect(screen.getByText("invoice")).toBeTruthy();
  });

  it("restores filtered list and selected word detail from URL search params on reload (F5)", async () => {
    vi.mocked(vocabApi.listVocabulary).mockResolvedValueOnce({ data: { items: [sampleItem] } });
    vi.mocked(vocabApi.getVocabularyDetail).mockResolvedValueOnce({ data: sampleItem });

    render(
      <MemoryRouter initialEntries={[`/vocabulary?q=invoice&selected=${sampleItem.vocabularyId}`]}>
        <VocabularyNotebookPage />
      </MemoryRouter>,
    );

    await waitFor(() => expect(vocabApi.listVocabulary).toHaveBeenCalledWith({ q: "invoice" }));
    await waitFor(() => expect(vocabApi.getVocabularyDetail).toHaveBeenCalledWith(sampleItem.vocabularyId));
    expect(await screen.findByText(/The vendor attached the revised invoice to the email/)).toBeTruthy();
  });

  it("deletes a saved word directly from the word detail view", async () => {
    vi.mocked(vocabApi.listVocabulary).mockResolvedValueOnce({ data: { items: [sampleItem] } });
    vi.mocked(vocabApi.getVocabularyDetail).mockResolvedValueOnce({ data: sampleItem });
    vi.mocked(vocabApi.deleteVocabulary).mockResolvedValueOnce({ data: undefined });

    render(<MemoryRouter><VocabularyNotebookPage /></MemoryRouter>);
    expect(await screen.findByText("invoice")).toBeTruthy();

    fireEvent.click(screen.getByRole("button", { name: "View Details" }));
    const detailPanel = screen.getByRole("complementary", { name: "Word details" });
    expect(await within(detailPanel).findByText(/The vendor attached the revised invoice to the email/)).toBeTruthy();

    fireEvent.click(within(detailPanel).getByRole("button", { name: "Delete Word" }));
    fireEvent.click(within(detailPanel).getByRole("button", { name: "Confirm Delete" }));

    await waitFor(() => expect(vocabApi.deleteVocabulary).toHaveBeenCalledWith(sampleItem.vocabularyId));
    expect(await screen.findByText("No saved words yet")).toBeTruthy();
  });
});
