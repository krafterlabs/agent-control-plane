import type { Reading } from '../band/severity'

type Json = Record<string, unknown>

const parse = (text: string): Json | Json[] | null => {
  try {
    return JSON.parse(text)
  } catch {
    return null
  }
}

export const countRunning = (stdout: string): number | null => {
  const state = parse(stdout) as Json | null
  if (!state || Array.isArray(state)) return null
  if (typeof state.running_agents === 'number') return state.running_agents
  const tickets = Array.isArray(state.tickets) ? (state.tickets as Json[]) : []
  const native = Array.isArray(state.native) ? (state.native as Json[]) : []
  const own = tickets.filter(t => t.state === 'running').length
  const sub = native.reduce((n, g) => n + (typeof g.running === 'number' ? g.running : 0), 0)
  return own + sub
}

export const ceilings = (stdout: string): Record<string, { ceiling: number; isOff: boolean }> => {
  const cfg = parse(stdout) as Json | null
  const providers = (cfg && !Array.isArray(cfg) ? cfg.providers : null) as Record<string, Json> | null
  const out: Record<string, { ceiling: number; isOff: boolean }> = {}
  for (const [name, p] of Object.entries(providers ?? {})) {
    out[name] = {
      ceiling: typeof p.quota_ceiling_pct === 'number' ? p.quota_ceiling_pct : 0,
      isOff: p.enabled === false,
    }
  }
  return out
}

export const readings = (
  stdout: string,
  known: Record<string, { ceiling: number; isOff: boolean }>,
): Reading[] | null => {
  const rows = parse(stdout)
  if (!Array.isArray(rows)) return null
  const top = new Map<string, number>()
  for (const r of rows as Json[]) {
    if (typeof r.provider !== 'string' || typeof r.percent !== 'number') continue
    top.set(r.provider, Math.max(top.get(r.provider) ?? 0, r.percent))
  }
  return [...top].map(([name, percent]) => ({
    name,
    percent,
    ceiling: known[name]?.ceiling ?? 0,
    isOff: known[name]?.isOff ?? false,
  }))
}

export const countClaude = (psOut: string): number => {
  const procs = psOut
    .split('\n')
    .map(line => line.trim().match(/^(\d+)\s+(\d+)\s+(\S+)/))
    .filter((m): m is RegExpMatchArray => m !== null)
    .map(m => ({ pid: m[1], ppid: m[2], name: m[3].split('/').pop() }))
    .filter(p => p.name === 'claude')
  const pids = new Set(procs.map(p => p.pid))
  return procs.filter(p => !pids.has(p.ppid)).length
}
