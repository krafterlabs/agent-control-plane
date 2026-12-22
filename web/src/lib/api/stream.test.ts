import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { STREAM_RECONNECT_CAP_MS, STREAM_RECONNECT_INITIAL_MS, STREAM_SEEN_LIMIT } from "./constants";
import { acceptReplayEvent, createEventStream } from "./stream";
import type { WatchEvent } from "./types";

const baseEvent: WatchEvent = {
  time: "2026-12-18T12:40:00Z",
  ticket: "docs-dashboard",
  name: "docs-dashboard",
  kind: "new",
  from: "",
  to: "queued",
};

describe("acceptReplayEvent", () => {
  it("dedupes replayed events by content hash", () => {
    const seen = new Set<string>();
    const seenNew = new Set<string>();
    const known = new Set<string>();
    expect(acceptReplayEvent(seen, seenNew, baseEvent, known)).toBe(true);
    expect(acceptReplayEvent(seen, seenNew, baseEvent, known)).toBe(false);
  });

  it("skips new events for tickets already known", () => {
    const seen = new Set<string>();
    const seenNew = new Set<string>();
    const known = new Set(["docs-dashboard"]);
    expect(acceptReplayEvent(seen, seenNew, baseEvent, known)).toBe(false);
  });
});

describe("createEventStream reconnect backoff", () => {
  beforeEach(() => {
    vi.useFakeTimers();
  });

  afterEach(() => {
    vi.useRealTimers();
  });

  it("doubles reconnect delay up to the cap", async () => {
    const delays: number[] = [];
    const setTimeoutImpl = ((fn: () => void, ms?: number) => {
      delays.push(ms ?? 0);
      return setTimeout(fn, ms);
    }) as typeof setTimeout;
    const statuses: string[] = [];
    const fetchImpl: typeof fetch = async () => {
      throw new Error("down");
    };
    const stream = createEventStream(
      {
        onStatus: (s) => statuses.push(s.kind),
        onEvent: () => {},
      },
      { fetchImpl, setTimeoutImpl, now: () => 0 },
    );
    await vi.runOnlyPendingTimersAsync();
    await vi.runOnlyPendingTimersAsync();
    stream.abort();
    expect(delays[0]).toBe(STREAM_RECONNECT_INITIAL_MS);
    expect(delays[1]).toBe(STREAM_RECONNECT_INITIAL_MS * 2);
    expect(delays[2]).toBeLessThanOrEqual(STREAM_RECONNECT_CAP_MS);
  });
});
describe("createEventStream replay memory", () => {
  it("forgets the oldest event once the seen limit is reached", async () => {
    const line = (i: number) => `data: ${JSON.stringify({ ...baseEvent, ticket: `t${i}`, name: `t${i}` })}\n\n`;
    const body = [...Array.from({ length: STREAM_SEEN_LIMIT + 1 }, (_, i) => line(i)), line(STREAM_SEEN_LIMIT), line(0)].join("");
    const got: string[] = [];
    const stream = createEventStream(
      { onStatus: () => {}, onEvent: (e) => got.push(e.ticket) },
      { fetchImpl: async () => new Response(body, { status: 200 }), setTimeoutImpl: (() => 0) as unknown as typeof setTimeout },
    );
    await vi.waitFor(() => expect(got.length).toBeGreaterThanOrEqual(STREAM_SEEN_LIMIT + 2));
    stream.abort();
    expect(got).toHaveLength(STREAM_SEEN_LIMIT + 2);
    expect(got.at(-1)).toBe("t0");
  });
});
