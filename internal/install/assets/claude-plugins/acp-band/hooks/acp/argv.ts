export const TUI_COMMAND = 'acp tui'

const WITH_BIN = 'PATH="$HOME/.local/bin:$PATH"'

export const acpArgv = (args: string[]): string[] => ['sh', '-c', `${WITH_BIN} exec acp "$@"`, 'acp', ...args]

export const tmuxArgv = (): string[] => ['tmux', 'new-window', '-n', 'acp', `${WITH_BIN} exec acp tui`]

export const macTerminalArgv = (): string[] => [
  'osascript',
  '-e',
  'tell application "Terminal" to activate',
  '-e',
  `tell application "Terminal" to do script "${TUI_COMMAND}"`,
]
