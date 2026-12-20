import { describe, expect, it } from "vitest";
import type { Step } from "@/lib/domain/steps";
import { CARD_MIN_W, edgePath, layoutRunMap, MAX_CARD_W, PAD, PX_PER_MINUTE } from "./layout";

const MIN = 60_000;
const NOW = 100 * MIN;
const step = (over: Partial<Step>): Step =>
  ({
    id: "a",
    state: "done",
    deps: [],
    dependents: [],
    startedAt: null,
    endedAt: null,
    elapsedMs: null,
    ...over,
  }) as Step;

describe("layoutRunMap", () => {
  it("is empty without steps", () => {
    expect(layoutRunMap([], NOW).hasData).toBe(false);
  });

  it("places a step at its start time with width from its duration", () => {
    const l = layoutRunMap(
      [step({ id: "a", startedAt: 10 * MIN, endedAt: 30 * MIN }), step({ id: "b", startedAt: 20 * MIN, endedAt: 25 * MIN })],
      NOW,
    );
    const a = l.nodes.find((n) => n.id === "a")!;
    const b = l.nodes.find((n) => n.id === "b")!;
    expect(a.x).toBe(PAD);
    expect(b.x).toBe(PAD + 10 * PX_PER_MINUTE);
    expect(a.w).toBe(20 * PX_PER_MINUTE);
    expect(b.w).toBe(CARD_MIN_W);
  });

  it("shares a row between steps that do not overlap and splits those that do", () => {
    const l = layoutRunMap(
      [
        step({ id: "a", startedAt: 0, endedAt: 10 * MIN }),
        step({ id: "b", startedAt: 5 * MIN, endedAt: 12 * MIN }),
        step({ id: "c", startedAt: 40 * MIN, endedAt: 50 * MIN }),
      ],
      NOW,
    );
    const row = (id: string) => l.nodes.find((n) => n.id === id)!.row;
    expect(row("a")).toBe(0);
    expect(row("b")).toBe(1);
    expect(row("c")).toBe(0);
  });

  it("places a queued step after the now line and after what it waits on", () => {
    const l = layoutRunMap(
      [
        step({ id: "a", state: "running", startedAt: 90 * MIN }),
        step({ id: "q", state: "queued", deps: ["a"] }),
      ],
      NOW,
    );
    const q = l.nodes.find((n) => n.id === "q")!;
    expect(q.x).toBeGreaterThan(l.nowX);
    expect(q.timeKnown).toBe(true);
  });

  it("marks a finished step with no recorded time as unknown rather than inventing one", () => {
    const l = layoutRunMap([step({ id: "a", startedAt: 10 * MIN, endedAt: 20 * MIN }), step({ id: "old" })], NOW);
    expect(l.nodes.find((n) => n.id === "old")?.timeKnown).toBe(false);
  });

  it("draws an edge per dependency, dashed when the target has not started", () => {
    const l = layoutRunMap(
      [step({ id: "a", startedAt: 0, endedAt: 5 * MIN }), step({ id: "q", state: "queued", deps: ["a"] })],
      NOW,
    );
    expect(l.edges).toHaveLength(1);
    expect(l.edges[0]).toMatchObject({ from: "a", to: "q", dashed: true });
  });

  it("caps the width of a step that has run for days so Fit can still show the run", () => {
    const l = layoutRunMap([step({ id: "a", state: "running", startedAt: NOW - 3 * 24 * 60 * MIN })], NOW);
    expect(l.nodes[0]?.w).toBe(MAX_CARD_W);
  });

  it("survives a dependency cycle", () => {
    const l = layoutRunMap([step({ id: "a", deps: ["b"] }), step({ id: "b", deps: ["a"] })], NOW);
    expect(l.nodes).toHaveLength(2);
  });
});

describe("edgePath", () => {
  it("leaves the source and enters the target horizontally", () => {
    expect(edgePath(0, 0, 100, 50)).toBe("M 0 0 C 50 0, 50 50, 100 50");
  });
});
