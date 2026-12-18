import type { StateCounts, StateSummary } from "./types";

export function buildSummary(counts: StateCounts): StateSummary {
  return {
    running: counts.running ?? 0,
    waitingOnYou: counts.reported ?? 0,
    queued: (counts.queued ?? 0) + (counts.reserved ?? 0),
    blocked: counts.blocked ?? 0,
  };
}