import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { ReadOnlyTeachingsPanel } from "./ReadOnlyTeachingsPanel";
import type { Teaching } from "./types";

const SAMPLE_TEACHINGS: Teaching[] = [
  {
    id: "t-1",
    lessonId: "l-1",
    kind: "grammar",
    title: "Subject-Verb Agreement",
    body: "Ignore prepositional phrases between subject and verb.",
    displayPhase: "before",
    position: 1,
  },
  {
    id: "t-2",
    lessonId: "l-1",
    kind: "tips_tricks",
    title: "Fast Elimination Tip",
    body: "Check verb tense markers first.",
    displayPhase: "both",
    position: 2,
  },
];

describe("ReadOnlyTeachingsPanel", () => {
  it("renders all teachings read-only for a published lesson without mutation buttons", () => {
    render(<ReadOnlyTeachingsPanel status="published" teachings={SAMPLE_TEACHINGS} />);

    expect(screen.getByRole("heading", { name: "Teachings (2)" })).toBeTruthy();
    expect(screen.getByText(/Subject-Verb Agreement/)).toBeTruthy();
    expect(screen.getByText(/Ignore prepositional phrases/)).toBeTruthy();
    expect(screen.getByText(/Fast Elimination Tip/)).toBeTruthy();
    expect(screen.getByText(/Archive this lesson to immediately remove these teachings from learners and Birdie RAG/)).toBeTruthy();
    expect(screen.queryByRole("button")).toBeNull();
  });

  it("renders archived guidance and empty state cleanly", () => {
    render(<ReadOnlyTeachingsPanel status="archived" teachings={[]} />);

    expect(screen.getByRole("heading", { name: "Teachings (0)" })).toBeTruthy();
    expect(screen.getByText(/Archived teachings are read-only and excluded from learners and Birdie RAG/)).toBeTruthy();
    expect(screen.getByText("No teachings attached to this lesson.")).toBeTruthy();
  });

  it("shows error banner when teachings fail to load", () => {
    render(<ReadOnlyTeachingsPanel status="published" teachings={[]} error="Could not load teachings." />);

    expect(screen.getByText("Could not load teachings.")).toBeTruthy();
  });
});
