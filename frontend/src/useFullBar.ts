// Lets the bar of work that went well reach its end before the verdict takes its place.

import { useEffect, useState } from 'react'
import type { Scene } from './wire'

/** FULL_MS is how long a full bar stays: the glide of .fill in look.css, then a moment to see it. */
export const FULL_MS = 750

/** useFullBar gives the scene to show: the newest, save while the bar before a good verdict fills. */
export function useFullBar(newest: Scene | null): Scene | null {
  const [shown, setShown] = useState(newest)
  const filling = Boolean(shown?.progress?.measured && newest?.verdict?.good)
  useEffect(() => {
    if (!filling) {
      setShown(newest)
      return
    }
    // Its buttons belong to work that is over.
    setShown((now) => now?.progress ? { ...now, actions: [], progress: { ...now.progress, percent: 100 } } : newest)
    const done = setTimeout(() => setShown(newest), FULL_MS)
    return () => clearTimeout(done)
  }, [newest, filling])
  return filling ? shown : newest
}
