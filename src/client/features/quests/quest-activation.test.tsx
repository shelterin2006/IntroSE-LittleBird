import { render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import type { ReactNode } from "react";
import { MemoryRouter, Route, Routes } from "react-router";
import { afterEach, expect, it, vi } from "vitest";
import { RequireRole } from "../../shared/route-guards";
import { AuthProvider } from "../auth/auth-context";
import type { AdminQuest, QuestCheckpointInput } from "./quest-activation-api";
import { AdminQuestActivationPage } from "./admin-quest-activation-page";
import { QuestCheckpointNotice } from "./quest-checkpoint-notice";
import { QuestPrerequisite } from "./quest-prerequisite";
import { firstLearner } from "./test/fixtures";
import { json, mockTransport } from "./test/quest-harness";

afterEach(() => vi.unstubAllGlobals());

const rule = { lessonId: "first", minimumCorrectPercent: 80 };
const starter = {
  questId: "dev-starter", questTitle: "Dispatch training", rule, checkpointLessonIds: [],
  checkpoints: [], rewardTitle: "", status: "published", version: 1,
};
const signalRule = { ...rule, minimumCorrectPercent: 75 };
const editor = {
  quests: [starter, { ...starter, questId: "signal-check", questTitle: "Signal Check", rule: signalRule, checkpointLessonIds: ["signal-lesson"] }],
  lessons: [
    { id: "first", title: "First prerequisite", slug: "first-prerequisite", part: 5 },
    { id: "second", title: "Second prerequisite", slug: "second-prerequisite", part: 5 },
    { id: "signal-lesson", title: "Signal checkpoint", slug: "signal-checkpoint", part: 5 },
  ],
};

function renderSignedIn(role: "admin" | "learner", child: ReactNode) {
  return render(
    <MemoryRouter>
      <AuthProvider>
        <Routes>
          <Route element={<RequireRole role={role} />}>
            <Route path="/" element={child} />
          </Route>
        </Routes>
      </AuthProvider>
    </MemoryRouter>,
  );
}

it("submits the new lesson and score with the rule the administrator loaded", async () => {
  const submitted = { lessonId: "second", minimumCorrectPercent: 0 };
  const transport = mockTransport([], { ...firstLearner, role: "admin" }, async (_path, init) =>
    json({ data: init?.method === "PUT" ? submitted : editor }));
  const user = userEvent.setup();
  renderSignedIn("admin", <AdminQuestActivationPage />);

  await user.selectOptions(await screen.findByLabelText("Quest"), "signal-check");
  expect(screen.queryByRole("option", { name: /Signal checkpoint/ })).toBeNull();
  await user.selectOptions(screen.getByLabelText("Prerequisite lesson"), "second");
  const score = screen.getByLabelText("Minimum correct answers (%)");
  await user.clear(score);
  await user.type(score, "0");
  await user.click(screen.getByRole("button", { name: "Save rule" }));

  expect(await screen.findByText("Quest rule saved.")).toBeTruthy();
  const update = transport.requests().find(([, init]) => init?.method === "PUT");
  expect(update?.[0]).toBe("/api/v1/admin/quests/activation");
  expect(JSON.parse(String(update?.[1]?.body))).toEqual({ questId: "signal-check", rule: submitted, expected: signalRule, expectedVersion: 1 });
});

it("shows the lesson metadata even when the linked lesson is no longer selectable", async () => {
  mockTransport([], { ...firstLearner, role: "admin" }, async () => json({ data: {
    ...editor,
    quests: [{ ...starter, checkpoints: [{
      title: "Find the signal", lessonId: "archived-lesson", minimumCorrectPercent: 75, replayAllowed: true,
      lesson: { title: "ETS Test 4", slug: "ets2024-t04-part-3", part: 3, version: 2, status: "archived" },
    }] }],
  } }));
  renderSignedIn("admin", <AdminQuestActivationPage />);

  const checkpoints = within(await screen.findByRole("region", { name: "Checkpoints" }));
  expect(checkpoints.getByRole("heading", { name: "Find the signal" })).toBeTruthy();
  expect(checkpoints.getByRole("link", { name: "ETS Test 4" }).getAttribute("href")).toBe("/admin/lessons/archived-lesson");
  expect(checkpoints.getByText(/Part 3 · Version 2 · Archived/)).toBeTruthy();
  expect(checkpoints.getByText("ets2024-t04-part-3")).toBeTruthy();
  expect(checkpoints.getByText("Pass score: 75% · Replay allowed")).toBeTruthy();
});

it("requires a reload after an edit conflict", async () => {
  const updated = { ...editor, quests: [{ ...starter, rule: { lessonId: "second", minimumCorrectPercent: 95 } }] };
  let reads = 0;
  mockTransport([], { ...firstLearner, role: "admin" }, async (_path, init) =>
    init?.method === "PUT" ? json({ error: { code: "QUEST_ACTIVATION_CHANGED" } }, 409)
      : json({ data: reads++ === 0 ? editor : updated }));
  const user = userEvent.setup();
  renderSignedIn("admin", <AdminQuestActivationPage />);

  await screen.findByLabelText("Prerequisite lesson");
  await user.click(screen.getByRole("button", { name: "Save rule" }));
  expect(await screen.findByRole("alert")).toBeTruthy();
  expect((screen.getByRole("button", { name: "Save rule" }) as HTMLButtonElement).disabled).toBe(true);
  await user.click(screen.getByRole("button", { name: "Reload quests" }));
  await waitFor(() => expect((screen.getByLabelText("Minimum correct answers (%)") as HTMLInputElement).value).toBe("95"));
});

it("can set the first activation rule for a manually assigned quest", async () => {
  const transport = mockTransport([], { ...firstLearner, role: "admin" }, async (_path, init) =>
    json({ data: init?.method === "PUT" ? rule : { ...editor, quests: [{ ...starter, rule: null }] } }));
  const user = userEvent.setup();
  renderSignedIn("admin", <AdminQuestActivationPage />);
  await user.selectOptions(await screen.findByLabelText("Prerequisite lesson"), "first");
  await user.type(screen.getByLabelText("Minimum correct answers (%)"), "80");
  await user.click(screen.getByRole("button", { name: "Save rule" }));
  await screen.findByText("Quest rule saved.");
  const update = transport.requests().find(([, init]) => init?.method === "PUT");
  expect(JSON.parse(String(update?.[1]?.body))).toEqual({ questId: "dev-starter", rule, expected: null, expectedVersion: 1 });
});

it("authors in an empty catalog, reorders checkpoints, saves, publishes and confirms archive", async () => {
  let quests: AdminQuest[] = [];
  let created: Record<string, unknown> = {};
  const transport = mockTransport([], { ...firstLearner, role: "admin" }, async (path, init) => {
    if (init?.method === "POST" && path === "/api/v1/admin/quests") {
      created = JSON.parse(String(init.body));
      quests = [{
        ...starter, questId: String(created.questId), questTitle: String(created.title),
        rule: { lessonId: "first", minimumCorrectPercent: 90 }, checkpointLessonIds: ["signal-lesson", "second"],
        status: "draft", checkpoints: created.checkpoints as QuestCheckpointInput[], rewardTitle: "New badge",
      }];
      return json({ data: {} }, 201);
    }
    if (init?.method === "POST" && String(path).endsWith("/publish")) {
      quests = quests.map((quest) => ({ ...quest, status: "published", version: 2 }));
    }
    if (init?.method === "POST" && String(path).endsWith("/archive")) {
      quests = quests.map((quest) => ({ ...quest, status: "archived", version: 3 }));
    }
    return json({ data: { ...editor, quests } });
  });

  const user = userEvent.setup();
  renderSignedIn("admin", <AdminQuestActivationPage />);
  await user.click(await screen.findByRole("button", { name: "New quest" }));
  const save = screen.getByRole("button", { name: "Save draft" }) as HTMLButtonElement;
  expect(save.disabled).toBe(true);
  await user.type(screen.getByLabelText("Quest title"), "Coastal patrol");
  await user.selectOptions(screen.getByLabelText("Prerequisite lesson"), "first");
  const score = screen.getByLabelText("Minimum correct answers to unlock (%)");
  await user.clear(score);
  await user.type(score, "90");
  const first = within(screen.getByRole("group", { name: "Checkpoint 1" }));
  expect((first.getByRole("option", { name: /First prerequisite/ }) as HTMLOptionElement).disabled).toBe(true);
  await user.type(first.getByLabelText("Checkpoint title"), "Send the report");
  await user.selectOptions(first.getByLabelText("Checkpoint lesson"), "second");
  await user.click(screen.getByRole("button", { name: "Add checkpoint" }));
  const second = within(screen.getByRole("group", { name: "Checkpoint 2" }));
  await user.type(second.getByLabelText("Checkpoint title"), "Find the signal");
  await user.selectOptions(second.getByLabelText("Checkpoint lesson"), "signal-lesson");
  await user.click(second.getByLabelText("Allow replay after completion"));
  await user.click(second.getByRole("button", { name: "Move up" }));
  await user.type(screen.getByLabelText("Completion badge name (optional)"), "New badge");
  await user.click(save);
  expect(await screen.findByText("Quest draft saved.")).toBeTruthy();
  expect(created).toMatchObject({
    title: "Coastal patrol", rule: { lessonId: "first", minimumCorrectPercent: 90 }, rewardTitle: "New badge",
    checkpoints: [
      { title: "Find the signal", lessonId: "signal-lesson", minimumCorrectPercent: 100, replayAllowed: true },
      { title: "Send the report", lessonId: "second", minimumCorrectPercent: 100, replayAllowed: false },
    ],
  });
  await user.click(await screen.findByRole("button", { name: "Publish quest" }));
  expect(await screen.findByText("Quest published.")).toBeTruthy();
  await user.click(await screen.findByRole("button", { name: "Archive quest" }));
  expect(transport.requests().some(([path]) => String(path).endsWith("/archive"))).toBe(false);
  expect(screen.getByText(/Learners who already have it can still complete it/)).toBeTruthy();
  await user.click(screen.getByRole("button", { name: "Archive quest" }));
  expect(await screen.findByText("Quest archived.")).toBeTruthy();
  await screen.findByRole("option", { name: "Coastal patrol · Archived" });
  expect(screen.queryByRole("button", { name: "Save rule" })).toBeNull();
  expect(screen.queryByRole("button", { name: "Archive quest" })).toBeNull();
});

it("retains values and the same create ID after the first save reply fails", async () => {
  let write = 0;
  const transport = mockTransport([], { ...firstLearner, role: "admin" }, async (_path, init) => {
    if (init?.method === "POST" && ++write === 1) throw new Error("lost create reply");
    return json({ data: { ...editor, quests: [] } });
  });
  const user = userEvent.setup();
  renderSignedIn("admin", <AdminQuestActivationPage />);
  await user.click(await screen.findByRole("button", { name: "New quest" }));
  await user.type(screen.getByLabelText("Quest title"), "Retry draft");
  await user.selectOptions(screen.getByLabelText("Prerequisite lesson"), "first");
  await user.type(screen.getByLabelText("Checkpoint title"), "First step");
  await user.selectOptions(screen.getByLabelText("Checkpoint lesson"), "second");

  await user.click(screen.getByRole("button", { name: "Save draft" }));
  expect((await screen.findByRole("alert")).textContent).toContain("Could not save the quest.");
  expect((screen.getByLabelText("Quest title") as HTMLInputElement).value).toBe("Retry draft");
  await user.click(screen.getByRole("button", { name: "Save draft" }));
  expect(await screen.findByText("Quest draft saved.")).toBeTruthy();
  const posts = transport.requests().filter(([, init]) => init?.method === "POST");
  expect(posts).toHaveLength(2);
  expect(posts[0]?.[1]?.body).toEqual(posts[1]?.[1]?.body);
});

it("shows the threshold and the learner's best submission with a link to the prerequisite", async () => {
  const refresh = vi.fn();
  const user = userEvent.setup();
  mockTransport([], firstLearner, async () => json({ data: { assignedQuestIds: ["route-patrol"], requirements: [
    {
      questId: "dev-starter", questTitle: "Dispatch training", minimumCorrectPercent: 80,
      lesson: { id: "first", title: "First prerequisite" },
      bestScore: { correctCount: 2, totalCount: 3 }, qualified: false,
    },
    {
      questId: "signal-check", questTitle: "Signal Check", minimumCorrectPercent: 75,
      lesson: { id: "second", title: "Second prerequisite" }, qualified: false,
    },
  ] } }));
  renderSignedIn("learner", <QuestPrerequisite onRefresh={refresh} knownQuestIds={["route-patrol"]} />);

  expect(await screen.findByText("Your best result is 2/3 correct (66%).")).toBeTruthy();
  expect(screen.getByText("Score at least 80% on the prerequisite lesson.")).toBeTruthy();
  const starter = screen.getByRole("article", { name: "Dispatch training" });
  const signal = screen.getByRole("article", { name: "Signal Check" });
  expect(within(starter).getByRole("link", { name: "Open prerequisite lesson" }).getAttribute("href")).toBe("/learn/lessons/first");
  expect(within(signal).getByRole("link", { name: "Open prerequisite lesson" }).getAttribute("href")).toBe("/learn/lessons/second");
  await user.click(screen.getByRole("button", { name: "Check quest status" }));
  expect(refresh).toHaveBeenCalledOnce();
});


it("points learners to Quest when they open a checkpoint lesson directly", async () => {
  const transport = mockTransport([], firstLearner, async () => json({ data: { checkpoint: true } }));
  renderSignedIn("learner", <QuestCheckpointNotice lessonId="signal-lesson" />);

  expect(await screen.findByText(/Open it from Quests to earn checkpoint credit/)).toBeTruthy();
  expect(screen.getByRole("link", { name: "Open Quests" }).getAttribute("href")).toBe("/learn/quests");
  expect(transport.requests().some(([path]) => path === "/api/v1/quests/checkpoint-lessons/signal-lesson")).toBe(true);
});

it("refreshes the quest list if assignment commits between the two reads", async () => {
  const refresh = vi.fn();
  mockTransport([], firstLearner, async () => json({ data: {
    assignedQuestIds: ["signal-check"], requirements: [],
  } }));
  renderSignedIn("learner", <QuestPrerequisite onRefresh={refresh} knownQuestIds={[]} />);

  await waitFor(() => expect(refresh).toHaveBeenCalledOnce());
  expect(screen.queryByText("No quests are currently available.")).toBeNull();
});
