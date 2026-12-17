export interface SectorActivityItem {
  lessonId: string;
  placementId?: string;
  slug?: string;
  title: string;
  kind: "teaching" | "question";
}

const libraryTitleOrder = new Intl.Collator("en", { numeric: true });
const teachingTestSlug = /^s5-p[1-7]-t(\d+)(?:-|$)/i;
const testTitle = /\btest\s*(\d+)\b/i;

function testNumber(title: string, slug?: string): number | undefined {
  const match = (slug && teachingTestSlug.exec(slug)) || testTitle.exec(title);
  return match ? Number(match[1]) : undefined;
}

export function selectRelevantUnplacedActivities(
  unplaced: readonly SectorActivityItem[],
  upcomingTitle: string | undefined,
): SectorActivityItem[] {
  const practice = unplaced
    .filter((item) => item.kind === "question")
    .sort((a, b) => libraryTitleOrder.compare(a.title, b.title));
  const teachings = unplaced.filter((item) => item.kind === "teaching");
  const upcomingTest = upcomingTitle ? testNumber(upcomingTitle) : undefined;
  const matching = upcomingTest === undefined
    ? []
    : teachings.filter((item) => testNumber(item.title, item.slug) === upcomingTest);
  const guides = matching.length > 0
    ? matching
    : teachings.filter((item) => testNumber(item.title, item.slug) === undefined);
  return [...practice, ...guides];
}
