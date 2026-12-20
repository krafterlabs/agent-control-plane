import type { Step } from "@/lib/domain/steps";

export const PX_PER_MINUTE = 24;
export const CARD_MIN_W = 176;
export const CARD_H = 76;
export const ROW_GAP = 16;
export const COL_GAP = 12;
export const PAD = 24;
export const RULER_H = 28;
const QUEUE_GAP_MS = 60_000;
const MIN_DURATION_MS = 60_000;
export const MAX_CARD_W = PX_PER_MINUTE * 60 * 4;

export type MapNode = {
  id: string;
  x: number;
  y: number;
  w: number;
  h: number;
  row: number;
  timeKnown: boolean;
  startMs: number;
  endMs: number;
};

export type MapEdge = {
  from: string;
  to: string;
  path: string;
  dashed: boolean;
};

export type RunMapLayout = {
  nodes: MapNode[];
  edges: MapEdge[];
  width: number;
  height: number;
  t0: number;
  nowX: number;
  hasData: boolean;
};

export function xOf(ms: number, t0: number): number {
  return PAD + ((ms - t0) / 60_000) * PX_PER_MINUTE;
}

export function edgePath(x1: number, y1: number, x2: number, y2: number): string {
  const dx = Math.max(24, Math.abs(x2 - x1) / 2);
  return `M ${x1} ${y1} C ${x1 + dx} ${y1}, ${x2 - dx} ${y2}, ${x2} ${y2}`;
}

type Span = { id: string; start: number; end: number; known: boolean };

function spanOf(step: Step, now: number, ends: Map<string, number>, t0: number): Span {
  if (step.startedAt !== null) {
    const end = step.endedAt ?? (step.state === "done" ? step.startedAt + MIN_DURATION_MS : now);
    return { id: step.id, start: step.startedAt, end: Math.max(end, step.startedAt + MIN_DURATION_MS), known: true };
  }
  const depEnds = step.deps.map((d) => ends.get(d)).filter((v): v is number => v !== undefined);
  if (step.state === "queued" || step.state === "paused") {
    const base = Math.max(now, ...depEnds);
    return { id: step.id, start: base + QUEUE_GAP_MS, end: base + QUEUE_GAP_MS + MIN_DURATION_MS * 2, known: true };
  }
  const start = depEnds.length > 0 ? Math.max(...depEnds) : t0;
  return { id: step.id, start, end: start + MIN_DURATION_MS * 2, known: false };
}

export function layoutRunMap(steps: Step[], now: number): RunMapLayout {
  if (steps.length === 0) {
    return { nodes: [], edges: [], width: 0, height: 0, t0: now, nowX: PAD, hasData: false };
  }
  const knownStarts = steps.map((s) => s.startedAt).filter((v): v is number => v !== null);
  const t0 = knownStarts.length > 0 ? Math.min(...knownStarts) : now;
  const byId = new Map(steps.map((s) => [s.id, s]));
  const ends = new Map<string, number>();
  const spans = new Map<string, Span>();
  const pending = new Set(steps.map((s) => s.id));
  for (let pass = 0; pass < steps.length + 1 && pending.size > 0; pass += 1) {
    for (const id of [...pending]) {
      const step = byId.get(id)!;
      const ready = step.startedAt !== null || step.deps.every((d) => !byId.has(d) || ends.has(d));
      if (!ready && pass < steps.length) continue;
      const span = spanOf(step, now, ends, t0);
      spans.set(id, span);
      ends.set(id, span.end);
      pending.delete(id);
    }
  }
  const ordered = [...spans.values()].sort((a, b) => a.start - b.start || a.id.localeCompare(b.id));
  const rowEnds: number[] = [];
  const nodes: MapNode[] = [];
  for (const span of ordered) {
    const w = Math.min(MAX_CARD_W, Math.max(CARD_MIN_W, ((span.end - span.start) / 60_000) * PX_PER_MINUTE));
    const x = xOf(span.start, t0);
    let row = rowEnds.findIndex((end) => end + COL_GAP <= x);
    if (row === -1) row = rowEnds.length;
    rowEnds[row] = x + w;
    nodes.push({
      id: span.id,
      x,
      y: RULER_H + PAD + row * (CARD_H + ROW_GAP),
      w,
      h: CARD_H,
      row,
      timeKnown: span.known,
      startMs: span.start,
      endMs: span.end,
    });
  }
  const pos = new Map(nodes.map((n) => [n.id, n]));
  const edges: MapEdge[] = [];
  for (const step of steps) {
    const to = pos.get(step.id);
    if (!to) continue;
    for (const dep of step.deps) {
      const from = pos.get(dep);
      if (!from) continue;
      edges.push({
        from: dep,
        to: step.id,
        path: edgePath(from.x + from.w, from.y + from.h / 2, to.x, to.y + to.h / 2),
        dashed: step.startedAt === null,
      });
    }
  }
  const width = Math.max(...nodes.map((n) => n.x + n.w), xOf(now, t0)) + PAD;
  const height = RULER_H + PAD * 2 + rowEnds.length * (CARD_H + ROW_GAP) - ROW_GAP;
  return { nodes, edges, width, height, t0, nowX: xOf(now, t0), hasData: true };
}
