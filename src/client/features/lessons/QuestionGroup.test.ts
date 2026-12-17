import { describe, expect, it } from "vitest";
import { orderedGroupResources } from "./QuestionGroup";
import type { QuestionGroup } from "./types";

function makeGroup(toeicPart: number, resources: QuestionGroup["resources"]): QuestionGroup {
  return {
    id: `g-${toeicPart}`,
    version: 1,
    toeicPart,
    format: toeicPart === 6 ? "TEXT_COMPLETION" : toeicPart === 7 ? "SINGLE_PASSAGE" : "CONVERSATION",
    convention: "standard",
    position: 1,
    resources,
    questions: [],
  };
}

describe("orderedGroupResources", () => {
  it("hides passage/document text when Part 6 (fill-in-the-blank) has a graphic image", () => {
    const group = makeGroup(6, [
      { id: "p-1", version: 1, kind: "passage", role: "passage", order: 1, accessRef: "/p1" },
      { id: "img-1", version: 1, kind: "graphic", role: "source page", order: 2, accessRef: "/img1" },
    ]);
    expect(orderedGroupResources(group).map((r) => r.id)).toEqual(["img-1"]);
  });

  it("hides passage/document text when Part 7 (reading) has graphic images", () => {
    const group = makeGroup(7, [
      { id: "img-1", version: 1, kind: "graphic", role: "source page", order: 1, accessRef: "/img1" },
      { id: "doc-1", version: 1, kind: "document", role: "document 1", order: 2, accessRef: "/doc1" },
      { id: "img-2", version: 1, kind: "graphic", role: "source page", order: 3, accessRef: "/img2" },
    ]);
    expect(orderedGroupResources(group).map((r) => r.id)).toEqual(["img-1", "img-2"]);
  });

  it("keeps passage/document text when Part 6/7 has no image", () => {
    const group = makeGroup(7, [
      { id: "doc-1", version: 1, kind: "document", role: "document 1", order: 1, accessRef: "/doc1" },
    ]);
    expect(orderedGroupResources(group).map((r) => r.id)).toEqual(["doc-1"]);
  });

  it("keeps all resources on Listening parts", () => {
    const group = makeGroup(3, [
      { id: "aud-1", version: 1, kind: "audio", role: "conversation", order: 1, accessRef: "/aud1" },
      { id: "img-1", version: 1, kind: "graphic", role: "chart", order: 2, accessRef: "/img1" },
    ]);
    expect(orderedGroupResources(group).map((r) => r.id)).toEqual(["aud-1", "img-1"]);
  });
});
