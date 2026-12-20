import { readdirSync, readFileSync, statSync } from "node:fs";
import path from "node:path";
import { describe, expect, it } from "vitest";

const SRC = path.resolve(__dirname, "..");
const PX = /(?<![\w$])-?\d*\.?\d+px\b/;

function sources(dir: string): string[] {
  return readdirSync(dir).flatMap((name) => {
    const full = path.join(dir, name);
    if (statSync(full).isDirectory()) return sources(full);
    return /\.(css|tsx|json)$/.test(name) ? [full] : [];
  });
}

describe("lengths are rem only (ADR 0070)", () => {
  it("no source file sets a length in px", () => {
    const hits = sources(SRC).flatMap((file) =>
      readFileSync(file, "utf8").split("\n").flatMap((line, i) => (PX.test(line) ? [`${path.relative(SRC, file)}:${i + 1}: ${line.trim()}`] : [])),
    );
    expect(hits).toEqual([]);
  });
});
