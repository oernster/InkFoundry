import { fireEvent, screen } from '@testing-library/react'
import { expect, test } from 'vitest'
import { button, key, opened, press } from '../testing/opened'

test('setup offers its licence and nothing that belongs to InkFoundry', async () => {
  await opened('setupinstall')
  for (const name of ['About', 'Check for updates', 'Donate']) expect(screen.queryByRole('button', { name })).toBeNull()
  press('Licence')
  expect(screen.getByText(/GNU GENERAL PUBLIC LICENSE/)).toBeTruthy()
  expect(screen.queryByRole('button', { name: 'Back' })).toBeNull()
  press('Close')
  expect(button('Install')).toBeTruthy()
})

test('Escape leaves the licence', async () => {
  await opened('setupinstall')
  press('Licence')
  key('Escape')
  expect(button('Install')).toBeTruthy()
})

test('the shortcuts are boxes of which any may be ticked', async () => {
  const program = await opened('setupinstall')
  const [menu, desktop] = screen.getAllByRole('checkbox') as HTMLInputElement[]
  expect([menu.checked, desktop.checked]).toEqual([true, false])
  fireEvent.click(desktop)
  expect(program.asked).toEqual(['tick 1 [desktop] true'])
})
