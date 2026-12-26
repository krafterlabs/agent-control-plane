import { describe, expect, it } from "vitest";
import type { Step } from "./steps";
import { DEFAULT_VIEW, groupSteps, isDefaultView, layoutView, matches, pinLayout, sortSteps } from "./view";

const step = (over: Partial<Step>): Step => ({
  id: "a",
  name: "a",
  role: "implementer",
  state: "queued",
  acpState: "queued",
  reason: "",
  providerKey: "grok-fast",
  provider: "grok",
  deps: [],
  dependents: [],
  activity: undefined,
  scope: "read-only",
  owner: "orch",
  attempt: "att-01",
  profile: "default",
  startedAt: null,
  endedAt: null,
  ...over,
});

const steps = [
  step({ id: "c", state: "done", provider: "claude" }),
  step({ id: "b", state: "needs", provider: "grok" }),
  step({ id: "a", state: "running", provider: "grok", startedAt: 200 }),
  step({ id: "d", state: "blocked", provider: "codex", startedAt: 100 }),
];

describe("matches", () => {
  it("filters by tab, provider and id search", () => {
    expect(matches(steps[1]!, { ...DEFAULT_VIEW, tab: "needs" })).toBe(true);
    expect(matches(steps[1]!, { ...DEFAULT_VIEW, tab: "done" })).toBe(false);
    expect(matches(steps[1]!, { ...DEFAULT_VIEW, provider: "claude" })).toBe(false);
    expect(matches(steps[1]!, { ...DEFAULT_VIEW, query: " B " })).toBe(true);
  });
});

describe("sortSteps", () => {
  it("sorts by attention with needs first and breaks ties by id", () => {
    expect(sortSteps(steps, DEFAULT_VIEW).map((s) => s.id)).toEqual(["b", "d", "a", "c"]);
  });

  it("reverses with the direction", () => {
    expect(sortSteps(steps, { sort: "id", dir: "desc" }).map((s) => s.id)).toEqual(["d", "c", "b", "a"]);
  });

  it("puts steps without a start last when sorting by start", () => {
    expect(sortSteps(steps, { sort: "started", dir: "asc" }).map((s) => s.id)).toEqual(["d", "a", "b", "c"]);
  });
});

describe("groupSteps", () => {
  it("groups by state in attention order and drops empty groups", () => {
    const groups = groupSteps(sortSteps(steps, DEFAULT_VIEW), "state");
    expect(groups.map((g) => g.title)).toEqual(["Needs you", "Blocked", "Running", "Done"]);
  });

  it("groups by provider alphabetically", () => {
    expect(groupSteps(steps, "provider").map((g) => g.key)).toEqual(["claude", "codex", "grok"]);
  });

  it("returns one group for none", () => {
    expect(groupSteps(steps, "none")).toHaveLength(1);
  });
});

describe("layoutView and defaults", () => {
  it("is default only when nothing is changed", () => {
    expect(isDefaultView(DEFAULT_VIEW)).toBe(true);
    expect(isDefaultView({ ...DEFAULT_VIEW, query: "x" })).toBe(false);
  });

  it("applies filter, sort and group together", () => {
    const groups = layoutView(steps, { ...DEFAULT_VIEW, provider: "grok" });
    expect(groups.flatMap((g) => g.steps.map((s) => s.id))).toEqual(["b", "a"]);
  });
});

describe("pinLayout", () => {
  it("keeps the frozen order and groups but shows fresh data", () => {
    const frozen = layoutView(steps, DEFAULT_VIEW);
    const next = steps.map((s) => (s.id === "a" ? { ...s, state: "done" as const } : s));
    const pinned = pinLayout(frozen, layoutView(next, DEFAULT_VIEW));
    const running = pinned.find((g) => g.key === "running");
    expect(running?.steps.map((s) => [s.id, s.state])).toEqual([["a", "done"]]);
  });

  it("adds new rows, drops gone ones and moves a row that starts needing you, keeping the rest in place", () => {
    const step = (id: string, state: "needs" | "running" | "blocked") => ({ id, name: id, state, provider: "grok", startedAt: null }) as unknown as Parameters<typeof layoutView>[0][number];
    const frozen = layoutView([step("b", "running"), step("c", "running"), step("d", "running")], { ...DEFAULT_VIEW, sort: "id" });
    const next = [step("a", "running"), step("b", "running"), step("d", "needs"), step("e", "blocked")];
    const pinned = pinLayout(frozen, layoutView(next, { ...DEFAULT_VIEW, sort: "id" }));
    expect(pinned.map((g) => [g.key, g.steps.map((s) => s.id)])).toEqual([["needs", ["d"]], ["blocked", ["e"]], ["running", ["a", "b"]]]);
  });

  it("returns the fresh layout when nothing is frozen", () => {
    const fresh = layoutView(steps, DEFAULT_VIEW);
    expect(pinLayout(null, fresh)).toBe(fresh);
  });
});

describe("grouping by goal", () => {
  it("counts what is done under each goal and keeps unnamed work last", () => {
    const step = (id: string, goal: string, state: "done" | "running") => ({ id, goal, state }) as unknown as Parameters<typeof groupSteps>[0][number];
    const groups = groupSteps([step("a", "", "running"), step("b", "ship", "done"), step("c", "ship", "running")], "goal");
    expect(groups.map((g) => g.title)).toEqual(["ship (1 of 2 done)", "No goal (0 of 1 done)"]);
  });
});
