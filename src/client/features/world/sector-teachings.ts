export interface SectorActivityItem {
  lessonId: string;
  placementId?: string;
  title: string;
  kind: "teaching" | "question";
}

const TEST_NUMBER_PATTERN = /\btest\s*0*(\d+)\b/i;
const NUMERIC_TITLE_COLLATOR = new Intl.Collator("en", { numeric: true, sensitivity: "base" });

export function compareNumericTitle(a: string, b: string): number {
  const cmp = NUMERIC_TITLE_COLLATOR.compare(a.trim(), b.trim());
  if (cmp !== 0) return cmp;
  return a.localeCompare(b);
}

function extractTestNumber(title: string): number | null {
  const match = TEST_NUMBER_PATTERN.exec(title);
  if (!match?.[1]) return null;
  const num = Number.parseInt(match[1], 10);
  return Number.isFinite(num) && num > 0 ? num : null;
}

/**
 * Filters unplaced sector activities so a sector/tower only displays the Teaching & Tips
 * guide(s) relevant to the upcoming test(s) instead of dumping all guides for the part.
 * Non-teaching unplaced practice lessons are always preserved in natural numeric title order.
 */
export function selectRelevantUnplacedActivities<T extends SectorActivityItem>(
  unplaced: readonly T[],
  upcomingLessons: readonly { id: string; title: string }[],
): T[] {
  const nonTeaching = unplaced
    .filter((item) => item.kind !== "teaching")
    .sort((a, b) => compareNumericTitle(a.title, b.title) || a.lessonId.localeCompare(b.lessonId));
  const teachings = unplaced
    .filter((item) => item.kind === "teaching")
    .sort((a, b) => compareNumericTitle(a.title, b.title) || a.lessonId.localeCompare(b.lessonId));
  if (teachings.length <= 1) return [...nonTeaching, ...teachings];

  const upcomingTests = upcomingLessons
    .map((lesson) => extractTestNumber(lesson.title))
    .filter((num): num is number => num !== null);

  if (upcomingTests.length > 0) {
    const testSet = new Set(upcomingTests);
    const exactMatches = teachings.filter((item) => {
      const num = extractTestNumber(item.title);
      return num !== null && testSet.has(num);
    });
    if (exactMatches.length > 0) {
      return [...nonTeaching, ...exactMatches];
    }

    const general = teachings.filter((item) => extractTestNumber(item.title) === null);
    const pool = general.length > 0 ? general : teachings;
    const primaryTest = upcomingTests[0]!;
    const picked = pool[(primaryTest - 1) % pool.length]!;
    return [...nonTeaching, picked];
  }

  return [...nonTeaching, teachings[0]!];
}
