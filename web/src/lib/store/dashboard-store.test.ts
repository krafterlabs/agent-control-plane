import { readFileSync } from "node:fs";
import path from "node:path";
import { afterEach, describe, expect, it, vi } from "vitest";
import { REFETCH_DEBOUNCE_MS } from "@/lib/api/constants";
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
      getToken: () => "tok",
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
      getToken: () => "tok",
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