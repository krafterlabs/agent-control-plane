import { describe, expect, it } from "vitest";
import { readFileSync } from "node:fs";
import tokens from "./tokens.json";
import {
  buildTokensCss,
  contrastPairs,
  contrastRatio,
  semanticColor,
  toRem,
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
    expect(css).toContain("--space-4: 1rem");
    expect(css).toContain("--radius-xl: 1rem");
    expect(css).not.toMatch(/\d+px/);
    expect(css).toContain("--motion-easing-standard: cubic-bezier(0.2, 0, 0, 1)");
  });

  it("turns pixel lengths into rem and leaves other values alone", () => {
    expect(toRem("12px")).toBe("0.75rem");
    expect(toRem("0px 6px 16px -4px #00000019")).toBe("0 0.375rem 1rem -0.25rem #00000019");
    expect(toRem("220ms")).toBe("220ms");
  });

  const pairs = contrastPairs(file);
  it("declares the contrast pairs", () => {
    expect(pairs.length).toBe(12);
  });

  for (const mode of ["light", "dark"] as const) {
    for (const [fg, bg, min] of pairs) {
      it(`${mode}: ${fg} on ${bg} is at least ${min}:1`, () => {
        const ratio = contrastRatio(semanticColor(file, mode, fg), semanticColor(file, mode, bg));
        expect(ratio).toBeGreaterThanOrEqual(min);
      });
    }
  }

  const mix = (fg: string, bg: string, share: number) =>
    "#" + [1, 3, 5].map((i) => Math.round(parseInt(fg.slice(i, i + 2), 16) * share + parseInt(bg.slice(i, i + 2), 16) * (1 - share)).toString(16).padStart(2, "0")).join("");
  const tints: [string, number][] = [["warning", 0.09], ["warning", 0.18], ["danger", 0.09], ["success", 0.08], ["accent.base", 0.09]];
  for (const mode of ["light", "dark"] as const) {
    for (const [name, share] of tints) {
      it(`${mode}: ${name} text stays 4.5:1 on its own ${share * 100}% tint`, () => {
        const fg = semanticColor(file, mode, name);
        expect(contrastRatio(fg, mix(fg, semanticColor(file, mode, "bg.raised"), share))).toBeGreaterThanOrEqual(4.5);
      });
    }
  }
});
