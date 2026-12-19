import { readFileSync } from "node:fs";
import path from "node:path";
import { describe, expect, it } from "vitest";
import { parseWatchEvent } from "./parse-event";
import { TESTDATA } from "./testdata-path";

describe("parseWatchEvent", () => {
  it("accepts events from the fixture", () => {
    const lines = readFileSync(path.join(TESTDATA, "events.ndjson"), "utf8").trim().split("\n");
    const parsed = lines.map((line) => parseWatchEvent(JSON.parse(line)));
    expect(parsed.every((ev) => ev !== null)).toBe(true);
    expect(parsed[0]?.kind).toBe("new");
  });

  it("rejects malformed events without throwing", () => {
    expect(parseWatchEvent(null)).toBeNull();
    expect(parseWatchEvent({ kind: "nope" })).toBeNull();
  });
});