// The whole keyboard. Tab and Right go forward, Shift+Tab and Left go back, both round the ends.
// Up and Down go along a list. Enter presses what is picked out. Nothing is picked out until a key
// asks for it. Only a control ever is: never the box that holds it.

import { useEffect, type RefObject } from 'react'

const STOPS = 'button:not([disabled]), input:not([disabled])'

/** along marks a list whose rows Up and Down go through. */
export const along = { 'data-along': '' }

function isText(at: Element | null): boolean {
  return at instanceof HTMLInputElement && (at.type === 'text' || at.type === 'password')
}

function go(stops: HTMLElement[], step: 1 | -1): void {
  if (stops.length === 0) return
  const at = stops.indexOf(document.activeElement as HTMLElement)
  const next = at < 0 ? (step > 0 ? 0 : stops.length - 1) : (at + step + stops.length) % stops.length
  stops[next].focus()
  // jsdom has no layout, so it has no scrolling either.
  stops[next].scrollIntoView?.({ block: 'nearest' })
}

const LINE = 60
/** PAGE leaves a little of the page before in sight. */
const PAGE = 0.9

const scrolled = (layer: HTMLElement) => layer.querySelector('[data-scrolls]') ?? layer

/** scroll moves the text, which never has the focus itself. */
function scroll(layer: HTMLElement, by: number): void {
  scrolled(layer).scrollTop += by
}

/** listStops are the boxes of the list the picked one stands in; none when it is in no list. */
function listStops(): HTMLElement[] {
  const list = document.activeElement?.closest('[data-along]')
  return list ? [...list.querySelectorAll<HTMLElement>('input:not([disabled])')] : []
}

function pressed(event: KeyboardEvent, layer: HTMLElement): boolean {
  const at = document.activeElement
  const typing = isText(at)
  const stops = () => [...layer.querySelectorAll<HTMLElement>(STOPS)]
  switch (event.key) {
    case 'Tab':
      go(stops(), event.shiftKey ? -1 : 1)
      return true
    case 'ArrowRight':
    case 'ArrowLeft':
      // The same keys move through what is typed.
      if (typing) return false
      go(stops(), event.key === 'ArrowRight' ? 1 : -1)
      return true
    case 'ArrowDown':
    case 'ArrowUp': {
      const rows = listStops()
      if (typing) return false
      if (rows.length === 0) {
        scroll(layer, event.key === 'ArrowDown' ? LINE : -LINE)
        return true
      }
      go(rows, event.key === 'ArrowDown' ? 1 : -1)
      return true
    }
    case 'PageDown':
    case 'PageUp':
      scroll(layer, (event.key === 'PageDown' ? PAGE : -PAGE) * scrolled(layer).clientHeight)
      return true
    case 'Enter':
      // A button does this by itself and a field sends what it holds; a box does neither.
      if (at instanceof HTMLInputElement && !typing) {
        at.click()
        return true
      }
  }
  return false
}

/** useKeyboard gives the window its keyboard. */
export function useKeyboard(layer: RefObject<HTMLElement | null>): void {
  useEffect(() => {
    const heard = (event: KeyboardEvent) => {
      if (event.ctrlKey || event.altKey || event.metaKey || !layer.current) return
      if (pressed(event, layer.current)) event.preventDefault()
    }
    window.addEventListener('keydown', heard)
    return () => window.removeEventListener('keydown', heard)
  }, [layer])
}
