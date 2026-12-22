import { readFileSync } from "node:fs";
import path from "node:path";
import { describe, expect, it } from "vitest";
import { parseGraph } from "./parse-graph";
import { TESTDATA } from "./testdata-path";

describe("parseGraph", () => {
  it("accepts the graph fixture", () => {
    const raw = JSON.parse(readFileSync(path.join(TESTDATA, "graph.json"), "utf8"));
    const { graph, droppedRecords } = parseGraph(raw);
    expect(droppedRecords).toBe(0);
    expect(graph?.nodes.length).toBe(6);
    expect(graph?.edges.length).toBe(1);
    expect(graph?.layers.length).toBe(2);
  });

  it("drops malformed nodes", () => {
    const raw = JSON.parse(readFileSync(path.join(TESTDATA, "graph.json"), "utf8"));
    raw.nodes.push({ id: "bad" });
    const { graph, droppedRecords } = parseGraph(raw);
    expect(droppedRecords).toBe(1);
    expect(graph?.nodes.some((n) => n.id === "session-join")).toBe(true);
  });
});
describe("an empty ledger", () => {
  it("accepts the null lists acp prints", () => {
    expect(parseGraph({ nodes: null, edges: null, layers: null }).graph).toEqual({ nodes: [], edges: [], layers: [] });
  });
});
