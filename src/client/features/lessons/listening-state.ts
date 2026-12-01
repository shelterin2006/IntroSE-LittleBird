export function listeningKey(attemptId: string, groupId: string, audioId: string, version: number): string {
  return "littlebird:played:" + JSON.stringify([attemptId, groupId, audioId, version]);
}

export function wasPlayed(key?: string): boolean {
  try { return key !== undefined && sessionStorage.getItem(key) === "1"; } catch { return false; }
}

export function rememberPlay(key?: string): void {
  try { if (key !== undefined) sessionStorage.setItem(key, "1"); } catch { /* Storage can be disabled. */ }
}
