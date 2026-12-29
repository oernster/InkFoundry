// The step under way stays in sight. jsdom has no layout, so what is asked of it is recorded.

import { act, fireEvent, screen } from '@testing-library/react'
import { afterEach, beforeEach, expect, test, vi } from 'vitest'
import { MANUAL_HOLD_MS, TICK_MS } from './autoScroll'
import { opened } from './testing/opened'
import { scenes, type Program } from './testing/program'

const APPS = 16
// One page lasts for the whole install, as in the program.
const PAGE = 1
let shown: string[] = []
const wait = (ms: number) => act(() => { vi.advanceTimersByTime(ms) })

beforeEach(() => {
  shown = []
  Element.prototype.scrollIntoView = function (this: Element) { shown.push(this.textContent ?? '') }
})
afterEach(() => {
  vi.useRealTimers()
  Reflect.deleteProperty(Element.prototype, 'scrollIntoView')
})

/** reach has the program go on to one of many apps. */
function reach(program: Program, at: number, status = 'copying') {
  const stages = Array.from({ length: APPS }, (_, i) => ({ words: `App ${i}.`, state: i < at ? 'done' : i === at ? 'now' : '' }))
  act(() => program.show(scenes.installing, { page: PAGE, progress: { measured: true, percent: at + 1, status, stages } }))
}

async function installing(): Promise<Program> {
  const program = await opened('installing')
  vi.useFakeTimers()
  shown = []
  return program
}

test('each app is brought into sight once, when its turn comes', async () => {
  const program = await installing()
  reach(program, 11)
  reach(program, 11, 'copying more')
  reach(program, 12)
  expect(shown).toEqual(['\u25B8App 11.', '\u25B8App 12.'])
})

test('it gives way to a user who scrolls, then goes back to the app of that moment', async () => {
  const program = await installing()
  reach(program, 11)
  fireEvent.wheel(screen.getByRole('main'))
  reach(program, 12)
  wait(MANUAL_HOLD_MS - TICK_MS)
  expect(shown).toEqual(['\u25B8App 11.'])
  wait(TICK_MS)
  expect(shown).toEqual(['\u25B8App 11.', '\u25B8App 12.'])
})
