import { describe, expect, it } from "vitest";
import { familiesOf, providerGlyph } from "./providers";

describe("providerGlyph", () => {
  it("gives the four known providers their fixed shapes", () => {
    expect(["claude", "grok", "gemini", "codex"].map((p) => providerGlyph(p))).toEqual(["◆", "▲", "✦", "■"]);
  });

  it("gives a provider the same shape wherever it is drawn", () => {
    expect(providerGlyph("agy")).toBe("▼");
    expect(providerGlyph("zeta")).toBe("◇");
  });

  it("lists the families in use once, sorted, without blanks", () => {
    expect(familiesOf(["grok", "", "claude", "grok"])).toEqual(["claude", "grok"]);
  });
});
