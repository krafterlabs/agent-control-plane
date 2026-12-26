import { describe, expect, it } from "vitest";
import type { State, Ticket, WatchEvent } from "@/lib/api/types";
import { buildSteps, costText, countByState, elapsedMs, pendingDeps, providerFamily, queueOf, waitText, seenFromEvents, stepStateOf, stepLabel, activityWords, needsAttention } from "./steps";
import type { Step } from "./steps";

const ticket = (over: Partial<Ticket>): Ticket => ({
  id: "a",
  name: "a",
  role: "implementer",
  state: "queued",
  reason: "",
  owner: "orch",
  provider: "grok-fast",
  profile: "default",
  scope: "read-only",
  deps: [],
  generation: 1,
  attempt: "att-01",
  ...over,
});

const stateOf = (tickets: Ticket[]): State => ({
  schema: 1,
  ruleset_generation: "g",
  host: "fake",
  degraded: "",
  tickets,
  counts: {},
  quota: [],
  running_agents: 0,
  terminals: [],
  advisor: { state: "off" },
  summary: { running: 0, waitingOnYou: 0, queued: 0, blocked: 0 },
});

describe("stepStateOf", () => {
  it.each([
    ["reported", "needs"],
    ["blocked", "blocked"],
    ["uncertain", "blocked"],
    ["failed", "blocked"],
    ["running", "running"],
    ["queued", "queued"],
    ["reserved", "queued"],
    ["closed", "done"],
    ["dropped", "done"],
    ["stale", "done"],
    ["mystery", "queued"],
  ])("%s becomes %s", (acp, step) => {
    expect(stepStateOf(acp)).toBe(step);
  });
});

describe("providerFamily", () => {
  it("takes the part before the first dash", () => {
    expect(providerFamily("grok-fast")).toBe("grok");
    expect(providerFamily("claude")).toBe("claude");
  });
});

describe("buildSteps", () => {
  const now = Date.parse("2026-12-18T13:00:00Z");

  it("returns nothing without state", () => {
    expect(buildSteps(null, null, [])).toEqual([]);
  });

  it("links dependents from deps", () => {
    const steps = buildSteps(stateOf([ticket({ id: "a" }), ticket({ id: "b", deps: ["a"] })]), null, [], now);
    expect(steps.find((s) => s.id === "a")?.dependents).toEqual(["b"]);
  });

  it("takes the launch time from the graph's time since reservation, measured at the fetch", () => {
    const state = stateOf([ticket({ id: "a", state: "running" })]);
    const graph = {
      nodes: [{ id: "a", name: "a", role: "r", state: "running", layer: 0, elapsed_ns: 60_000_000_000 }],
      edges: [],
      layers: [],
    };
    const [step] = buildSteps(state, graph, [], now);
    expect(step?.startedAt).toBe(now - 60_000);
    expect(elapsedMs(step!, now + 30_000)).toBe(90_000);
  });

  it("never reads a finished step's growing time since reservation as how long it took", () => {
    const graph = {
      nodes: [{ id: "a", name: "a", role: "r", state: "closed", layer: 0, elapsed_ns: 3_600_000_000_000 }],
      edges: [],
      layers: [],
    };
    const [step] = buildSteps(stateOf([ticket({ id: "a", state: "closed" })]), graph, [], now);
    expect(step?.startedAt).toBe(now - 3_600_000);
    expect(elapsedMs(step!, now)).toBeNull();
  });

  it("does not use the activity timestamp as a start", () => {
    const t = ticket({ id: "a", state: "running", activity: { state: "working", heuristic: false, since: "2026-12-18T12:59:00Z" } });
    expect(buildSteps(stateOf([t]), null, [], now)[0]?.startedAt).toBeNull();
  });

  it("uses the ticket's own started_at and ended_at when ACP sends them", () => {
    const t = ticket({ id: "a", state: "closed", started_at: "2026-12-18T12:10:00Z", ended_at: "2026-12-18T12:25:00Z" });
    const graph = { nodes: [{ id: "a", name: "a", role: "r", state: "closed", layer: 0, elapsed_ns: 9_000_000_000_000 }], edges: [], layers: [] };
    const [step] = buildSteps(stateOf([t]), graph, [], now);
    expect(step?.startedAt).toBe(Date.parse("2026-12-18T12:10:00Z"));
    expect(step?.endedAt).toBe(Date.parse("2026-12-18T12:25:00Z"));
    expect(elapsedMs(step!, now)).toBe(15 * 60_000);
  });

  it("falls back to the first running event when the graph has no time", () => {
    const events: WatchEvent[] = [
      { time: "2026-12-18T12:40:00Z", ticket: "a", name: "a", kind: "state", from: "queued", to: "running" },
    ];
    const [step] = buildSteps(stateOf([ticket({ id: "a", state: "running" })]), null, events, now);
    expect(step?.startedAt).toBe(Date.parse("2026-12-18T12:40:00Z"));
  });

  it("leaves a queued step without a start", () => {
    const [step] = buildSteps(stateOf([ticket({ id: "a" })]), null, [], now);
    expect(step?.startedAt).toBeNull();
    expect(elapsedMs(step!, now)).toBeNull();
  });

  it("records the end of a done step from its closing event", () => {
    const events: WatchEvent[] = [
      { time: "2026-12-18T12:10:00Z", ticket: "a", name: "a", kind: "state", from: "queued", to: "running" },
      { time: "2026-12-18T12:20:00Z", ticket: "a", name: "a", kind: "state", from: "reported", to: "closed" },
    ];
    const [step] = buildSteps(stateOf([ticket({ id: "a", state: "closed" })]), null, events, now);
    expect(step?.endedAt).toBe(Date.parse("2026-12-18T12:20:00Z"));
    expect(elapsedMs(step!, now)).toBe(10 * 60_000);
  });
});

