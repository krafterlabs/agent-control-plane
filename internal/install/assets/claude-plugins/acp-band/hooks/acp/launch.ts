import type { Engine } from 'claude-code'

import { acpArgv, macTerminalArgv, TUI_COMMAND, tmuxArgv } from './argv'

async function inTmux($: Engine): Promise<boolean> {
  try {
    const out = await $.process.run(['printenv', 'TMUX'], { timeoutMs: 500 })
    return out.exitCode === 0 && out.stdout.trim() !== ''
  } catch {
    return false
  }
}

const why = (e: unknown): string => (e instanceof Error ? e.message : String(e)).slice(0, 80)

export async function openTui($: Engine): Promise<void> {
  const reasons: string[] = []
  if (await inTmux($)) {
    try {
      const win = await $.process.run(tmuxArgv(), { timeoutMs: 2000 })
      if (win.exitCode === 0) return
      reasons.push(`tmux exit ${win.exitCode}`)
    } catch (e) {
      reasons.push(`tmux: ${why(e)}`)
    }
  }
  try {
    const out = await $.process.run(acpArgv(['tui']), { terminal: true })
    if (out.exitCode === 0 || out.exitCode === 130) return
    reasons.push(`acp exit ${out.exitCode}`)
  } catch (e) {
    reasons.push(`here: ${why(e)}`)
  }
  try {
    const mac = await $.process.run(macTerminalArgv(), { timeoutMs: 5000 })
    if (mac.exitCode === 0) return
    reasons.push(`Terminal exit ${mac.exitCode}`)
  } catch (e) {
    reasons.push(`Terminal: ${why(e)}`)
  }
  $.ui.toast(`Can't open the ACP TUI (${reasons.join('; ')}). Run in a terminal: ${TUI_COMMAND}`)
}
