import { describe, expect, it } from "vitest";
import { providerGlyph } from "./providers";

describe("providerGlyph", () => {
  it("gives the four known providers their fixed shapes", () => {
    expect(["claude", "grok", "gemini", "codex"].map((p) => providerGlyph(p))).toEqual(["◆", "▲", "✦", "■"]);
  });

  it("gives new providers the next free shape in a stable order", () => {
    const known = ["zeta", "alpha", "claude"];
    expect(providerGlyph("alpha", known)).toBe("◇");
    expect(providerGlyph("zeta", known)).toBe("▼");
  });
});
