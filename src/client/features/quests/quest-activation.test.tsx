import { render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import type { ReactNode } from "react";
import { MemoryRouter, Route, Routes } from "react-router";
import { afterEach, expect, it, vi } from "vitest";
import { RequireRole } from "../../shared/route-guards";
import { AuthProvider } from "../auth/auth-context";
import { AdminQuestActivationPage } from "./admin-quest-activation-page";
import { QuestCheckpointNotice } from "./quest-checkpoint-notice";
import { QuestPrerequisite } from "./quest-prerequisite";
import { firstLearner } from "./test/fixtures";
import { json, mockTransport } from "./test/quest-harness";

afterEach(() => vi.unstubAllGlobals());

const rule = { lessonId: "first", minimumCorrectPercent: 80 };
const starter = { questId: "dev-starter", questTitle: "Dispatch training", rule, checkpointLessonIds: [] };
const signalRule = { ...rule, minimumCorrectPercent: 75 };
const editor = {
  quests: [starter, { questId: "signal-check", questTitle: "Signal Check", rule: signalRule, checkpointLessonIds: ["signal-lesson"] }],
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
  expect(JSON.parse(String(update?.[1]?.body))).toEqual({ questId: "signal-check", rule: submitted, expected: signalRule });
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
  await user.click(screen.getByRole("button", { name: "Reload rule" }));
  await waitFor(() => expect((screen.getByLabelText("Minimum correct answers (%)") as HTMLInputElement).value).toBe("95"));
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
