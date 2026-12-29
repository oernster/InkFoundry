// Work under way and how it ended.

import { useRef } from 'react'
import { Heading, type ScreenProps } from '../parts'
import { useFollow } from '../useFollow'
import type { Stage } from '../wire'

const MARKS: Record<string, string> = { done: '\u2713', now: '\u25B8', bad: '\u2717' }
const TO_COME = '\u00B7'
const SAID: Record<string, string> = { done: 'done', now: 'under way', bad: 'failed' }

export function Working({ scene }: ScreenProps) {
  const work = scene.progress
  return (
    <>
      {/* It stays in sight while the steps go by beneath it. */}
      <div className="overseen">
        <Heading scene={scene} />
        {work && (
          <>
            <div
              className={`track ${work.measured ? '' : 'searching'}`}
              role="progressbar"
              aria-label={scene.title}
              aria-valuenow={work.measured ? work.percent : undefined}
            >
              <div className="fill" style={{ width: work.measured ? `${work.percent}%` : undefined }} />
            </div>
            <p className="status" role="status">{work.status}</p>
          </>
        )}
      </div>
      <Ladder stages={work?.stages} />
    </>
  )
}

function Ladder({ stages }: { stages?: Stage[] }) {
  const current = useRef<HTMLLIElement>(null)
  useFollow(current, stages?.find((stage) => stage.state === 'now')?.words)
  if (!stages) return null
  return (
    <ul className="steps">
      {stages.map((stage) => (
        <li key={stage.words} className={stage.state} ref={stage.state === 'now' ? current : undefined}>
          <i role="img" aria-label={SAID[stage.state] ?? 'to come'}>{MARKS[stage.state] ?? TO_COME}</i>
          {stage.words}
        </li>
      ))}
    </ul>
  )
}

export function Ending({ scene }: ScreenProps) {
  const end = scene.verdict
  if (!end) return <Heading scene={scene} />
  return (
    <div className="centred">
      <div className="overseen">
        <div className={`verdict ${end.good ? 'good' : 'bad'}`} aria-hidden="true">{end.good ? '\u2713' : '\u26A0'}</div>
        <Heading scene={scene} />
      </div>
      {end.results && (
        <ul className="results box">
          {end.results.map((one) => (
            <li key={one.name} className={one.words ? '' : 'short'}>
              <i role="img" aria-label={one.ok ? 'done' : 'failed'} className={one.ok ? 'good' : 'bad'}>
                {one.ok ? MARKS.done : MARKS.bad}
              </i>
              <span>{one.name}</span>
              <span>{one.words}</span>
            </li>
          ))}
        </ul>
      )}
      {end.log && (
        <p className="lead small gap">
          What happened is written in <span className="path">{end.log}</span>
        </p>
      )}
    </div>
  )
}
