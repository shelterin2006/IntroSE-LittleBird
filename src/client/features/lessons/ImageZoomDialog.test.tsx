import { fireEvent, render, screen } from "@testing-library/react";
import { expect, it } from "vitest";
import { ImageZoomDialog } from "./ImageZoomDialog";

it("opens a named image dialog and returns focus after Escape", () => {
  render(<ImageZoomDialog src="/media/fixtures/page.png" label="Passage page 1" />);
  const open = screen.getByRole("button", { name: "Zoom Passage page 1" });
  const dialog = document.querySelector("dialog")!;
  dialog.showModal ??= () => { dialog.open = true; };
  dialog.close ??= () => { dialog.open = false; };
  open.focus();
  fireEvent.click(open);
  expect(screen.getByRole("dialog", { name: "Passage page 1" })).toBeTruthy();
  fireEvent(dialog, new Event("cancel", { cancelable: true }));
  expect(dialog.open).toBe(false);
  expect(document.activeElement).toBe(open);
});
