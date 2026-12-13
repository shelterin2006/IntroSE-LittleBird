import { act, cleanup, fireEvent, render, screen, waitFor } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { ApiError } from "../../shared/api";
import { askBirdie, readBirdieStatus, type BirdieResponse } from "./birdie-api";
import { BirdieWidget } from "./BirdieWidget";

vi.mock("./birdie-api", () => ({ askBirdie: vi.fn(), readBirdieStatus: vi.fn() }));

const answer: BirdieResponse = {
  answer: "Dùng hiện tại hoàn thành.",
  examples: [], keyTakeaway: "", relatedConcepts: [],
  recommendedLessonIds: [], evidenceRefs: [], followUpQuestions: [],
};

beforeEach(() => {
  vi.resetAllMocks();
  vi.mocked(readBirdieStatus).mockResolvedValue({available:true,quota:{remaining:9,limit:10,resetsAt:"2026-12-04T00:00:00Z"}});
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
    render(<BirdieWidget context={{ type: "FREE_CHAT" }} initiallyOpen />);
    await screen.findByRole("button", { name: "Ask with sources" });
    send("When do I use since and for?", "Ask with sources");
    expect(askBirdie).toHaveBeenCalledWith({
      action: "EXPLAIN_WITH_SOURCES",
      context: { type: "FREE_CHAT" },
      message: "When do I use since and for?",
      history: [],
    }, expect.any(AbortSignal));
    expect((await screen.findByRole("list", { name: "Sources" })).textContent).toContain("Since and for");
  });

  it("sends free chat without page identifiers and resets history on reopen", async () => {
    render(<BirdieWidget context={{type:"FREE_CHAT"}} />);
    fireEvent.click(screen.getByRole("button", {name:"Ask Birdie"}));
    await waitFor(() => expect((screen.getByRole("textbox") as HTMLTextAreaElement).disabled).toBe(false));
    expect(screen.queryByRole("button", { name: "Ask with sources" })).toBeNull();
    send("Present perfect?", "Send question");
    await screen.findByText(answer.answer);
    expect(screen.getByText("9 / 10")).toBeTruthy();
    expect(askBirdie).toHaveBeenLastCalledWith({
      action:"EXPLAIN_CONTENT", context:{type:"FREE_CHAT"}, message:"Present perfect?", history:[],
    }, expect.any(AbortSignal));
    send("Extra practice?", "Suggest practice");
    await waitFor(() => expect(askBirdie).toHaveBeenLastCalledWith({
      action:"SUGGEST_PRACTICE", context:{type:"FREE_CHAT"}, message:"Extra practice?",
      history:[{role:"user",content:"Present perfect?"},{role:"assistant",content:answer.answer}],
    }, expect.any(AbortSignal)));
    fireEvent.click(screen.getByRole("button",{name:"Close"}));
    fireEvent.click(screen.getByRole("button",{name:"Ask Birdie"}));
    await waitFor(() => expect((screen.getByRole("textbox") as HTMLTextAreaElement).disabled).toBe(false));
    send("New question", "Send question");
    expect(askBirdie).toHaveBeenLastCalledWith(expect.objectContaining({history:[]}), expect.any(AbortSignal));
  });

  it("uses pinned review identifiers and cancels responses when the item changes", async () => {
    let finish!: (value: BirdieResponse) => void;
    vi.mocked(askBirdie).mockImplementationOnce(() => new Promise(resolve => {finish=resolve;}));
    const first = {type:"QUESTION_REVIEW", id:"q1", attemptId:"a1"} as const;
    const second = {type:"QUESTION_REVIEW", id:"q2", attemptId:"a1"} as const;
    const {rerender} = render(<BirdieWidget context={first} initiallyOpen />);
    await waitFor(() => expect((screen.getByRole("textbox") as HTMLTextAreaElement).disabled).toBe(false));
    send("Why?", "Explain answer");
    const signal = vi.mocked(askBirdie).mock.calls[0]?.[1];
    expect(askBirdie).toHaveBeenCalledWith(expect.objectContaining({action:"EXPLAIN_MISTAKE",context:first}), signal);
    rerender(<BirdieWidget context={second} initiallyOpen />);
    expect(signal?.aborted).toBe(true);
    await act(async () => finish(answer));
    expect(screen.queryByText(answer.answer)).toBeNull();
  });


  it("requests practice from an authorized review context and renders a verified lesson link", async () => {
    const context = {type:"QUESTION_REVIEW", id:"q1", attemptId:"a1"} as const;
    vi.mocked(askBirdie).mockResolvedValue({...answer,recommendedLessonIds:["lesson-650"]});
    render(<BirdieWidget context={context} initiallyOpen />);
    await waitFor(() => expect((screen.getByRole("textbox") as HTMLTextAreaElement).disabled).toBe(false));
    send("What should I practice next?", "Suggest practice");
    expect(askBirdie).toHaveBeenCalledWith(expect.objectContaining({action:"SUGGEST_PRACTICE", context}), expect.any(AbortSignal));
    expect((await screen.findByRole("link", {name:"Practice lesson 1"})).getAttribute("href")).toBe("/learn/lessons/lesson-650");
  });

  it("clears visible chat when a foreground poll observes a cross-tab assessment", async () => {
    vi.useFakeTimers();
    vi.mocked(readBirdieStatus).mockResolvedValueOnce({available:true})
      .mockRejectedValue(new ApiError(403,"ASSESSMENT_ACTIVE","restricted"));
    render(<BirdieWidget context={{type:"FREE_CHAT"}} initiallyOpen />);
    await act(async () => { await vi.advanceTimersByTimeAsync(0); });
    send("Help", "Send question");
    await act(async () => { await vi.advanceTimersByTimeAsync(0); });
    expect(screen.getByText(answer.answer)).toBeTruthy();
    await act(async () => { await vi.advanceTimersByTimeAsync(2000); });
    expect(screen.queryByText(answer.answer)).toBeNull();
    expect(screen.getByRole("status").textContent).toContain("unavailable during an active attempt");
    expect((screen.getByRole("textbox") as HTMLTextAreaElement).disabled).toBe(true);
  });
});
