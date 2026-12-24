import { readdirSync, readFileSync, statSync } from "node:fs";
import path from "node:path";
import { describe, expect, it } from "vitest";

const SRC = path.resolve(__dirname, "..");
const PX = /(?<![\w$])-?\d*\.?\d+px\b/;
const RAW_COLOUR = /#[0-9a-fA-F]{3,8}\b|\b(rgba?|hsla?|oklch)\(/;

function sources(dir: string): string[] {
  return readdirSync(dir).flatMap((name) => {
    const full = path.join(dir, name);
    if (statSync(full).isDirectory()) return sources(full);
    return /\.(css|tsx|json)$/.test(name) ? [full] : [];
  });
}

describe("lengths are rem only (ADR-4)", () => {
  it("no source file sets a length in px", () => {
    const hits = sources(SRC).flatMap((file) =>
      readFileSync(file, "utf8").split("\n").flatMap((line, i) => (PX.test(line) ? [`${path.relative(SRC, file)}:${i + 1}: ${line.trim()}`] : [])),
    );
    expect(hits).toEqual([]);
  });
});

describe("colours come from tokens", () => {
  it("no component or stylesheet sets a raw colour", () => {
    const hits = sources(SRC)
      .filter((file) => !file.startsWith(path.join(SRC, "tokens")))
      .flatMap((file) => readFileSync(file, "utf8").split("\n").flatMap((line, i) => (RAW_COLOUR.test(line) ? [`${path.relative(SRC, file)}:${i + 1}: ${line.trim()}`] : [])));
    expect(hits).toEqual([]);
  });
});
