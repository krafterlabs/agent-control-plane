import { describe, expect, it } from "vitest";
import { PAD } from "./layout";
import { ticks } from "./ticks";

const HOUR = 3_600_000;
const T0 = new Date(2026, 11, 14, 20, 9).getTime();

describe("ticks", () => {
  it("labels a short run by time of day", () => {
    const out = ticks(T0, 24, 1, 600, 0, HOUR);
    expect(out[0]!.label).toBe("20:09");
    expect(out[1]!.label).toBe("20:14");
  });

  it("labels a run of many days by date, never the same label twice", () => {
    const span = 158 * HOUR;
    const out = ticks(T0, 1000 / (span / 60_000), 1, 1000, 0, span);
    const dateAt = (ms: number) => {
      const x = PAD + ((ms - T0) / 60_000) * (1000 / (span / 60_000));
      return out.filter((t) => t.x <= x).at(-1)!.label;
    };
    expect(dateAt(new Date(2026, 11, 15, 15, 10).getTime())).toBe("15 Dec");
    expect(dateAt(new Date(2026, 11, 16, 0, 5).getTime())).toBe("16 Dec");
    expect(dateAt(new Date(2026, 11, 20, 10, 22).getTime())).toBe("20 Dec");
    expect(new Set(out.map((t) => t.label)).size).toBe(out.length);
  });

  it("keeps labels apart however far the map is zoomed out", () => {
    const span = 60 * 24 * HOUR;
    const ppm = 1000 / (span / 60_000);
    const out = ticks(T0, ppm, 0.2, 800, 0, span);
    expect((out[1]!.x - out[0]!.x) * 0.2).toBeGreaterThanOrEqual(80);
  });

  it("adds the date to times when a run crosses a day", () => {
    const out = ticks(T0, 24, 1, 600, 0, 30 * HOUR);
    expect(out[0]!.label).toBe("14 Dec 20:09");
  });
});
