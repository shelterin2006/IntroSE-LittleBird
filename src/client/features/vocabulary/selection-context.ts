export interface SelectionVocabularyContext {
  word?: string;
  sentence?: string;
}

const BLOCK_TAGS = new Set([
  "P", "LI", "DD", "DT", "BLOCKQUOTE", "ARTICLE", "SECTION", "DIV",
  "TD", "TH", "PRE", "H1", "H2", "H3", "H4", "H5", "H6",
]);

function findTextContainer(node: Node | null): Node | null {
  let current: Node | null = node;
  while (current) {
    if (current.nodeType === Node.ELEMENT_NODE) {
      const tag = (current as Element).tagName.toUpperCase();
      if (BLOCK_TAGS.has(tag)) {
        return current;
      }
    }
    current = current.parentNode;
  }
  return node;
}

/**
 * Extracts the containing sentence from a block of text around a target substring.
 */
export function extractContainingSentence(containerText: string, selectedText: string): string | undefined {
  const normalizedContainer = containerText.replace(/\s+/g, " ").trim();
  const normalizedTarget = selectedText.replace(/\s+/g, " ").trim();
  if (!normalizedContainer || !normalizedTarget) return undefined;

  const lowerContainer = normalizedContainer.toLowerCase();
  const lowerTarget = normalizedTarget.toLowerCase();
  const matchIdx = lowerContainer.indexOf(lowerTarget);
  if (matchIdx === -1) return undefined;

  // Walk backwards to the previous sentence boundary (. ! ? or start of text).
  let start = 0;
  for (let i = matchIdx - 1; i >= 0; i--) {
    const ch = normalizedContainer[i];
    const nextCh = normalizedContainer[i + 1];
    if ((ch === "." || ch === "!" || ch === "?") && (nextCh === undefined || /\s/.test(nextCh))) {
      start = i + 1;
      break;
    }
  }

  // Walk forwards to the next sentence boundary (. ! ? or end of text).
  let end = normalizedContainer.length;
  for (let i = matchIdx + normalizedTarget.length; i < normalizedContainer.length; i++) {
    const ch = normalizedContainer[i];
    if (ch === "." || ch === "!" || ch === "?") {
      end = i + 1;
      break;
    }
  }

  const sentence = normalizedContainer.slice(start, end).trim();
  return sentence || undefined;
}

/**
 * Extracts the selected word and its actual containing sentence from the active DOM Selection
 * (e.g., when a learner highlights a word inside a reading passage or transcript).
 */
export function extractSelectionContext(selection?: Selection | null): SelectionVocabularyContext {
  const sel = selection !== undefined ? selection : (typeof window !== "undefined" ? window.getSelection() : null);
  if (!sel || sel.rangeCount === 0) return {};

  const word = sel.toString().trim();
  if (!word) return {};

  const container = findTextContainer(sel.anchorNode);
  const containerText = container?.textContent ?? "";
  const sentence = extractContainingSentence(containerText, word);

  return { word, sentence };
}
