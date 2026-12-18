import { parseWatchEvent } from "./parse-event";
import type { WatchEvent } from "./types";

const DATA_PREFIX = "data: ";

export function parseSseChunk(chunk: string): WatchEvent[] {
  const events: WatchEvent[] = [];
  const lines = chunk.split("\n");
  for (const line of lines) {
    if (!line.startsWith(DATA_PREFIX)) {
      continue;
    }
    const raw = line.slice(DATA_PREFIX.length);
    try {
      const parsed = parseWatchEvent(JSON.parse(raw));
      if (parsed !== null) {
        events.push(parsed);
      }
    } catch {
    }
  }
  return events;
}

export function feedSseBuffer(buf: string, chunk: string): { buffer: string; events: WatchEvent[] } {
  let next = buf + chunk;
  const events: WatchEvent[] = [];
  let idx = next.indexOf("\n\n");
  while (idx >= 0) {
    events.push(...parseSseChunk(next.slice(0, idx)));
    next = next.slice(idx + 2);
    idx = next.indexOf("\n\n");
  }
  return { buffer: next, events };
}