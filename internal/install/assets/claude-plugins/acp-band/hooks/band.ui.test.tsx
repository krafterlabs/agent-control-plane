import { expect, test } from 'claude-code/testing'

const stubs = (on: any) => {
  on('session.start', (_, e) => e)
  on('clock.now', () => ({ value: 1000 }))
  on('clock.every', () => ({ value: { cancel: () => {} } }))
  on('store.get', () => ({ value: undefined }))
  on('store.set', () => ({ value: undefined }))
  on('command.register', () => ({ value: undefined }))
  on('process.run', () => ({ value: { exitCode: 1, stdout: '', stderr: '' } }))
}

for (const surface of ['terminal', 'desktop'] as const) {
  const BAND = { plugin: 'acp-band', surface, component: 'AbovePrompt', props: { hasSurvey: false } } as const

  test(`${surface}: the band draws the TUI button, and /acp-band fold swaps it for a chip`, async ($, on) => {
    stubs(on)
    const ui = await $.ui.mount(BAND)
    expect(await ui.find({ type: 'Button', key: 'tui' })).toBeDefined()
    await $.command.run({ command: 'acp-band', args: 'fold' })
    expect(await ui.find({ type: 'Button', key: 'unfold' })).toBeDefined()
    expect(await ui.find({ type: 'Button', key: 'tui' })).toBeUndefined()
    await ui.unmount()
  })

  test(`${surface}: disabled draws nothing`, { options: { enabled: false } }, async ($, on) => {
    stubs(on)
    await $.session.start({ source: 'startup', cwd: '/tmp' } as never)
    const ui = await $.ui.mount(BAND)
    expect(await ui.find({ type: 'Button' })).toBeUndefined()
    await ui.unmount()
  })
}
