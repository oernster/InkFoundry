// Drives the cycle of autoScroll.ts against the element that scrolls.

import { useEffect, type RefObject } from 'react'
import { TICK_MS, autoScrollTick, initialAutoScrollState, suspended } from './autoScroll'
import { byHand } from './byHand'

/**
 * useAutoScroll has a surface read itself while it shows what is named, afresh for each name. With
 * null it stays still.
 *
 * It does not look at prefers-reduced-motion: on Windows that follows the general animation switch,
 * which people turn off for speed. Whoever wants the text still touches it.
 */
export function useAutoScroll(surface: RefObject<HTMLElement | null>, shows: string | null): void {
  useEffect(() => {
    const node = surface.current
    if (shows === null || !node) return
    let state = initialAutoScrollState()
    const stop = byHand(node, () => { state = suspended(state) })
    const timer = window.setInterval(() => {
      const next = autoScrollTick(state, { scrollTop: node.scrollTop, maxScrollTop: node.scrollHeight - node.clientHeight })
      state = next.state
      if (next.delta !== 0) node.scrollTop += next.delta
    }, TICK_MS)
    return () => {
      window.clearInterval(timer)
      stop()
    }
  }, [surface, shows])
}
