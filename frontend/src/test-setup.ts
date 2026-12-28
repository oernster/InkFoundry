import { cleanup } from '@testing-library/react'
import { afterEach } from 'vitest'

// Newer versions of Node have a localStorage of their own, which is empty-handed without a file
// and stands in the way of the test page's.
const { jsdom } = globalThis as unknown as { jsdom: { window: Window } }
Object.defineProperty(globalThis, 'localStorage', { value: jsdom.window.localStorage, configurable: true })

afterEach(() => {
  cleanup()
  localStorage.clear()
})
