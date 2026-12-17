import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { AdminLessonTutorialDialog } from "./AdminLessonTutorialDialog";

describe("AdminLessonTutorialDialog", () => {
  afterEach(() => cleanup());

  it("walks through all 5 authoring steps and closes on final CTA or Escape", () => {
    const onClose = vi.fn();
    render(<AdminLessonTutorialDialog open={true} onClose={onClose} />);

    expect(screen.getByRole("dialog")).toBeTruthy();
    expect(screen.getByText("Step 1 / 5")).toBeTruthy();
    expect(screen.getByText("Set Up Lesson Info")).toBeTruthy();

    fireEvent.click(screen.getByRole("button", { name: /Next step/ }));
    expect(screen.getByText("Step 2 / 5")).toBeTruthy();
    expect(screen.getByText("Author Questions")).toBeTruthy();

    fireEvent.click(screen.getByRole("tab", { name: "5" }));
    expect(screen.getByText("Step 5 / 5")).toBeTruthy();
    expect(screen.getByText("Assign Placement & Publish")).toBeTruthy();

    fireEvent.click(screen.getByRole("button", { name: /Got it, start authoring/ }));
    expect(onClose).toHaveBeenCalledTimes(1);
  });

  it("closes on Escape key", () => {
    const onClose = vi.fn();
    render(<AdminLessonTutorialDialog open={true} onClose={onClose} />);
    fireEvent.keyDown(window, { key: "Escape" });
    expect(onClose).toHaveBeenCalledTimes(1);
  });
});
