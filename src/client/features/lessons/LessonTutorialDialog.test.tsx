import { fireEvent, render, screen } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import { LessonTutorialDialog } from "./LessonTutorialDialog";

describe("LessonTutorialDialog", () => {
  it("renders nothing when closed", () => {
    const { container } = render(<LessonTutorialDialog open={false} onClose={vi.fn()} />);
    expect(container.innerHTML).toBe("");
  });

  it("steps through all 5 lesson UI operation steps and closes on finish or Escape", () => {
    const onClose = vi.fn();
    render(<LessonTutorialDialog open={true} onClose={onClose} />);

    expect(screen.getByRole("dialog", { name: "Lesson Guide" })).toBeTruthy();
    expect(screen.getByText("Step 1 / 5")).toBeTruthy();

    for (let step = 2; step <= 5; step++) {
      fireEvent.click(screen.getByRole("button", { name: "Next step →" }));
      expect(screen.getByText(`Step ${step} / 5`)).toBeTruthy();
    }

    fireEvent.click(screen.getByRole("button", { name: "Got it, start learning" }));
    expect(onClose).toHaveBeenCalledTimes(1);

    fireEvent.keyDown(window, { key: "Escape" });
    expect(onClose).toHaveBeenCalledTimes(2);
  });
});
