import { describe, expect, it } from "vitest";
import { PAD } from "./layout";
import { rulerTicks, ticks } from "./ticks";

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

describe("rulerTicks", () => {
  it("labels each stretch with its own date and time", () => {
    const later = T0 + 72 * HOUR;
    const segments = [
      { startMs: T0, endMs: T0 + HOUR, x0: PAD, x1: PAD + 300 },
      { startMs: later, endMs: later + HOUR, x0: PAD + 348, x1: PAD + 648 },
    ];
    const out = rulerTicks(segments, 5, 1, 800, 0, 73 * HOUR);
    expect(out.find((t) => t.x === PAD)!.label).toBe("14 Dec 20:09");
    expect(out.find((t) => t.x === PAD + 348)!.label).toBe("17 Dec 20:09");
    expect(out.every((t, i) => i === 0 || t.x - out[i - 1]!.x >= 112)).toBe(true);
  });

  it("always labels where a stretch starts and never dates the empty space after one ends", () => {
    const later = T0 + 49 * HOUR;
    const segments = [
      { startMs: T0, endMs: T0 + HOUR / 2, x0: PAD, x1: PAD + 500 },
      { startMs: later, endMs: later + HOUR, x0: PAD + 548, x1: PAD + 848 },
    ];
    const out = rulerTicks(segments, 0.5, 1, 1000, 0, 50 * HOUR);
    expect(out.map((t) => t.x)).toEqual([PAD, PAD + 548]);
    expect(out[1]!.label).toBe("16 Dec 21:09");
  });
});

describe("ruler end", () => {
  it("draws no tick past the last card", () => {
    const segment = { startMs: T0, endMs: T0 + HOUR, x0: PAD, x1: PAD + 1440 };
    const out = rulerTicks([segment], 24, 1, 4000, 0, HOUR, 600);
    expect(out.length).toBeGreaterThan(0);
    expect(out.every((t) => t.x <= 600)).toBe(true);
  });
});
