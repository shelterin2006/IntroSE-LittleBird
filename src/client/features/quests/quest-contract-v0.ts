import { ApiError } from "../../shared/api";
import type {
  Quest, QuestActionKind, QuestCheckpoint, QuestProgress, QuestReward, QuestSnapshot,
  QuestSubmission, QuestTarget, QuestZoneAccess,
} from "./quest-state";

export const QUEST_DEV_VERSION = "fg07-dev/v0";
const opaqueID = /^[A-Za-z0-9_-]{1,128}$/;
const activityID = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/;
const progressStatuses = ["available", "in_progress", "locked", "completed"] as const;
const actionKinds = ["start", "continue", "review", "replay"] as const;
const submissionStatuses = ["pending", "confirmed_incomplete", "confirmed_complete"] as const;

export interface QuestReadReference {
  questId?: string;
  checkpointId?: string;
  attemptId?: string;
}

export interface QuestAttemptContext {
  contractVersion: typeof QUEST_DEV_VERSION;
  questId: string;
  checkpointId: string;
  attemptId: string;
  submitPending?: boolean;
}

function invalid() {
  return new Error("The server returned invalid quest information.");
}

function record(value: unknown): Record<string, unknown> {
  if (typeof value !== "object" || value === null || Array.isArray(value)) throw invalid();
  return value as Record<string, unknown>;
}

function text(value: unknown): string {
  if (typeof value !== "string" || !value.trim()) throw invalid();
  return value;
}

function safeQuestReference(value: unknown): value is string {
  return typeof value === "string" && opaqueID.test(value);
}

function isActivityID(value: unknown): value is string {
  return typeof value === "string" && activityID.test(value);
}

function activityId(value: unknown): string {
  if (!isActivityID(value)) throw invalid();
  return value;
}

function id(value: unknown): string {
  if (!safeQuestReference(value)) throw invalid();
  return value;
}

function list<T>(value: unknown, decodeItem: (item: unknown) => T): T[] {
  if (!Array.isArray(value)) throw invalid();
  return value.map(decodeItem);
}

function enumValue<T extends string>(value: unknown, options: readonly T[]): T {
  for (const option of options) {
    if (value === option) return option;
  }
  throw invalid();
}

function versioned(value: unknown) {
  const data = record(value);
  if (data.contractVersion !== QUEST_DEV_VERSION) throw invalid();
  return data;
}

function identity(value: unknown): QuestReward {
  const data = record(value);
  return { id: id(data.id), title: text(data.title) };
}

function checkUniqueIDs<T extends { id: string }>(rows: T[]): T[] {
  if (new Set(rows.map((row) => row.id)).size !== rows.length) throw invalid();
  return rows;
}

function item(data: Record<string, unknown>) {
  const status: QuestProgress = enumValue(data.status, progressStatuses);
  const lockReason = status === "locked" ? text(data.lockReason) : undefined;
  return { ...identity(data), status, lockReason };
}

function checkpoint(value: unknown): QuestCheckpoint {
  const data = record(value);
  const result = item(data);
  const allowedActions: QuestActionKind[] = list(data.allowedActions, (action) => enumValue(action, actionKinds));
  if (new Set(allowedActions).size !== allowedActions.length || (result.status === "locked" && allowedActions.length)) {
    throw invalid();
  }
  const minimum = data.minimumCorrectPercent;
  if (minimum !== undefined && (typeof minimum !== "number" || !Number.isInteger(minimum) || minimum < 1 || minimum > 100)) {
    throw invalid();
  }
  return { ...result, lessonId: activityId(data.lessonId), allowedActions,
    ...(minimum === undefined ? {} : { minimumCorrectPercent: minimum }),
    ...(data.abandonAttemptId === undefined ? {} : { abandonAttemptId: activityId(data.abandonAttemptId) }) };
}

function quest(value: unknown): Quest {
  const data = record(value);
  if (data.allowedActions !== undefined && list(data.allowedActions, (action) => enumValue(action, actionKinds)).length > 0) {
    throw invalid();
  }
  return { ...item(data), checkpoints: checkUniqueIDs(list(data.checkpoints, checkpoint)) };
}

function target(value: unknown): QuestTarget {
  const data = record(value);
  if (data.kind === "lesson" || data.kind === "attempt") return { kind: data.kind, id: activityId(data.id) };
  if (data.kind === "sector" && typeof data.part === "number" && Number.isInteger(data.part) && data.part >= 1 && data.part <= 7) {
    return { kind: "sector", part: data.part };
  }
  throw invalid();
}

