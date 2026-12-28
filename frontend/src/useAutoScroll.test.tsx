// The licence reads itself. jsdom has no layout, so the surface's measures are stood in for.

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

test('nothing else moves by itself', async () => {
  const text = await licence()
  press('Back')
  expect(vi.getTimerCount()).toBe(0)
  wait(START_HOLD_MS + A_WHILE)
  expect(text.scrollTop).toBe(0)
  expect(screen.getByRole('main').scrollTop).toBe(0)
})
