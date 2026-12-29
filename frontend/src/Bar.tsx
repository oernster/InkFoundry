// The one bar of work under way. It only ever fills.

import { useLayoutEffect, useRef, useState } from 'react'
import type { Progress } from './wire'

/** FULL is a bar that has reached its end. */
export const FULL = 100

/** NEARLY is how far work of unknown length moves the bar by itself; look.css has how slowly. */
const NEARLY = 90

/**
 * Bar draws measured work as far as it is. Work of unknown length moves it on ever more slowly. When
 * the one turns into the other, the rest of the bar stands for what was measured, so it goes on from
 * where it was.
 */
export function Bar({ work, title }: { work: Progress; title: string }) {
  const fill = useRef<HTMLDivElement>(null)
  const [begun, setBegun] = useState(false)
  // From where measured work goes on, once there is any.
  const [from, setFrom] = useState<number | null>(null)

  useLayoutEffect(() => {
    // Read so that the browser has drawn it empty: it glides only from what it has drawn.
    const drawn = fill.current!.getBoundingClientRect().width
    // It has moved a little since that was drawn, so it goes on from just past there.
    const reached = drawn ? (drawn / fill.current!.parentElement!.clientWidth) * FULL + 1 : 0
    setBegun(true)
    if (work.measured) setFrom((known) => known ?? reached)
  }, [work.measured])

  let width = begun ? NEARLY : 0
  if (work.percent === FULL) width = FULL
  else if (work.measured && from !== null) width = from + (work.percent * (FULL - from)) / FULL
  return (
    <div
      className={`track ${work.measured ? '' : 'searching'} ${work.percent === FULL ? 'full' : ''}`}
      role="progressbar"
      aria-label={title}
      aria-valuenow={work.measured ? work.percent : undefined}
    >
      <div className="fill" ref={fill} style={{ width: `${width}%` }} />
    </div>
  )
}
