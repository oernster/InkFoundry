// Opens the window on one of the program's real scenes, as a test needs it.

import { fireEvent, render, screen } from '@testing-library/react'
import { App } from '../App'
import { scenes, standIn, type Program } from './program'

export async function opened(name: string): Promise<Program> {
  const program = standIn(scenes[name])
  render(<App />)
  await screen.findByRole('heading', { name: scenes[name].title })
  return program
}

export const button = (name: string) => screen.getByRole('button', { name })
export const press = (name: string) => fireEvent.click(button(name))
/** key presses a key where the focus is. */
export const key = (name: string, how: object = {}) =>
  fireEvent.keyDown(document.activeElement ?? document.body, { key: name, ...how })
/** picked is what the keyboard stands on, by its name; empty when on nothing. */
export const picked = () => {
  const at = document.activeElement
  if (!at || at === document.body) return ''
  return at.getAttribute('aria-label') ?? at.textContent ?? ''
}
