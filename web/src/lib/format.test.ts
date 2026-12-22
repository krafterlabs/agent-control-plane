import { describe, expect, it } from "vitest";
import { ago, clock, duration, stamp } from "./format";

describe("duration", () => {
  it.each([
    [null, ""],
    [5_000, "5 s"],
    [8 * 60_000, "8 min"],
    [60 * 60_000, "1 h"],
    [135 * 60_000, "2 h 15 min"],
  ])("%s becomes %s", (ms, text) => {
    expect(duration(ms)).toBe(text);
  });
});

describe("clock", () => {
  it("is 24-hour, zero padded", () => {
    expect(clock(new Date(2026, 11, 18, 7, 5).getTime())).toBe("07:05");
  });
});

describe("ago", () => {
  it("says just now under 45 seconds", () => {
    expect(ago(0, 30_000)).toBe("just now");
    expect(ago(0, 4 * 60_000)).toBe("4 min ago");
  });
});

describe("stamp", () => {
  it("shows the date only for another day", () => {
    const now = new Date(2026, 11, 22, 10, 0).getTime();
    expect(stamp(new Date(2026, 11, 22, 9, 5).getTime(), now)).toBe("09:05");
    expect(stamp(new Date(2026, 11, 14, 20, 9).getTime(), now)).toBe("14 Dec 20:09");
  });
});