describe("seenFromEvents", () => {
  it("ignores unordered input", () => {
    const seen = seenFromEvents([
      { time: "2026-12-18T12:20:00Z", ticket: "a", name: "a", kind: "state", from: "running", to: "closed" },
      { time: "2026-12-18T12:10:00Z", ticket: "a", name: "a", kind: "state", from: "queued", to: "running" },
    ]);
    expect(seen.get("a")).toEqual({ startedAt: Date.parse("2026-12-18T12:10:00Z"), endedAt: Date.parse("2026-12-18T12:20:00Z") });
  });
});

describe("countByState", () => {
  it("counts each design state", () => {
    const steps = buildSteps(
      stateOf([ticket({ id: "a", state: "reported" }), ticket({ id: "b", state: "closed" }), ticket({ id: "c", state: "closed" })]),
      null,
      [],
      0,
    );
    expect(countByState(steps)).toMatchObject({ needs: 1, done: 2, running: 0 });
  });
});

describe("pendingDeps", () => {
  it("lists only dependencies that exist and are not done", () => {
    const steps = buildSteps(
      stateOf([ticket({ id: "a", state: "closed" }), ticket({ id: "b", state: "running" }), ticket({ id: "c", deps: ["a", "b", "gone"] })]),
      null,
      [],
      0,
    );
    const c = steps.find((s) => s.id === "c")!;
    expect(pendingDeps(c, steps)).toEqual(["b"]);
  });
});

describe("stepLabel", () => {
  it("shows the name, or the id when a ticket has none", () => {
    expect(stepLabel({ id: "01a2", name: "adr-plan" })).toBe("adr-plan");
    expect(stepLabel({ id: "01a2", name: "" })).toBe("01a2");
  });
});

describe("a held ticket", () => {
  it("shows as paused", () => {
    expect(stepStateOf("queued", true)).toBe("paused");
    expect(stepStateOf("queued")).toBe("queued");
    expect(stepStateOf("closed", true)).toBe("done");
  });
});

describe("the queue", () => {
  const steps = () =>
    buildSteps(
      stateOf([
        ticket({ id: "low", name: "low", position: 2 }),
        ticket({ id: "held", position: 3, held: true, deps: ["low"], started_at: "2026-01-01T00:00:00Z" }),
        ticket({ id: "top", name: "top", position: 1 }),
        ticket({ id: "after", position: 4, deps: ["top"] }),
      ]),
      null,
      [],
    );

  it("lists tickets in launch order", () => {
    expect(queueOf(steps()).map((s) => s.id)).toEqual(["top", "low", "held", "after"]);
  });

  it("never shows a run time for paused work", () => {
    const held = steps().find((s) => s.id === "held")!;
    expect(held.startedAt).toBeNull();
    expect(elapsedMs(held, Date.now())).toBeNull();
  });

  it("says paused before anything else it waits for", () => {
    const all = steps();
    const text = (id: string) => waitText(all.find((s) => s.id === id)!, all);
    expect(text("held")).toBe("Paused");
    expect(text("after")).toBe("Waits for top");
    expect(text("top")).toBe("Ready to launch");
  });
});

describe("cost", () => {
  it.each([
    [{}, "--"],
    [{ tokens: 950, cost: null }, "950 tok"],
    [{ tokens: 1500, cost: null }, "1.5k tok"],
    [{ tokens: 2_500_000, cost: null }, "2.5M tok"],
    [{ tokens: 1500, cost: 1.234 }, "~1.23"],
  ])("shows %j as %s", (step, want) => {
    expect(costText(step)).toBe(want);
  });

  it("reads tokens and cost from the server", () => {
    const [step] = buildSteps(stateOf([ticket({ tokens: 12, cost: 0.5 })]), null, []);
    expect(costText(step!)).toBe("~0.50");
  });
});

describe("asking sessions", () => {
  const asking = { state: "waiting_input", heuristic: false, tool: "Bash" };

  it("puts a live ticket that asks into Needs you, and leaves finished ones alone", () => {
    expect(stepStateOf("running", false, asking)).toBe("needs");
    expect(stepStateOf("reserved", false, asking)).toBe("needs");
    expect(stepStateOf("closed", false, asking)).toBe("done");
    expect(stepStateOf("running", false, { state: "working", heuristic: false })).toBe("running");
  });

  it("words what a session is doing, and marks a guess", () => {
    expect(activityWords("waiting_input", "Bash")).toBe("asks to use Bash");
    expect(activityWords("waiting_input")).toBe("asking for permission");
    expect(activityWords("waiting_input", "Bash", true)).toBe("asking? (Bash)");
    expect(activityWords("working")).toBe("working");
    expect(activityWords("unknown")).toBe("no activity yet");
  });

  it("does not count failed tickets as needing attention", () => {
    const state = { tickets: [ticket({ id: "f", state: "failed" }), ticket({ id: "u", state: "uncertain" }), ticket({ id: "r", state: "reported" })] } as State;
    const steps = buildSteps(state, null, []);
    expect(steps.filter(needsAttention).map((s) => s.id)).toEqual(["u", "r"]);
  });
});

describe("wait reasons", () => {
  it("never shows a raw ticket id", () => {
    const step = { state: "queued", deps: [], reason: "write scope overlaps 01a2b2c4-1ac3-7c77-972f-6c83b5b556e7 (pricing-config)" } as unknown as Step;
    expect(waitText(step, [step])).toBe("write scope overlaps pricing-config");
  });
});
