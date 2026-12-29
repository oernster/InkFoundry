// Keeps what is under way in sight in a list that is taller than the window.

import { useEffect, useRef, type RefObject } from 'react'
import { MANUAL_HOLD_MS } from './autoScroll'
import { byHand } from './byHand'

/**
 * useFollow brings row to the middle of what scrolls each time at changes. While the user scrolls
 * by hand it stays away, then goes back to the row as it is by then.
 */
export function useFollow(row: RefObject<HTMLElement | null>, at: string | undefined): void {
  const held = useRef(false)
  useEffect(() => {
    // jsdom has no layout, so it has no scrolling either.
    if (!held.current) row.current?.scrollIntoView?.({ block: 'center', behavior: 'smooth' })
  }, [row, at])
  const some = at !== undefined
  useEffect(() => {
    const surface = row.current?.closest<HTMLElement>('[data-scrolls]')
    if (!some || !surface) return
    let timer = 0
    const stop = byHand(surface, () => {
      held.current = true
      window.clearTimeout(timer)
      timer = window.setTimeout(() => {
        held.current = false
        row.current?.scrollIntoView?.({ block: 'center', behavior: 'smooth' })
      }, MANUAL_HOLD_MS)
    })
    return () => {
      window.clearTimeout(timer)
      held.current = false
      stop()
    }
  }, [row, some])
}
