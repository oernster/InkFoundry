import { screen } from '@testing-library/react'
import { expect, test } from 'vitest'
import { button, key, opened, press } from '../testing/opened'

test('About credits, gives the licence and leads back to where the user was', async () => {
  const program = await opened('welcome')
  press('About')
  await screen.findByRole('heading', { name: 'InkFoundry 1.0.0' })
  const credit = screen.getByText('another library')
  const disclaimer = screen.getByText(/Not made or endorsed/)
  expect(disclaimer.compareDocumentPosition(credit) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy()
  expect(screen.queryByRole('button', { name: 'About' })).toBeNull()
  press('Donate')
  expect(program.asked).toEqual(['about', 'donate'])
  press('Licence')
  expect(screen.getByText(/GNU GENERAL PUBLIC LICENSE/)).toBeTruthy()
  press('Back')
  press('Close')
  expect(screen.getByRole('heading', { name: 'Welcome' })).toBeTruthy()
})

test('Escape leaves About', async () => {
  await opened('welcome')
  press('About')
  await screen.findByText('another library')
  key('Escape')
  expect(button('About')).toBeTruthy()
})
