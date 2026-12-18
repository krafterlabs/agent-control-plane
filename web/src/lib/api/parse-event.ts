import { asString, isRecord } from "./guards";
import type { WatchEvent, WatchEventKind } from "./types";

const WATCH_KINDS: WatchEventKind[] = [
  "state",
  "activity",
  "new",
  "stalled",
  "done",
  "quota",
];

export function parseWatchEvent(raw: unknown): WatchEvent | null {
  if (!isRecord(raw)) {
    return null;
  }
  const time = asString(raw.time);
  const ticket = asString(raw.ticket);
  const name = asString(raw.name);
  const kindRaw = asString(raw.kind);
  const from = asString(raw.from);
  const to = asString(raw.to);
  if (time === null || ticket === null || name === null || kindRaw === null || from === null || to === null) {
    return null;
  }
  if (!WATCH_KINDS.includes(kindRaw as WatchEventKind)) {
    return null;
  }
  return {
    time,
    ticket,
    name,
    kind: kindRaw as WatchEventKind,
    from,
    to,
  };
}

export function watchEventContentHash(event: WatchEvent): string {
  return [event.time, event.ticket, event.name, event.kind, event.from, event.to].join("\t");
}