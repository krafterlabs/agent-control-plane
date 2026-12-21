import { describe, expect, it } from "vitest";
import type { Step } from "@/lib/domain/steps";
import { CARD_MIN_W, edgePath, layoutRunMap, linkPath, MAX_CARD_W, PAD, PX_PER_MINUTE, TARGET_W } from "./layout";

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

  it("compresses the time axis for a step that has run for days so Fit can still show the run", () => {
    const l = layoutRunMap([step({ id: "a", state: "running", startedAt: NOW - 3 * 24 * 60 * MIN })], NOW);
    expect(l.nodes[0]?.w).toBeLessThanOrEqual(Math.min(MAX_CARD_W, TARGET_W));
    expect(l.width).toBeLessThanOrEqual(TARGET_W + 2 * PAD);
  });

  it("keeps a run that spans two days readable: both ends fit and the foot bar shows the true duration", () => {
    const start = NOW - 55 * 60 * MIN;
    const l = layoutRunMap(
      [step({ id: "old", startedAt: start, endedAt: start + 5 * MIN }), step({ id: "new", state: "running", startedAt: NOW - 10 * MIN })],
      NOW,
    );
    expect(l.pxPerMinute).toBeLessThan(PX_PER_MINUTE);
    expect(l.width).toBeLessThanOrEqual(TARGET_W + CARD_MIN_W + 2 * PAD);
    const old = l.nodes.find((n) => n.id === "old")!;
    expect(old.w).toBe(CARD_MIN_W);
    expect(old.durW).toBeLessThan(old.w);
  });

  it("fits the time axis to the width it is given", () => {
    const start = NOW - 55 * 60 * MIN;
    const l = layoutRunMap([step({ id: "a", startedAt: start, endedAt: start + MIN }), step({ id: "b", state: "running", startedAt: NOW - MIN })], NOW, 1000);
    expect(l.nowX).toBeCloseTo(PAD + 1000, 0);
  });

  it("draws a link to a step that started before its dependency ended as a vertical connector, never a loop", () => {
    const d = linkPath({ x: 0, y: 0, w: 400, h: 50 }, { x: 100, y: 100, w: 200, h: 50 });
    const xs = [...d.matchAll(/(-?\d+(?:\.\d+)?) (-?\d+(?:\.\d+)?)/g)].map((m) => Number(m[1]));
    expect(new Set(xs).size).toBe(1);
    expect(xs[0]).toBeGreaterThanOrEqual(100);
    expect(xs[0]).toBeLessThanOrEqual(400);
  });

  it("keeps the full 24 px per minute for a short run", () => {
    expect(layoutRunMap([step({ id: "a", startedAt: 10 * MIN, endedAt: 30 * MIN })], NOW).pxPerMinute).toBe(PX_PER_MINUTE);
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

describe("finished history", () => {
  const done = [step({ id: "a", startedAt: 10 * MIN, endedAt: 30 * MIN }), step({ id: "b", startedAt: 40 * MIN, endedAt: 50 * MIN })];

  it("ends the axis and the run at the last step, whatever the time is now", () => {
    const l = layoutRunMap(done, NOW);
    expect(layoutRunMap(done, NOW * 100)).toEqual(l);
    expect(l.finished).toBe(true);
    expect(l.runEndMs).toBe(50 * MIN);
  });

  it("runs to now while a step is not done", () => {
    const l = layoutRunMap([...done, step({ id: "c", state: "running", startedAt: 45 * MIN })], NOW);
    expect(l.finished).toBe(false);
    expect(l.runEndMs).toBe(NOW);
  });
});
