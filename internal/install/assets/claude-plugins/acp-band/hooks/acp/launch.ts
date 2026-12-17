import type { Engine } from 'claude-code'

export const TUI_COMMAND = 'acp tui'

async function inTmux($: Engine): Promise<boolean> {
  try {
    const out = await $.process.run(['printenv', 'TMUX'], { timeoutMs: 500 })
    return out.exitCode === 0 && out.stdout.trim() !== ''
  } catch {
    return false
  }
}

export async function openTui($: Engine): Promise<void> {
  try {
    if (await inTmux($)) {
      const win = await $.process.run(['tmux', 'new-window', '-n', 'acp', 'acp', 'tui'], { timeoutMs: 2000 })
      if (win.exitCode === 0) return
    }
    const out = await $.process.run(['acp', 'tui'], { terminal: true })
    if (out.exitCode !== 0 && out.exitCode !== 130) $.ui.toast(`acp tui exited ${out.exitCode}. Run: ${TUI_COMMAND}`)
  } catch {
    $.ui.toast(`Can't open the ACP TUI here. Run in a terminal: ${TUI_COMMAND}`)
  }
}
