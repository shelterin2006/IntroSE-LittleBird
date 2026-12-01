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

it("reorders passage pages without changing pinned resource IDs or versions", () => {
  const change = vi.fn();
  const resources = [{ id: "first", version: 3, role: "page", position: 1 }, { id: "second", version: 2, role: "page", position: 2 }];
  render(<GroupBuilder part={7} groups={[{ id: "group", version: 1, toeicPart: 7, format: "DOUBLE_PASSAGE", questionIds: [], resources }]}
    questions={[]} assets={[]} onChange={change} />);
  fireEvent.click(screen.getByRole("button", { name: "Move resource 2 earlier" }));
  expect(change).toHaveBeenCalledWith([expect.objectContaining({
    resources: [{ ...resources[1], position: 1 }, { ...resources[0], position: 2 }],
  })]);
});

it("replaces the draft group identity when its format changes", () => {
  const change = vi.fn();
  render(<GroupBuilder part={7} groups={[{ id: "old-group", version: 2, toeicPart: 7, format: "SINGLE_PASSAGE", questionIds: ["original"], resources: [] }]}
    questions={[{ id: "original", position: 1 }]} assets={[]} onChange={change} />);
  fireEvent.change(screen.getByLabelText("Format"), { target: { value: "DOUBLE_PASSAGE" } });
  expect(change).toHaveBeenCalledWith([expect.objectContaining({
    id: expect.not.stringMatching(/^old-group$/), version: 1, format: "DOUBLE_PASSAGE", questionIds: ["original"],
  })]);
});
