import { afterEach, describe, expect, it, vi } from "vitest";
import { actionCode, actionsEnabled, runAction, takeActionCode } from "./actions";

afterEach(() => {
  vi.unstubAllGlobals();
  window.sessionStorage.clear();
  window.location.hash = "";
});

describe("action code", () => {
  it("moves the code from the address bar into the tab", () => {
    window.location.hash = "#code=abc123";
    takeActionCode();
    expect(actionCode()).toBe("abc123");
    expect(window.location.hash).toBe("");
  });

  it("leaves routes alone", () => {
    window.location.hash = "#/ledger";
    takeActionCode();
    expect(actionCode()).toBe("");
    expect(window.location.hash).toBe("#/ledger");
  });
});

describe("runAction", () => {
  it("sends the code and reports the server's reason", async () => {
    window.sessionStorage.setItem("acp.actionCode", "c0de");
    const fetchMock = vi.fn().mockResolvedValue(new Response(JSON.stringify({ error: "not reported" }), { status: 409 }));
    vi.stubGlobal("fetch", fetchMock);
    await expect(runAction({ action: "accept", ticket: "a" })).rejects.toThrow("not reported");
    expect(fetchMock.mock.calls[0]?.[1]?.headers["X-Acp-Code"]).toBe("c0de");
  });

  it("treats an unreachable server as actions off", async () => {
    vi.stubGlobal("fetch", vi.fn().mockRejectedValue(new Error("down")));
    await expect(actionsEnabled()).resolves.toBe(false);
  });
});
