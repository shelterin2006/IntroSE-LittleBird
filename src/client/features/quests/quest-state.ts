// The read boundary supplies a normalized projection. D1–D3 own the eventual wire format.
export type QuestProgress = "available" | "in_progress" | "locked" | "completed";

export type QuestTarget =
  | { kind: "lesson" | "attempt"; id: string }
  | { kind: "sector"; part: number };

export interface QuestAction {
  kind: QuestActionKind;
  target: QuestTarget;
}

export type QuestActionKind = "start" | "continue" | "review" | "replay";

export interface QuestCheckpoint {
  id: string;
  title: string;
  status: QuestProgress;
  lockReason?: string;
  actions?: readonly QuestAction[];
  lessonId?: string;
  allowedActions?: readonly QuestActionKind[];
  minimumCorrectPercent?: number;
  abandonAttemptId?: string;
}

export interface Quest extends QuestCheckpoint {
  checkpoints: readonly QuestCheckpoint[];
}

export interface QuestSubmissionRef {
  questId?: string;
  checkpointId: string;
  attemptId: string;
}

export interface QuestSubmission extends QuestSubmissionRef {
  status: "pending" | "confirmed_incomplete" | "confirmed_complete";
}

export interface QuestReward {
  id: string;
  title: string;
}

interface QuestZone {
  id: string;
  title: string;
}

export type QuestZoneAccess = QuestZone & (
  | { status: "pending" }
  | { status: "locked"; lockReason: string; unlockPending?: boolean }
  | { status: "open"; nextAction?: QuestTarget }
);

export interface QuestSnapshot {
  // Ordered by the authoritative read adapter within the learner's Quest projection.
  revision: number;
  quests: readonly Quest[];
  submission?: QuestSubmission;
  grants: readonly QuestReward[];
  pendingRewards?: readonly QuestReward[];
  zones: readonly QuestZoneAccess[];
  nextAction?: QuestTarget;
}

export function latestQuestSnapshot(current: QuestSnapshot | undefined, incoming: QuestSnapshot): QuestSnapshot {
  return current && current.revision >= incoming.revision ? current : incoming;
}

export function resolveQuestSubmission(snapshot: QuestSnapshot | undefined, submitted?: QuestSubmissionRef): QuestSubmission | undefined {
  const result = snapshot?.submission;
  if (!submitted || (result?.checkpointId === submitted.checkpointId && result.attemptId === submitted.attemptId
    && (submitted.questId === undefined || result.questId === submitted.questId))) {
    return result;
  }
  return { ...submitted, status: "pending" };
}

const activityId = /^[A-Za-z0-9_-]+$/;

export function questTargetPath(target: QuestTarget): string | undefined {
  if (target.kind === "sector") {
    return Number.isInteger(target.part) && target.part >= 1 && target.part <= 7
      ? `/learn/sectors/${target.part}`
      : undefined;
  }
  if (typeof target.id !== "string" || !activityId.test(target.id)) return undefined;
  if (target.kind === "lesson") return `/learn/lessons/${target.id}`;
  if (target.kind === "attempt") return `/learn/attempts/${target.id}`;
  return undefined;
}

export function questResultNextPath({ nextAction }: QuestSnapshot): string | undefined {
  // A sector destination must come from the confirmed open zone row.
  return nextAction && nextAction.kind !== "sector" ? questTargetPath(nextAction) : undefined;
}

export function availableQuestActions(item: Quest | QuestCheckpoint): readonly QuestAction[] {
  if (item.status === "locked") return [];
  return (item.actions ?? []).filter(({ kind, target }) => {
    if (!questTargetPath(target)) return false;
    switch (kind) {
      case "start":
        return target.kind === "lesson";
      case "continue":
      case "review":
        return target.kind === "attempt";
      case "replay":
        return target.kind === "lesson" || target.kind === "attempt";
    }
  });
}

export function uniqueQuestOutcomes<T extends { id: string }>(outcomes: readonly T[]): readonly T[] {
  const seen = new Set<string>();
  return outcomes.filter(({ id }) => {
    if (seen.has(id)) return false;
    seen.add(id);
    return true;
  });
}

export function pendingQuestRewards({ grants, pendingRewards = [] }: QuestSnapshot): readonly QuestReward[] {
  const grantedIds = new Set(grants.map(({ id }) => id));
  return uniqueQuestOutcomes(pendingRewards).filter(({ id }) => !grantedIds.has(id));
}
