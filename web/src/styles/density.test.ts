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
