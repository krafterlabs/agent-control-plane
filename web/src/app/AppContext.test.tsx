import { readFileSync } from "node:fs";
import path from "node:path";
import { act, cleanup, render } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { parseState } from "@/lib/api/parse-state";
import { TESTDATA } from "@/lib/api/testdata-path";
import { ThemeProvider } from "@/lib/theme/ThemeProvider";
import { AppProvider, useApp, type AppValue } from "./AppContext";
import { STALE_AFTER_MS } from "./constants";

const snapshot = {
  state: parseState(JSON.parse(readFileSync(path.join(TESTDATA, "state.json"), "utf8"))).state,
  graph: null,
  events: [],
  connection: { kind: "live" },
  error: null,
  droppedParseRecords: 0,
};

vi.mock("@/lib/store/dashboard-store", () => ({
  useDashboardStore: () => snapshot,
  getDashboardStore: () => ({ start: () => undefined, stop: () => undefined }),
}));

describe("AppProvider", () => {
  afterEach(() => {
    cleanup();
    vi.useRealTimers();
  });

  it("does not re-render its consumers on the clock tick, and still turns stale", async () => {
    vi.useFakeTimers();
    const seen: AppValue[] = [];
    function Probe() {
      seen.push(useApp());
      return null;
    }
    render(
      <ThemeProvider>
        <AppProvider>
          <Probe />
        </AppProvider>
      </ThemeProvider>,
    );
    const renders = seen.length;
    const steps = seen.at(-1)?.steps;
    await act(() => vi.advanceTimersByTimeAsync(10_000));
    expect(seen.length).toBe(renders);
    expect(seen.at(-1)?.steps).toBe(steps);
    expect(seen.at(-1)?.health).toBe("live");
    await act(() => vi.advanceTimersByTimeAsync(STALE_AFTER_MS));
    expect(seen.at(-1)?.health).toBe("stale");
  });

  it("does not turn stale while the tab is hidden, and counts again once shown", async () => {
    vi.useFakeTimers();
    const seen: AppValue[] = [];
    function Probe() {
      seen.push(useApp());
      return null;
    }
    const show = (value: "visible" | "hidden") => {
      Object.defineProperty(document, "visibilityState", { value, configurable: true });
      document.dispatchEvent(new Event("visibilitychange"));
    };
    render(<ThemeProvider><AppProvider><Probe /></AppProvider></ThemeProvider>);
    await act(async () => show("hidden"));
    await act(() => vi.advanceTimersByTimeAsync(STALE_AFTER_MS * 3));
    expect(seen.at(-1)?.health).toBe("live");
    await act(async () => show("visible"));
    expect(seen.at(-1)?.health).toBe("live");
    await act(() => vi.advanceTimersByTimeAsync(STALE_AFTER_MS + 1));
    expect(seen.at(-1)?.health).toBe("stale");
  });
});
