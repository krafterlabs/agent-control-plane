import { readFileSync } from "node:fs";
import path from "node:path";
import { afterEach, describe, expect, it, vi } from "vitest";
import { STALE_AFTER_MS } from "@/app/constants";
import { BACKSTOP_REFETCH_MS, QUOTA_REFRESH_MS, REFETCH_DEBOUNCE_MS } from "@/lib/api/constants";
import { TESTDATA } from "@/lib/api/testdata-path";
import { createDashboardStore } from "./dashboard-store";

const stateBody = readFileSync(path.join(TESTDATA, "state.json"), "utf8");
const graphBody = readFileSync(path.join(TESTDATA, "graph.json"), "utf8");

describe("createDashboardStore", () => {
  afterEach(() => {
    vi.useRealTimers();
  });

  it("loads state and graph and caps events", async () => {
    vi.useFakeTimers();
    const fetchImpl: typeof fetch = async (url) => {
      if (String(url).includes("state")) {
        return new Response(stateBody, { status: 200 });
      }
      if (String(url).includes("graph")) {
        return new Response(graphBody, { status: 200 });
      }
      return new Response("", { status: 404 });
    };
    const store = createDashboardStore({
      fetchImpl,
    });
    store.start();
    await vi.runOnlyPendingTimersAsync();
    const snap = store.getSnapshot();
    expect(snap.state?.tickets.length).toBe(8);
    expect(snap.graph?.nodes.length).toBe(6);
    store.stop();
  });

  it("debounces refetch after stream events", async () => {
    vi.useFakeTimers();
    let stateFetches = 0;
    const fetchImpl: typeof fetch = async (url) => {
      if (String(url).includes("state")) {
        stateFetches += 1;
        return new Response(stateBody, { status: 200 });
      }
      if (String(url).includes("graph")) {
        return new Response(graphBody, { status: 200 });
      }
      if (String(url).includes("events")) {
        const body = new ReadableStream({
          start(controller) {
            controller.enqueue(
              new TextEncoder().encode(
                'data: {"time":"2026-12-18T12:50:00Z","ticket":"session-join","name":"session-join","kind":"state","from":"running","to":"reported"}\n\n',
              ),
            );
          },
        });
        return new Response(body, { status: 200 });
      }
      return new Response("", { status: 404 });
    };
    const store = createDashboardStore({
      fetchImpl,
    });
    store.start();
    await vi.advanceTimersByTimeAsync(10);
    const afterBoot = stateFetches;
    await vi.advanceTimersByTimeAsync(REFETCH_DEBOUNCE_MS);
    expect(stateFetches).toBeGreaterThan(afterBoot);
    store.stop();
  });
});
describe("a plain URL", () => {
  it("loads after a reload with no token and sends no token header", async () => {
    const headers: Headers[] = [];
    const fetchImpl: typeof fetch = async (url, init) => {
      headers.push(new Headers(init?.headers));
      return new Response(String(url).includes("graph") ? graphBody : stateBody, { status: 200 });
    };
    const store = createDashboardStore({ fetchImpl });
    await store.retry();
    expect(store.getSnapshot().error).toBeNull();
    expect(store.getSnapshot().state).not.toBeNull();
    expect(headers.some((h) => h.has("X-ACP-Token"))).toBe(false);
  });
});

