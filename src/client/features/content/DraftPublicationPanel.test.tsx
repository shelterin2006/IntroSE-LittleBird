import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { ApiError } from "../../shared/api";
import { DraftPublicationPanel } from "./DraftPublicationPanel";
import * as contentApi from "./content-api";

vi.mock("./content-api", async (importOriginal) => {
  const actual = await importOriginal<typeof contentApi>();
  return {
    ...actual,
    getDraftDefinition: vi.fn(),
    patchDraftDefinition: vi.fn(),
    deleteTeaching: vi.fn(),
    listDraftMedia: vi.fn(),
    listTrainingMaps: vi.fn(),
    uploadDraftMedia: vi.fn(),
    publishLessonRevision: vi.fn(),
  };
});

const PART1_DRAFT: contentApi.DraftDefinition = {
  id: "lesson-1",
  revision: 42,
  composition: "PART_1_DRILL",
  toeicPart: 1,
  groups: [
    {
      id: "group-1",
      version: 1,
      toeicPart: 1,
      format: "PHOTO_DESCRIPTION",
      questionIds: ["q-1"],
      resources: [],
    },
  ],
  teachings: [
    {
      id: "teach-1",
      kind: "grammar",
      title: "Part 1 Action Verbs",
      body: "Focus on present continuous actions in the foreground.",
      position: 1,
      displayPhase: "before",
    },
  ],
};

const EXISTING_MEDIA: contentApi.MediaCandidate[] = [
  { id: "existing-photo", version: 1, kind: "image", role: "photo", description: "Seed photo" },
];

