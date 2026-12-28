import { act, fireEvent, screen } from '@testing-library/react'
import { expect, test } from 'vitest'
import { drawn } from '../drawings'
import { button, opened } from '../testing/opened'
import { scenes } from '../testing/program'

test('the two answers of the first screen reach the program', async () => {
  const program = await opened('welcome')
  fireEvent.click(screen.getByRole('button', { name: /^Developer mode is on/ }))
  expect(program.asked).toEqual(['choose 1 on []'])
})

test('the guide shows its step, its instructions and the tablet', async () => {
  await opened('guide1')
  expect(screen.getByText('Step 1 of 8')).toBeTruthy()
  expect(screen.getAllByRole('listitem')).toHaveLength(scenes.guide1.steps!.length)
  expect(screen.getByRole('img', { name: /The tablet shows/ })).toBeTruthy()
})

test('the warning before the erasing is ticked, then the way on appears', async () => {
  const program = await opened('guide2')
  expect(screen.getByText('Turning on developer mode erases everything on the tablet.')).toBeTruthy()
  expect(screen.queryByRole('button', { name: 'Next' })).toBeNull()
  screen.getByRole('checkbox', { name: scenes.guide2.tick!.label }).click()
  expect(program.asked).toEqual(['tick 1 [agree] true'])
  act(() => program.show(scenes.guide1))
  expect(button('Next')).toBeTruthy()
})

test('every drawing a scene asks for exists', () => {
  const asked = Object.values(scenes).flatMap((scene) => scene.drawing ?? [])
  expect(asked.length).toBeGreaterThan(0)
  expect(asked.filter((name) => !drawn(name))).toEqual([])
})
