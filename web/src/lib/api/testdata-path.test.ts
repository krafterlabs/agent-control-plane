import { readFileSync } from "node:fs";
import path from "node:path";
import { describe, expect, it } from "vitest";
import { TESTDATA } from "./testdata-path";

describe("TESTDATA constant", () => {
  it("points at web fixtures", () => {
    const body = readFileSync(path.join(TESTDATA, "state.json"), "utf8");
    expect(body.includes("ruleset_generation")).toBe(true);
  });
});