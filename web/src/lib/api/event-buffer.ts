import { EVENT_RING_SIZE } from "./constants";
import type { WatchEvent } from "./types";

export function prependEventRing(events: WatchEvent[], event: WatchEvent, limit = EVENT_RING_SIZE): WatchEvent[] {
  const next = [event, ...events];
  if (next.length > limit) {
    next.length = limit;
  }
  return next;
}