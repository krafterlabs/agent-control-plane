import { describe, expect, it } from "vitest";
import { readAppearance } from "./appearance";
import { settingSections } from "./settings";

describe("appearance from config.yml", () => {
  it("takes only values the page knows", () => {
    expect(readAppearance({ dashboard: { theme: "light", density: "comfortable", notify: false } })).toEqual({ theme: "light", density: "comfortable", notify: false });
    expect(readAppearance({ dashboard: { theme: "", density: "huge", notify: null } })).toEqual({});
    expect(readAppearance(null)).toEqual({});
  });

  it("is not listed twice in the settings rows", () => {
    const rows = settingSections({ dashboard: { port: 1, theme: "", density: "", notify: null } }).flatMap((s) => s.rows.map((r) => r.key));
    expect(rows).toEqual(["dashboard::port"]);
  });
});
