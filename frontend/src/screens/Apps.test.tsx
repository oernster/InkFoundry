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

test('an app newer than published says so and can be ticked', async () => {
  const program = await opened('appsreturn')
  expect(screen.getByText('newer than published')).toBeTruthy()
  box('WildFolio').click()
  expect(program.asked).toEqual(['tick 1 [wildfolio] true'])
})

test('each row has the colour of how its app stands', async () => {
  await opened('appsreturn')
  const row = (name: string) => box(name).closest('.app')!.className
  expect([row('InkBoard'), row('The Inkquirer'), row('InkGem')]).toEqual(['app absent', 'app installed', 'app update'])
})

test('More opens the app and ticks nothing', async () => {
  const program = await opened('appsreturn')
  const row = box('InkGem').closest<HTMLElement>('.app')!
  within(row).getByRole('button', { name: 'More' }).click()
  expect(program.asked).toEqual(['choose 1 more inkgem []'])
})

test('without the internet the apps on the tablet can still be ticked and opened', async () => {
  const program = await opened('offline')
  expect(screen.getAllByRole('checkbox')).toHaveLength(1 + scenes.offline.list!.rows!.length)
  expect(screen.getByText(scenes.offline.lead)).toBeTruthy()
  press('Select all')
  press('More')
  expect(program.asked).toEqual(['tick 1 [] true', 'choose 1 more inkgem []'])
})

test('what is ticked is removed from the same list', async () => {
  const program = await opened('removelist')
  expect(box('InkGem').checked && box('WildFolio').checked).toBe(true)
  press('Remove 2 apps')
  expect(program.asked).toEqual(['choose 1 remove []'])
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

test('what a check brought is said beside the title', async () => {
  await opened('refreshed')
  expect(screen.getByRole('status').textContent).toBe(scenes.refreshed.list!.news)
  expect(button('Check for updates')).toBeTruthy()
})
