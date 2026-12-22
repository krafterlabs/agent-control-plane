import { clock, day } from "@/lib/format";
import { PAD } from "./layout";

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
  const first = Math.floor((-tx / scale - PAD) / stepPx);
  const out: Tick[] = [];
  for (let i = Math.max(0, first); i < first + width / (stepPx * scale) + 3; i += 1) {
    const at = t0 + i * stepMin * 60_000;
    out.push({ x: PAD + i * stepPx, label: stepMin >= DAY_MIN ? day(at) : manyDays ? `${day(at)} ${clock(at)}` : clock(at) });
  }
  return out;
}
