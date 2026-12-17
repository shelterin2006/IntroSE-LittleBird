import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { TUTORIAL_STEPS } from "./tutorial-state";
import { UserTutorialDialog } from "./UserTutorialDialog";

afterEach(() => cleanup());

describe("UserTutorialDialog", () => {
  it("steps through all 5 slides with buttons and keyboard arrows and calls onComplete on Finish", () => {
    const onComplete = vi.fn();
    const onDismiss = vi.fn();
    render(<UserTutorialDialog open onComplete={onComplete} onDismiss={onDismiss} />);

    const dialog = screen.getByRole("dialog");
    expect(screen.getByText(/Step 1 of 5/)).toBeTruthy();
    expect(screen.getByRole("heading", { name: TUTORIAL_STEPS[0]!.title })).toBeTruthy();
    expect((screen.getByRole("button", { name: "Back" }) as HTMLButtonElement).disabled).toBe(true);

    fireEvent.click(screen.getByRole("button", { name: "Next" }));
    expect(screen.getByText(/Step 2 of 5/)).toBeTruthy();
    expect(screen.getByRole("heading", { name: TUTORIAL_STEPS[1]!.title })).toBeTruthy();

    fireEvent.keyDown(dialog, { key: "ArrowRight" });
    expect(screen.getByText(/Step 3 of 5/)).toBeTruthy();

    fireEvent.keyDown(dialog, { key: "ArrowLeft" });
    expect(screen.getByText(/Step 2 of 5/)).toBeTruthy();

    fireEvent.click(screen.getByRole("button", { name: `Go to step 5: ${TUTORIAL_STEPS[4]!.title}` }));
    expect(screen.getByText(/Step 5 of 5/)).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Finish" }));
    expect(onComplete).toHaveBeenCalledOnce();
    expect(onDismiss).not.toHaveBeenCalled();
  });

  it("dismisses on Skip, Escape, and backdrop click without dismissing on inner clicks", () => {
    const onDismiss = vi.fn();
    render(<UserTutorialDialog open onComplete={vi.fn()} onDismiss={onDismiss} />);
    const dialog = screen.getByRole("dialog");
    vi.spyOn(dialog, "getBoundingClientRect").mockReturnValue(new DOMRect(100, 100, 500, 400));

    fireEvent.click(dialog, { clientX: 200, clientY: 200 });
    expect(onDismiss).not.toHaveBeenCalled();

    fireEvent.click(dialog, { clientX: 10, clientY: 10 });
    expect(onDismiss).toHaveBeenCalledTimes(1);

    const cancel = new Event("cancel", { cancelable: true });
    fireEvent(dialog, cancel);
    expect(cancel.defaultPrevented).toBe(true);
    expect(onDismiss).toHaveBeenCalledTimes(2);

    fireEvent.click(screen.getByRole("button", { name: "Skip tutorial" }));
    expect(onDismiss).toHaveBeenCalledTimes(3);
  });

  it("triggers quick-jump navigation and background preview callbacks and verifies interactive keycaps", () => {
    const onNavigate = vi.fn();
    const onPreview = vi.fn();
    render(
      <UserTutorialDialog
        open
        onComplete={vi.fn()}
        onDismiss={vi.fn()}
        onNavigate={onNavigate}
        onPreview={onPreview}
      />,
    );

    const wKey = screen.getByRole("button", { name: "W" });
    expect(wKey.getAttribute("aria-pressed")).toBe("false");
    fireEvent.click(wKey);
    expect(wKey.getAttribute("aria-pressed")).toBe("true");
    fireEvent.keyDown(screen.getByRole("dialog"), { key: "e" });
    expect(screen.getByRole("button", { name: "E" }).getAttribute("aria-pressed")).toBe("true");
    expect(screen.getByText("Controls verified! Ready to roam.")).toBeTruthy();

    fireEvent.click(screen.getByRole("button", { name: "Preview in background" }));
    expect(onPreview).toHaveBeenCalledExactlyOnceWith(TUTORIAL_STEPS[0]!.route);

    fireEvent.click(screen.getByRole("button", { name: TUTORIAL_STEPS[0]!.ctaLabel }));
    expect(onNavigate).toHaveBeenCalledExactlyOnceWith(TUTORIAL_STEPS[0]!.route);
  });
});
