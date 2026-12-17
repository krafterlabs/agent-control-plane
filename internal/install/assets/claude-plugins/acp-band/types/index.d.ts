export type Mode = 'on' | 'off' | 'fold'
export type Level = 'calm' | 'warning' | 'alarm'
export type Row = { name: string; percent: number; level: Level }
export type Snapshot = { running: number; rows: Row[]; at: number; isOk: boolean }

declare module 'claude-code' {
  interface PluginState {
    'acp-band': { mode: Mode; snapshot: Snapshot | null }
  }
}
