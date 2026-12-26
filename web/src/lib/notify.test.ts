import { describe, expect, it } from "vitest";
import type { Step } from "@/lib/domain/steps";
import { attentionIds, newAttention, notificationText } from "./notify";

const s = (id: string, state: Step["state"], reason = ""): Step => ({ id, state, reason }) as Step;

describe("newAttention", () => {
  it("announces nothing on the first load", () => {
    expect(newAttention(null, [s("a", "needs")])).toEqual([]);
  });

  it("announces a step once when it starts needing attention", () => {
    const before = attentionIds([s("a", "needs")]);
    const now = [s("a", "needs"), s("b", "blocked"), s("c", "running")];
    expect(newAttention(before, now).map((x) => x.id)).toEqual(["b"]);
  });

  it("announces again when a step moves from needs you to blocked", () => {
    expect(newAttention(["a:needs"], [s("a", "blocked")]).map((x) => x.id)).toEqual(["a"]);
  });
});

describe("notificationText", () => {
  it("says what happened, using the reason when there is one", () => {
    expect(notificationText(s("a", "blocked", "terminal lost"))).toEqual({ title: "ACP: a is blocked", body: "terminal lost" });
    expect(notificationText(s("a", "needs")).title).toBe("ACP: a needs you");
  });
});

describe("asking", () => {
  it("says which tool a session asks to use", () => {
    const step = { id: "a", state: "needs", reason: "old reason", acpState: "running", activity: { state: "waiting_input", tool: "Bash", heuristic: false } } as Step;
    expect(notificationText(step)).toEqual({ title: "ACP: a needs you", body: "It asks to use Bash." });
  });

  it("leaves failed tickets out", () => {
    const failed = { id: "f", state: "blocked", acpState: "failed", reason: "" } as Step;
    expect(attentionIds([failed])).toEqual([]);
    expect(newAttention([], [failed])).toEqual([]);
  });
});
