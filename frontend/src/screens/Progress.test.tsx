import { act, screen } from '@testing-library/react'
import { afterEach, expect, test, vi } from 'vitest'
import { opened } from '../testing/opened'
import { scenes } from '../testing/program'
import { FOUND_MS, FULL_MS } from '../useFullBar'

const bar = () => screen.getByRole('progressbar')
const title = () => screen.getByRole('heading').textContent

afterEach(() => void vi.useRealTimers())

test('the bar, the words and the steps say how far the work is', async () => {
  await opened('installing')
  const work = scenes.installing.progress!
  expect(bar().getAttribute('aria-valuenow')).toBe(String(work.percent))
  expect(screen.getByRole('status').textContent).toBe(work.status)
  expect(screen.getByRole('img', { name: 'done' })).toBeTruthy()
  expect(screen.getByRole('img', { name: 'under way' })).toBeTruthy()
})

test('a search that cannot be measured claims no percentage', async () => {
  await opened('finding')
  expect(bar().hasAttribute('aria-valuenow')).toBe(false)
})

test('measured work starts at nought and never shows the bar of a search', async () => {
  const program = await opened('installing')
  const work = scenes.installing.progress!
  act(() => program.show(scenes.installing, { page: 1, progress: { ...work, percent: 0 } }))
  expect(bar().getAttribute('aria-valuenow')).toBe('0')
  expect(bar().className).not.toContain('searching')
})

test('the bar fills before a good verdict takes its place', async () => {
  const program = await opened('setupworking')
  vi.useFakeTimers()
  act(() => program.show(scenes.setupdone))
  expect(title()).toBe(scenes.setupworking.title)
  expect(bar().getAttribute('aria-valuenow')).toBe('100')
  act(() => void vi.advanceTimersByTime(FULL_MS))
  expect(title()).toBe(scenes.setupdone.title)
})

test('work that follows on a search keeps its bar, which then fills before the list', async () => {
  const program = await opened('finding')
  const first = bar()
  act(() => program.show(scenes.waiting, { page: 1 }))
  expect(bar()).toBe(first)
  act(() => program.show(scenes.installing, { page: 1 }))
  expect(bar()).toBe(first)
  act(() => program.show(scenes.waiting, { page: 2 }))
  vi.useFakeTimers()
  act(() => program.show(scenes.apps, { page: 3 }))
  expect(bar().className).toContain('full')
  expect(title()).toBe(scenes.waiting.title)
  act(() => void vi.advanceTimersByTime(FOUND_MS))
  expect(title()).toBe(scenes.apps.title)
})

test('a verdict that something failed is not kept waiting', async () => {
  const program = await opened('installing')
  act(() => program.show(scenes.verdictpart))
  expect(title()).toBe(scenes.verdictpart.title)
})

test('a picture that arrives late is dropped', async () => {
  const program = await opened('installing')
  act(() => program.show(scenes.finding, { serial: 0 }))
  expect(screen.getByRole('heading').textContent).toBe(scenes.installing.title)
})

test('an ending says what worked, what did not and where more is written', async () => {
  await opened('verdictpart')
  expect(screen.getByText('it is open on the tablet')).toBeTruthy()
  expect(screen.getByRole('img', { name: 'failed' })).toBeTruthy()
  expect(screen.getByText(scenes.verdictpart.verdict!.log)).toBeTruthy()
})
