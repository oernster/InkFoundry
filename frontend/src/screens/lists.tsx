// The list of apps and the facts about the tablet.

import type { CSSProperties } from 'react'
import { along } from '../keyboard'
import { Boxes, Heading, Press, type Calls, type ScreenProps } from '../parts'
import type { List, Row } from '../wire'

/** EVERY names all the boxes at once, as the program does. */
const EVERY = ''

export function Apps({ scene, calls }: ScreenProps) {
  const list = scene.list
  if (!list) return <Heading scene={scene} />
  const rows = list.rows ?? []
  const half = { '--rows': Math.ceil(rows.length / 2) } as CSSProperties
  return (
    <>
      <div className="listhead">
        <h1>{scene.title}</h1>
        {list.choosing && (
          <>
            <p className="lead small news" role="status">{scene.lead}</p>
            <button type="button" className="btn slim" onClick={() => calls.tick(EVERY, true)}>Select all</button>
            <button type="button" className="btn slim" onClick={() => calls.tick(EVERY, false)}>Select none</button>
          </>
        )}
      </div>
      {!list.choosing && <p className="lead">{scene.lead}</p>}
      {list.prepared && <Preparation list={list} calls={calls} />}
      <div className="apps" style={half} {...along}>
        {rows.map((row) => <App key={row.id} row={row} choosing={list.choosing} calls={calls} />)}
      </div>
    </>
  )
}

/** Preparation is the ticked row that nobody can clear: every app needs it. */
function Preparation({ list, calls }: { list: List; calls: Calls }) {
  return (
    <div className="prep">
      <input type="checkbox" checked disabled readOnly aria-label="Tablet preparation" />
      <span className="check" />
      <span className="t">
        <b>Tablet preparation</b> {list.prepared}
      </span>
      {list.ready && <Press action={list.ready} calls={calls} slim />}
    </div>
  )
}

function App({ row, choosing, calls }: { row: Row; choosing: boolean; calls: Calls }) {
  const about = (
    <>
      {row.icon && <img src={row.icon} alt="" />}
      <span className="t">
        <b>{row.name}</b>
        <span>{row.line}</span>
      </span>
      <span className={`s ${row.new ? 'new' : ''}`}>
        {row.state?.map((line) => <span key={line}>{line}</span>)}
      </span>
    </>
  )
  return (
    <div className={`app ${row.fixed ? 'fixed' : ''}`}>
      {choosing ? (
        <label>
          <input
            type="checkbox"
            aria-label={row.name}
            checked={row.on}
            disabled={row.fixed}
            onChange={(e) => calls.tick(row.id, e.target.checked)}
          />
          <span className="check" />
          {about}
        </label>
      ) : (
        <div className="only">{about}</div>
      )}
      {row.more && <Press action={row.more} calls={calls} slim />}
    </div>
  )
}

export function Tablet({ scene, calls }: ScreenProps) {
  return (
    <>
      <Heading scene={scene} />
      <div className="box facts">
        {scene.facts?.map((fact) => (
          <div key={fact.name}>
            <span>{fact.name}</span>
            <span>{fact.value}</span>
            {fact.action && <Press action={fact.action} calls={calls} slim />}
          </div>
        ))}
      </div>
      <div className="two gap">
        <Boxes boxes={scene.boxes} calls={calls} />
      </div>
    </>
  )
}
