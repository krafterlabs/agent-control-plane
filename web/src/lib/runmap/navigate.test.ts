import { describe, expect, it } from "vitest";
import type { MapEdge, MapNode } from "./layout";
import { neighbour } from "./navigate";

const node = (id: string, x: number, y: number): MapNode => ({ id, x, y, w: 100, h: 50, row: 0, timeKnown: true, startMs: 0, endMs: 0, durW: 100 });
const nodes = [node("a", 0, 0), node("b", 300, 0), node("c", 300, 100), node("d", 600, 400)];
const edges: MapEdge[] = [
  { from: "a", to: "c", path: "", dashed: false },
  { from: "a", to: "b", path: "", dashed: false },
];

describe("neighbour", () => {
  it("follows a dependency edge to the right, choosing the nearest linked step", () => {
    expect(neighbour(nodes, edges, "a", "right")).toBe("b");
  });

  it("follows the edge back to what it waits on to the left", () => {
    expect(neighbour(nodes, edges, "c", "left")).toBe("a");
  });

  it("moves up and down to the nearest step in that direction", () => {
    expect(neighbour(nodes, edges, "b", "down")).toBe("c");
    expect(neighbour(nodes, edges, "c", "up")).toBe("b");
  });

  it("falls back to the nearest step on that side when no edge leads there", () => {
    expect(neighbour(nodes, edges, "d", "left")).toBe("c");
  });

  it("returns null at the edge of the map or for an unknown id", () => {
    expect(neighbour(nodes, edges, "a", "left")).toBeNull();
    expect(neighbour(nodes, edges, "zzz", "right")).toBeNull();
  });
});
