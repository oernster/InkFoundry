import { act, screen } from '@testing-library/react'
import { expect, test } from 'vitest'
import { opened, press } from '../testing/opened'
import { scenes } from '../testing/program'

test('what changes and what does not are both said before anything is done', async () => {
  const program = await opened('prepare')
  for (const box of scenes.prepare.boxes!) {
    expect(screen.getByText(box.title)).toBeTruthy()
    for (const line of box.lines!) expect(screen.getByText(line)).toBeTruthy()
  }
  press('Prepare the tablet')
  expect(program.asked).toEqual(['choose 1 prepare []'])
})

test('both versions are shown after an update of the tablet', async () => {
  await opened('repair')
  expect(screen.getByText('3.29.1.0')).toBeTruthy()
  expect(screen.getByText('3.29.2.0')).toBeTruthy()
})

test('a window that has to stay open says why', async () => {
  const program = await opened('preparing')
  act(() => program.show(scenes.preparing, { wait: 'It can close when that is done.' }))
  expect(screen.getByRole('alert').textContent).toContain('can close when that is done')
})
