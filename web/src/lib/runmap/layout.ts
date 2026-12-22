import type { Step } from "@/lib/domain/steps";

export const PX_PER_MINUTE = 24;
export const CARD_MIN_W = 224;
const CARD_H = 52;
const ROW_GAP = 8;
const COL_GAP = 12;
export const PAD = 24;
const RULER_H = 28;
const QUEUE_GAP_MS = 60_000;
const MIN_DURATION_MS = 60_000;
export const MAX_CARD_W = PX_PER_MINUTE * 60 * 4;
export const TARGET_W = 2400;
export const BREAK_PX = 48;
const MAX_IDLE_MS = 2 * 60 * 60_000;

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
  durW: number;
};

export type MapEdge = {
  from: string;
  to: string;
  path: string;
  dashed: boolean;
};

export type Segment = { startMs: number; endMs: number; x0: number; x1: number };

export type RunMapLayout = {
  segments: Segment[];
  breaks: number[];
  nodes: MapNode[];
  edges: MapEdge[];
  width: number;
  height: number;
  t0: number;
  nowX: number;
  finished: boolean;
  runEndMs: number;
  hasData: boolean;
  pxPerMinute: number;
};

function timeToX(segments: Segment[], ppm: number, ms: number): number {
  const seg = segments.filter((g) => g.startMs <= ms).at(-1) ?? segments[0]!;
  return seg.x0 + ((ms - seg.startMs) / 60_000) * ppm;
}

function stretches(spans: { start: number; end: number }[]): { start: number; end: number }[] {
  const out: { start: number; end: number }[] = [];
  for (const span of [...spans].sort((a, b) => a.start - b.start)) {
    const last = out.at(-1);
    if (last && span.start - last.end <= MAX_IDLE_MS) last.end = Math.max(last.end, span.end);
    else out.push({ start: span.start, end: span.end });
  }
  return out;
}

export function edgePath(x1: number, y1: number, x2: number, y2: number): string {
  const dx = Math.max(24, Math.abs(x2 - x1) / 2);
  return `M ${x1} ${y1} C ${x1 + dx} ${y1}, ${x2 - dx} ${y2}, ${x2} ${y2}`;
}

type Box = { x: number; y: number; w: number; h: number };

export function linkPath(from: Box, to: Box): string {
  if (to.x >= from.x + from.w) return edgePath(from.x + from.w, from.y + from.h / 2, to.x, to.y + to.h / 2);
  const x = Math.min(Math.max(to.x + PAD, from.x + PAD), from.x + from.w - PAD);
  const down = to.y > from.y;
  const y1 = down ? from.y + from.h : from.y;
  const y2 = down ? to.y : to.y + to.h;
  const mid = (y1 + y2) / 2;
  return `M ${x} ${y1} C ${x} ${mid}, ${x} ${mid}, ${x} ${y2}`;
}

const LEG = COL_GAP / 2;

function crosses(from: Box, to: Box, others: Box[]): boolean {
  const x1 = from.x + from.w;
  const y1 = from.y + from.h / 2;
  const y2 = to.y + to.h / 2;
  const dx = Math.max(24, Math.abs(to.x - x1) / 2);
  return Array.from({ length: 41 }, (_, i) => i / 40).some((t) => {
    const u = 1 - t;
    const x = u ** 3 * x1 + 3 * u * u * t * (x1 + dx) + 3 * u * t * t * (to.x - dx) + t ** 3 * to.x;
    const y = (u ** 3 + 3 * u * u * t) * y1 + (3 * u * t * t + t ** 3) * y2;
    return others.some((b) => x > b.x && x < b.x + b.w && y > b.y && y < b.y + b.h);
  });
}

