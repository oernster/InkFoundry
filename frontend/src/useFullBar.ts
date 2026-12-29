// Lets the bar of work that went well reach its end before what it led to takes its place.

import { useEffect, useState } from 'react'
import { FULL } from './Bar'
import type { Scene } from './wire'

/** FULL_MS is how long a full bar stays: the glide of .fill in look.css, then a moment to see it. */
export const FULL_MS = 750

/** FOUND_MS is the same for work of unknown length, which often is a short wait. */
export const FOUND_MS = 300

/** useFullBar gives the scene to show: the newest, save while the bar before it fills. */
export function useFullBar(newest: Scene | null): Scene | null {
  const [shown, setShown] = useState(newest)
  const filling = Boolean(shown?.progress && newest && !newest.progress && wentWell(newest))
  useEffect(() => {
    if (!filling) {
      setShown(newest)
      return
    }
    // Its buttons belong to work that is over.
    setShown((now) => now?.progress ? { ...now, actions: [], progress: { ...now.progress, percent: FULL } } : newest)
    const done = setTimeout(() => setShown(newest), shown?.progress?.measured ? FULL_MS : FOUND_MS)
    return () => clearTimeout(done)
    // shown is left out: filling the bar changes it, which must not start the wait again.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [newest, filling])
  return filling ? shown : newest
}

/** wentWell tells that work led to what it was for: a good verdict or a page that needed it. */
function wentWell(scene: Scene): boolean {
  if (scene.verdict) return scene.verdict.good
  if (scene.field) return !scene.field.problem
  return Boolean(scene.list || scene.facts || scene.change || scene.boxes)
}
