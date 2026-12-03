import { useEffect, useState, type FormEvent } from "react";
import { ApiError, describeError } from "../../shared/api";
import { StatusBanner } from "../../shared/status-banner";
import { saveVocabulary } from "./api";
import { lookupStaticGlossary, suggestWordFromContext } from "./static-glossary";
import type { VocabularyItem, VocabularyPrefill } from "./types";
import { validateSaveVocabularyForm } from "./validation";

const PARTS_OF_SPEECH = ["noun", "verb", "adjective", "adverb", "phrase", "preposition", "other"] as const;

interface Props {
  open: boolean;
  prefill: VocabularyPrefill;
  onClose: () => void;
  onSaved?: (item: VocabularyItem) => void;
}

export function SaveVocabularyModal({ open, prefill, onClose, onSaved }: Props) {
  const suggested = prefill.word
    ? lookupStaticGlossary(prefill.word)
    : suggestWordFromContext(prefill.contextText);

  const [word, setWord] = useState(prefill.word ?? suggested?.word ?? "");
  const [partOfSpeech, setPartOfSpeech] = useState(prefill.partOfSpeech ?? suggested?.partOfSpeech ?? "noun");
  const [meaningVi, setMeaningVi] = useState(prefill.meaningVi ?? suggested?.meaningVi ?? "");
  const [ipa, setIpa] = useState(prefill.ipa ?? suggested?.ipa ?? "");
  const [definitionEn, setDefinitionEn] = useState(prefill.definitionEn ?? suggested?.definitionEn ?? "");
  const [note, setNote] = useState("");
  const [contextText, setContextText] = useState(prefill.contextText);
  const [fieldErrors, setFieldErrors] = useState<Record<string, string>>({});
  const [submitError, setSubmitError] = useState("");
  const [duplicateInfo, setDuplicateInfo] = useState<{ word: string; meaningVi: string } | null>(null);
  const [saving, setSaving] = useState(false);
  const [dirtyFields, setDirtyFields] = useState<{
    partOfSpeech: boolean;
    meaningVi: boolean;
    ipa: boolean;
    definitionEn: boolean;
  }>({
    partOfSpeech: Boolean(prefill.partOfSpeech),
    meaningVi: Boolean(prefill.meaningVi),
    ipa: Boolean(prefill.ipa),
    definitionEn: Boolean(prefill.definitionEn),
  });

  useEffect(() => {
    if (!open) return;
    const match = prefill.word
      ? lookupStaticGlossary(prefill.word)
      : suggestWordFromContext(prefill.contextText);
    setWord(prefill.word ?? match?.word ?? "");
    setPartOfSpeech(prefill.partOfSpeech ?? match?.partOfSpeech ?? "noun");
    setMeaningVi(prefill.meaningVi ?? match?.meaningVi ?? "");
    setIpa(prefill.ipa ?? match?.ipa ?? "");
    setDefinitionEn(prefill.definitionEn ?? match?.definitionEn ?? "");
    setNote("");
    setContextText(prefill.contextText);
    setFieldErrors({});
    setSubmitError("");
    setDuplicateInfo(null);
    setSaving(false);
    setDirtyFields({
      partOfSpeech: Boolean(prefill.partOfSpeech),
      meaningVi: Boolean(prefill.meaningVi),
      ipa: Boolean(prefill.ipa),
      definitionEn: Boolean(prefill.definitionEn),
    });
  }, [open, prefill]);

  useEffect(() => {
    if (!open) return;
    function onKeyDown(event: KeyboardEvent) {
      if (event.key === "Escape" && !saving) onClose();
    }
    window.addEventListener("keydown", onKeyDown);
    return () => window.removeEventListener("keydown", onKeyDown);
  }, [open, saving, onClose]);

  if (!open) return null;

  function handleWordChange(nextWord: string) {
    setWord(nextWord);
    setDuplicateInfo(null);
    const match = lookupStaticGlossary(nextWord);
    if (match) {
      if (!dirtyFields.meaningVi) setMeaningVi(match.meaningVi);
      if (!dirtyFields.ipa) setIpa(match.ipa);
      if (!dirtyFields.definitionEn) setDefinitionEn(match.definitionEn);
      if (!dirtyFields.partOfSpeech) setPartOfSpeech(match.partOfSpeech);
    } else {
      if (!dirtyFields.meaningVi) setMeaningVi("");
      if (!dirtyFields.ipa) setIpa("");
      if (!dirtyFields.definitionEn) setDefinitionEn("");
      if (!dirtyFields.partOfSpeech) setPartOfSpeech("noun");
    }
  }

  async function handleSubmit(event: FormEvent) {
    event.preventDefault();
    setSubmitError("");
    setDuplicateInfo(null);

    const payload = {
      word,
      partOfSpeech,
      meaningVi,
      ipa: ipa.trim() || undefined,
      definitionEn: definitionEn.trim() || undefined,
      note: note.trim() || undefined,
      context: {
        attemptId: prefill.attemptId || undefined,
        lessonId: prefill.lessonId || undefined,
        questionId: prefill.questionId || undefined,
        sourceType: prefill.sourceType ?? "lesson",
        contextText: contextText.trim(),
        lessonTitle: prefill.lessonTitle,
        toeicPart: prefill.toeicPart,
      },
    };

    const errors = validateSaveVocabularyForm(payload);
    if (Object.keys(errors).length > 0) {
      setFieldErrors(errors);
      return;
    }

    setFieldErrors({});
    setSaving(true);
    try {
      const response = await saveVocabulary(payload);
      onSaved?.(response.data);
      onClose();
    } catch (error) {
      if (error instanceof ApiError && error.status === 409) {
        setDuplicateInfo({
          word: error.fields.word || word.trim(),
          meaningVi: error.fields.meaningVi || meaningVi.trim(),
        });
        setSubmitError(error.message || "This word is already saved in your Vocabulary Notebook.");
      } else if (error instanceof ApiError && error.status === 422 && Object.keys(error.fields).length > 0) {
        setFieldErrors(error.fields);
        setSubmitError(error.message);
      } else {
        setSubmitError(describeError(error));
      }
    } finally {
      setSaving(false);
    }
  }

  const skillClass = prefill.toeicPart <= 4 ? "vocab-badge-listening" : "vocab-badge-reading";

  return (
    <div className="vocab-modal-backdrop" role="presentation" onClick={(e) => { if (e.target === e.currentTarget && !saving) onClose(); }}>
      <div className="vocab-modal card" role="dialog" aria-modal="true" aria-labelledby="save-vocab-title">
        <div className="vocab-modal-head">
          <div>
            <p className="xs gold">MEMORY CHIP · SAVE VOCABULARY</p>
            <h2 className="d d-md" id="save-vocab-title">Save Word to Notebook</h2>
          </div>
          <button className="cb sm" type="button" onClick={onClose} disabled={saving} aria-label="Close save vocabulary dialog">Close</button>
        </div>

        <div className="vocab-context-preview">
          <div className="hstack vocab-context-badges">
            <span className={`chip ${skillClass}`}>Part {prefill.toeicPart}</span>
            <span className="sm">{prefill.lessonTitle}</span>
          </div>
          <p className="xs mute">Offline glossary lookup only — enter or refine the Vietnamese meaning and personal note below.</p>
        </div>

        {submitError && (
          <StatusBanner kind="error">
            <p>{submitError}</p>
            {duplicateInfo && (
              <p className="sm">
                Existing entry: <strong>{duplicateInfo.word}</strong> — {duplicateInfo.meaningVi}
              </p>
            )}
          </StatusBanner>
        )}

        <form className="vocab-form" onSubmit={(e) => void handleSubmit(e)} noValidate>
          <div className="vocab-form-row">
            <div className="field">
              <label htmlFor="vocab-word">Word / Phrase *</label>
              <input
                id="vocab-word"
                name="word"
                type="text"
                value={word}
                onChange={(e) => handleWordChange(e.target.value)}
                placeholder="e.g. invoice, reimburse"
                aria-invalid={Boolean(fieldErrors.word)}
                autoFocus
              />
              {fieldErrors.word && <span className="field-error" role="alert">{fieldErrors.word}</span>}
            </div>

            <div className="field">
              <label htmlFor="vocab-pos">Part of Speech *</label>
              <select
                id="vocab-pos"
                name="partOfSpeech"
                value={partOfSpeech}
                onChange={(e) => {
                  setPartOfSpeech(e.target.value);
                  setDirtyFields((prev) => ({ ...prev, partOfSpeech: true }));
                }}
                aria-invalid={Boolean(fieldErrors.partOfSpeech)}
              >
                {PARTS_OF_SPEECH.map((pos) => (
                  <option key={pos} value={pos}>{pos}</option>
                ))}
              </select>
              {fieldErrors.partOfSpeech && <span className="field-error" role="alert">{fieldErrors.partOfSpeech}</span>}
            </div>
          </div>

          <div className="field">
            <label htmlFor="vocab-meaning">Vietnamese Meaning *</label>
            <input
              id="vocab-meaning"
              name="meaningVi"
              type="text"
              value={meaningVi}
              onChange={(e) => {
                setMeaningVi(e.target.value);
                setDirtyFields((prev) => ({ ...prev, meaningVi: e.target.value.trim().length > 0 }));
              }}
              placeholder="Ví dụ: hóa đơn, hoàn tiền"
              aria-invalid={Boolean(fieldErrors.meaningVi)}
            />
            {fieldErrors.meaningVi && <span className="field-error" role="alert">{fieldErrors.meaningVi}</span>}
          </div>

          <div className="field">
            <label htmlFor="vocab-context">Source Sentence / Context *</label>
            {!contextText.trim() && (
              <p className="xs mute" role="note">Missing source sentence — enter the original sentence where this word appeared.</p>
            )}
            <textarea
              id="vocab-context"
              name="contextText"
              rows={2}
              value={contextText}
              onChange={(e) => setContextText(e.target.value)}
              aria-invalid={Boolean(fieldErrors.contextText)}
            />
            {fieldErrors.contextText && <span className="field-error" role="alert">{fieldErrors.contextText}</span>}
          </div>

          <div className="field">
            <label htmlFor="vocab-note">Personal Note (optional)</label>
            <textarea
              id="vocab-note"
              name="note"
              rows={2}
              value={note}
              onChange={(e) => setNote(e.target.value)}
              placeholder="Ghi chú cách nhớ hoặc cụm từ hay gặp..."
              aria-invalid={Boolean(fieldErrors.note)}
            />
            {fieldErrors.note && <span className="field-error" role="alert">{fieldErrors.note}</span>}
          </div>

          <div className="vocab-modal-actions">
            <button className="cb sm" type="button" onClick={onClose} disabled={saving}>Cancel</button>
            <button className="cb gold" type="submit" disabled={saving}>
              {saving ? "Saving…" : "Save to Notebook"}
            </button>
          </div>
        </form>
      </div>
    </div>
  );
}
