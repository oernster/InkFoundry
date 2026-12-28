import { act, fireEvent, screen } from '@testing-library/react'
import { expect, test } from 'vitest'
import { key, opened, press } from '../testing/opened'
import { scenes } from '../testing/program'

const field = () => screen.getByRole<HTMLInputElement>('textbox', { name: 'Password' })
const type = (text: string) => fireEvent.change(field(), { target: { value: text } })

test('the password goes with the button at the foot and with Enter', async () => {
  const program = await opened('password')
  type('Ab3d')
  press('Connect')
  field().focus()
  key('Enter')
  expect(program.asked).toEqual(['choose 1 send [Ab3d]', 'choose 1 send [Ab3d]'])
})

test('a refused password is gone and the reason is said', async () => {
  const program = await opened('password')
  type('Ab3d')
  act(() => program.show(scenes.wrongpassword))
  expect(field().value).toBe('')
  expect(screen.getByRole('alert').textContent).toBe(scenes.wrongpassword.field!.problem)
})

test('the password is kept nowhere and never suggested', async () => {
  await opened('password')
  type('Ab3d')
  expect(JSON.stringify({ ...localStorage })).not.toContain('Ab3d')
  expect(field().autocomplete).toBe('off')
})
