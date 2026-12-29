// What counts as reading by hand, which every surface that moves by itself gives way to.

// mousedown covers a press on the scroll bar as well as on the text.
const BY_HAND = ['wheel', 'mousedown', 'touchstart'] as const

/** byHand calls taken whenever the reader takes over the surface. It gives what stops that. */
export function byHand(surface: HTMLElement, taken: () => void): () => void {
  for (const type of BY_HAND) surface.addEventListener(type, taken, { passive: true })
  // Text never has the focus here: the window hears its keys.
  window.addEventListener('keydown', taken)
  return () => {
    window.removeEventListener('keydown', taken)
    for (const type of BY_HAND) surface.removeEventListener(type, taken)
  }
}