export function routeLink(from: Box, to: Box, boxes: Box[]): string {
  const x1 = from.x + from.w;
  const others = boxes.filter((b) => b.x !== from.x || b.y !== from.y).filter((b) => b.x !== to.x || b.y !== to.y);
  if (to.x < x1 || !crosses(from, to, others)) return linkPath(from, to);
  const y1 = from.y + from.h / 2;
  const y2 = to.y + to.h / 2;
  const channel = to.y > from.y ? to.y - ROW_GAP / 2 : to.y + to.h + ROW_GAP / 2;
  const top = Math.min(y1, channel);
  const bottom = Math.max(y1, channel);
  const inSpan = others.filter((b) => b.y < bottom && b.y + b.h > top);
  const nextInRow = Math.min(to.x, ...others.filter((b) => b.y === from.y && b.x >= x1).map((b) => b.x));
  const xa = [x1 + LEG, ...inSpan.map((b) => b.x + b.w + LEG)]
    .sort((a, b) => a - b)
    .find((x) => x >= x1 && x < nextInRow && x <= to.x - LEG && inSpan.every((b) => x <= b.x || x >= b.x + b.w));
  if (xa === undefined) return linkPath(from, to);
  return `M ${x1} ${y1} L ${xa} ${y1} L ${xa} ${channel} L ${to.x - LEG} ${channel} L ${to.x - LEG} ${y2} L ${to.x} ${y2}`;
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

export function layoutRunMap(steps: Step[], now: number, targetW = TARGET_W): RunMapLayout {
  if (steps.length === 0) {
    return { segments: [], breaks: [], nodes: [], edges: [], width: 0, height: 0, t0: now, nowX: PAD, finished: false, runEndMs: now, hasData: false, pxPerMinute: PX_PER_MINUTE };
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
  const finished = steps.every((s) => s.state === "done");
  const runEndMs = finished ? Math.max(t0, ...steps.map((s) => s.endedAt ?? s.startedAt ?? t0)) : now;
  const axisEnd = Math.max(finished ? t0 : now, ...ordered.map((sp) => sp.end));
  const markMs = finished ? axisEnd : now;
  const busy = stretches(finished ? ordered : [...ordered, { start: now, end: now }]);
  const activeMin = busy.reduce((sum, g) => sum + (g.end - g.start), 0) / 60_000;
  const room = Math.max(1, targetW - (busy.length - 1) * BREAK_PX);
  const ppm = activeMin > 0 ? Math.min(PX_PER_MINUTE, room / activeMin) : PX_PER_MINUTE;
  const rowEnds: number[] = [];
  const nodes: MapNode[] = [];
  const segments: Segment[] = [];
  let x0 = PAD;
  for (const g of busy) {
    let right = x0 + ((g.end - g.start) / 60_000) * ppm;
    for (const span of ordered.filter((sp) => sp.start >= g.start && sp.start <= g.end)) {
      const durW = ((span.end - span.start) / 60_000) * ppm;
      const w = Math.min(MAX_CARD_W, Math.max(CARD_MIN_W, durW));
      const x = x0 + ((span.start - g.start) / 60_000) * ppm;
      let row = rowEnds.findIndex((end) => end + COL_GAP <= x);
      if (row === -1) row = rowEnds.length;
      rowEnds[row] = x + w;
      right = Math.max(right, x + w);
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
        durW: Math.min(w, durW),
      });
    }
    segments.push({ startMs: g.start, endMs: g.end, x0, x1: right });
    x0 = right + BREAK_PX;
  }
  const breaks = segments.slice(1).map((g) => g.x0 - BREAK_PX / 2);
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
        path: routeLink(from, to, nodes),
        dashed: step.startedAt === null,
      });
    }
  }
  const nowX = timeToX(segments, ppm, markMs);
  const width = Math.max(segments.at(-1)!.x1, nowX) + PAD;
  const height = RULER_H + PAD * 2 + rowEnds.length * (CARD_H + ROW_GAP) - ROW_GAP;
  return { segments, breaks, nodes, edges, width, height, t0, nowX, finished, runEndMs, hasData: true, pxPerMinute: ppm };
}
