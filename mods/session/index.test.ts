import type { EngineInterface, On } from 'claude-code'
import { describe, expect, mock, test, type Engine } from 'claude-code/testing'
import { start as startSession } from './index.js'

// Stands in for the engine: records each process run, which succeeds.
function host(on: On) {
  const clock = mock.clock(on)
  const runs: (readonly string[])[] = []
  on('command.register', (_, e) => ({ value: { command: e.name } }))
  on('session.start', (_, e) => ({ cwd: e.cwd }))
  on('process.hookEnv', () => ({ value: { CLAUDE_PLUGIN_ROOT: '/plugin' } }))
  on('process.run', (_, e) => {
    runs.push(e.argv)
    return { value: { exitCode: 0, stdout: '', stderr: '', isStdoutTruncated: false, isStderrTruncated: false } }
  })
  return { clock, runs }
}

const start = ($: Engine) => $.session.start({ cwd: '/repo', surface: 'terminal', isInteractive: true })

const VERSION = ['/plugin/bin/kit', 'version']

describe('session start', () => {
  test('kit version runs from the plugin root, after the start, which does not wait for it', async ($, on) => {
    const h = host(on)
    expect(await start($)).toEqual({ cwd: '/repo' })
    expect(h.runs).toEqual([])
    await h.clock.settle()
    expect(h.runs).toEqual([VERSION])
  })

  test('each start runs it, as after a reload', async ($, on) => {
    const h = host(on)
    await start($)
    await h.clock.settle()
    await start($)
    await h.clock.settle()
    expect(h.runs).toEqual([VERSION, VERSION])
  })

  test('with kit_stats off it still runs', { options: { kit_stats: false } }, async ($, on) => {
    const h = host(on)
    await start($)
    await h.clock.settle()
    expect(h.runs).toEqual([VERSION])
  })

  // A stand-in $, since the engine only reports a callback that throws, and the test passes.
  test('a run that cannot start stays inside the timer', async () => {
    let callback: () => unknown = () => undefined
    const runs: (readonly string[])[] = []
    startSession({
      clock: {
        after: (_: number, fn: () => unknown) => {
          callback = fn
        },
      },
      process: {
        hookEnv: async () => ({ CLAUDE_PLUGIN_ROOT: '/plugin' }),
        run: async (argv: readonly string[]) => {
          runs.push(argv)
          throw new Error('no such file')
        },
      },
    } as unknown as EngineInterface)
    await callback()
    expect(runs).toEqual([VERSION])
  })
})
