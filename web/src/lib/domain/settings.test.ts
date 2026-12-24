import { describe, expect, it } from "vitest";
import { encodeSetting, settingSections } from "./settings";

const CONFIG = {
  version: 1,
  retention_days: 90,
  review_required: null,
  models: null,
  providers: { gemini: { adapter: "gemini", enabled: false, max_sessions: 1 }, claude: { enabled: null, max_sessions: 3 } },
  routes: { implementer: { small: ["balanced", "codex"] } },
  scoring: { bands: { small: [0, 2] } },
  pricing: { x: { input: 1 } },
};

describe("settings rows", () => {
  const rows = settingSections(CONFIG).flatMap((s) => s.rows);
  const row = (key: string) => rows.find((r) => r.key === key);

  it("shows every editable setting with its type", () => {
    expect(row("retention_days")).toMatchObject({ kind: "number", value: "90" });
    expect(row("review_required")).toMatchObject({ kind: "list", value: "" });
    expect(row("providers::claude::enabled")).toMatchObject({ kind: "bool", value: "true" });
    expect(row("providers::gemini::enabled")).toMatchObject({ kind: "bool", value: "false" });
    expect(row("routes::implementer::small")).toMatchObject({ kind: "list", value: "balanced, codex" });
  });

  it("does not repeat the section name in a label", () => {
    expect(row("providers::claude::max_sessions")?.label).toBe("claude · max sessions");
  });

  it("leaves out what the server refuses", () => {
    expect(rows.map((r) => r.key).filter((k) => /adapter|version|pricing|command/.test(k))).toEqual([]);
  });

  it("writes values back in their own type", () => {
    expect(encodeSetting(row("retention_days")!, "30")).toBe("30");
    expect(encodeSetting(row("review_required")!, "implementer, code-reviewer")).toBe('["implementer","code-reviewer"]');
    expect(encodeSetting(row("review_required")!, "")).toBe("[]");
    expect(encodeSetting(row("scoring::bands::small")!, "1, 3")).toBe("[1,3]");
    expect(encodeSetting(row("providers::claude::enabled")!, "false")).toBe("false");
  });
});
