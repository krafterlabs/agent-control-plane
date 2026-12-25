import { describe, expect, it } from "vitest";
import { parseTicket } from "./parse-ticket";

const raw = { id: "a", name: "a", role: "r", state: "running", reason: "", owner: "o", provider: "claude", profile: "p", scope: "read-only", generation: 1, attempt: "x", deps: [] };

describe("parseTicket cost", () => {
  it("adds the token kinds and keeps an unpriced cost null", () => {
    const got = parseTicket({ ...raw, tokens: { input: 1, output: 2, cache_write: 3, cache_read: 4 }, cost: null });
    expect(got?.tokens).toBe(10);
    expect(got?.cost).toBeNull();
  });

  it("leaves unknown usage out", () => {
    const got = parseTicket({ ...raw, tokens: null, cost: null });
    expect(got).not.toHaveProperty("tokens");
    expect(got).not.toHaveProperty("cost");
  });
});
