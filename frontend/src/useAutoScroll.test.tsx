// What is only there to be read reads itself. jsdom has no layout, so the surface's measures are stood in for.

import { act, fireEvent, screen } from '@testing-library/react'
import { afterEach, beforeEach, expect, test, vi } from 'vitest'
import { MANUAL_HOLD_MS, START_HOLD_MS, TICK_MS } from './autoScroll'
import { key, opened, press } from './testing/opened'

const TALL = 1000
const A_WHILE = TICK_MS * 20
const wait = (ms: number) => act(() => { vi.advanceTimersByTime(ms) })

beforeEach(() => {
  vi.spyOn(HTMLElement.prototype, 'scrollHeight', 'get').mockReturnValue(TALL)
})
afterEach(() => {
  vi.useRealTimers()
  vi.restoreAllMocks()
})

async function licence(): Promise<HTMLElement> {
  await opened('welcome')
  press('About')
  await screen.findByText('another library')
  vi.useFakeTimers()
  press('Licence')
  return screen.getByRole('main')
}

test('the licence holds still, then reads itself', async () => {
  const text = await licence()
  wait(START_HOLD_MS - TICK_MS)
  expect(text.scrollTop).toBe(0)
  wait(A_WHILE)
  expect(text.scrollTop).toBeGreaterThan(0)
})

test.each([
  ['the wheel', (at: HTMLElement) => fireEvent.wheel(at)],
  ['the mouse', (at: HTMLElement) => fireEvent.mouseDown(at)],
  ['a finger', (at: HTMLElement) => fireEvent.touchStart(at)],
  ['a key', () => key('PageDown')],
])('%s suspends it; it goes on from there', async (_, takes) => {
  const text = await licence()
  wait(START_HOLD_MS + A_WHILE)
  takes(text)
  const left = text.scrollTop
  wait(MANUAL_HOLD_MS - TICK_MS)
  expect(text.scrollTop).toBe(left)
  wait(A_WHILE)
  expect(text.scrollTop).toBeGreaterThan(left)
})

test('About reads itself, afresh when the licence leads back to it', async () => {
  const text = await licence()
  press('Back')
  const about = screen.getByRole('main')
  expect(about).not.toBe(text)
  wait(START_HOLD_MS - TICK_MS)
  expect(about.scrollTop).toBe(0)
  wait(A_WHILE)
  expect(about.scrollTop).toBeGreaterThan(0)
  expect(text.scrollTop).toBe(0)
})

test('how an install ended reads itself', async () => {
  vi.useFakeTimers({ shouldAdvanceTime: true })
  await opened('verdict')
  wait(START_HOLD_MS + A_WHILE)
  expect(screen.getByRole('main').scrollTop).toBeGreaterThan(0)
})

test.each(['welcome', 'apps', 'installing'])('%s has something to do or to follow, so it stays still', async (scene) => {
  vi.useFakeTimers({ shouldAdvanceTime: true })
  await opened(scene)
  wait(START_HOLD_MS + A_WHILE)
  expect(screen.getByRole('main').scrollTop).toBe(0)
})
