import { describe, expect, it } from "vitest";
import { selectRelevantUnplacedActivities, type SectorActivityItem } from "./sector-teachings";

const teaching = (id: string, title: string): SectorActivityItem => ({
  lessonId: id,
  title,
  kind: "teaching",
});

const question = (id: string, title: string): SectorActivityItem => ({
  lessonId: id,
  title,
  kind: "question",
});

describe("selectRelevantUnplacedActivities", () => {
  it("shows only the teaching explicitly matching the upcoming test number", () => {
    const unplaced: SectorActivityItem[] = [
      teaching("t4", "TOEIC Part 1 (Test 04): Office & Meeting Room Scenes"),
      teaching("t5", "TOEIC Part 1 (Test 05): Outdoor Streets"),
      teaching("t6", "TOEIC Part 1 (Test 06): Dining & Shopping"),
      teaching("g1", "TOEIC Part 1 Teaching: Photograph Description"),
    ];

    const result = selectRelevantUnplacedActivities(unplaced, [
      { id: "l4", title: "ETS 2024 — Test 4 · Part 1" },
    ]);

    expect(result.map((item) => item.lessonId)).toEqual(["t4"]);
  });

  it("filters out teachings tagged for other tests and shows one matching guide for the upcoming test", () => {
    const unplaced: SectorActivityItem[] = [
      teaching("t4", "TOEIC Part 1 (Test 04): Office & Meeting Room Scenes"),
      teaching("t5", "TOEIC Part 1 (Test 05): Outdoor Streets"),
      teaching("g1", "TOEIC Part 1 Teaching: Photograph Description"),
      teaching("g2", "TOEIC Part 1 Teaching: Similar-Sounding Word Traps"),
      teaching("g3", "TOEIC Part 1 Teaching: Spatial Prepositions & Objects"),
    ];

    const result = selectRelevantUnplacedActivities(unplaced, [
      { id: "l2", title: "ETS 2024 — Test 2 · Part 1" },
    ]);

    expect(result).toHaveLength(1);
    expect(result[0]?.lessonId).toBe("g2");
  });

  it("shows only one focused teaching when many unnumbered guides exist for a test", () => {
    const unplaced: SectorActivityItem[] = Array.from({ length: 10 }, (_, i) =>
      teaching(`guide-${i + 1}`, `TOEIC Part 1 Guide ${i + 1}`),
    );

    const result = selectRelevantUnplacedActivities(unplaced, [
      { id: "l3", title: "ETS 2024 — Test 3 · Part 1" },
    ]);

    expect(result).toHaveLength(1);
    expect(result[0]?.lessonId).toBe("guide-3");
  });

  it("preserves non-teaching unplaced practice lessons alongside the matched teaching", () => {
    const unplaced: SectorActivityItem[] = [
      question("legacy-5", "Published sentence completion"),
      teaching("g1", "TOEIC Part 5 Guide 1"),
      teaching("g2", "TOEIC Part 5 Guide 2"),
    ];

    const result = selectRelevantUnplacedActivities(unplaced, [
      { id: "l1", title: "ETS 2024 — Test 1 · Part 5" },
    ]);

    expect(result.map((item) => item.lessonId)).toEqual(["legacy-5", "g1"]);
  });

  it("handles empty inputs safely", () => {
    expect(selectRelevantUnplacedActivities([], [{ id: "l1", title: "Test 1" }])).toEqual([]);
    expect(selectRelevantUnplacedActivities([teaching("g1", "Guide 1"), teaching("g2", "Guide 2")], [])).toHaveLength(1);
  });

  it("FG06-17: sorts Test 1–10 unplaced practice lessons in numeric order (Test 2 before Test 10)", () => {
    const lexOrder = [1, 10, 2, 3, 4, 5, 6, 7, 8, 9].map((n) =>
      question(`ets-t${n}-p5`, `ETS 2024 Test ${n} · Part 5`),
    );

    const result = selectRelevantUnplacedActivities(lexOrder, []);
    expect(result.map((item) => item.title)).toEqual(
      [1, 2, 3, 4, 5, 6, 7, 8, 9, 10].map((n) => `ETS 2024 Test ${n} · Part 5`),
    );
  });
});
