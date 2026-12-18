import { act, fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { useState } from "react";
import { MemoryRouter, useNavigate } from "react-router";
import { afterEach, describe, expect, it, vi } from "vitest";
import { AppRoutes } from "../../app";
import type { AuthUser } from "../auth/auth-api";
import { AuthProvider, useAuth } from "../auth/auth-context";
import { questReturnPath } from "./quest-activity-reference";
import { questAttemptPath } from "./quest-attempt-route";
import { devAttempt, devBinding, devOtherAttemptId, devReplayAttemptId, devResult, devSnapshot } from "./test/dev-fixtures";

vi.mock("../world/engine/WorldGameEngine", () => ({
  startWorldGame: vi.fn(() => {
    throw new Error("Static map test");
  }),
  speak: () => {},
}));

const learnerA: AuthUser = { id: "a", role: "learner", email: "a@example.test" };
const learnerB: AuthUser = { id: "b", role: "learner", email: "b@example.test" };
const binding = devBinding();
const scopedReturn = questReturnPath(binding, true);
const questsApi = "/api/v1/dev/fg07/v0/quests";
const launchApi = `${questsApi}/${binding.questId}/checkpoints/${binding.checkpointId}/launch`;
const attemptRoute = `/learn/attempts/${binding.attemptId}`;
const attemptApi = `/api/v1/attempts/${binding.attemptId}`;
const replayApi = `/api/v1/attempts/${devReplayAttemptId}`;
const submitApi = `/api/v1/dev/fg07/v0/attempts/${binding.attemptId}/submit`;
const answerApi = `${attemptApi}/answers/question-1`;
const lessonId = devAttempt().targetId;

function ok(data: unknown, status = 200) {
  return Response.json({ data }, { status });
}

function failure(status: number) {
  return Response.json({ error: { message: "Private server message" } }, { status });
}

function launchReply(attemptId = binding.attemptId) {
  return ok({ ...devBinding(attemptId), target: { kind: "attempt", id: attemptId } });
}

interface Call {
  method: string;
  url: URL;
  body: RequestInit["body"];
  signal: RequestInit["signal"];
}

function transport(handler: (call: Call, sessionNumber: number) => Response | Promise<Response> | undefined, initial: AuthUser | null = learnerA) {
  const calls: Call[] = [];
  let sessionNumber = 1;
  let user = initial;
  vi.stubGlobal("fetch", vi.fn(async (input: RequestInfo | URL, init: RequestInit = {}) => {
    const url = new URL(String(input), "http://localhost");
    const method = init.method ?? "GET";
    const call = { url, method, body: init.body, signal: init.signal };
    calls.push(call);
    if (url.pathname === "/api/v1/auth/me") return user ? ok(user) : failure(401);
    if (url.pathname === "/api/v1/auth/login") {
      const { email } = JSON.parse(String(init.body));
      user = email === learnerA.email ? learnerA : learnerB;
      sessionNumber++;
      return ok({ user });
    }
    if (url.pathname === "/api/v1/auth/logout") {
      user = null;
      sessionNumber++;
      return new Response(null, { status: 204 });
    }
    return await handler(call, sessionNumber) ?? failure(404);
  }));
  return calls;
}

function SessionControls({ remount }: { remount: () => void }) {
  const auth = useAuth();
  const navigate = useNavigate();
  async function signIn(email: string, stayOnPage = false) {
    await auth.login({ email, password: "test-password" });
    if (!stayOnPage) navigate("/learn/quests");
  }
  return <>
    <button type="button" onClick={() => void signIn(learnerA.email)}>Sign in again</button>
    <button type="button" onClick={() => void signIn(learnerB.email)}>Switch learner</button>
    <button type="button" onClick={() => void signIn(learnerB.email, true)}>Switch learner on this page</button>
    <button type="button" onClick={() => navigate(attemptRoute)}>Open saved attempt</button>
    <button type="button" onClick={remount}>Remount current route</button>
  </>;
}

function TestRoutes({ enabled, controls }: { enabled: boolean; controls: boolean }) {
  const [version, setVersion] = useState(0);
  return <>
    {controls && <SessionControls remount={() => setVersion((current) => current + 1)} />}
    <AppRoutes key={version} enableDevQuests={enabled} />
  </>;
}

function renderRoute(entry: string, enabled = true, controls = false) {
  return render(<MemoryRouter initialEntries={[entry]}><AuthProvider>
    <TestRoutes enabled={enabled} controls={controls} />
  </AuthProvider></MemoryRouter>);
}

function waitForReply() {
  let reply!: (value: Response) => void;
  const promise = new Promise<Response>((resolve) => { reply = resolve; });
  return { promise, reply };
}

async function loginFromProtectedPage() {
  const login = await screen.findByRole("button", { name: "Log in" });
  fireEvent.change(screen.getByRole("textbox", { name: "Email" }), { target: { value: learnerA.email } });
  fireEvent.change(screen.getByLabelText("Password"), { target: { value: "test-password" } });
  fireEvent.click(login);
}

describe("proposed FG07 development routes", () => {
  afterEach(() => {
    vi.unstubAllGlobals();
    sessionStorage.clear();
  });

  it("can abandon the exact active attempt and returns from a scoped quest to the catalog", async () => {
    const base = devSnapshot(["continue"], 1, "in_progress");
    const abandonApi = `/api/v1/dev/fg07/v0/attempts/${binding.attemptId}/abandon`;
    let abandoned = false;
    const calls = transport(({ method, url }) => {
      if (url.pathname === abandonApi && method === "POST") {
        abandoned = true;
        return ok({});
      }
      if (url.pathname === questsApi) {
        if (abandoned) return ok(devSnapshot(["start"], 2));
        const quest = base.quests[0]!;
        return ok({
          ...base, quests: [{ ...quest, checkpoints: quest.checkpoints.map((checkpoint) =>
            checkpoint.id === binding.checkpointId ? { ...checkpoint, abandonAttemptId: binding.attemptId } : checkpoint) }],
        });
      }
    });
    const confirm = vi.fn().mockReturnValueOnce(false).mockReturnValueOnce(true);
    vi.stubGlobal("confirm", confirm);
    renderRoute(`/learn/quests?questId=${binding.questId}`);

    const action = await screen.findByRole("button", { name: "Abandon attempt for First briefing" });
    expect(screen.getByRole("link", { name: "All quests" }).getAttribute("href")).toBe("/learn/quests");
    fireEvent.click(action);
    expect(calls.filter(({ method }) => method === "POST")).toHaveLength(0);
    fireEvent.click(action);
    expect(await screen.findByRole("button", { name: "Start First briefing" })).toBeTruthy();
    expect(screen.queryByRole("button", { name: "Abandon attempt for First briefing" })).toBeNull();
    expect(calls.filter(({ method }) => method === "POST").map(({ url }) => url.pathname)).toEqual([abandonApi]);
    expect(calls.at(-1)?.url.search).toBe("");
  });

  it("keeps the route and Map entry disabled by default", async () => {
    const calls = transport(() => failure(503));
    const map = renderRoute("/learn/map", false);
    expect(await screen.findByRole("heading", { name: "Night City training map" })).toBeTruthy();
    expect(screen.queryByRole("link", { name: "Open quests" })).toBeNull();
    map.unmount();
    renderRoute("/learn/quests", false);
    expect(await screen.findByRole("heading", { name: "Signal Lost · Sector Not Found" })).toBeTruthy();
    expect(calls.some(({ url }) => url.pathname === questsApi)).toBe(false);
  });

  it("requires a learner session before requesting Quest", async () => {
    const calls = transport(() => undefined, null);
    renderRoute("/learn/quests");
    expect(await screen.findByRole("button", { name: "Log in" })).toBeTruthy();
    expect(calls.some(({ url }) => url.pathname === questsApi)).toBe(false);
  });

  it.each(["extra quest", "missing evidence", "different attempt"])("keeps a scoped read with %s unverified until a valid retry", async (invalidScope) => {
    const { questId, checkpointId, attemptId } = binding;
    const initial = questReturnPath(binding, invalidScope !== "extra quest");
    const payload = devSnapshot(["continue"], 2, "in_progress");
    const verified = invalidScope === "extra quest" ? payload
      : { ...payload, submission: { questId, checkpointId, attemptId, status: "pending" } };
    const rejected = {
      ...devSnapshot(["replay"], 4, "completed"),
      grants: [{ id: "wrong-grant", title: "Wrong grant" }],
      zones: [{ id: "wrong-zone", title: "Wrong zone", status: "open" }],
    };
    const responses = [
      invalidScope === "extra quest" ? {
        ...rejected, quests: [...rejected.quests, { ...rejected.quests[0]!, id: "wrong-quest", title: "Wrong quest" }],
      } : invalidScope === "different attempt" ? {
        ...rejected, submission: { questId, checkpointId, attemptId: devOtherAttemptId, status: "confirmed_complete" },
      } : rejected,
      verified,
    ];
    const calls = transport(({ url }) => url.pathname === questsApi ? ok(responses.shift()) : undefined);

    renderRoute(initial);
    expect(await screen.findByText("Could not verify quest status.")).toBeTruthy();
    expect(screen.queryByRole("heading", { name: "Evening dispatch" })).toBeNull();
    expect(screen.queryByRole("heading", { name: "Wrong quest" })).toBeNull();
    expect(screen.queryByRole("button", { name: "Replay First briefing" })).toBeNull();
    expect(screen.queryByRole("region", { name: "Granted rewards" })).toBeNull();
    expect(screen.queryByRole("region", { name: "Unlocked areas" })).toBeNull();
    expect(screen.queryByText("Submission confirmation is pending.")).toBeNull();

    fireEvent.click(screen.getByRole("button", { name: "Retry" }));
    expect(await screen.findByRole("heading", { name: "Evening dispatch" })).toBeTruthy();
    expect(screen.queryByText("Could not verify quest status.")).toBeNull();
    if (invalidScope !== "extra quest") expect(screen.getByText("Submission confirmation is pending.")).toBeTruthy();
    expect(calls.filter(({ url }) => url.pathname === questsApi).map(({ method, url, body }) => [method, url.search, body]))
      .toEqual(Array(2).fill(["GET", new URL(initial, "http://localhost").search, undefined]));
    expect(calls.every(({ method }) => method === "GET")).toBe(true);
  });

  it("opens Quest from a failed Map by keyboard and recovers a lost submit reply with read-only Retry in the exact scope", async () => {
    const save = waitForReply();
    let confirmationReads = 0;
    const calls = transport(({ url }) => {
      if (url.pathname === "/api/v1/lessons") return failure(503);
      if (url.pathname === questsApi && !url.search) return ok(devSnapshot());
      if (url.pathname === questsApi) {
        confirmationReads++;
        if (confirmationReads === 1) return failure(503);
        if (confirmationReads === 4) return ok({ ...devSnapshot(["replay"], 4, "completed"),
          submission: { ...devBinding(devOtherAttemptId), status: "confirmed_complete" } });
        if (confirmationReads < 4) return ok({ ...devSnapshot(["continue"], confirmationReads, "in_progress"),
          submission: { ...binding, status: "pending" } });
        return ok({ ...devSnapshot(["review", "start"], confirmationReads),
          submission: { ...binding, status: "confirmed_incomplete" } });
      }
      if (url.pathname === launchApi) return launchReply();
      if (url.pathname === attemptApi) return ok(devAttempt());
      if (url.pathname === answerApi) return save.promise;
      if (url.pathname === submitApi) return Promise.reject(new Error("Connection lost"));
    });
    sessionStorage.setItem(`littlebird:lesson:${lessonId}:attempt`, devOtherAttemptId);
    renderRoute("/learn/map", true, true);
    const user = userEvent.setup();
    const entry = await screen.findByRole("link", { name: "Open quests" });
    expect(await screen.findByText("Private server message", { exact: false })).toBeTruthy();
    entry.focus();
    await user.keyboard("{Enter}");
    expect(await screen.findByRole("heading", { name: "Quests" })).toBeTruthy();
    expect(screen.getByRole("navigation", { name: "Main" })).toBeTruthy();
    const checkpoints = within(await screen.findByRole("list", { name: "Checkpoints for Evening dispatch" })).getAllByRole("listitem");
    expect(checkpoints).toHaveLength(2);
    expect(within(checkpoints[0]!).getByRole("heading", { name: "First briefing" })).toBeTruthy();
    const locked = within(checkpoints[1]!);
    expect(locked.getByText("Locked")).toBeTruthy();
    expect(locked.getByText("Complete First briefing first.")).toBeTruthy();
    expect(locked.queryByRole("button")).toBeNull();
    screen.getByRole("button", { name: "Start First briefing" }).focus();
    await user.keyboard("{Enter}");
    expect(await screen.findByText("The train ___ on time.")).toBeTruthy();
    expect(screen.getByRole("link", { name: "Return to quests" }).getAttribute("href")).toBe("/learn/quests");
    await user.click(screen.getByRole("radio", { name: /is/ }));
    await user.click(screen.getByRole("button", { name: "Lock answer" }));
    const submit = screen.getByRole<HTMLButtonElement>("button", { name: /^Submit gig/ });
    expect(submit.disabled).toBe(true);
    expect(calls.some(({ url }) => url.pathname === submitApi)).toBe(false);
    await act(async () => save.reply(ok({ questionId: "question-1", selectedOptionId: "option-a" })));
    await user.click(submit);
    expect(await screen.findByText("Could not verify the submission. Check server status or return to quests.")).toBeTruthy();
    expect(screen.getByRole("link", { name: "Return to quests" }).getAttribute("href")).toBe(scopedReturn);

    // The lookup hint survives route remounts within the same authenticated document.
    await user.click(screen.getByRole("button", { name: "Remount current route" }));
    expect(await screen.findByText("Submission confirmation is pending.", { exact: false })).toBeTruthy();
    const check = screen.getByRole("button", { name: "Check server status" });
    await user.click(check);
    expect(await screen.findByRole("button", { name: "Retry submission" })).toBeTruthy();
    expect(calls.filter(({ method }) => method === "POST").map(({ url }) => url.pathname)).toEqual([launchApi, submitApi]);
    await user.click(screen.getByRole("link", { name: "Return to quests" }));
    expect(await screen.findByText("Could not verify quest status.")).toBeTruthy();
    screen.getByRole("button", { name: "Retry" }).focus();
    await user.keyboard("{Enter}");
    expect(await screen.findByRole("button", { name: "Check status" })).toBeTruthy();
    expect(screen.queryByText("Checkpoint confirmed incomplete.")).toBeNull();

    await user.click(screen.getByRole("button", { name: "Remount current route" }));
    expect(await screen.findByRole("button", { name: "Check status" })).toBeTruthy();
    await user.click(screen.getByRole("button", { name: "Check status" }));
    expect(await screen.findByText("Could not verify quest status.")).toBeTruthy();
    expect(screen.getByText("Submission confirmation is pending.")).toBeTruthy();
    expect(screen.queryByText("Checkpoint confirmed incomplete.")).toBeNull();
    expect(screen.queryByRole("button", { name: "Replay First briefing" })).toBeNull();
    await user.click(screen.getByRole("button", { name: "Retry" }));
    expect(await screen.findByText("Checkpoint confirmed incomplete.")).toBeTruthy();
    const confirmationCalls = calls.filter(({ url }) => url.pathname === questsApi && url.search);
    expect(confirmationCalls).toHaveLength(5);
    expect(confirmationCalls.every(({ url, method, body }) =>
      url.search === new URL(scopedReturn, "http://localhost").search && method === "GET" && body === undefined)).toBe(true);
    expect(calls.filter(({ method }) => method === "POST").map(({ url }) => url.pathname)).toEqual([launchApi, submitApi]);
    expect(calls.some(({ url }) => url.pathname === `/api/v1/attempts/${devOtherAttemptId}`)).toBe(false);
  });

  it("uses server Continue, Review and Replay permissions, and shows independent late outcomes once", async () => {
    const actions: string[] = [];
    let submitted = false;
    let scopeReads = 0;
    const reward = { id: "grant-1", title: "Courier badge" };
    const zone = { id: "zone-1", title: "Evening district" };
    const calls = transport(({ url, body }) => {
      if (url.pathname === launchApi) {
        const { action } = JSON.parse(String(body));
        actions.push(action);
        return launchReply(action === "replay" ? devReplayAttemptId : binding.attemptId);
      }
      if (url.pathname === attemptApi) {
        return ok({ ...devAttempt(binding.attemptId, submitted ? devResult() : undefined),
          answers: [{ questionId: "question-1", selectedOptionId: "option-a" }] });
      }
      if (url.pathname === replayApi) return ok(devAttempt(devReplayAttemptId));
      if (url.pathname === submitApi) {
        submitted = true;
        return ok({ ...binding, status: "submitted", result: devResult() });
      }
      if (url.pathname === questsApi && !url.search) return ok(devSnapshot(["continue"], 1, "in_progress"));
      if (url.pathname === questsApi) {
        scopeReads++;
        const rewardGranted = scopeReads >= 2;
        const zoneOpen = scopeReads >= 3;
        return ok({
          ...devSnapshot(zoneOpen ? ["review", "replay"] : ["review"], Math.min(scopeReads + 2, 5), "completed"),
          submission: { ...binding, status: "confirmed_complete" },
          grants: rewardGranted ? [reward, reward] : [],
          pendingRewards: rewardGranted ? [] : [reward],
          zones: zoneOpen ? [{ ...zone, status: "open" }, { ...zone, status: "open" }]
            : [{ ...zone, status: "locked", lockReason: "Awaiting access confirmation.", unlockPending: true }],
        });
      }
    });
    const user = userEvent.setup();
    const screenLoad = renderRoute("/learn/quests");
    await user.click(await screen.findByRole("button", { name: "Continue First briefing" }));
    await user.click(await screen.findByRole("button", { name: "Submit gig" }));
    expect(await screen.findByRole("heading", { name: "Gig complete!" })).toBeTruthy();
    expect(screen.queryByRole("button", { name: "Replay gig" })).toBeNull();
    await user.click(screen.getByRole("link", { name: "Check quest progress" }));
    expect(await screen.findByRole("region", { name: "Pending rewards" })).toBeTruthy();
    expect(screen.getByText("Awaiting access confirmation.")).toBeTruthy();
    expect(screen.queryByRole("button", { name: "Replay First briefing" })).toBeNull();
    await user.click(screen.getByRole("button", { name: "Review First briefing" }));
    expect(await screen.findByRole("heading", { name: "Gig complete!" })).toBeTruthy();
    expect(screen.queryByRole("button", { name: "Replay gig" })).toBeNull();
    await user.click(screen.getByRole("link", { name: "Check quest progress" }));
    const rewardRegion = await screen.findByRole("region", { name: "Granted rewards" });
    expect(within(rewardRegion).getAllByText("Courier badge")).toHaveLength(1);
    expect(screen.getByText("Awaiting access confirmation.")).toBeTruthy();
    await user.click(screen.getByRole("button", { name: "Check status" }));
    const open = await screen.findByRole("region", { name: "Unlocked areas" });
    expect(within(open).getAllByText("Evening district")).toHaveLength(1);
    expect(screen.queryByText("Awaiting access confirmation.")).toBeNull();
    screenLoad.unmount();
    renderRoute(scopedReturn);
    expect(within(await screen.findByRole("region", { name: "Granted rewards" })).getAllByText("Courier badge")).toHaveLength(1);
    await user.click(screen.getByRole("button", { name: "Replay First briefing" }));
    expect(await screen.findByText("The train ___ on time.")).toBeTruthy();
    expect(new URL(screen.getByRole("link", { name: "Return to quests" }).getAttribute("href")!, "http://localhost").searchParams.has("attemptId")).toBe(false);
    expect(calls.some(({ url }) => url.pathname === replayApi)).toBe(true);
    expect(actions).toEqual(["continue", "review", "replay"]);
  });

  it("keeps launch denial generic and clears it through a bodyless read", async () => {
    const calls = transport(({ url }) => {
      if (url.pathname === questsApi) return ok(devSnapshot());
      if (url.pathname === launchApi) return failure(409);
    });
    renderRoute("/learn/quests");
    fireEvent.click(await screen.findByRole("button", { name: "Start First briefing" }));
    expect(await screen.findByText("This checkpoint activity is unavailable.")).toBeTruthy();
    expect(screen.queryByText("Private server message")).toBeNull();
    fireEvent.click(screen.getByRole("button", { name: "Check quest status" }));
    await waitFor(() => expect(screen.queryByText("This checkpoint activity is unavailable.")).toBeNull());
    expect(calls.filter(({ url }) => url.pathname === launchApi)).toHaveLength(1);
    expect(calls.filter(({ url }) => url.pathname === questsApi).map(({ method, body }) => [method, body]))
      .toEqual([["GET", undefined], ["GET", undefined]]);
  });

  it("recovers a recorded pending intent in a fresh tab through an authorized Continue", async () => {
    const calls = transport(({ url }) => {
      if (url.pathname === questsApi) return ok({ ...devSnapshot(["continue"], 2, "in_progress"), submission: { ...binding, status: "pending" } });
      if (url.pathname === launchApi) return launchReply();
      if (url.pathname === attemptApi) return ok({ ...devAttempt(), questContext: { ...binding, submitPending: true } });
      if (url.pathname === submitApi) return ok({ ...binding, status: "pending" }, 202);
    });
    renderRoute(scopedReturn);
    expect(await screen.findByText("Submission confirmation is pending.", { exact: false })).toBeTruthy();
    fireEvent.click(await screen.findByRole("button", { name: "Continue First briefing" }));
    const check = await screen.findByRole("button", { name: "Check server status" });
    expect(screen.getByText("Submission confirmation is pending.", { exact: false })).toBeTruthy();
    expect(screen.queryByRole("button", { name: "Retry submission" })).toBeNull();
    expect(screen.getByRole("radio", { name: /is/ }).matches(":disabled")).toBe(true);
    fireEvent.click(check);
    expect(await screen.findByRole("button", { name: "Retry submission" })).toBeTruthy();
    expect(calls.filter(({ method }) => method === "POST").map(({ url }) => url.pathname)).toEqual([launchApi]);
    fireEvent.click(screen.getByRole("button", { name: "Retry submission" }));
    await waitFor(() => expect(calls.filter(({ method }) => method === "POST").map(({ url }) => url.pathname)).toEqual([launchApi, submitApi]));
    expect(screen.getByText("Submission confirmation is pending.", { exact: false })).toBeTruthy();
  });

  const raceCases = (["read", "save", "submit", "replay"] as const).flatMap((operation) =>
    [200, 401].flatMap((status) => [false, true].map((sameAccount) => ({ operation, status, sameAccount }))));
  it.each(raceCases)("ignores stale $operation $status after auth changes (same account $sameAccount)", async ({ operation, status, sameAccount }) => {
    const old = waitForReply();
    const racePath = { read: questsApi, save: answerApi, submit: submitApi, replay: launchApi }[operation];
    const calls = transport(({ url }, current) => {
      if (current === 1 && url.pathname === racePath) return old.promise;
      if (url.pathname === questsApi) {
        const payload = devSnapshot(["replay"], current === 1 ? 99 : 2, "completed");
        return ok({ ...payload, quests: payload.quests.map((row) => ({
          ...row, title: current === 1 ? "Previous quest" : "Fresh quest",
        })) });
      }
      if (url.pathname === attemptApi) return ok({
        ...devAttempt(),
        answers: operation === "save" ? [] : [{ questionId: "question-1", selectedOptionId: "option-a" }],
      });
    });
    renderRoute(operation === "replay" || operation === "read" ? "/learn/quests" : attemptRoute, true, true);
    if (operation === "save") {
      fireEvent.click(await screen.findByRole("radio", { name: /is/ }));
      fireEvent.click(screen.getByRole("button", { name: "Lock answer" }));
    } else if (operation !== "read") {
      const button = operation === "replay" ? "Replay First briefing" : "Submit gig";
      fireEvent.click(await screen.findByRole("button", { name: button }));
    }
    await waitFor(() => expect(calls.some(({ url }) => url.pathname === racePath)).toBe(true));
    fireEvent.click(screen.getByRole("button", { name: sameAccount ? "Sign in again" : "Switch learner" }));
    expect(await screen.findByRole("heading", { name: "Fresh quest" })).toBeTruthy();
    const replies = {
      read: ok(devSnapshot(["replay"], 99, "completed")),
      save: ok({ questionId: "question-1", selectedOptionId: "option-a" }),
      submit: ok({ ...binding, status: "submitted", result: devResult() }),
      replay: launchReply(devOtherAttemptId),
    };
    await act(async () => old.reply(status === 401 ? failure(401) : replies[operation]));
    expect(screen.getByText(sameAccount ? learnerA.email : learnerB.email)).toBeTruthy();
    expect(screen.getByRole("heading", { name: "Fresh quest" })).toBeTruthy();
    expect(screen.queryByRole("heading", { name: "Previous quest" })).toBeNull();
    expect(screen.queryByRole("heading", { name: "Evening dispatch" })).toBeNull();
    expect(screen.queryByText("Submission confirmation is pending.")).toBeNull();
    expect(calls.some(({ url }) => url.pathname === `/api/v1/attempts/${devOtherAttemptId}`)).toBe(false);
  });

  it("removes private Quest state on current submit expiry and rereads after sign-in", async () => {
    const calls = transport(({ url }) => {
      if (url.pathname === attemptApi) return ok({ ...devAttempt(), answers: [{ questionId: "question-1", selectedOptionId: "option-a" }] });
      if (url.pathname === submitApi) return failure(401);
      if (url.pathname === questsApi) return ok(devSnapshot());
    });
    renderRoute(attemptRoute);
    fireEvent.click(await screen.findByRole("button", { name: "Submit gig" }));
    await screen.findByRole("button", { name: "Log in" });
    expect(screen.queryByText("The train ___ on time.")).toBeNull();
    await loginFromProtectedPage();
    expect(await screen.findByRole("button", { name: "Submit gig" })).toBeTruthy();
    expect(screen.queryByRole("button", { name: "Check server status" })).toBeNull();
    fireEvent.click(await screen.findByRole("link", { name: "Return to quests" }));
    expect(await screen.findByRole("heading", { name: "Evening dispatch" })).toBeTruthy();
    expect(calls.filter(({ url, method }) => url.pathname === questsApi && method === "GET")).toHaveLength(1);
  });

  it("removes private Quest state on current confirmation expiry and restores the exact read after sign-in", async () => {
    let reads = 0;
    const calls = transport(({ url }) => {
      if (url.pathname !== questsApi) return;
      reads++;
      if (reads === 2) return failure(401);
      return ok({ ...devSnapshot(["continue"], reads, "in_progress"), submission: { ...binding, status: "pending" } });
    });
    renderRoute(scopedReturn);
    fireEvent.click(await screen.findByRole("button", { name: "Check status" }));
    await screen.findByRole("button", { name: "Log in" });
    expect(screen.queryByRole("heading", { name: "Evening dispatch" })).toBeNull();
    expect(screen.queryByText("Submission confirmation is pending.")).toBeNull();
    await loginFromProtectedPage();
    expect(await screen.findByRole("button", { name: "Check status" })).toBeTruthy();
    const readsForAttempt = calls.filter(({ url }) => url.pathname === questsApi);
    expect(readsForAttempt).toHaveLength(3);
    expect(readsForAttempt.every(({ url, method }) => url.searchParams.get("attemptId") === binding.attemptId && method === "GET")).toBe(true);
  });

  it("preserves the standalone lesson resume, submit and replay while Quest is enabled", async () => {
    const standalonePath = `/api/v1/attempts/${devOtherAttemptId}`;
    const standalone = { ...devAttempt(devOtherAttemptId), questContext: undefined };
    const calls = transport(({ url, method }) => {
      if (url.pathname === `/api/v1/lessons/${lessonId}`) {
        return ok({ id: lessonId, version: 1, title: "Standalone gig", description: "Practice", toeicPart: 5, skill: "reading", groups: standalone.groups });
      }
      if (url.pathname === standalonePath) {
        return ok({ ...standalone, answers: [{ questionId: "question-1", selectedOptionId: "option-a" }] });
      }
      if (url.pathname === `${standalonePath}/submit`) return ok(devResult(devOtherAttemptId));
      if (url.pathname === `/api/v1/lessons/${lessonId}/preflight`) {
        return ok({ target: { id: lessonId, version: 1, kind: "lesson" }, activityKind: "question", resources: [], limits: { maxAssetBytes: 1024, maxTotalBytes: 1024, concurrency: 1 } });
      }
      if (url.pathname === `/api/v1/lessons/${lessonId}/prepared-attempts` && method === "POST") {
        return ok({ ...standalone, id: devReplayAttemptId });
      }
      if (url.pathname === replayApi) return ok({ ...standalone, id: devReplayAttemptId });
    });
    sessionStorage.setItem(`littlebird:lesson:${lessonId}:attempt`, devOtherAttemptId);
    renderRoute(`/learn/lessons/${lessonId}`);
    fireEvent.click(await screen.findByRole("link", { name: "Resume active attempt" }));
    fireEvent.click(await screen.findByRole("button", { name: "Submit gig" }));
    expect(await screen.findByRole("heading", { name: "Gig complete!" })).toBeTruthy();
    expect(screen.queryByRole("link", { name: "Return to quests" })).toBeNull();
    fireEvent.click(screen.getByRole("link", { name: "Replay gig" }));
    const accept = await screen.findByRole<HTMLButtonElement>("button", { name: "Accept gig" });
    await waitFor(() => expect(accept.disabled).toBe(false));
    fireEvent.click(accept);
    await waitFor(() => expect(calls.filter(({ method }) => method === "POST").map(({ url }) => url.pathname))
      .toEqual([`${standalonePath}/submit`, `/api/v1/lessons/${lessonId}/prepared-attempts`]));
    await waitFor(() => expect(calls.some(({ url }) => url.pathname === replayApi)).toBe(true));
    expect(calls.some(({ url }) => url.pathname.startsWith("/api/v1/dev/fg07/v0"))).toBe(false);
  });

  it.each([
    { change: "A → B → A", responseStatus: 200 },
    { change: "logout and log in as A", responseStatus: 401 },
  ])("clears transient submit hints after $change and discards a late $responseStatus", async ({ change, responseStatus }) => {
    const staleSubmit = waitForReply();
    const calls = transport(({ url }) => {
      if (url.pathname === submitApi) return staleSubmit.promise;
      if (url.pathname === attemptApi) return ok({
        ...devAttempt(), answers: [{ questionId: "question-1", selectedOptionId: "option-a" }],
      });
      if (url.pathname === questsApi) return ok({
        ...devSnapshot(["continue"], 2, "in_progress"),
        ...(url.search ? { submission: { ...binding, status: "pending" } } : {}),
      });
    });
    renderRoute(attemptRoute, true, true);
    const user = userEvent.setup();
    await user.click(await screen.findByRole("button", { name: "Submit gig" }));
    await waitFor(() => expect(calls.some(({ url }) => url.pathname === submitApi)).toBe(true));

    if (change === "A → B → A") {
      await user.click(screen.getByRole("button", { name: "Switch learner" }));
      expect(await screen.findByText(learnerB.email)).toBeTruthy();
      await user.click(screen.getByRole("button", { name: "Sign in again" }));
      expect(await screen.findByText(learnerA.email)).toBeTruthy();
    } else {
      await user.click(screen.getByRole("link", { name: "Return to quests" }));
      await user.click(await screen.findByRole("button", { name: "Log out" }));
      await loginFromProtectedPage();
      await waitFor(() => expect(screen.queryByRole("button", { name: "Log in" })).toBeNull());
    }

    await user.click(screen.getByRole("button", { name: "Open saved attempt" }));
    expect(await screen.findByRole("button", { name: "Submit gig" })).toBeTruthy();
    expect(screen.queryByRole("button", { name: "Check server status" })).toBeNull();
    const attemptReads = calls.filter(({ url }) => url.pathname === attemptApi).length;
    await act(async () => staleSubmit.reply(responseStatus === 401 ? failure(401) : ok({
      ...binding, status: "submitted", result: devResult(),
    })));

    expect(screen.getByRole("button", { name: "Submit gig" })).toBeTruthy();
    expect(screen.queryByRole("button", { name: "Log in" })).toBeNull();
    expect(screen.queryByText("Submission confirmation is pending.")).toBeNull();
    expect(calls.filter(({ url }) => url.pathname === attemptApi)).toHaveLength(attemptReads);
  });

  it("restores pending after a page reload only when the owned attempt reports durable intent", async () => {
    let intentPersisted = false;
    const calls = transport(({ url }) => {
      if (url.pathname === submitApi) return Promise.reject(new Error("Connection lost"));
      if (url.pathname === attemptApi) return ok({
        ...devAttempt(), answers: [{ questionId: "question-1", selectedOptionId: "option-a" }],
        questContext: { ...binding, submitPending: intentPersisted },
      });
    });
    const original = renderRoute(attemptRoute);
    fireEvent.click(await screen.findByRole("button", { name: "Submit gig" }));
    expect(await screen.findByRole("button", { name: "Check server status" })).toBeTruthy();
    original.unmount();

    const withoutIntent = renderRoute(attemptRoute);
    expect(await screen.findByRole("button", { name: "Submit gig" })).toBeTruthy();
    expect(screen.queryByText("Submission confirmation is pending.")).toBeNull();
    withoutIntent.unmount();

    intentPersisted = true;
    renderRoute(attemptRoute);
    const check = await screen.findByRole("button", { name: "Check server status" });
    expect(screen.getByText("Submission confirmation is pending.")).toBeTruthy();
    expect(screen.queryByRole("button", { name: "Submit gig" })).toBeNull();
    fireEvent.click(check);
    expect(await screen.findByRole("button", { name: "Retry submission" })).toBeTruthy();
    expect(calls.filter(({ url, method }) => url.pathname === submitApi && method === "POST")).toHaveLength(1);
    expect(calls.filter(({ url }) => url.pathname === attemptApi).every(({ method, body }) => method === "GET" && body === undefined)).toBe(true);
  });

  it.each([
    { action: "start", status: "available", reply: { ...devAttempt(), questContext: undefined } },
    { action: "continue", status: "in_progress", reply: { ...devAttempt(), questContext: { ...binding, questId: "another-quest" } } },
    { action: "review", status: "completed", reply: { ...devAttempt(binding.attemptId, devResult()), questContext: { ...binding, checkpointId: "another-checkpoint" } } },
    { action: "replay", status: "completed", reply: devAttempt(devReplayAttemptId, devResult()) },
  ] as const)("fails closed when a launched $action returns unverified activity data", async ({ action, status, reply }) => {
    const attemptId = action === "replay" ? devReplayAttemptId : binding.attemptId;
    const calls = transport(({ url }) => {
      if (url.pathname === questsApi) return ok(devSnapshot([action], 1, status));
      if (url.pathname === launchApi) return launchReply(attemptId);
      if (url.pathname === `/api/v1/attempts/${attemptId}`) return ok(reply);
    });
    renderRoute("/learn/quests");
    fireEvent.click(await screen.findByRole("button", { name: new RegExp(`^${action} First briefing$`, "i") }));
    expect(await screen.findByText("Could not verify this Quest attempt.")).toBeTruthy();
    expect(screen.queryAllByRole("radio")).toHaveLength(0);
    expect(screen.queryByRole("heading", { name: "Gig complete!" })).toBeNull();
    expect(screen.queryByRole("button", { name: "Replay gig" })).toBeNull();
    expect(calls.filter(({ method }) => method === "POST").map(({ url }) => url.pathname)).toEqual([launchApi]);
  });

  it("does not navigate after a launch response identifies the wrong checkpoint", async () => {
    const calls = transport(({ url }) => {
      if (url.pathname === questsApi) return ok(devSnapshot());
      if (url.pathname === launchApi) return ok({ ...binding, checkpointId: "another-checkpoint", target: { kind: "attempt", id: binding.attemptId } });
    });
    renderRoute("/learn/quests");
    fireEvent.click(await screen.findByRole("button", { name: "Start First briefing" }));
    expect(await screen.findByText("Could not open this checkpoint.", { exact: false })).toBeTruthy();
    expect(calls.some(({ url }) => url.pathname.startsWith("/api/v1/attempts/"))).toBe(false);
  });

  it("recovers a reloaded launch URL only after reading its exact bound activity", async () => {
    let attemptReads = 0;
    const calls = transport(({ url }) => {
      if (url.pathname === attemptApi) {
        attemptReads++;
        return ok(attemptReads === 1 ? devAttempt(devOtherAttemptId) : devAttempt(binding.attemptId, devResult()));
      }
    });
    renderRoute(questAttemptPath(binding));
    expect(await screen.findByText("Could not verify this Quest attempt.")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Retry" }));
    expect(await screen.findByRole("heading", { name: "Gig complete!" })).toBeTruthy();
    expect(screen.getByRole("link", { name: "Return to quests" }).getAttribute("href")).toBe("/learn/quests");
    expect(screen.getByRole("link", { name: "Check quest progress" }).getAttribute("href")).toBe(scopedReturn);
    expect(calls.filter(({ url }) => url.pathname === attemptApi).map(({ method }) => method)).toEqual(["GET", "GET"]);
  });

  it.each(["submit response", "follow-up read"] as const)(
    "does not confirm or return on an old result in the %s after submission",
    async (staleAt) => {
      let attempts = 0;
      const calls = transport(({ url }) => {
        if (url.pathname === attemptApi) {
          attempts++;
          if (attempts === 1) return ok({ ...devAttempt(), answers: [{ questionId: "question-1", selectedOptionId: "option-a" }] });
          const resultId = staleAt === "follow-up read" && attempts === 2 ? devOtherAttemptId : binding.attemptId;
          return ok(devAttempt(binding.attemptId, devResult(resultId)));
        }
        if (url.pathname === submitApi) {
          const resultId = staleAt === "submit response" ? devOtherAttemptId : binding.attemptId;
          return ok({ ...binding, status: "submitted", result: devResult(resultId) });
        }
      });
      renderRoute(questAttemptPath(binding));
      fireEvent.click(await screen.findByRole("button", { name: "Submit gig" }));
      expect(await screen.findByText("Could not verify this Quest attempt.")).toBeTruthy();
      expect(screen.queryByRole("heading", { name: "Gig complete!" })).toBeNull();
      expect(screen.queryByRole("link", { name: "Return to quests" })).toBeNull();
      expect(calls.filter(({ url }) => url.pathname === attemptApi)).toHaveLength(staleAt === "submit response" ? 1 : 2);
      fireEvent.click(screen.getByRole("button", { name: "Retry" }));
      expect(await screen.findByRole("heading", { name: "Gig complete!" })).toBeTruthy();
      expect(screen.getByRole("link", { name: "Return to quests" }).getAttribute("href")).toBe("/learn/quests");
      expect(screen.getByRole("link", { name: "Check quest progress" }).getAttribute("href")).toBe(scopedReturn);
      expect(calls.filter(({ method }) => method === "POST").map(({ url }) => url.pathname)).toEqual([submitApi]);
    },
  );

  it.each([
    { response: "a mismatched result", reply: () => ok(devAttempt(binding.attemptId, devResult(devOtherAttemptId))) },
    { response: "a current 403", reply: () => failure(403) },
    { response: "a current 404", reply: () => failure(404) },
  ])("keeps status recovery read-only and withholds activity controls after $response", async ({ reply }) => {
    let attemptReads = 0;
    const pending = { ...devAttempt(), questContext: { ...binding, submitPending: true } };
    const calls = transport(({ url }) => {
      if (url.pathname === attemptApi) {
        attemptReads++;
        return attemptReads === 2 ? reply() : ok(pending);
      }
    });
    renderRoute(questAttemptPath(binding));
    fireEvent.click(await screen.findByRole("button", { name: "Check server status" }));
    expect(await screen.findByText("Could not verify this Quest attempt.")).toBeTruthy();
    expect(screen.queryByRole("heading", { name: "Gig complete!" })).toBeNull();
    expect(screen.queryByRole("button", { name: "Retry submission" })).toBeNull();
    expect(screen.queryAllByRole("radio")).toHaveLength(0);
    fireEvent.click(screen.getByRole("button", { name: "Retry" }));
    expect(await screen.findByRole("button", { name: "Check server status" })).toBeTruthy();
    expect(calls.filter(({ url }) => url.pathname === attemptApi).map(({ method }) => method)).toEqual(["GET", "GET", "GET"]);
    expect(calls.some(({ method }) => method === "POST")).toBe(false);
  });

  it("discards a delayed successful result after the checkpoint selector changes on the same Attempt URL", async () => {
    const previous = waitForReply();
    let attemptReads = 0;
    const calls = transport(({ url }) => {
      if (url.pathname === attemptApi) return ++attemptReads === 1 ? previous.promise : ok(devAttempt());
    });
    function CheckpointNavigation() {
      const navigate = useNavigate();
      return <button type="button" onClick={() => navigate(questAttemptPath({ ...binding, checkpointId: "another-checkpoint" }))}>
        Open another checkpoint
      </button>;
    }
    render(<MemoryRouter initialEntries={[questAttemptPath(binding)]}><AuthProvider>
      <CheckpointNavigation />
      <AppRoutes enableDevQuests />
    </AuthProvider></MemoryRouter>);
    await waitFor(() => expect(attemptReads).toBe(1));
    fireEvent.click(screen.getByRole("button", { name: "Open another checkpoint" }));
    expect(await screen.findByText("Could not verify this Quest attempt.")).toBeTruthy();
    await act(async () => previous.reply(ok(devAttempt(binding.attemptId, devResult()))));
    expect(screen.getByText("Could not verify this Quest attempt.")).toBeTruthy();
    expect(screen.queryByRole("heading", { name: "Gig complete!" })).toBeNull();
    expect(calls.filter(({ url }) => url.pathname === attemptApi).map(({ method }) => method)).toEqual(["GET", "GET"]);
  });
});

describe("T055 Map read scopes", () => {
  const progressPath = "/api/v1/progress/me";
  const worldPath = "/api/v1/world/maps";
  const mapPaths = [progressPath, worldPath];
  // The learner level shown in the HUD marks which world read the Map rendered.
  const world = (level = 1) => ok({ level, maps: [{ id: "night-city", name: "Night City", requiredLevel: 1, unlocked: true, zones: [] }] });
  const levelText = (level: number) => `Your level: ${level}`;
  const mapCalls = (calls: Call[]) => calls.filter(({ url }) => mapPaths.includes(url.pathname));
  const progress = () => ok({ lessons: [], parts: [] });

  afterEach(() => vi.unstubAllGlobals());

  it.each(mapPaths)("ignores a late 401 from %s after leaving Map and signing in as B", async (path) => {
    const previous = waitForReply();
    const calls = transport(({ url }, session) => {
      if (session === 1 && url.pathname === path) return previous.promise;
      if (url.pathname === progressPath) return progress();
      if (url.pathname === worldPath) return world();
      if (url.pathname === questsApi) {
        const snapshot = devSnapshot();
        return ok({ ...snapshot, quests: snapshot.quests.map((quest) => ({
          ...quest, title: session === 1 ? "Learner A Quest" : "Learner B Quest",
        })) });
      }
    });
    renderRoute("/learn/map", true, true);
    await screen.findByText("Scanning Night City…");
    await waitFor(() => expect(mapCalls(calls)).toHaveLength(mapPaths.length));
    fireEvent.click(screen.getByRole("link", { name: "Open quests" }));
    expect(await screen.findByRole("heading", { name: "Learner A Quest" })).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Switch learner" }));
    expect(await screen.findByRole("heading", { name: "Learner B Quest" })).toBeTruthy();

    await act(async () => previous.reply(failure(401)));
    expect(screen.queryByRole("button", { name: "Log in" })).toBeNull();
    expect(screen.getByText(learnerB.email)).toBeTruthy();
    expect(screen.getByRole("heading", { name: "Learner B Quest" })).toBeTruthy();
    expect(mapCalls(calls).every(({ signal }) => signal?.aborted)).toBe(true);
  });

  it.each(mapPaths)("invalidates the old %s request when Retry replaces a failed read", async (path) => {
    const previous = waitForReply();
    const counts = new Map<string, number>();
    const calls = transport(({ url: { pathname } }) => {
      if (!mapPaths.includes(pathname)) return;
      const count = (counts.get(pathname) ?? 0) + 1;
      counts.set(pathname, count);
      if (count === 1) return pathname === path ? previous.promise : failure(503);
      if (pathname === worldPath) return world(7);
      return progress();
    });
    renderRoute("/learn/map");
    const retry = await screen.findByRole("button", { name: "Retry" });
    expect(screen.getByRole("link", { name: "Open quests" })).toBeTruthy();
    const initial = mapCalls(calls);
    expect(initial).toHaveLength(mapPaths.length);
    fireEvent.click(retry);
    expect(await screen.findByText(levelText(7))).toBeTruthy();

    await act(async () => previous.reply(failure(401)));
    expect(screen.queryByRole("button", { name: "Log in" })).toBeNull();
    expect(screen.getByText(levelText(7))).toBeTruthy();
    expect(initial.every(({ signal }) => signal?.aborted)).toBe(true);
    expect(mapCalls(calls).slice(mapPaths.length).every(({ signal }) => signal?.aborted === false)).toBe(true);
  });

  it.each(["ready", "loading"])("starts a fresh Map read when switching learners from a %s Map", async (initialState) => {
    const previous = waitForReply();
    const next = waitForReply();
    const calls = transport(({ url }, session) => {
      if (url.pathname === worldPath) return world(session === 1 ? 3 : 4);
      if (url.pathname === progressPath) {
        if (session !== 1) return next.promise;
        return initialState === "ready" ? progress() : previous.promise;
      }
    });
    renderRoute("/learn/map", true, true);
    if (initialState === "ready") await screen.findByText(levelText(3));
    await waitFor(() => expect(mapCalls(calls)).toHaveLength(mapPaths.length));
    fireEvent.click(screen.getByRole("button", { name: "Switch learner on this page" }));
    expect(await screen.findByText(learnerB.email)).toBeTruthy();
    expect(screen.queryByText(levelText(3))).toBeNull();
    expect(screen.getByText("Scanning Night City…")).toBeTruthy();

    await act(async () => previous.reply(progress()));
    expect(screen.queryByText(levelText(3))).toBeNull();
    expect(screen.getByText("Scanning Night City…")).toBeTruthy();
    await act(async () => next.reply(progress()));
    expect(await screen.findByText(levelText(4))).toBeTruthy();
    expect(mapCalls(calls).slice(0, mapPaths.length).every(({ signal }) => signal?.aborted)).toBe(true);
    expect(mapCalls(calls)).toHaveLength(mapPaths.length * 2);
  });

  it("ignores a late 401 from a map gig list after switching learners on Map", async () => {
    const gigsPath = "/api/v1/world/maps/night-city/gigs";
    const previous = waitForReply();
    const calls = transport(({ url: { pathname } }, session) => {
      if (pathname === progressPath) return progress();
      if (pathname === worldPath) return ok({ level: 1, maps: [{
        id: "night-city", name: "Night City", requiredLevel: 1, unlocked: true,
        zones: [{ id: "net-cafe", locationId: "map-zone", name: "Net Café", toeicPart: 5, available: true }],
      }] });
      if (pathname === gigsPath) {
        return session === 1
          ? previous.promise
          : ok([{ locationId: "map-zone", lessonId, placementId: "placement-b", title: "Learner B practice", toeicPart: 5, kind: "practice" }]);
      }
    });
    renderRoute("/learn/map", true, true);
    await waitFor(() => expect(calls.some(({ url }) => url.pathname === gigsPath)).toBe(true));
    fireEvent.click(screen.getByRole("button", { name: "Switch learner on this page" }));
    await screen.findByRole("heading", { name: "Learner B practice" });

    await act(async () => previous.reply(failure(401)));
    expect(screen.getByText(learnerB.email)).toBeTruthy();
    expect(screen.getByRole("heading", { name: "Learner B practice" })).toBeTruthy();
    expect(calls.find(({ url }) => url.pathname === gigsPath)?.signal?.aborted).toBe(true);
  });

  it.each(mapPaths)("still signs in again after a current 401 from %s", async (path) => {
    const calls = transport(({ url }, session) => {
      if (session === 1 && url.pathname === path) return failure(401);
      if (url.pathname === progressPath) return progress();
      if (url.pathname === worldPath) return world(5);
    });
    renderRoute("/learn/map");
    await loginFromProtectedPage();
    expect(await screen.findByText(levelText(5))).toBeTruthy();
    expect(screen.getByRole("link", { name: "Open quests" })).toBeTruthy();
    expect(mapCalls(calls)).toHaveLength(mapPaths.length * 2);
  });
});

