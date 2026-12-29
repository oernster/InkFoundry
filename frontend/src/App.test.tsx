import { act, render, screen } from '@testing-library/react'
import { afterEach, expect, test } from 'vitest'
import { App } from './App'
import { key, opened, picked, press } from './testing/opened'
import { scenes } from './testing/program'

afterEach(() => {
  delete window.go
  delete window.runtime
})

test('nothing is picked out until a key asks, then the ring goes round both ways', async () => {
  await opened('repair')
  expect(picked()).toBe('')
  key('Tab')
  expect(picked()).toBe('Check for updates')
  key('ArrowLeft')
  expect(picked()).toBe('Prepare it again')
  key('ArrowRight')
  expect(picked()).toBe('Check for updates')
  key('Tab', { shiftKey: true })
  expect(picked()).toBe('Prepare it again')
})

test('Shift+Tab enters the ring at its end', async () => {
  await opened('repair')
  key('Tab', { shiftKey: true })
  expect(picked()).toBe('Prepare it again')
})

test('Down and Up go along the apps, round the ends; Enter ticks', async () => {
  const program = await opened('apps')
  const rows = scenes.apps.list!.rows!
  screen.getByRole('checkbox', { name: rows[0].name }).focus()
  key('ArrowUp')
  expect(picked()).toBe(rows[rows.length - 1].name)
  key('ArrowDown')
  expect(picked()).toBe(rows[0].name)
  key('Enter')
  expect(program.asked).toEqual([`tick 1 [${rows[0].id}] true`])
})

test('the arrows belong to the text while one is being typed', async () => {
  await opened('password')
  const field = screen.getByRole('textbox')
  field.focus()
  key('ArrowLeft')
  key('ArrowUp')
  expect(document.activeElement).toBe(field)
  key('Tab')
  expect(picked()).toBe('Back')
})

test('Down and the page keys move the text where there is no list', async () => {
  await opened('repair')
  const main = screen.getByRole('main')
  Object.defineProperty(main, 'clientHeight', { value: 100 })
  key('ArrowDown')
  const line = main.scrollTop
  expect(line).toBeGreaterThan(0)
  key('PageDown')
  expect(main.scrollTop).toBeGreaterThan(line)
  key('PageUp')
  key('ArrowUp')
  expect(main.scrollTop).toBe(0)
})

test('no container can be picked out', async () => {
  await opened('apps')
  expect(document.querySelectorAll('[tabindex]')).toHaveLength(0)
})

test('a press that fails says why; the next screen clears it', async () => {
  const program = await opened('welcome')
  program.refuse('the program is gone')
  press('Close')
  expect((await screen.findByRole('alert')).textContent).toBe('the program is gone')
  act(() => program.show(scenes.guide1))
  expect(screen.queryByRole('alert')).toBeNull()
})

test('outside the program the page says so', async () => {
  render(<App />)
  expect((await screen.findByRole('alert')).textContent).toBe('This page belongs inside InkFoundry.')
})

test('the look switches, shows the one it would switch to and is remembered', async () => {
  await opened('welcome')
  expect(document.documentElement.dataset.theme).toBe('light')
  press('Switch to dark')
  expect(document.documentElement.dataset.theme).toBe('dark')
  expect(screen.getByRole('button', { name: 'Switch to light' })).toBeTruthy()
  expect(localStorage.getItem('theme')).toBe('dark')
})

test.each(Object.keys(scenes))('the screen %s shows its heading and all its buttons, none picked out', async (name) => {
  await opened(name)
  expect(document.activeElement).toBe(document.body)
  for (const action of scenes[name].actions) {
    expect(screen.getAllByRole('button', { name: action.label }).length).toBeGreaterThan(0)
  }
  expect(document.body.textContent).not.toContain('*')
})

test('the header says which version runs and checks for a newer one', async () => {
  const program = await opened('repair')
  expect(screen.getByText('Version 1.0.0 · the latest version')).toBeTruthy()
  press('Check for updates')
  expect(program.asked).toEqual(['check'])
})

test('with a newer one the button updates, from About as well', async () => {
  const program = await opened('newerheld')
  expect(screen.getByText('Version 1.0.0 · 1.1.0 is available')).toBeTruthy()
  press('About')
  await screen.findByText('another library')
  press('Check for updates')
  expect(screen.getByText('another library')).toBeTruthy()
  press('Update to 1.1.0')
  expect(program.asked).toEqual(['about', 'check', 'update'])
  expect(screen.queryByText('another library')).toBeNull()
})
