import type { ItemFeedback } from "../lessons/types";

export type ReviewFilter = "All" | "Mistakes" | "Unanswered";
export const secondsLeft = (remaining: number, elapsed: number) => Math.max(0, Math.ceil((remaining - elapsed) / 1000));
export function countdown(seconds: number) {
  return `${String(Math.floor(seconds / 60)).padStart(2, "0")}:${String(seconds % 60).padStart(2, "0")}`;
}
export function numbersUnanswered(ids: string[], saved: ReadonlyMap<string, string>) {
  return ids.flatMap((id, i) => saved.has(id) ? [] : [i + 1]);
}
export function filterItems(items: ItemFeedback[], filter: ReviewFilter) {
  return items.filter((item) => filter === "All" || item.outcome === (filter === "Mistakes" ? "incorrect_answered" : "unanswered"));
}