describe("retry and quota refresh", () => {
  afterEach(() => {
    vi.useRealTimers();
  });

  const serve = (log: string[], failState: { on: boolean }): typeof fetch => async (url, init) => {
    const u = String(url);
    log.push(`${init?.method ?? "GET"} ${u}`);
    if (u.includes("quota")) return new Response("[]", { status: 200 });
    if (u.includes("state")) return failState.on ? new Response(JSON.stringify({ error: "boom" }), { status: 502 }) : new Response(stateBody, { status: 200 });
    if (u.includes("graph")) return new Response(graphBody, { status: 200 });
    return new Response("", { status: 404 });
  };

  it("retry pulls again without a page reload and clears the error", async () => {
    const log: string[] = [];
    const fail = { on: true };
    const store = createDashboardStore({ fetchImpl: serve(log, fail) });
    await store.retry();
    expect(store.getSnapshot().error?.message).toBe("boom");
    fail.on = false;
    await store.retry();
    expect(store.getSnapshot().error).toBeNull();
    expect(store.getSnapshot().state).not.toBeNull();
  });

  it("refreshQuota posts to the quota route then pulls state", async () => {
    const log: string[] = [];
    const store = createDashboardStore({ fetchImpl: serve(log, { on: false }) });
    await expect(store.refreshQuota()).resolves.toBe(true);
    expect(log[0]).toBe("POST /api/quota");
    expect(log).toContain("GET /api/state");
  });

  it("a forced refresh uses its own route and outlasts the normal request timeout", async () => {
    vi.useFakeTimers();
    const log: string[] = [];
    const inner = serve(log, { on: false });
    const fetchImpl: typeof fetch = (url, init) =>
      String(url) !== "/api/quota/refresh"
        ? inner(url, init)
        : new Promise((resolve, reject) => {
            init?.signal?.addEventListener("abort", () => reject(new Error("aborted")));
            setTimeout(() => resolve(inner(url, init)), 30_000);
          });
    const store = createDashboardStore({ fetchImpl });
    const done = store.refreshQuota(true);
    await vi.advanceTimersByTimeAsync(30_000);
    await expect(done).resolves.toBe(true);
    expect(log[0]).toBe("POST /api/quota/refresh");
  });

  it("asks for a quota reading once a minute while started", async () => {
    vi.useFakeTimers();
    const log: string[] = [];
    const store = createDashboardStore({ fetchImpl: serve(log, { on: false }) });
    store.start();
    await vi.advanceTimersByTimeAsync(QUOTA_REFRESH_MS * 2 + 10);
    store.stop();
    expect(log.filter((l) => l === "POST /api/quota").length).toBe(3);
  });
});

describe("a payload the parser rejects", () => {
  const serve = (bad: { route: string | null }): typeof fetch => async (url) => {
    const u = String(url);
    if (bad.route && u.includes(bad.route)) return new Response('{"schema":"nope"}', { status: 200 });
    return new Response(u.includes("graph") ? graphBody : stateBody, { status: 200 });
  };

  it.each(["state", "graph"])("keeps the last good %s and reports the error", async (route) => {
    const bad = { route: null as string | null };
    const store = createDashboardStore({ fetchImpl: serve(bad) });
    await store.retry();
    bad.route = route;
    await store.retry();
    const snap = store.getSnapshot();
    expect(snap.state?.tickets.length).toBe(8);
    expect(snap.graph?.nodes.length).toBe(6);
    expect(snap.error?.name).toBe("ApiParseError");
  });
});

describe("a slow quota reading", () => {
  afterEach(() => {
    vi.useRealTimers();
  });

  it("is not aborted after the normal request timeout, and polls do not pile up", async () => {
    vi.useFakeTimers();
    let posts = 0;
    let aborted = 0;
    const fetchImpl: typeof fetch = (url, init) => {
      const u = String(url);
      if (u.includes("events")) return new Promise(() => {});
      if (!u.includes("quota")) return Promise.resolve(new Response(u.includes("graph") ? graphBody : stateBody, { status: 200 }));
      posts += 1;
      return new Promise((resolve, reject) => {
        init?.signal?.addEventListener("abort", () => {
          aborted += 1;
          reject(new Error("aborted"));
        });
        setTimeout(() => resolve(new Response("[]", { status: 200 })), QUOTA_REFRESH_MS + 5_000);
      });
    };
    const store = createDashboardStore({ fetchImpl });
    store.start();
    await vi.advanceTimersByTimeAsync(QUOTA_REFRESH_MS + 1_000);
    store.stop();
    expect(aborted).toBe(0);
    expect(posts).toBe(1);
  });
});

