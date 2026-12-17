import type { Engine } from 'claude-code'

import type { Mode } from '../types'

const MODES: readonly Mode[] = ['on', 'off', 'fold']

export const isMode = (v: unknown): v is Mode => MODES.includes(v as Mode)

export async function initialMode($: Engine, options: { enabled?: boolean }): Promise<Mode> {
  const saved = await $.store.get('mode')
  if (isMode(saved)) return saved
  return options.enabled === false ? 'off' : 'on'
}

export async function saveMode($: Engine, mode: Mode): Promise<void> {
  await $.store.set('mode', mode)
}
