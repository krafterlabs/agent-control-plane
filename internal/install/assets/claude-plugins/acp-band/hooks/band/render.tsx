import type { Engine, RenderEvent } from 'claude-code'

import type { Mode, Snapshot } from '../../types'
import { isStale, MARK } from './severity'

const COLOR = { calm: undefined, warning: 'warning', alarm: 'error' } as const

type Actions = { onOpen: () => void; onUnfold: () => void }

export function view($: Engine, e: RenderEvent, mode: Mode, snap: Snapshot | null, now: number, act: Actions) {
  const { Box, Text, Button } = $.ui.resolve(e)

  if (mode === 'fold') {
    return (
      <Box gap="sm">
        <Button key="unfold" label="ACP ▸" onPress={act.onUnfold} />
      </Box>
    )
  }

  const open = <Button key="tui" label="ACP TUI" onPress={act.onOpen} />

  if (snap === null) {
    return (
      <Box gap="md">
        <Text dimColor>ACP …</Text>
        <Box flexGrow={1} />
        {open}
      </Box>
    )
  }

  const stale = !snap.isOk || isStale(snap.at, now)
  const left = snap.running > 0 ? (
    <Text color="success">● {snap.running} running</Text>
  ) : (
    <Text dimColor>○ 0 running</Text>
  )
  const middle = !snap.isOk && snap.at === 0 ? (
    <Text dimColor>ACP offline</Text>
  ) : snap.rows.length === 0 ? (
    <Text dimColor>no quota data</Text>
  ) : (
    <Box gap="md">
      {snap.rows.map(r => (
        <Text key={r.name} dimColor={stale} color={stale ? undefined : COLOR[r.level]}>
          {stale ? '~' : ''}{r.name} <Text bold>{r.percent}%</Text>{MARK[r.level]}
        </Text>
      ))}
    </Box>
  )

  return (
    <Box gap="md">
      {left}
      {middle}
      <Box flexGrow={1} />
      {open}
    </Box>
  )
}
