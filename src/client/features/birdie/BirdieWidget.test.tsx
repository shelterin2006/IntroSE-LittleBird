import { act, cleanup, fireEvent, render, screen, waitFor } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { ApiError } from "../../shared/api";
import { askBirdie, readBirdieStatus, type BirdieResponse } from "./birdie-api";
import { BirdieWidget } from "./BirdieWidget";

vi.mock("./birdie-api", () => ({ askBirdie: vi.fn(), readBirdieStatus: vi.fn() }));

const answer: BirdieResponse = {
  answer: "Dùng hiện tại hoàn thành.",
  examples: [], keyTakeaway: "", relatedConcepts: [],
  evidenceRefs: [], followUpQuestions: [],
};

beforeEach(() => {
  vi.resetAllMocks();
  vi.mocked(readBirdieStatus).mockResolvedValue({available:true,knowledgeAvailable:true,quota:{remainingTokens:9000,limitTokens:10000,resetsAt:"2026-12-04T00:00:00Z"}});
  vi.mocked(askBirdie).mockResolvedValue(answer);
});
afterEach(() => {cleanup();vi.useRealTimers();});

function send(message: string, action: string) {
  fireEvent.change(screen.getByRole("textbox", { name: "Question for Birdie" }), {target:{value:message}});
  fireEvent.click(screen.getByRole("button", {name:action}));
}

describe("Birdie widget", () => {
  it("offers grounded explanations when enabled and renders source titles", async () => {
    vi.mocked(readBirdieStatus).mockResolvedValue({ available: true, knowledgeAvailable: true });
    vi.mocked(askBirdie).mockResolvedValue({
      ...answer,
      evidenceRefs: ["since-and-for"],
      sources: [{ id: "since-and-for", title: "Since and for" }],
    });
    render(<BirdieWidget context={{ type: "LESSON_TEACHING", id: "lesson-1" }} initiallyOpen />);
    await waitFor(() => expect((screen.getByRole("textbox") as HTMLTextAreaElement).disabled).toBe(false));
    send("When do I use since and for?", "Ask Birdie");
    expect(askBirdie).toHaveBeenCalledWith({
      action: "EXPLAIN_WITH_SOURCES",
      context: { type: "LESSON_TEACHING", id: "lesson-1" },
      message: "When do I use since and for?",
      history: [],
    }, expect.any(AbortSignal));
    expect((await screen.findByRole("list", { name: "Sources" })).textContent).toContain("Since and for");
  });

  it("sends grounded Map chat without page identifiers and resets history on reopen", async () => {
    vi.mocked(readBirdieStatus).mockResolvedValue({available:true,knowledgeAvailable:true,quota:{remainingTokens:9000,limitTokens:10000,resetsAt:"2026-12-04T00:00:00Z"}});
    render(<BirdieWidget context={{type:"WORLD_MAP"}} />);
    fireEvent.click(screen.getByRole("button", {name:"Ask Birdie"}));
    await waitFor(() => expect((screen.getByRole("textbox") as HTMLTextAreaElement).disabled).toBe(false));
    expect(screen.queryByRole("button", { name: "Ask with sources" })).toBeNull();
    send("Present perfect?", "Ask Birdie");
    await screen.findByText(answer.answer);
    expect(screen.getByText("90% remaining")).toBeTruthy();
    const progress = screen.getByRole("progressbar") as HTMLProgressElement;
    expect(progress.value).toBe(9000);
    expect(progress.max).toBe(10000);
    expect(askBirdie).toHaveBeenLastCalledWith({
      action:"EXPLAIN_WITH_SOURCES", context:{type:"WORLD_MAP"}, message:"Present perfect?", history:[],
    }, expect.any(AbortSignal));
    expect(screen.queryByRole("button", {name:"Suggest practice"})).toBeNull();
    send("Can you give another example?", "Ask Birdie");
    await waitFor(() => expect(askBirdie).toHaveBeenLastCalledWith({
      action:"EXPLAIN_WITH_SOURCES", context:{type:"WORLD_MAP"}, message:"Can you give another example?",
      history:[{role:"user",content:"Present perfect?"},{role:"assistant",content:answer.answer}],
    }, expect.any(AbortSignal)));
    fireEvent.click(screen.getByRole("button",{name:"Close"}));
    fireEvent.click(screen.getByRole("button",{name:"Ask Birdie"}));
    await waitFor(() => expect((screen.getByRole("textbox") as HTMLTextAreaElement).disabled).toBe(false));
    send("New question", "Ask Birdie");
    expect(askBirdie).toHaveBeenLastCalledWith(expect.objectContaining({history:[]}), expect.any(AbortSignal));
  });

  it("uses pinned review identifiers and cancels responses when the item changes", async () => {
    let finish!: (value: BirdieResponse) => void;
    vi.mocked(askBirdie).mockImplementationOnce(() => new Promise(resolve => {finish=resolve;}));
    const first = {type:"QUESTION_REVIEW", id:"q1", attemptId:"a1"} as const;
    const second = {type:"QUESTION_REVIEW", id:"q2", attemptId:"a1"} as const;
    const {rerender} = render(<BirdieWidget context={first} initiallyOpen />);
    await waitFor(() => expect((screen.getByRole("textbox") as HTMLTextAreaElement).disabled).toBe(false));
    send("Why?", "Ask Birdie");
    const signal = vi.mocked(askBirdie).mock.calls[0]?.[1];
    expect(askBirdie).toHaveBeenCalledWith(expect.objectContaining({action:"EXPLAIN_WITH_SOURCES",context:first}), signal);
    rerender(<BirdieWidget context={second} initiallyOpen />);
    expect(signal?.aborted).toBe(true);
    await act(async () => finish(answer));
    expect(screen.queryByText(answer.answer)).toBeNull();
  });


  it("clears visible chat when a foreground poll observes a cross-tab assessment", async () => {
    vi.useFakeTimers();
    vi.mocked(readBirdieStatus).mockResolvedValueOnce({available:true,knowledgeAvailable:true})
      .mockRejectedValue(new ApiError(403,"ASSESSMENT_ACTIVE","restricted"));
    render(<BirdieWidget context={{type:"WORLD_MAP"}} initiallyOpen />);
    await act(async () => { await vi.advanceTimersByTimeAsync(0); });
    send("Help", "Ask Birdie");
    await act(async () => { await vi.advanceTimersByTimeAsync(0); });
    expect(screen.getByText(answer.answer)).toBeTruthy();
    await act(async () => { await vi.advanceTimersByTimeAsync(2000); });
    expect(screen.queryByText(answer.answer)).toBeNull();
    expect(screen.getByRole("status").textContent).toContain("unavailable during an active attempt");
    expect((screen.getByRole("textbox") as HTMLTextAreaElement).disabled).toBe(true);
  });
});
