import { describe, expect, it } from "vitest";
import { configCeilings, quotaByProvider, quotaLevel } from "./quota";

describe("quotaLevel", () => {
  it.each([
    [59, 70, "under"],
    [60, 70, "near"],
    [70, 70, "past"],
    [90, 70, "past"],
  ])("%i of ceiling %i is %s", (p, c, level) => {
    expect(quotaLevel(p, c)).toBe(level);
  });

  it("never reports past ceiling when no ceiling is known", () => {
    expect(quotaLevel(99, null)).toBe("near");
    expect(quotaLevel(40, null)).toBe("under");
  });
});

describe("quotaByProvider", () => {
  it("joins the pools of one provider", () => {
    const rows = [
      { provider: "grok", pool: "five_hour", percent: 31, recorded_at: "b", expires_at: "" },
      { provider: "grok", pool: "seven_day", percent: 49, recorded_at: "a", expires_at: "" },
    ];
    expect(quotaByProvider(rows)).toEqual([{ provider: "grok", weekly: 49, sonnetWeekly: null, fiveHour: 31, recordedAt: "b", ceiling: null }]);
  });

  it("keeps the Sonnet week apart from the overall week", () => {
    const rows = [
      { provider: "claude", pool: "seven_day", percent: 40, recorded_at: "a", expires_at: "" },
      { provider: "claude", pool: "seven_day_sonnet", percent: 95, recorded_at: "a", expires_at: "" },
    ];
    expect(quotaByProvider(rows)[0]).toMatchObject({ weekly: 40, sonnetWeekly: 95 });
  });

  it("carries the ceiling ACP sends for the provider", () => {
    const rows = [{ provider: "claude", pool: "seven_day", percent: 76, recorded_at: "a", expires_at: "", ceiling_pct: 70 }];
    expect(quotaByProvider(rows)[0]?.ceiling).toBe(70);
  });
});

describe("configured ceilings", () => {
  it("reads each provider's ceiling from the config and ignores the rest", () => {
    expect(configCeilings({ providers: { claude: { quota_ceiling_pct: 90 }, codex: { quota_ceiling_pct: 0 }, gemini: {} } })).toEqual([["claude", 90]]);
    expect(configCeilings(null)).toEqual([]);
  });
});