function zone(value: unknown): QuestZoneAccess {
  const data = record(value);
  const row = identity(data);
  switch (data.status) {
    case "locked":
      if (data.unlockPending !== undefined && typeof data.unlockPending !== "boolean") throw invalid();
      return { ...row, status: "locked", lockReason: text(data.lockReason), unlockPending: data.unlockPending };
    case "pending":
      return { ...row, status: "pending" };
    case "open":
      return { ...row, status: "open", nextAction: data.nextAction === undefined ? undefined : target(data.nextAction) };
    default:
      throw invalid();
  }
}

export function decodeQuestReadReference(params: URLSearchParams): QuestReadReference {
  const reference: QuestReadReference = {};
  for (const key of params.keys()) {
    if (key !== "questId" && key !== "checkpointId" && key !== "attemptId") throw unavailableReference();
  }
  for (const key of ["questId", "checkpointId", "attemptId"] as const) {
    const values = params.getAll(key);
    if (!values.length) continue;
    const value = values[0];
    if (values.length !== 1 || !(key === "attemptId" ? isActivityID(value) : safeQuestReference(value))) throw unavailableReference();
    reference[key] = value;
  }
  if (reference.checkpointId && !reference.questId && !reference.attemptId) {
    throw unavailableReference();
  }
  return reference;
}

function unavailableReference() {
  return new ApiError(404, "QUEST_NOT_AVAILABLE", "Quest information is unavailable.");
}

export function questReferenceSearch(reference: QuestReadReference): URLSearchParams {
  const query = new URLSearchParams();
  for (const key of ["questId", "checkpointId", "attemptId"] as const) {
    const value = reference[key];
    if (value !== undefined) query.set(key, value);
  }
  return query;
}

export function decodeQuestSnapshot(value: unknown, reference: QuestReadReference): QuestSnapshot {
  const data = versioned(value);
  if (typeof data.revision !== "number" || !Number.isSafeInteger(data.revision) || data.revision < 0) throw invalid();
  const quests = checkUniqueIDs(list(data.quests, quest));
  if (reference.questId !== undefined) {
    const [selected] = quests;
    if (quests.length !== 1 || selected?.id !== reference.questId ||
        (reference.checkpointId !== undefined && !selected.checkpoints.some((entry) => entry.id === reference.checkpointId))) {
      throw invalid();
    }
  } else if (reference.checkpointId !== undefined && reference.attemptId === undefined) {
    throw invalid();
  }

  let submission: QuestSubmission | undefined;
  if (data.submission !== undefined) {
    const evidence = record(data.submission);
    const questId = id(evidence.questId);
    const checkpointId = id(evidence.checkpointId);
    const attemptId = activityId(evidence.attemptId);
    if ((reference.questId !== undefined && reference.questId !== questId) ||
        (reference.checkpointId !== undefined && reference.checkpointId !== checkpointId) ||
        (reference.attemptId !== undefined && reference.attemptId !== attemptId) ||
        !quests.some((row) => row.id === questId && row.checkpoints.some((entry) => entry.id === checkpointId))) throw invalid();
    submission = { questId, checkpointId, attemptId, status: enumValue(evidence.status, submissionStatuses) };
  }
  if (reference.attemptId !== undefined && (quests.length !== 1 || submission === undefined)) throw invalid();

  return {
    revision: data.revision,
    quests,
    submission,
    grants: list(data.grants, identity),
    pendingRewards: list(data.pendingRewards, identity),
    zones: list(data.zones, zone),
    ...(data.nextAction === undefined ? {} : { nextAction: target(data.nextAction) }),
  };
}

export function decodeQuestAttemptContext(value: unknown, expected: QuestReadReference): QuestAttemptContext {
  const data = versioned(value);
  const questId = id(data.questId);
  const checkpointId = id(data.checkpointId);
  const attemptId = activityId(data.attemptId);
  if ((expected.questId && expected.questId !== questId) ||
      (expected.checkpointId && expected.checkpointId !== checkpointId) ||
      (expected.attemptId && expected.attemptId !== attemptId)) throw invalid();
  if (data.submitPending !== undefined && typeof data.submitPending !== "boolean") throw invalid();
  return {
    contractVersion: QUEST_DEV_VERSION, questId, checkpointId, attemptId,
    ...(data.submitPending !== undefined ? { submitPending: data.submitPending } : {}),
  };
}

export function decodeQuestLaunch(value: unknown, expected: QuestReadReference): QuestAttemptContext {
  const binding = decodeQuestAttemptContext(value, expected);
  const destination = target(record(value).target);
  if (destination.kind !== "attempt" || destination.id !== binding.attemptId) throw invalid();
  return binding;
}

export function decodeQuestSubmit(value: unknown, binding: QuestAttemptContext): "submitted" | "pending" {
  decodeQuestAttemptContext(value, binding);
  const data = record(value);
  const status = enumValue(data.status, ["submitted", "pending"]);
  if (status === "pending" && data.result !== undefined) throw invalid();
  if (status === "submitted" && record(data.result).attemptId !== binding.attemptId) throw invalid();
  return status;
}
