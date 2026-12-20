import type { MapEdge, MapNode } from "./layout";

export type Dir = "left" | "right" | "up" | "down";

function centre(n: MapNode): { x: number; y: number } {
  return { x: n.x + n.w / 2, y: n.y + n.h / 2 };
}

export function neighbour(nodes: MapNode[], edges: MapEdge[], fromId: string, dir: Dir): string | null {
  const from = nodes.find((n) => n.id === fromId);
  if (!from) return null;
  const byId = new Map(nodes.map((n) => [n.id, n]));
  const c = centre(from);
  const dist = (n: MapNode) => {
    const p = centre(n);
    return Math.hypot(p.x - c.x, p.y - c.y);
  };
  const nearest = (list: MapNode[]) => list.sort((a, b) => dist(a) - dist(b))[0]?.id ?? null;
  if (dir === "left" || dir === "right") {
    const linked = edges
      .filter((e) => (dir === "left" ? e.to === fromId : e.from === fromId))
      .map((e) => byId.get(dir === "left" ? e.from : e.to))
      .filter((n): n is MapNode => n !== undefined);
    const viaEdge = nearest(linked);
    if (viaEdge) return viaEdge;
  }
  const ahead = nodes.filter((n) => {
    if (n.id === fromId) return false;
    const p = centre(n);
    if (dir === "left") return p.x < c.x;
    if (dir === "right") return p.x > c.x;
    if (dir === "up") return p.y < c.y;
    return p.y > c.y;
  });
  return nearest(ahead);
}
