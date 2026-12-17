import type { Level, Row } from '../../types'

export const WARN_FRACTION = 0.7
export const STALE_MS = 60_000

export type Reading = { name: string; percent: number; ceiling: number; isOff: boolean }

export const levelOf = (percent: number, ceiling: number): Level => {
  const limit = ceiling > 0 ? ceiling : 100
  if (ceiling > 0 && percent >= ceiling) return 'alarm'
  return percent >= limit * WARN_FRACTION ? 'warning' : 'calm'
}

export const nearest = (readings: Reading[], count = 2): Row[] =>
  readings
    .filter(r => !r.isOff)
    .map(r => ({ r, ratio: r.percent / (r.ceiling > 0 ? r.ceiling : 100) }))
    .sort((a, b) => b.ratio - a.ratio || a.r.name.localeCompare(b.r.name))
    .slice(0, count)
    .map(({ r }) => ({ name: r.name, percent: r.percent, level: levelOf(r.percent, r.ceiling) }))

export const isStale = (at: number, now: number): boolean => now - at > STALE_MS

export const MARK: Record<Level, string> = { calm: '', warning: ' △', alarm: ' ▲' }