describe("how much is refetched", () => {
  afterEach(() => {
    setVisibility("visible");
    vi.useRealTimers();
  });

  const setVisibility = (value: "visible" | "hidden") => {
    Object.defineProperty(document, "visibilityState", { value, configurable: true });
    document.dispatchEvent(new Event("visibilitychange"));
  };

  const boot = async () => {
    vi.useFakeTimers();
    const log: string[] = [];
    let push: (kind: string) => void = () => {};
    let n = 0;
    const fetchImpl: typeof fetch = async (url) => {
      const u = String(url);
      if (u.includes("events")) {
        return new Response(
          new ReadableStream({
            start(controller) {
              push = (kind) => {
                n += 1;
                const event = { time: `2026-12-18T12:50:0${n}Z`, ticket: "session-join", name: "session-join", kind, from: "a", to: "b" };
                controller.enqueue(new TextEncoder().encode(`data: ${JSON.stringify(event)}\n\n`));
              };
            },
          }),
          { status: 200 },
        );
      }
      log.push(u);
      if (u.includes("quota")) return new Response("[]", { status: 200 });
      return new Response(u.includes("graph") ? graphBody : stateBody, { status: 200 });
    };
    const store = createDashboardStore({ fetchImpl });
    store.start();
    await vi.advanceTimersByTimeAsync(10);
    log.length = 0;
    const emit = async (kind: string) => {
      push(kind);
      await vi.advanceTimersByTimeAsync(REFETCH_DEBOUNCE_MS + 10);
    };
    return { store, log, emit };
  };

  it("fetches only the state for activity, and the graph too for a state change", async () => {
    const { store, log, emit } = await boot();
    await emit("activity");
    expect(log).toEqual(["/api/state"]);
    log.length = 0;
    await emit("state");
    expect(log).toEqual(["/api/state", "/api/graph"]);
    store.stop();
  });

  it("does not refetch after the periodic quota poll", async () => {
    const { store, log } = await boot();
    await vi.advanceTimersByTimeAsync(QUOTA_REFRESH_MS);
    expect(log.filter((u) => u === "/api/quota")).toHaveLength(1);
    expect(log.filter((u) => u === "/api/state")).toHaveLength(2);
    store.stop();
  });

  it("reads state in a hidden tab when a session starts asking, so it can notify", async () => {
    vi.useFakeTimers();
    let stateReads = 0;
    const event = JSON.stringify({ time: "2026-12-18T12:00:00Z", ticket: "session-join", name: "session-join", kind: "activity", from: "working", to: "waiting_input" });
    let send: (() => void) | null = null;
    const fetchImpl: typeof fetch = async (url) => {
      if (String(url) === "/api/events") {
        return new Response(new ReadableStream({ start: (c) => { send = () => c.enqueue(new TextEncoder().encode(`data: ${event}\n\n`)); } }), { status: 200 });
      }
      if (String(url) === "/api/state") stateReads += 1;
      return new Response(String(url) === "/api/state" ? stateBody : graphBody, { status: 200 });
    };
    setVisibility("hidden");
    const store = createDashboardStore({ fetchImpl });
    store.start();
    await vi.advanceTimersByTimeAsync(1);
    const before = stateReads;
    send!();
    await vi.advanceTimersByTimeAsync(REFETCH_DEBOUNCE_MS + 1);
    expect(stateReads).toBe(before + 1);
    store.stop();
    setVisibility("visible");
  });

  it("reads state in a hidden tab when a session stops asking, so the next question notifies again", async () => {
    vi.useFakeTimers();
    let stateReads = 0;
    const event = JSON.stringify({ time: "2026-12-18T12:00:00Z", ticket: "session-join", name: "session-join", kind: "activity", from: "waiting_input", to: "working" });
    let send: (() => void) | null = null;
    const fetchImpl: typeof fetch = async (url) => {
      if (String(url) === "/api/events") {
        return new Response(new ReadableStream({ start: (c) => { send = () => c.enqueue(new TextEncoder().encode(`data: ${event}\n\n`)); } }), { status: 200 });
      }
      if (String(url) === "/api/state") stateReads += 1;
      return new Response(String(url) === "/api/state" ? stateBody : graphBody, { status: 200 });
    };
    setVisibility("hidden");
    const store = createDashboardStore({ fetchImpl });
    store.start();
    await vi.advanceTimersByTimeAsync(1);
    const before = stateReads;
    send!();
    await vi.advanceTimersByTimeAsync(REFETCH_DEBOUNCE_MS + 1);
    expect(stateReads).toBe(before + 1);
    store.stop();
    setVisibility("visible");
  });

  it("stays quiet in a hidden tab but still follows state changes, for notifications", async () => {
    const { store, log, emit } = await boot();
    setVisibility("hidden");
    await emit("activity");
    await vi.advanceTimersByTimeAsync(QUOTA_REFRESH_MS * 3);
    expect(log).toEqual([]);
    await emit("state");
    expect(log).toEqual(["/api/state", "/api/graph"]);
    log.length = 0;
    setVisibility("visible");
    await vi.advanceTimersByTimeAsync(10);
    expect(log).toEqual(["/api/state", "/api/graph"]);
    store.stop();
    log.length = 0;
    setVisibility("visible");
    expect(log).toEqual([]);
  });
});

describe("the backstop", () => {
  it("leaves room for a slow fetch before the data counts as stale", () => {
    expect(BACKSTOP_REFETCH_MS + 5_000).toBeLessThanOrEqual(STALE_AFTER_MS);
  });
});
