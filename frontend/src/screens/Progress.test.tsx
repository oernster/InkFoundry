import { act, screen } from '@testing-library/react'
import { expect, test } from 'vitest'
import { opened } from '../testing/opened'
import { scenes } from '../testing/program'

const bar = () => screen.getByRole('progressbar')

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
