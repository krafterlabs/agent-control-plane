import type { Engine } from 'claude-code'

import type { Snapshot } from '../../types'
import { nearest } from '../band/severity'
import { acpArgv } from './argv'
import { ceilings, countClaude, countRunning, readings } from './parse'

const TIMEOUT_MS = 1500
const CONFIG_EVERY_MS = 60_000

let known: ReturnType<typeof ceilings> = {}
let knownAt = 0

async function run($: Engine, argv: string[]): Promise<string | null> {
  try {
    const out = await $.process.run(argv, { timeoutMs: TIMEOUT_MS })
    return out.exitCode === 0 ? out.stdout : null
  } catch {
    return null
  }
}

async function acp($: Engine, argv: string[]): Promise<string | null> {
  return run($, acpArgv(argv))
}

export async function poll($: Engine, previous: Snapshot | null): Promise<Snapshot> {
  const now = await $.clock.now()
  if (now - knownAt > CONFIG_EVERY_MS) {
    const cfg = await acp($, ['config', 'show', '--effective', '--json'])
    if (cfg) {
      known = ceilings(cfg)
      knownAt = now
    }
  }
  const [state, quota, ps] = await Promise.all([
    acp($, ['state', '--json']),
    acp($, ['quota', 'status', '--json']),
    run($, ['ps', '-axo', 'pid=,ppid=,comm=']),
  ])
  const running = ps !== null ? countClaude(ps) : state === null ? null : countRunning(state)
  const list = quota === null ? null : readings(quota, known)
  if (running === null && list === null) {
    return { running: previous?.running ?? 0, rows: previous?.rows ?? [], at: previous?.at ?? 0, isOk: false }
  }
  return {
    running: running ?? previous?.running ?? 0,
    rows: list === null ? (previous?.rows ?? []) : nearest(list),
    at: now,
    isOk: true,
  }
}
