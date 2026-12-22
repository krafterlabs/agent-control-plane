import { readFileSync } from "node:fs";
import path from "node:path";
import { describe, expect, it } from "vitest";
import { parseState } from "./parse-state";
import { TESTDATA } from "./testdata-path";

describe("parseState", () => {
  it("accepts the state fixture", () => {
    const raw = JSON.parse(readFileSync(path.join(TESTDATA, "state.json"), "utf8"));
    const { state, droppedRecords } = parseState(raw);
    expect(droppedRecords).toBe(0);
    expect(state).not.toBeNull();
    expect(state?.tickets.length).toBe(8);
    expect(state?.ruleset_generation).toBe("2026-12-18-a1b2c3");
    expect(state?.summary.running).toBe(2);
    expect(state?.summary.waitingOnYou).toBe(1);
    expect(state?.summary.queued).toBe(2);
    expect(state?.summary.blocked).toBe(1);
  });

  it("reads the power field and tolerates an acp that does not send it", () => {
    const raw = JSON.parse(readFileSync(path.join(TESTDATA, "state.json"), "utf8"));
    expect(parseState(raw).state?.power).toBeUndefined();
    const power = { on_battery: true, known: true, keep_awake: "ask", warn: true, detail: "on battery" };
    expect(parseState({ ...raw, power }).state?.power).toEqual({ on_battery: true, warn: true, keep_awake: "ask", detail: "on battery" });
    expect(parseState({ ...raw, power: { warn: "yes" } }).state?.power).toBeUndefined();
  });

  it("drops bad ticket records and keeps the rest", () => {
    const raw = JSON.parse(readFileSync(path.join(TESTDATA, "state.json"), "utf8"));
    raw.tickets.push({ id: 1 }, { id: "ok-extra", state: "queued" });
    const { state, droppedRecords } = parseState(raw);
    expect(droppedRecords).toBe(2);
    expect(state?.tickets.some((t) => t.id === "session-join")).toBe(true);
    expect(state?.tickets.some((t) => t.id === "ok-extra")).toBe(false);
  });

  it("ignores unknown extra fields", () => {
    const raw = JSON.parse(readFileSync(path.join(TESTDATA, "state.json"), "utf8"));
    raw.extra_field = { nested: true };
    raw.tickets[0].future = "ignored";
    const { state, droppedRecords } = parseState(raw);
    expect(droppedRecords).toBe(0);
    expect(state?.tickets[0]?.id).toBe("session-join");
  });

  it("keeps no field the console never shows", () => {
    const raw = JSON.parse(readFileSync(path.join(TESTDATA, "state.json"), "utf8"));
    const state = parseState(raw).state;
    expect(state).not.toHaveProperty("native");
    expect(state?.advisor).toEqual({ state: raw.advisor.state });
  });
});
