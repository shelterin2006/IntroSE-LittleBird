import { Link } from "react-router";
import { useContentLanguage } from "../../shared/content-language";
import { StatusBanner } from "../../shared/status-banner";
import { WorldLoadingScreen } from "../world/WorldLoadingScreen";
import {
  availableQuestActions,
  pendingQuestRewards,
  questResultNextPath,
  questTargetPath,
  uniqueQuestOutcomes,
  type Quest,
  type QuestAction,
  type QuestActionKind,
  type QuestCheckpoint,
  type QuestSnapshot,
  type QuestSubmissionRef,
} from "./quest-state";
import { QuestPrerequisite } from "./quest-prerequisite";
import { useQuest, type ReadQuest } from "./use-quest";

const progressLabels = {
  available: "Available",
  in_progress: "In progress",
  locked: "Locked",
  completed: "Completed",
} satisfies Record<QuestCheckpoint["status"], string>;

const actionLabels = {
  start: "Start",
  continue: "Continue",
  review: "Review",
  replay: "Replay",
} satisfies Record<QuestAction["kind"], string>;

interface QuestPageProps {
  readQuest: ReadQuest;
  submission?: QuestSubmissionRef;
  refreshKey?: string | number;
  scopeKey?: string;
  showPrerequisite?: boolean;
  showAllQuestsLink?: boolean;
  onAbandon?: (attemptId: string) => Promise<void>;
  onLaunch?: (questId: string, checkpointId: string, action: QuestActionKind) => Promise<void>;
  launchBusy?: boolean;
  launchError?: string;
}

function QuestActions({ item, launch, busy, confirming }: {
  item: Quest | QuestCheckpoint;
  launch?: (kind: QuestActionKind) => Promise<void>;
  busy?: boolean;
  confirming?: boolean;
}) {
  if (launch) {
    const actions = item.allowedActions?.filter((kind) => !confirming || kind === "continue");
    if (item.status === "locked" || !actions?.length) return null;
    return (
      <div className="actions actions-inline quest-actions">
        {actions.map((kind) => (
          <button key={kind} type="button" className="btn btn-small" disabled={busy}
            aria-label={`${actionLabels[kind]} ${item.title}`} onClick={() => void launch(kind)}>
            {actionLabels[kind]}
          </button>
        ))}
      </div>
    );
  }
  const actions = availableQuestActions(item);
  if (actions.length === 0) return null;

  return (
    <div className="actions actions-inline quest-actions">
      {actions.map((action) => {
        const path = questTargetPath(action.target);
        if (!path) return null;
        const label = actionLabels[action.kind];
        return (
          <Link
            key={`${action.kind}:${path}`}
            className="btn btn-small"
            to={path}
            aria-label={`${label} ${item.title}`}
          >
            {label}
          </Link>
        );
      })}
    </div>
  );
}

function QuestProgress({ item }: { item: Quest | QuestCheckpoint }) {
  return (
    <span className="quest-progress" data-status={item.status}>
      {progressLabels[item.status]}
    </span>
  );
}

