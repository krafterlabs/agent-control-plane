import { readFileSync } from "node:fs";
import path from "node:path";
import { describe, expect, it } from "vitest";

const CSS = readFileSync(path.resolve(__dirname, "app.css"), "utf8");

function rule(selectorStart: string): string {
  const line = CSS.split("\n").find((l) => l.startsWith(selectorStart));
  if (!line) throw new Error(`no rule ${selectorStart}`);
  return line;
}

describe("density (design pack: compact 2rem rows, sm text; comfortable 2.5rem rows, md text)", () => {
  it("compact", () => {
    const r = rule('html[data-density="compact"]');
    expect(r).toContain("--row-h: 2rem");
    expect(r).toContain("--text: var(--font-size-sm)");
  });
  it("comfortable", () => {
    const r = rule('html[data-density="comfortable"]');
    expect(r).toContain("--row-h: 2.5rem");
    expect(r).toContain("--text: var(--font-size-md)");
    expect(r).toContain("--label: var(--font-size-md)");
  });
  it("no rule pins the small size, so density reaches every text", () => {
    expect(CSS).not.toContain("font-size: var(--font-size-sm)");
  });
});

describe("touch, cards and controls", () => {
  it("keeps 2.75rem targets on touch, after and at least as specific as the small and tab rules", () => {
    const at = CSS.indexOf("@media (pointer: coarse)");
    const block = CSS.slice(at, CSS.indexOf("}", CSS.indexOf("}", at) + 1));
    expect(block).toContain(".btn.sm");
    expect(block).toContain("min-height: 2.75rem");
    for (const later of [".btn.sm {", ".tab {", ".qlist .qid {", ".field.search {", ".pal-btn {"]) expect(CSS.indexOf(later)).toBeLessThan(at);
  });
  it("clips the role on a run map card, never the time", () => {
    expect(rule(".rcard .l2 > span")).toContain("flex: none");
    expect(rule(".rcard .l2 .role")).toContain("text-overflow: ellipsis");
  });
  it("gives controls their own border colour", () => {
    for (const start of [".btn {", ".field {", ".pal-btn {"]) expect(rule(start)).toContain("var(--color-border-control)");
  });
});
