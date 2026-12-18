import { describe, expect, it } from "vitest";
import { EVENT_RING_SIZE } from "./constants";
import { prependEventRing } from "./event-buffer";
import type { WatchEvent } from "./types";

const sample = (n: number): WatchEvent => ({
  time: `2026-12-18T12:${String(n).padStart(2, "0")}:00Z`,
  ticket: `t-${n}`,
  name: `t-${n}`,
  kind: "state",
  from: "",
  to: "running",
});

describe("prependEventRing", () => {
  it("caps the buffer at five hundred events", () => {
    let events: WatchEvent[] = [];
    for (let i = 0; i < 600; i += 1) {
      events = prependEventRing(events, sample(i));
    }
    expect(events.length).toBe(EVENT_RING_SIZE);
    expect(events[0]?.ticket).toBe("t-599");
  });
});