function QuestCard({
  quest,
  allowActions,
  pendingCheckpointId,
  onLaunch,
  onAbandon,
  launchBusy,
}: {
  quest: Quest;
  allowActions: boolean;
  pendingCheckpointId?: string;
  onLaunch?: QuestPageProps["onLaunch"];
  onAbandon?: QuestPageProps["onAbandon"];
  launchBusy?: boolean;
}) {
  const { lang } = useContentLanguage();
  const questHasPendingCheckpoint = quest.checkpoints.some((checkpoint) => checkpoint.id === pendingCheckpointId);

  return (
    <article className="panel quest-card" aria-label={quest.title}>
      <header className="quest-item-header">
        <h2>{quest.title}</h2>
        <QuestProgress item={quest} />
      </header>
      {quest.status === "locked" && quest.lockReason && <p className="quest-lock-reason">{quest.lockReason}</p>}
      {allowActions && !onLaunch && !questHasPendingCheckpoint && <QuestActions item={quest} />}
      {quest.checkpoints.length > 0 && (
        <ol className="quest-checkpoints" aria-label={`Checkpoints for ${quest.title}`}>
          {quest.checkpoints.map((checkpoint) => (
            <li key={checkpoint.id}>
              <div className="quest-checkpoint">
                <div className="quest-item-header">
                  <h3>{checkpoint.title}</h3>
                  <QuestProgress item={checkpoint} />
                </div>
                {checkpoint.minimumCorrectPercent !== undefined && (
                  <p className="muted">{lang === "vi"
                    ? `Trả lời đúng ít nhất ${checkpoint.minimumCorrectPercent}% để vượt chặng.`
                    : `Get at least ${checkpoint.minimumCorrectPercent}% correct to pass.`}</p>
                )}
                {checkpoint.status === "locked" && checkpoint.lockReason && (
                  <p className="quest-lock-reason">{checkpoint.lockReason}</p>
                )}
                {allowActions && quest.status !== "locked" && (onLaunch || pendingCheckpointId !== checkpoint.id) && (
                  <QuestActions item={checkpoint} busy={launchBusy} confirming={pendingCheckpointId === checkpoint.id}
                    launch={onLaunch ? (kind) => onLaunch(quest.id, checkpoint.id, kind) : undefined} />
                )}
                {allowActions && onAbandon && checkpoint.abandonAttemptId && pendingCheckpointId !== checkpoint.id && (
                  <button type="button" className="btn btn-danger btn-small quest-abandon" disabled={launchBusy}
                    aria-label={lang === "vi" ? `Bỏ lượt ${checkpoint.title}` : `Abandon attempt for ${checkpoint.title}`}
                    onClick={() => {
                      const id = checkpoint.abandonAttemptId;
                      if (id && window.confirm(lang === "vi"
                        ? "Bỏ lượt đang làm? Câu đã trả lời trong lượt này sẽ không được dùng lại. Các chặng đã hoàn thành vẫn được giữ."
                        : "Abandon this attempt? If you return, you will start this checkpoint with a fresh attempt. Completed checkpoints stay saved.")) {
                        void onAbandon(id);
                      }
                    }}>
                    {lang === "vi" ? "Bỏ lượt đang làm" : "Abandon attempt"}
                  </button>
                )}
              </div>
            </li>
          ))}
        </ol>
      )}
    </article>
  );
}

function QuestOutcomes({ snapshot, allowNextAction }: { snapshot: QuestSnapshot; allowNextAction: boolean }) {
  const rewards = uniqueQuestOutcomes(snapshot.grants);
  const pendingRewards = pendingQuestRewards(snapshot);
  const zones = uniqueQuestOutcomes(snapshot.zones);
  const openZones = zones.filter((zone) => zone.status === "open");
  const lockedZones = zones.filter((zone) => zone.status === "locked");
  const pendingZones = zones.filter((zone) => zone.status === "pending");
  const nextPath = allowNextAction ? questResultNextPath(snapshot) : undefined;
  if (rewards.length === 0 && pendingRewards.length === 0 && zones.length === 0 && !nextPath) return null;

  return (
    <aside className="panel quest-outcomes" aria-label="Quest outcomes">
      {rewards.length > 0 && (
        <section aria-label="Granted rewards">
          <h2>Granted rewards</h2>
          <ul>{rewards.map((reward) => <li key={reward.id}>{reward.title}</li>)}</ul>
        </section>
      )}
      {pendingRewards.length > 0 && (
        <section aria-label="Pending rewards">
          <h2>Pending rewards</h2>
          <ul>{pendingRewards.map((reward) => <li key={reward.id}>{reward.title}</li>)}</ul>
        </section>
      )}
      {lockedZones.length > 0 && (
        <section aria-label="Locked areas">
          <h2>Locked areas</h2>
          <ul>
            {lockedZones.map((zone) => (
              <li key={zone.id}>
                <span>{zone.title}</span>
                <p className="quest-lock-reason">{zone.lockReason}</p>
                {zone.unlockPending && <p className="muted">Unlock pending</p>}
              </li>
            ))}
          </ul>
        </section>
      )}
      {pendingZones.length > 0 && (
        <section aria-label="Pending unlocks">
          <h2>Pending unlocks</h2>
          <ul>{pendingZones.map((zone) => <li key={zone.id}>{zone.title}</li>)}</ul>
        </section>
      )}
      {openZones.length > 0 && (
        <section aria-label="Unlocked areas">
          <h2>Unlocked areas</h2>
          <ul>
            {openZones.map((zone) => {
              const path = allowNextAction && zone.nextAction ? questTargetPath(zone.nextAction) : undefined;
              return (
                <li key={zone.id}>
                  <span>{zone.title}</span>
                  {path && (
                    <div className="quest-actions">
                      <Link className="btn btn-small" to={path}>Continue to {zone.title}</Link>
                    </div>
                  )}
                </li>
              );
            })}
          </ul>
        </section>
      )}
      {nextPath && <Link className="btn btn-primary" to={nextPath}>Continue to next activity</Link>}
    </aside>
  );
}

