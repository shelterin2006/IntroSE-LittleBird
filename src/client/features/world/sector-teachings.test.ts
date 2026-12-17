import { describe, expect, it } from "vitest";
import { selectRelevantUnplacedActivities, type SectorActivityItem } from "./sector-teachings";

const teaching = (id: string, title: string, slug?: string): SectorActivityItem => ({
  lessonId: id,
  title,
  slug,
  kind: "teaching",
});

const question = (id: string, title: string): SectorActivityItem => ({
  lessonId: id,
  title,
  kind: "question",
});

describe("selectRelevantUnplacedActivities", () => {
  it("matches seeded guides by their test slug and authored guides by title", () => {
    const activities = [
      teaching("t4", "Office & Meeting Room Scenes", "s5-p1-t04-office"),
      teaching("t10", "TOEIC Part 1 (Test 10): Outdoor Streets"),
      teaching("general", "TOEIC Part 1: Photograph Description"),
      question("legacy", "Published practice"),
    ];

    expect(selectRelevantUnplacedActivities(activities, "ETS 2024 — Test 4 · Part 1")
      .map((item) => item.lessonId)).toEqual(["legacy", "t4"]);
    expect(selectRelevantUnplacedActivities(activities, "ETS 2024 — Test 10 · Part 1")
      .map((item) => item.lessonId)).toEqual(["legacy", "t10"]);
  });

  it("keeps general guides when a matching test guide is unavailable", () => {
    const wrongTest = teaching("t1", "Guide", "s5-p5-t01-guide");
    const general = teaching("general", "Word Forms");
    expect(selectRelevantUnplacedActivities([wrongTest, general], "Test 2")).toEqual([general]);
    expect(selectRelevantUnplacedActivities([wrongTest], "Test 2")).toEqual([]);
    expect(selectRelevantUnplacedActivities([wrongTest, general], undefined)).toEqual([general]);
    expect(selectRelevantUnplacedActivities([], undefined)).toEqual([]);
  });

  it("orders unplaced practice by numeric title without mutating the input", () => {
    const titles = [1, 10, 2, 3, 4, 5, 6, 7, 8, 9];
    const activities = titles.map((test) => question(String(test), `ETS 2024 — Test ${test} · Part 5`));
    expect(selectRelevantUnplacedActivities(activities, undefined).map((item) => Number(item.lessonId)))
      .toEqual([1, 2, 3, 4, 5, 6, 7, 8, 9, 10]);
    expect(activities.map((item) => Number(item.lessonId))).toEqual(titles);
  });
});
