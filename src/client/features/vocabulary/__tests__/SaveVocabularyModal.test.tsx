import { cleanup, fireEvent, render, screen, waitFor } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { SaveVocabularyModal } from "../SaveVocabularyModal";
import { extractContainingSentence } from "../selection-context";
import * as api from "../api";

describe("SaveVocabularyModal autofill & selection context", () => {
  afterEach(() => {
    cleanup();
    vi.restoreAllMocks();
  });

  it("updates autofilled metadata when switching between two glossary words and clears on unknown word", async () => {
    const saveSpy = vi.spyOn(api, "saveVocabulary").mockResolvedValue({
      data: {
        vocabularyId: "10000000-0000-4000-8000-000000000001",
        word: "reimburse",
        normalizedWord: "reimburse",
        partOfSpeech: "verb",
        senseKey: "",
        meaningVi: "hoàn tiền, bồi hoàn",
        definitionEn: "To repay a person who has spent money on business expenses.",
        ipa: "/ˌriː.ɪmˈbɜːrs/",
        exampleEn: "",
        exampleVi: "",
        note: "",
        state: "new",
        savedAt: "2026-12-03T00:00:00Z",
      },
    });

    render(
      <SaveVocabularyModal
        open={true}
        prefill={{
          word: "invoice",
          lessonId: "20000000-0000-4000-8000-000000000007",
          sourceType: "lesson",
          lessonTitle: "Business Travel",
          toeicPart: 7,
          contextText: "Please submit the invoice to accounting.",
        }}
        onClose={vi.fn()}
      />,
    );

    const wordInput = screen.getByLabelText(/Word \/ Phrase/i) as HTMLInputElement;
    const posSelect = screen.getByLabelText(/Part of Speech/i) as HTMLSelectElement;
    const meaningInput = screen.getByLabelText(/Vietnamese Meaning/i) as HTMLInputElement;

    expect(wordInput.value).toBe("invoice");
    expect(posSelect.value).toBe("noun");
    expect(meaningInput.value).toContain("hóa đơn");

    // Switch to another glossary word: autofilled fields must update, not stay stale.
    fireEvent.change(wordInput, { target: { value: "reimburse" } });
    expect(posSelect.value).toBe("verb");
    expect(meaningInput.value).toContain("hoàn tiền");

    // Switch to a non-glossary word: stale autofill must be cleared.
    fireEvent.change(wordInput, { target: { value: "unlistedword" } });
    expect(meaningInput.value).toBe("");
    expect(posSelect.value).toBe("noun");

    // Switch back to reimburse and submit to verify ipa/definitionEn were updated (not invoice's).
    fireEvent.change(wordInput, { target: { value: "reimburse" } });
    fireEvent.click(screen.getByRole("button", { name: /Save to Notebook/i }));

    await waitFor(() => expect(saveSpy).toHaveBeenCalledTimes(1));
    const submitted = saveSpy.mock.calls[0]?.[0];
    expect(submitted).toBeDefined();
    expect(submitted!.word).toBe("reimburse");
    expect(submitted!.partOfSpeech).toBe("verb");
    expect(submitted!.ipa).toContain("riː");
    expect(submitted!.definitionEn?.toLowerCase()).toContain("pay back");
  });

  it("preserves manual user edits when changing the lookup word", () => {
    render(
      <SaveVocabularyModal
        open={true}
        prefill={{
          word: "invoice",
          lessonTitle: "Finance",
          toeicPart: 7,
          contextText: "The invoice is due Friday.",
        }}
        onClose={vi.fn()}
      />,
    );

    const wordInput = screen.getByLabelText(/Word \/ Phrase/i) as HTMLInputElement;
    const meaningInput = screen.getByLabelText(/Vietnamese Meaning/i) as HTMLInputElement;

    // User manually enters a custom meaning.
    fireEvent.change(meaningInput, { target: { value: "nghĩa tự nhập của tôi" } });
    // Switching to another glossary word must NOT overwrite the manual edit.
    fireEvent.change(wordInput, { target: { value: "reimburse" } });
    expect(meaningInput.value).toBe("nghĩa tự nhập của tôi");
  });

  it("extracts the exact containing sentence from a multi-sentence reading passage", () => {
    const passage = "Welcome to the annual conference. Please submit your reimbursement form by Friday! Thank you for attending.";
    expect(extractContainingSentence(passage, "reimbursement")).toBe(
      "Please submit your reimbursement form by Friday!",
    );
  });
});