export function QuestPage({ readQuest, submission, refreshKey, scopeKey, showPrerequisite, showAllQuestsLink, onLaunch, onAbandon, launchBusy, launchError }: QuestPageProps) {
  const { lang } = useContentLanguage();
  const { view, retry } = useQuest(readQuest, { submission, refreshKey, scopeKey });
  const unavailable = view.status === "unavailable";
  const snapshot = unavailable ? undefined : view.snapshot;
  const ready = view.status === "ready";
  const pending = !unavailable && view.submission?.status === "pending";
  const confirmedIncomplete = !unavailable && view.submission?.status === "confirmed_incomplete";
  const pendingOutcomes = snapshot && (pendingQuestRewards(snapshot).length > 0 ||
    snapshot.zones.some((zone) => zone.status === "pending" || (zone.status === "locked" && zone.unlockPending)));

  const quests = snapshot?.quests ?? [];
  const openQuests = quests.filter((quest) => quest.status !== "completed");
  const completedQuests = quests.filter((quest) => quest.status === "completed");

  function renderQuestList(items: readonly Quest[], label: string) {
    if (items.length === 0) return null;
    return (
      <ul className="quest-list" aria-label={label}>
        {items.map((quest) => (
          <li key={quest.id}>
            <QuestCard quest={quest} allowActions={ready}
              pendingCheckpointId={pending && (!view.submission?.questId || view.submission.questId === quest.id)
                ? view.submission?.checkpointId : undefined}
              onLaunch={onLaunch} onAbandon={onAbandon} launchBusy={launchBusy} />
          </li>
        ))}
      </ul>
    );
  }

  return (
    <section className="quest-page" aria-labelledby="quest-page-title">
      <header className="page-header">
        <h1 id="quest-page-title">Quests</h1>
        <div className="actions actions-inline">
          {showAllQuestsLink && <Link className="btn btn-primary" to="/learn/quests">{lang === "vi" ? "Tất cả Quest" : "All quests"}</Link>}
          <Link className="btn" to="/learn/map">Return to District Map</Link>
        </div>
      </header>

      {view.status === "loading" && <WorldLoadingScreen label="Loading quests…" />}
      {view.status === "unverified" && (
        <StatusBanner kind="error">
          <div className="quest-banner-content">
            <span>Could not verify quest status.</span>
            <button className="btn btn-small" type="button" onClick={retry}>Retry</button>
          </div>
        </StatusBanner>
      )}
      {unavailable && <StatusBanner kind="error">Quest information is unavailable.</StatusBanner>}
      {ready && launchError && (
        <StatusBanner kind="error">
          <span>{launchError}</span>
          <button className="btn btn-small" type="button" onClick={retry}>Check quest status</button>
        </StatusBanner>
      )}
      {pending && (
        <StatusBanner kind="warning">
          <div className="quest-banner-content">
            <span>Submission confirmation is pending.</span>
            {ready && <button className="btn btn-small" type="button" onClick={retry}>Check status</button>}
          </div>
        </StatusBanner>
      )}
      {confirmedIncomplete && <StatusBanner kind="info">Checkpoint confirmed incomplete.</StatusBanner>}
      {ready && !pending && pendingOutcomes && onLaunch && (
        <button className="btn btn-small" type="button" onClick={retry}>Check status</button>
      )}
      {ready && !showPrerequisite && snapshot?.quests.length === 0 && <p>No quests are currently available.</p>}

      {snapshot && (
        <>
          {(!ready || pending) && <p className="muted">Last confirmed quest progress</p>}
          {ready && showPrerequisite && snapshot.quests.length > 0 && (
            <p className="muted">{lang === "vi"
              ? "Để được tính checkpoint, hãy bắt đầu hoặc tiếp tục bài từ trang Quest."
              : "Start or continue an activity from Quests to earn checkpoint credit."}</p>
          )}
          <div className="quest-content">
            {renderQuestList(openQuests, "Quests")}
            <QuestOutcomes snapshot={snapshot} allowNextAction={ready && !pending} />
          </div>
          {ready && showPrerequisite && <QuestPrerequisite onRefresh={retry} knownQuestIds={quests.map((quest) => quest.id)} />}
          {completedQuests.length > 0 && (
            <section className="quest-completed" aria-labelledby="completed-quests-heading">
              <h2 id="completed-quests-heading">{lang === "vi" ? "Quest đã hoàn thành" : "Completed quests"}</h2>
              {renderQuestList(completedQuests, lang === "vi" ? "Quest đã hoàn thành" : "Completed quests")}
            </section>
          )}
        </>
      )}
    </section>
  );
}
