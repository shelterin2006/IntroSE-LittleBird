import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";
import { CharacterPicker } from "./CharacterPicker";

describe("CharacterPicker", () => {
  it("renders reviewed catalog metadata and reports selection", async () => {
    const onSelect = vi.fn();
    render(<CharacterPicker selectedId={null} onSelect={onSelect} assets={[{
      id: "asset-1", key: "bird", version: 1, displayName: "Little Bird", altText: "A yellow bird",
      width: 128, height: 128, imageUrl: "/api/v1/character-assets/asset-1/image", etag: "hash",
    }]} />);
    await userEvent.click(screen.getByRole("radio", { name: /little bird/i }));
    expect(onSelect).toHaveBeenCalledWith("asset-1");
    expect(screen.getByAltText("A yellow bird")).toBeTruthy();
  });
});
