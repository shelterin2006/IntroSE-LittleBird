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
import type { ReviewCard, VocabularyItem } from "../types";
import { canSaveVocabularyInContext, normalizeWord, validateSaveVocabularyForm } from "../validation";
import { VocabularyNotebookPage } from "../VocabularyNotebookPage";
import { VocabularyReviewPage } from "../VocabularyReviewPage";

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
    getReviewQueue: vi.fn(),
    submitVocabularyReview: vi.fn(),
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
    const { rerender } = render(<MemoryRouter><AttemptFeedback attempt={makeSubmittedAttempt("lesson")} title="Office Billing & Orders" /></MemoryRouter>);
    expect(screen.getByRole("button", { name: "Save Word" })).toBeTruthy();

    rerender(<MemoryRouter><AttemptFeedback attempt={makeSubmittedAttempt("diagnostic")} title="Placement Test" /></MemoryRouter>);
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
    const mapCta = screen.getByRole("link", { name: "Explore District Map" }) as HTMLAnchorElement;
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

const sampleReviewCard1: ReviewCard = {
  ...sampleItem,
  easeFactor: 2.5,
  intervalDays: 0,
  repetitions: 0,
  lapses: 0,
  dueAt: "2026-12-03T03:00:00Z",
  lastReviewedAt: null,
};

const sampleReviewCard2: ReviewCard = {
  vocabularyId: "10000000-0000-4000-8000-000000000002",
  word: "deadline",
  normalizedWord: "deadline",
  partOfSpeech: "noun",
  senseKey: "",
  meaningVi: "hạn chót",
  definitionEn: "",
  ipa: "",
  exampleEn: "",
  exampleVi: "",
  note: "",
  state: "new",
  savedAt: "2026-12-03T02:00:00Z",
  easeFactor: 2.5,
  intervalDays: 0,
  repetitions: 0,
  lapses: 0,
  dueAt: "2026-12-03T03:10:00Z",
  lastReviewedAt: null,
};

