import { describe, expect, it } from "vitest";
import { DEFAULT_PREFS, loadPrefs, parseRoute, PREFS_KEY, sanitize, savePrefs } from "./prefs";

const store = (initial?: string) => {
  let value = initial ?? null;
  return {
    getItem: (k: string) => (k === PREFS_KEY ? value : null),
    setItem: (_k: string, v: string) => {
      value = v;
    },
    read: () => value,
  };
};

describe("prefs", () => {
  it("falls back to defaults on empty, broken or foreign data", () => {
    expect(loadPrefs(store())).toEqual(DEFAULT_PREFS);
    expect(loadPrefs(store("{nope"))).toEqual(DEFAULT_PREFS);
    expect(sanitize(42)).toEqual(DEFAULT_PREFS);
  });

  it("round-trips the view, sidebar and folded groups", () => {
    const s = store();
    const prefs = { ...DEFAULT_PREFS, sidebarCollapsed: true, view: { ...DEFAULT_PREFS.view, tab: "needs" as const, provider: "grok" } };
    savePrefs(prefs, s);
    expect(loadPrefs(s)).toEqual(prefs);
  });

  it("drops unknown values field by field", () => {
    const got = sanitize({ view: { tab: "bogus", sort: "id", query: 5 }, sidebarCollapsed: "yes" });
    expect(got.view.tab).toBe("all");
    expect(got.view.sort).toBe("id");
    expect(got.view.query).toBe("");
    expect(got.sidebarCollapsed).toBe(false);
  });
});

describe("parseRoute", () => {
  it("maps hashes to views and defaults to inbox", () => {
    expect(parseRoute("#/pipeline")).toBe("pipeline");
    expect(parseRoute("#usage")).toBe("usage");
    expect(parseRoute("#/nope")).toBe("inbox");
    expect(parseRoute("")).toBe("inbox");
  });
});
