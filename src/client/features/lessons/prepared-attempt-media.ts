import { releaseMedia, type ReadyMedia } from "./media-readiness";

// A navigation within this tab keeps the verified object URLs alive until the attempt exits.
const pending = new Map<string, Map<string, ReadyMedia>>();
const releases = new Map<string, ReturnType<typeof setTimeout>>();

export function mediaKey(id: string, version: number): string {
  return JSON.stringify([id, version]);
}

export function handOffMedia(attemptId: string, media: Map<string, ReadyMedia>): void {
  const scheduled = releases.get(attemptId);
  if (scheduled) clearTimeout(scheduled);
  releases.delete(attemptId);
  const previous = pending.get(attemptId);
  if (previous) releaseMedia(previous);
  pending.set(attemptId, media);
}

export function takeMedia(attemptId: string): Map<string, ReadyMedia> | undefined {
  const scheduled = releases.get(attemptId);
  if (scheduled) clearTimeout(scheduled);
  releases.delete(attemptId);
  return pending.get(attemptId);
}

export function releaseAttemptMedia(attemptId: string): void {
  if (!pending.has(attemptId)) return;
  // StrictMode runs a cleanup followed by a setup without leaving the route.
  const scheduled = setTimeout(() => {
    const media = pending.get(attemptId);
    if (media) releaseMedia(media);
    pending.delete(attemptId);
    releases.delete(attemptId);
  }, 0);
  releases.set(attemptId, scheduled);
}
