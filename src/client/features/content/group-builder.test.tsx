import { fireEvent, render, screen, within } from "@testing-library/react";
import { expect, it, vi } from "vitest";
import { GroupBuilder } from "./group-builder";

it("binds the selected existing resource by identity, version and order", () => {
  const change = vi.fn();
  render(<GroupBuilder part={7} groups={[{ id: "group", version: 1, toeicPart: 7, format: "SINGLE_PASSAGE", questionIds: ["question"], resources: [] }]}
    questions={[{ id: "question", position: 3 }]} assets={[{ id: "page", version: 2, kind: "graphic", role: "passage", description: "Page image" }]} onChange={change} />);
  const group = screen.getByRole("group", { name: "Group 1" });
  fireEvent.change(within(group).getByLabelText("Existing resource"), { target: { value: "0" } });
  fireEvent.click(within(group).getByRole("button", { name: "Append resource" }));
  expect(change).toHaveBeenCalledWith([expect.objectContaining({ questionIds: ["question"], resources: [{ id: "page", version: 2, role: "passage", position: 1 }] })]);
});
