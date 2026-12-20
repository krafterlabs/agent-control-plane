import { describe, expect, it } from "vitest";
import { readFileSync } from "node:fs";
import tokens from "./tokens.json";
import {
  buildTokensCss,
  contrastPairs,
  contrastRatio,
  semanticColor,
  type TokenFile,
} from "./build-css";

const file = tokens as unknown as TokenFile;

describe("tokens", () => {
  it("tokens.css is the generated output of tokens.json", () => {
    const onDisk = readFileSync("src/tokens/tokens.css", "utf8");
    expect(onDisk).toBe(buildTokensCss(file));
  });

  it("emits both themes and the auto media queries", () => {
    const css = buildTokensCss(file);
    expect(css).toContain('--color-bg-base: #F6F7F9');
    expect(css).toContain('--color-bg-base: #0E1014');
    expect(css).toContain('prefers-color-scheme: dark');
    expect(css).toContain("--space-4: 16px");
    expect(css).toContain("--radius-xl: 16px");
    expect(css).toContain("--motion-easing-standard: cubic-bezier(0.2, 0, 0, 1)");
  });

  const pairs = contrastPairs(file);
  it("declares the contrast pairs", () => {
    expect(pairs.length).toBe(10);
  });

  for (const mode of ["light", "dark"] as const) {
    for (const [fg, bg, min] of pairs) {
      it(`${mode}: ${fg} on ${bg} is at least ${min}:1`, () => {
        const ratio = contrastRatio(semanticColor(file, mode, fg), semanticColor(file, mode, bg));
        expect(ratio).toBeGreaterThanOrEqual(min);
      });
    }
  }
});
