import type { AuthUser } from "../../auth/auth-api";
import type { QuestSnapshot, QuestSubmissionRef } from "../quest-state";

export const firstLearner: AuthUser = {
  id: "learner-a",
  email: "learner-a@example.test",
  role: "learner",
};

export const secondLearner: AuthUser = {
  id: "learner-b",
  email: "learner-b@example.test",
  role: "learner",
};

// These are normalized UI projections of the examples in the U06 spec. The
// FG07 owners still need to approve the transport and wire representation.
export const activeSubmission: QuestSubmissionRef = {
  checkpointId: "example-checkpoint",
  attemptId: "example-attempt",
};

export const mixedQuestSnapshot: QuestSnapshot = {
  revision: 1,
  quests: [
    {
      id: "evening-dispatch",
      title: "Evening dispatch",
      status: "in_progress",
      checkpoints: [
        {
          id: "z-briefing",
          title: "Dispatch briefing",
          status: "available",
          actions: [{ kind: "start", target: { kind: "lesson", id: "dispatch-briefing" } }],
        },
        {
          id: activeSubmission.checkpointId,
          title: "Decode the signal",
          status: "in_progress",
          actions: [{ kind: "continue", target: { kind: "attempt", id: activeSubmission.attemptId } }],
        },
        {
          id: "b-locked",
          title: "Open the relay",
          status: "locked",
          lockReason: "Complete the signal checkpoint first.",
        },
        {
          id: "a-replay",
          title: "Practice the call",
          status: "completed",
          actions: [
            { kind: "review", target: { kind: "attempt", id: "previous-call" } },
            { kind: "replay", target: { kind: "lesson", id: "practice-call" } },
          ],
        },
        {
          id: "c-review",
          title: "Read the handoff",
          status: "completed",
          actions: [{ kind: "review", target: { kind: "attempt", id: "handoff-result" } }],
        },
      ],
    },
    {
      id: "next-shift",
      title: "Next shift",
      status: "locked",
      lockReason: "Finish Evening dispatch first.",
      checkpoints: [],
    },
  ],
  grants: [],
  zones: [],
};

export const emptyQuestSnapshot: QuestSnapshot = {
  revision: 2,
  quests: [],
  grants: [],
  zones: [],
};

export const pendingQuestSnapshot: QuestSnapshot = {
  ...mixedQuestSnapshot,
  revision: 2,
  submission: { ...activeSubmission, status: "pending" },
};

export const incompleteQuestSnapshot: QuestSnapshot = {
  ...pendingQuestSnapshot,
  revision: 4,
  submission: { ...activeSubmission, status: "confirmed_incomplete" },
};

export const completeQuestSnapshot: QuestSnapshot = {
  ...mixedQuestSnapshot,
  revision: 5,
  quests: mixedQuestSnapshot.quests.map((quest) => ({
    ...quest,
    checkpoints: quest.checkpoints.map((checkpoint) => (
      checkpoint.id === activeSubmission.checkpointId
        ? { ...checkpoint, status: "completed", actions: [] }
        : checkpoint
    )),
  })),
  submission: { ...activeSubmission, status: "confirmed_complete" },
  grants: [{ id: "dispatch-grant", title: "Station badge" }],
  zones: [{
    id: "side-station",
    title: "Side station",
    status: "open",
    nextAction: { kind: "sector", part: 2 },
  }],
};

export const finishedQuestSnapshot: QuestSnapshot = {
  ...completeQuestSnapshot,
  quests: completeQuestSnapshot.quests
    .filter(({ id }) => id === "evening-dispatch")
    .map(({ id, title, checkpoints }) => ({
      id,
      title,
      status: "completed",
      checkpoints: checkpoints.map((checkpoint) => ({
        id: checkpoint.id,
        title: checkpoint.title,
        status: "completed",
      })),
    })),
};

export const secondLearnerQuestSnapshot: QuestSnapshot = {
  ...emptyQuestSnapshot,
  revision: 1,
  quests: [{ id: "day-shift", title: "Day shift", status: "available", checkpoints: [] }],
};
