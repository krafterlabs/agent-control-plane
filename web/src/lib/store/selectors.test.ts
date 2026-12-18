import { readFileSync } from "node:fs";
import path from "node:path";
import { describe, expect, it } from "vitest";
import { parseState } from "@/lib/api/parse-state";
import { TESTDATA } from "@/lib/api/testdata-path";
import {
  selectAgentsByAttention,
  selectEventsByKind,
  selectQueue,
  selectSummary,
} from "./selectors";

describe("selectors", () => {
  const state = parseState(JSON.parse(readFileSync(path.join(TESTDATA, "state.json"), "utf8"))).state;

  it("summary counts match fixture counts", () => {
    const summary = selectSummary(state);
    expect(summary.running).toBe(2);
    expect(summary.waitingOnYou).toBe(1);
    expect(summary.queued).toBe(2);
    expect(summary.blocked).toBe(1);
  });

  it("orders agents by attention", () => {
    const agents = selectAgentsByAttention(state);
    expect(agents[0]?.state).toBe("reported");
    expect(agents[1]?.state).toBe("blocked");
    const runningIndex = agents.findIndex((t) => t.state === "running");
    const queuedIndex = agents.findIndex((t) => t.state === "queued");
    expect(runningIndex).toBeGreaterThan(-1);
    expect(queuedIndex).toBeGreaterThan(runningIndex);
  });

  it("lists queued and reserved tickets with reasons", () => {
    const queue = selectQueue(state);
    expect(queue.length).toBe(2);
    expect(queue.some((row) => row.ticket.state === "reserved")).toBe(true);
    expect(queue[0]?.ticket.reason).not.toBe("");
  });

  it("filters events by kind", () => {
    const events = [
      { time: "", ticket: "", name: "", kind: "state" as const, from: "", to: "" },
      { time: "", ticket: "", name: "", kind: "quota" as const, from: "", to: "" },
    ];
    expect(selectEventsByKind(events, "quota")).toHaveLength(1);
    expect(selectEventsByKind(events, "all")).toHaveLength(2);
  });
});