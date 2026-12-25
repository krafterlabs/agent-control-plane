import { describe, expect, it } from "vitest";
import { actionsFor, buttonTone, commandFor } from "./actions";
import type { Step } from "./steps";

const step = (acpState: string, state: Step["state"]): Step =>
  ({ id: "fix-ui", acpState, state }) as Step;

describe("actionsFor", () => {
  it("offers Accept first for a reported step and confirms closing", () => {
    const [first, second] = actionsFor(step("reported", "needs"));
    expect(first).toMatchObject({ label: "Accept", command: "acp close fix-ui", confirm: true, primary: true });
    expect(second?.kind).toBe("fail");
  });

  it("offers Run again without confirmation for a failed step", () => {
    expect(actionsFor(step("failed", "blocked"))).toMatchObject([{ command: "acp rework fix-ui", confirm: false }]);
  });

  it("must close a blocked step as failed before reworking it", () => {
    const actions = actionsFor(step("blocked", "blocked"));
    expect(actions.map((a) => a.kind)).toEqual(["fail"]);
  });

  it("offers no action for queued work and none to pause a run", () => {
    expect(actionsFor(step("queued", "queued"))).toEqual([]);
    expect(actionsFor(step("queued", "queued"), true).map((a) => a.kind)).toEqual(["pause", "stop"]);
    expect(actionsFor(step("queued", "paused"), true).map((a) => a.kind)).toEqual(["resume", "stop"]);
    expect(commandFor("pause", "a")).toBe("acp pause a");
    expect(actionsFor(step("running", "running")).map((a) => a.kind)).toEqual(["send"]);
  });
});

describe("commandFor", () => {
  it("quotes an id that is not plain", () => {
    expect(commandFor("accept", "a b; rm")).toBe("acp close 'a b; rm'");
  });

  it("quotes user text", () => {
    expect(commandFor("send", "a", "it's fine")).toBe(`acp send a 'it'\\''s fine'`);
  });
});

describe("buttonTone", () => {
  it("never paints a destructive action as the primary one", () => {
    expect(buttonTone({ kind: "fail", primary: true })).toBe("danger");
    expect(buttonTone({ kind: "stop", primary: false })).toBe("danger");
    expect(buttonTone({ kind: "accept", primary: true })).toBe("primary");
    expect(buttonTone({ kind: "review", primary: false })).toBe("");
  });
});