describe("VocabularyReviewPage & Notebook Due State (U04)", () => {
  beforeEach(() => {
    vi.resetAllMocks();
    sessionStorage.clear();
  });

  it("displays live due-for-review badge and Start Review CTA on VocabularyNotebookPage", async () => {
    vi.mocked(vocabApi.listVocabulary).mockResolvedValue({ data: { items: [sampleItem] } });
    vi.mocked(vocabApi.getReviewQueue).mockResolvedValue({
      data: { dueCount: 2, totalSavedCount: 5, items: [sampleReviewCard1, sampleReviewCard2] },
    });

    render(
      <MemoryRouter initialEntries={["/vocabulary"]}>
        <Routes>
          <Route path="/vocabulary" element={<VocabularyNotebookPage />} />
        </Routes>
      </MemoryRouter>,
    );

    expect((await screen.findByTestId("vocab-due-badge")).textContent).toContain("2 words due for review");
    const startLink = screen.getByRole("link", { name: "Start Review" });
    expect(startLink.getAttribute("href")).toBe("/vocabulary/review");
  });

  it("flips flashcard, submits rating, shows next schedule, advances, and renders session summary", async () => {
    vi.mocked(vocabApi.getReviewQueue).mockResolvedValue({
      data: { dueCount: 2, totalSavedCount: 2, items: [sampleReviewCard1, sampleReviewCard2] },
    });
    vi.mocked(vocabApi.submitVocabularyReview)
      .mockResolvedValueOnce({
        data: {
          reviewEventId: "ev-1",
          vocabularyId: sampleReviewCard1.vocabularyId,
          rating: "good",
          state: "learning",
          intervalDays: 1,
          easeFactor: 2.5,
          repetitions: 1,
          lapses: 0,
          dueAt: "2026-12-04T03:00:00Z",
          schedulerVersion: "sm2-v1",
          reviewedAt: "2026-12-03T03:00:00Z",
          idempotentReplay: false,
        },
      })
      .mockResolvedValueOnce({
        data: {
          reviewEventId: "ev-2",
          vocabularyId: sampleReviewCard2.vocabularyId,
          rating: "easy",
          state: "review",
          intervalDays: 4,
          easeFactor: 2.65,
          repetitions: 1,
          lapses: 0,
          dueAt: "2026-12-07T03:00:00Z",
          schedulerVersion: "sm2-v1",
          reviewedAt: "2026-12-03T03:01:00Z",
          idempotentReplay: false,
        },
      });

    render(
      <MemoryRouter initialEntries={["/vocabulary/review"]}>
        <Routes>
          <Route path="/vocabulary/review" element={<VocabularyReviewPage />} />
        </Routes>
      </MemoryRouter>,
    );

    // Front hides meaning
    expect(await screen.findByText("invoice")).toBeTruthy();
    expect(screen.queryByText("hóa đơn")).toBeNull();

    // Flip reveals meaning, IPA, note, and 4 rating buttons
    fireEvent.click(screen.getByRole("button", { name: "Flip Card" }));
    expect(screen.getByText("hóa đơn")).toBeTruthy();
    expect(screen.getByText("/ˈɪn.vɔɪs/")).toBeTruthy();
    expect(screen.getByRole("button", { name: "Again" })).toBeTruthy();
    expect(screen.getByRole("button", { name: "Hard" })).toBeTruthy();
    expect(screen.getByRole("button", { name: "Good" })).toBeTruthy();
    expect(screen.getByRole("button", { name: "Easy" })).toBeTruthy();

    // Rate Good -> shows next schedule and advances to card 2 (missing optional fields)
    fireEvent.click(screen.getByRole("button", { name: "Good" }));
    expect(await screen.findByText("deadline")).toBeTruthy();
    expect(screen.getByTestId("next-schedule-feedback").textContent).toContain("1 day");

    // Flip card 2 (no IPA/context/note) and rate Easy -> session summary
    fireEvent.click(screen.getByRole("button", { name: "Flip Card" }));
    expect(screen.getByText("hạn chót")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Easy" }));

    const summary = await screen.findByTestId("vocab-review-summary");
    expect(within(summary).getByText("Review Session Summary")).toBeTruthy();
    const summaryBanner = within(summary).getByRole("status");
    expect(summaryBanner.childNodes).toHaveLength(1);
    expect(summaryBanner.textContent).toContain("deadline:");
    expect(screen.getByTestId("summary-good").textContent).toBe("1");
    expect(screen.getByTestId("summary-easy").textContent).toBe("1");
  });

  it("shows differentiated empty states for no saved words vs all caught up", async () => {
    vi.mocked(vocabApi.getReviewQueue).mockResolvedValueOnce({
      data: { dueCount: 0, totalSavedCount: 0, items: [] },
    });

    const { unmount } = render(
      <MemoryRouter initialEntries={["/vocabulary/review"]}>
        <Routes>
          <Route path="/vocabulary/review" element={<VocabularyReviewPage />} />
        </Routes>
      </MemoryRouter>,
    );
    expect(await screen.findByText("No saved words yet")).toBeTruthy();
    unmount();

    vi.mocked(vocabApi.getReviewQueue).mockResolvedValueOnce({
      data: { dueCount: 0, totalSavedCount: 4, items: [] },
    });

    render(
      <MemoryRouter initialEntries={["/vocabulary/review"]}>
        <Routes>
          <Route path="/vocabulary/review" element={<VocabularyReviewPage />} />
        </Routes>
      </MemoryRouter>,
    );
    expect(await screen.findByText("All caught up for today")).toBeTruthy();
  });

  it("shows error banner without advancing on failed submit and reuses the same reviewEventId on Retry", async () => {
    vi.mocked(vocabApi.getReviewQueue).mockResolvedValue({
      data: { dueCount: 1, totalSavedCount: 1, items: [sampleReviewCard1] },
    });
    vi.mocked(vocabApi.submitVocabularyReview)
      .mockRejectedValueOnce(new ApiError(500, "INTERNAL", "Temporary database error"))
      .mockResolvedValueOnce({
        data: {
          reviewEventId: "reused-id",
          vocabularyId: sampleReviewCard1.vocabularyId,
          rating: "hard",
          state: "learning",
          intervalDays: 1,
          easeFactor: 2.35,
          repetitions: 1,
          lapses: 0,
          dueAt: "2026-12-04T03:00:00Z",
          schedulerVersion: "sm2-v1",
          reviewedAt: "2026-12-03T03:00:00Z",
          idempotentReplay: false,
        },
      });

    render(
      <MemoryRouter initialEntries={["/vocabulary/review"]}>
        <Routes>
          <Route path="/vocabulary/review" element={<VocabularyReviewPage />} />
        </Routes>
      </MemoryRouter>,
    );

    expect(await screen.findByText("invoice")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Flip Card" }));
    fireEvent.click(screen.getByRole("button", { name: "Hard" }));

    // Error banner shown, card did NOT advance
    expect(await screen.findByText("Temporary database error")).toBeTruthy();
    expect(screen.getByText("invoice")).toBeTruthy();
    expect(screen.queryByTestId("vocab-review-summary")).toBeNull();

    // Retry reuses exact same reviewEventId
    fireEvent.click(screen.getByRole("button", { name: "Retry" }));
    await waitFor(() => {
      expect(screen.getByTestId("vocab-review-summary")).toBeTruthy();
    });

    expect(vocabApi.submitVocabularyReview).toHaveBeenCalledTimes(2);
    const firstCall = vi.mocked(vocabApi.submitVocabularyReview).mock.calls[0]?.[1];
    const secondCall = vi.mocked(vocabApi.submitVocabularyReview).mock.calls[1]?.[1];
    expect(firstCall?.reviewEventId).toBeTruthy();
    expect(secondCall?.reviewEventId).toBe(firstCall?.reviewEventId);
    expect(secondCall?.rating).toBe("hard");
  });

  it("persists completed review summary across F5/remount when dueCount is 0 and clears it on leaving", async () => {
    vi.mocked(vocabApi.getReviewQueue)
      .mockResolvedValueOnce({
        data: { dueCount: 2, totalSavedCount: 2, items: [sampleReviewCard1, sampleReviewCard2] },
      })
      .mockResolvedValueOnce({
        data: { dueCount: 0, totalSavedCount: 2, items: [] },
      })
      .mockResolvedValueOnce({
        data: { dueCount: 0, totalSavedCount: 2, items: [] },
      });
    vi.mocked(vocabApi.submitVocabularyReview)
      .mockResolvedValueOnce({
        data: {
          reviewEventId: "ev-reload-1",
          vocabularyId: sampleReviewCard1.vocabularyId,
          rating: "good",
          state: "learning",
          intervalDays: 1,
          easeFactor: 2.5,
          repetitions: 1,
          lapses: 0,
          dueAt: "2026-12-04T03:00:00Z",
          schedulerVersion: "sm2-v1",
          reviewedAt: "2026-12-03T03:00:00Z",
          idempotentReplay: false,
        },
      })
      .mockResolvedValueOnce({
        data: {
          reviewEventId: "ev-reload-2",
          vocabularyId: sampleReviewCard2.vocabularyId,
          rating: "easy",
          state: "review",
          intervalDays: 4,
          easeFactor: 2.65,
          repetitions: 1,
          lapses: 0,
          dueAt: "2026-12-07T03:00:00Z",
          schedulerVersion: "sm2-v1",
          reviewedAt: "2026-12-03T03:01:00Z",
          idempotentReplay: false,
        },
      });

    const renderReview = () => render(
      <MemoryRouter initialEntries={["/vocabulary/review"]}>
        <Routes>
          <Route path="/vocabulary/review" element={<VocabularyReviewPage />} />
          <Route path="/vocabulary" element={<p>Notebook Route</p>} />
        </Routes>
      </MemoryRouter>,
    );

    const first = renderReview();
    expect(await screen.findByText("invoice")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Flip Card" }));
    fireEvent.click(screen.getByRole("button", { name: "Good" }));

    expect(await screen.findByText("deadline")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Flip Card" }));
    fireEvent.click(screen.getByRole("button", { name: "Easy" }));

    expect(await screen.findByTestId("vocab-review-summary")).toBeTruthy();
    first.unmount();

    // Simulate F5 reload with dueCount: 0
    const reloaded = renderReview();
    const summary = await screen.findByTestId("vocab-review-summary");
    expect(screen.queryByTestId("vocab-review-empty")).toBeNull();
    expect(within(summary).getByText(/You reviewed/i).textContent).toContain("2 cards");
    expect(within(summary).getByTestId("summary-again").textContent).toBe("0");
    expect(within(summary).getByTestId("summary-hard").textContent).toBe("0");
    expect(within(summary).getByTestId("summary-good").textContent).toBe("1");
    expect(within(summary).getByTestId("summary-easy").textContent).toBe("1");
    expect(within(summary).getByRole("status").textContent).toContain("deadline:");
    expect(within(summary).getByRole("status").textContent).toContain("4 days");

    // Leaving via Back to Notebook clears stored summary
    fireEvent.click(within(summary).getByRole("link", { name: "Back to Notebook" }));
    expect(await screen.findByText("Notebook Route")).toBeTruthy();
    expect(sessionStorage.getItem("littlebird:vocab-review-summary")).toBeNull();
    reloaded.unmount();

    // Subsequent visit with no due cards shows "All caught up"
    const nextVisit = renderReview();
    expect(await screen.findByText("All caught up for today")).toBeTruthy();
    expect(screen.queryByTestId("vocab-review-summary")).toBeNull();
    nextVisit.unmount();
  });

  it("clears stale stored summary when new due cards exist", async () => {
    sessionStorage.setItem("littlebird:vocab-review-summary", JSON.stringify({
      reviewedCount: 3,
      ratingCounts: { again: 1, hard: 0, good: 2, easy: 0 },
      lastScheduleFeedback: { word: "old", summary: "Next review in 1 day" },
      completedAt: "2026-12-03T03:00:00Z",
    }));
    vi.mocked(vocabApi.getReviewQueue).mockResolvedValueOnce({
      data: { dueCount: 1, totalSavedCount: 3, items: [sampleReviewCard1] },
    });

    render(
      <MemoryRouter initialEntries={["/vocabulary/review"]}>
        <Routes>
          <Route path="/vocabulary/review" element={<VocabularyReviewPage />} />
        </Routes>
      </MemoryRouter>,
    );

    expect(await screen.findByTestId("vocab-flashcard")).toBeTruthy();
    expect(screen.getByText("invoice")).toBeTruthy();
    expect(screen.queryByTestId("vocab-review-summary")).toBeNull();
    expect(sessionStorage.getItem("littlebird:vocab-review-summary")).toBeNull();
  });

  it("falls back safely to All caught up when stored review summary is corrupt or invalid", async () => {
    sessionStorage.setItem("littlebird:vocab-review-summary", "{not-valid-json");
    vi.mocked(vocabApi.getReviewQueue).mockResolvedValueOnce({
      data: { dueCount: 0, totalSavedCount: 3, items: [] },
    });

    const first = render(
      <MemoryRouter initialEntries={["/vocabulary/review"]}>
        <Routes>
          <Route path="/vocabulary/review" element={<VocabularyReviewPage />} />
        </Routes>
      </MemoryRouter>,
    );

    expect(await screen.findByText("All caught up for today")).toBeTruthy();
    expect(screen.queryByTestId("vocab-review-summary")).toBeNull();
    expect(sessionStorage.getItem("littlebird:vocab-review-summary")).toBeNull();
    first.unmount();

    sessionStorage.setItem("littlebird:vocab-review-summary", JSON.stringify({
      reviewedCount: 0,
      ratingCounts: { again: 0, hard: 0, good: 0, easy: 0 },
      lastScheduleFeedback: null,
      completedAt: "2026-12-03T03:00:00Z",
    }));
    vi.mocked(vocabApi.getReviewQueue).mockResolvedValueOnce({
      data: { dueCount: 0, totalSavedCount: 3, items: [] },
    });

    render(
      <MemoryRouter initialEntries={["/vocabulary/review"]}>
        <Routes>
          <Route path="/vocabulary/review" element={<VocabularyReviewPage />} />
        </Routes>
      </MemoryRouter>,
    );

    expect(await screen.findByText("All caught up for today")).toBeTruthy();
    expect(screen.queryByTestId("vocab-review-summary")).toBeNull();
  });
});
