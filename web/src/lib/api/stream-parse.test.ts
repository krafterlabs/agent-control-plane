import { describe, expect, it } from "vitest";
import { feedSseBuffer, parseSseChunk } from "./stream-parse";

describe("feedSseBuffer", () => {
  it("parses events across chunk boundaries", () => {
    const part1 = ": ping\n\ndata: {\"time\":\"2026-12-18T12:40:00Z\",\"ticket\":\"a\",\"name\":\"a\",\"kind\":\"state\",\"from\":\"\",\"to\":\"running\"}\n\n";
    const part2 = "data: {\"time\":\"2026-12-18T12:41:00Z\",\"ticket\":\"b\",\"name\":\"b\",\"kind\":\"state\",\"from\":\"\",\"to\":\"running\"}\n\n";
    const first = feedSseBuffer("", part1.slice(0, 40));
    const second = feedSseBuffer(first.buffer, part1.slice(40) + part2);
    expect(first.events.length + second.events.length).toBe(2);
  });

  it("ignores comment and ping lines", () => {
    const events = parseSseChunk(": ping\n: keepalive\ndata: {\"time\":\"2026-12-18T12:40:00Z\",\"ticket\":\"a\",\"name\":\"a\",\"kind\":\"state\",\"from\":\"\",\"to\":\"running\"}");
    expect(events).toHaveLength(1);
  });
});