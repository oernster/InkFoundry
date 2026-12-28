// Drives the cycle of autoScroll.ts against the element that scrolls.

import { useEffect, type RefObject } from 'react'
import { TICK_MS, autoScrollTick, initialAutoScrollState, suspended } from './autoScroll'

// What counts as reading by hand and so suspends the cycle. mousedown covers a press on the scroll
// bar as well as on the text.
const BY_HAND = ['wheel', 'mousedown', 'touchstart'] as const

/**
 * useAutoScroll has a surface read itself while on is true, afresh each time it becomes so.
 *
 * It does not look at prefers-reduced-motion: on Windows that follows the general animation switch,
 * which people turn off for speed. Whoever wants the text still touches it.
 */
export function useAutoScroll(surface: RefObject<HTMLElement | null>, on: boolean): void {
  useEffect(() => {
    const node = surface.current
    if (!on || !node) return
    let state = initialAutoScrollState()
    const taken = () => { state = suspended(state) }
    for (const type of BY_HAND) node.addEventListener(type, taken, { passive: true })
    // The text never has the focus here: the window hears its keys.
    window.addEventListener('keydown', taken)
    const timer = window.setInterval(() => {
      const next = autoScrollTick(state, { scrollTop: node.scrollTop, maxScrollTop: node.scrollHeight - node.clientHeight })
      state = next.state
      if (next.delta !== 0) node.scrollTop += next.delta
    }, TICK_MS)
    return () => {
      window.clearInterval(timer)
      window.removeEventListener('keydown', taken)
      for (const type of BY_HAND) node.removeEventListener(type, taken)
    }
  }, [surface, on])
}
