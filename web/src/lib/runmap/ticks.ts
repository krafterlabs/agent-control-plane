import { clock, day } from "@/lib/format";
import { PAD, type Segment } from "./layout";

const DAY_MIN = 1440;
const STEPS_MIN = [1, 5, 10, 15, 30, 60, 120, 240, 360, 720, DAY_MIN, 2 * DAY_MIN, 7 * DAY_MIN, 14 * DAY_MIN, 30 * DAY_MIN, 90 * DAY_MIN];
const MIN_GAP_PX = 80;
const MIN_DATED_GAP_PX = 112;

export type Tick = { x: number; label: string };

export function ticks(t0: number, ppm: number, scale: number, width: number, tx: number, spanMs: number): Tick[] {
  const manyDays = spanMs >= DAY_MIN * 60_000;
  const gapFor = (m: number) => (manyDays && m < DAY_MIN ? MIN_DATED_GAP_PX : MIN_GAP_PX);
  const stepMin = STEPS_MIN.find((m) => m * ppm * scale >= gapFor(m)) ?? STEPS_MIN[STEPS_MIN.length - 1]!;
  const stepPx = stepMin * ppm;
  const first = Math.max(0, Math.floor((-tx / scale - PAD) / stepPx));
  const days = stepMin / DAY_MIN;
  const out: Tick[] = [];
  for (let i = first; i < first + width / (stepPx * scale) + 3; i += 1) {
    const at = days >= 1 ? midnight(t0, i * days) : t0 + i * stepMin * 60_000;
    const label = days >= 1 ? day(at) : manyDays ? `${day(at)} ${clock(at)}` : clock(at);
    out.push({ x: PAD + ((at - t0) / 60_000) * ppm, label });
  }
  return out;
}

export function rulerTicks(segments: Segment[], ppm: number, scale: number, width: number, tx: number, spanMs: number, endX = Infinity): Tick[] {
  return allRulerTicks(segments, ppm, scale, width, tx, spanMs).filter((t) => t.x <= endX);
}

function allRulerTicks(segments: Segment[], ppm: number, scale: number, width: number, tx: number, spanMs: number): Tick[] {
  if (segments.length < 2) return ticks(segments[0]!.startMs, ppm, scale, width, tx, spanMs);
  const manyDays = spanMs >= DAY_MIN * 60_000;
  const gap = MIN_DATED_GAP_PX / scale;
  const out: Tick[] = [];
  const fits = (x: number) => out.length === 0 || x - out[out.length - 1]!.x >= gap;
  segments.forEach((g, i) => {
    if (fits(g.x0)) out.push({ x: g.x0, label: manyDays ? `${day(g.startMs)} ${clock(g.startMs)}` : clock(g.startMs) });
    const next = segments[i + 1]?.x0 ?? Infinity;
    const end = g.x0 + ((g.endMs - g.startMs) / 60_000) * ppm;
    for (const t of ticks(g.startMs, ppm, scale, (end - g.x0) * scale, 0, spanMs)) {
      const x = t.x + g.x0 - PAD;
      if (x <= end && next - x >= gap && fits(x)) out.push({ x, label: t.label });
    }
  });
  return out;
}

function midnight(t0: number, addDays: number): number {
  const d = new Date(t0);
  d.setHours(0, 0, 0, 0);
  d.setDate(d.getDate() + addDays);
  return d.getTime();
}