describe("DraftPublicationPanel", () => {
  beforeEach(() => {
    vi.clearAllMocks();
    vi.mocked(contentApi.getDraftDefinition).mockResolvedValue({ data: PART1_DRAFT });
    vi.mocked(contentApi.listDraftMedia).mockResolvedValue({ data: EXISTING_MEDIA });
    vi.mocked(contentApi.listTrainingMaps).mockResolvedValue({
      data: [{ id: "map-1", title: "Night City", slug: "night-city", locations: [{ id: "loc-1", title: "Street Market" }] }],
    });
  });

  it("deletes a teaching when confirmed and lifts success message to onDraftSaved", async () => {
    const confirmSpy = vi.spyOn(window, "confirm").mockReturnValue(true);
    const onDraftSaved = vi.fn().mockResolvedValue(undefined);
    vi.mocked(contentApi.deleteTeaching).mockResolvedValue({ data: undefined });

    render(
      <DraftPublicationPanel
        id="lesson-1"
        questions={[{ id: "q-1", position: 1 }]}
        onDraftSaved={onDraftSaved}
        onPublished={vi.fn()}
        onPublishError={vi.fn()}
        disabled={false}
      />,
    );

    const deleteButton = await screen.findByRole("button", { name: "Delete teaching" });
    fireEvent.click(deleteButton);

    await waitFor(() => {
      expect(contentApi.deleteTeaching).toHaveBeenCalledWith("lesson-1", "teach-1", 42);
    });
    expect(onDraftSaved).toHaveBeenCalledWith("Teaching deleted.");
    confirmSpy.mockRestore();
  });

  it("does not delete a teaching when confirmation is cancelled", async () => {
    const confirmSpy = vi.spyOn(window, "confirm").mockReturnValue(false);
    const onDraftSaved = vi.fn().mockResolvedValue(undefined);

    render(
      <DraftPublicationPanel
        id="lesson-1"
        questions={[{ id: "q-1", position: 1 }]}
        onDraftSaved={onDraftSaved}
        onPublished={vi.fn()}
        onPublishError={vi.fn()}
        disabled={false}
      />,
    );

    const deleteButton = await screen.findByRole("button", { name: "Delete teaching" });
    fireEvent.click(deleteButton);

    expect(contentApi.deleteTeaching).not.toHaveBeenCalled();
    expect(onDraftSaved).not.toHaveBeenCalled();
    confirmSpy.mockRestore();
  });

  it("shows an error banner on 409 STALE_VERSION when deleting a teaching", async () => {
    const confirmSpy = vi.spyOn(window, "confirm").mockReturnValue(true);
    const onDraftSaved = vi.fn().mockResolvedValue(undefined);
    vi.mocked(contentApi.deleteTeaching).mockRejectedValue(
      new ApiError(409, "STALE_VERSION", "Draft changed. Refresh and try again."),
    );

    render(
      <DraftPublicationPanel
        id="lesson-1"
        questions={[{ id: "q-1", position: 1 }]}
        onDraftSaved={onDraftSaved}
        onPublished={vi.fn()}
        onPublishError={vi.fn()}
        disabled={false}
      />,
    );

    fireEvent.click(await screen.findByRole("button", { name: "Delete teaching" }));

    expect(await screen.findByText(/Draft changed\. Refresh and try again\./)).toBeTruthy();
    expect(onDraftSaved).not.toHaveBeenCalled();
    confirmSpy.mockRestore();
  });

  it("uploads new media and immediately makes it selectable in Existing resource", async () => {
    vi.mocked(contentApi.uploadDraftMedia).mockResolvedValue({
      data: {
        id: "uploaded-photo-1",
        version: 1,
        kind: "image",
        role: "photo",
        description: "Cafe barista photo",
      },
    });

    render(
      <DraftPublicationPanel
        id="lesson-1"
        questions={[{ id: "q-1", position: 1 }]}
        onDraftSaved={vi.fn().mockResolvedValue(undefined)}
        onPublished={vi.fn()}
        onPublishError={vi.fn()}
        disabled={false}
      />,
    );

    const fileInput = await screen.findByLabelText("Media file");
    const file = new File([new Uint8Array([0x89, 0x50, 0x4e, 0x47])], "barista.png", { type: "image/png" });
    fireEvent.change(fileInput, { target: { files: [file] } });
    fireEvent.change(screen.getByLabelText("Media description"), { target: { value: "Cafe barista photo" } });
    fireEvent.click(screen.getByRole("button", { name: "Upload media" }));

    await waitFor(() => {
      expect(contentApi.uploadDraftMedia).toHaveBeenCalledWith("lesson-1", file, "photo", "Cafe barista photo");
    });
    expect(await screen.findByText(/Media uploaded\./)).toBeTruthy();

    const resourceSelect = screen.getByLabelText("Existing resource");
    expect(resourceSelect.textContent).toContain("Cafe barista photo");
    expect(resourceSelect.textContent).toContain("Seed photo");
  });

  it("displays 422 validation errors on media upload without breaking existing selection", async () => {
    vi.mocked(contentApi.uploadDraftMedia).mockRejectedValue(
      new ApiError(422, "VALIDATION_ERROR", "Unsupported media format; allowed: PNG, JPEG, WebP, MP3, WAV, OGG, M4A."),
    );

    render(
      <DraftPublicationPanel
        id="lesson-1"
        questions={[{ id: "q-1", position: 1 }]}
        onDraftSaved={vi.fn().mockResolvedValue(undefined)}
        onPublished={vi.fn()}
        onPublishError={vi.fn()}
        disabled={false}
      />,
    );

    const fileInput = await screen.findByLabelText("Media file");
    const badFile = new File(["<svg></svg>"], "evil.svg", { type: "image/svg+xml" });
    fireEvent.change(fileInput, { target: { files: [badFile] } });
    fireEvent.click(screen.getByRole("button", { name: "Upload media" }));

    expect(await screen.findByText(/Unsupported media format/)).toBeTruthy();
    expect(screen.getByLabelText("Existing resource").textContent).toContain("Seed photo");
  });

  it("gracefully reports 503 MEDIA_UNAVAILABLE while keeping existing resource dropdown usable", async () => {
    vi.mocked(contentApi.uploadDraftMedia).mockRejectedValue(
      new ApiError(503, "MEDIA_UNAVAILABLE", "Media storage is not configured in this environment."),
    );

    render(
      <DraftPublicationPanel
        id="lesson-1"
        questions={[{ id: "q-1", position: 1 }]}
        onDraftSaved={vi.fn().mockResolvedValue(undefined)}
        onPublished={vi.fn()}
        onPublishError={vi.fn()}
        disabled={false}
      />,
    );

    const fileInput = await screen.findByLabelText("Media file");
    const file = new File([new Uint8Array([0x89, 0x50, 0x4e, 0x47])], "photo.png", { type: "image/png" });
    fireEvent.change(fileInput, { target: { files: [file] } });
    fireEvent.click(screen.getByRole("button", { name: "Upload media" }));

    expect(await screen.findByText(/Media storage is not configured/)).toBeTruthy();
    const resourceSelect = screen.getByLabelText("Existing resource") as HTMLSelectElement;
    expect(resourceSelect.disabled).toBe(false);
    expect(resourceSelect.textContent).toContain("Seed photo");
  });

  it("passes 'Draft saved.' to onDraftSaved when saving a teaching", async () => {
    const onDraftSaved = vi.fn().mockResolvedValue(undefined);
    vi.mocked(contentApi.patchDraftDefinition).mockResolvedValue({
      data: { ...PART1_DRAFT, revision: 43 },
    });

    render(
      <DraftPublicationPanel
        id="lesson-1"
        questions={[{ id: "q-1", position: 1 }]}
        onDraftSaved={onDraftSaved}
        onPublished={vi.fn()}
        onPublishError={vi.fn()}
        disabled={false}
      />,
    );

    fireEvent.change(await screen.findByLabelText("Teaching title"), { target: { value: "New tip" } });
    fireEvent.change(screen.getByLabelText("Teaching body"), { target: { value: "Listen for subject nouns." } });
    fireEvent.click(screen.getByRole("button", { name: "Add teaching" }));

    await waitFor(() => {
      expect(onDraftSaved).toHaveBeenCalledWith("Draft saved.");
    });
  });

  it("hides media upload form for Reading Part 5 drafts", async () => {
    vi.mocked(contentApi.getDraftDefinition).mockResolvedValue({
      data: { ...PART1_DRAFT, toeicPart: 5, composition: "PART_5_DRILL", groups: [] },
    });

    render(
      <DraftPublicationPanel
        id="lesson-1"
        questions={[{ id: "q-1", position: 1 }]}
        onDraftSaved={vi.fn().mockResolvedValue(undefined)}
        onPublished={vi.fn()}
        onPublishError={vi.fn()}
        disabled={false}
      />,
    );

    await screen.findByText(/Draft composition: PART_5_DRILL/);
    expect(screen.queryByLabelText("Media file")).toBeNull();
  });
});
