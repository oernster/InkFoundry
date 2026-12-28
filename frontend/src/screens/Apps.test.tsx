import { screen, within } from '@testing-library/react'
import { expect, test } from 'vitest'
import { button, opened, press } from '../testing/opened'
import { scenes } from '../testing/program'

const box = (name: string) => screen.getByRole<HTMLInputElement>('checkbox', { name })

test('the preparation is ticked and cannot be cleared', async () => {
  await opened('apps')
  expect(box('Tablet preparation').checked).toBe(true)
  expect(box('Tablet preparation').disabled).toBe(true)
  expect(screen.getByText(/Needed by every app/)).toBeTruthy()
})

test('a tick reaches the program and shows only when it answers', async () => {
  const program = await opened('apps')
  box('InkGem').click()
  expect(program.asked).toEqual(['tick 1 [inkgem] true'])
  expect(box('InkGem').checked).toBe(false)
})

test('all and none are one press each', async () => {
  const program = await opened('apps')
  press('Select all')
  press('Select none')
  expect(program.asked).toEqual(['tick 1 [] true', 'tick 1 [] false'])
})

test('an app newer than published cannot be ticked', async () => {
  await opened('appsreturn')
  const fixed = scenes.appsreturn.list!.rows!.find((row) => row.fixed)!
  expect(box(fixed.name).disabled).toBe(true)
  expect(screen.getByText('newer than published')).toBeTruthy()
})

test('More opens the app and ticks nothing', async () => {
  const program = await opened('appsreturn')
  const row = box('InkGem').closest<HTMLElement>('.app')!
  within(row).getByRole('button', { name: 'More' }).click()
  expect(program.asked).toEqual(['choose 1 more inkgem []'])
})

test('with no list to choose from there are no boxes, yet an app can be opened', async () => {
  await opened('offline')
  expect(screen.getAllByRole('checkbox')).toHaveLength(1)
  expect(screen.queryByRole('button', { name: 'Select all' })).toBeNull()
  expect(button('More')).toBeTruthy()
})

test('the list of what may go has boxes, all of them at once too, with no preparation', async () => {
  const program = await opened('removelist')
  expect(screen.getAllByRole('checkbox')).toHaveLength(scenes.removelist.list!.rows!.length)
  expect(box('WildFolio').disabled).toBe(false)
  press('Select all')
  press('Remove 2 apps')
  expect(program.asked).toEqual(['tick 1 [] true', 'choose 1 remove []'])
})

test('a place is looked up with what was typed and one of several is chosen', async () => {
  const program = await opened('placefound')
  press('Look up')
  screen.getByRole('radio', { name: 'Springfield, Missouri, United States' }).click()
  expect(program.asked).toEqual(['choose 1 look [Springfield]', 'tick 1 [0] true'])
})

test('the facts about the tablet have their buttons', async () => {
  const program = await opened('tabletnew')
  press(scenes.tabletnew.facts!.find((fact) => fact.name === 'AppLoad')!.action!.label)
  expect(program.asked).toEqual(['choose 1 ready []'])
})

test('what a refresh brought is said beside the title', async () => {
  await opened('refreshed')
  expect(screen.getByRole('status').textContent).toBe(scenes.refreshed.lead)
  expect(button('Refresh')).toBeTruthy()
})
