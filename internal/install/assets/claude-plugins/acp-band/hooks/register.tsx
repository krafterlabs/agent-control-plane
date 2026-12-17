import { atom, read, update } from 'claude-code'
import type { Engine, Register } from 'claude-code'

import type { Mode, Snapshot } from '../types'
import { poll } from './acp/query'
import { openTui } from './acp/launch'
import { view } from './band/render'
import { initialMode, isMode, saveMode } from './config'

const mode = atom({ plugin: 'acp-band', key: 'mode' } as const, 'on' as Mode)
const snapshot = atom({ plugin: 'acp-band', key: 'snapshot' } as const, null as Snapshot | null)

const POLL_MS = 5000

let timer: { cancel: () => void } | undefined
let isPolling = false
const alarmed = new Set<string>()

async function refresh($: Engine) {
  if (isPolling) return
  isPolling = true
  try {
    const next = await poll($, await read($, snapshot))
    for (const r of next.rows) {
      if (r.level === 'alarm' && !alarmed.has(r.name)) {
        alarmed.add(r.name)
        $.ui.toast(`${r.name} at ${r.percent}% of its quota ceiling`)
      } else if (r.level !== 'alarm') {
        alarmed.delete(r.name)
      }
    }
    await update($, snapshot, () => next)
  } finally {
    isPolling = false
  }
}

async function tick($: Engine) {
  if ((await read($, mode)) !== 'off') await refresh($)
}

function startPolling($: Engine) {
  timer?.cancel()
  void refresh($)
  timer = $.clock.every(POLL_MS, () => void tick($))
}

async function apply($: Engine, next: Mode, isSaved: boolean) {
  await update($, mode, () => next)
  if (isSaved) await saveMode($, next)
  if (next === 'off') {
    timer?.cancel()
    timer = undefined
  } else if (!timer) startPolling($)
}

export const register: Register = (on, options) => {
  on('session.start', async ($, e, next) => {
    const start = await initialMode($, options as { enabled?: boolean })
    await update($, mode, () => start)
    await $.command.register({ name: 'acp-band', description: 'ACP band: /acp-band on | off | fold' })
    await $.command.register({ name: 'acp', description: 'Open the ACP TUI', isTerminalOnly: true })
    if (start !== 'off') startPolling($)
    return next(e)
  })

  on('command.run', { command: 'acp-band' }, async ($, e) => {
    const arg = e.args.trim()
    if (!isMode(arg)) return { text: 'Usage: /acp-band on | off | fold' }
    await apply($, arg, true)
    return { text: `ACP band: ${arg}` }
  })

  on('command.run', { command: 'acp' }, async $ => {
    await openTui($)
    return { text: '' }
  })

  on('ui.render', { component: 'AbovePrompt' }, async ($, e, next) => {
    const m = await read($, mode)
    if (m === 'off' || e.props.hasSurvey) return next(e)
    return view($, e, m, await read($, snapshot), await $.clock.now(), {
      onOpen: () => void openTui($),
      onUnfold: () => void apply($, 'on', false),
    })
  })
}
