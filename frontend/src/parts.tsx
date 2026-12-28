// The pieces the screens are made of.

import { Fragment, type ReactNode } from 'react'
import type { Action, Box, Scene, Tick } from './wire'

/** Calls is what a screen can do: press a button (with what was typed) or tick a box. */
export interface Calls {
  press: (action: Action, text?: string) => void
  tick: (name: string, on: boolean) => void
}

/** ScreenProps is what every screen is given. */
export interface ScreenProps {
  scene: Scene
  calls: Calls
}

/** Words shows what stands between asterisks in bold: the tablet's own words. */
export function Words({ children }: { children: string }) {
  return (
    <>
      {children.split('*').map((part, i) => (i % 2 ? <b key={i}>{part}</b> : <Fragment key={i}>{part}</Fragment>))}
    </>
  )
}

export function Heading({ scene }: { scene: Scene }) {
  return (
    <>
      <h1>{scene.title}</h1>
      {scene.lead && (
        <p className="lead">
          <Words>{scene.lead}</Words>
        </p>
      )}
    </>
  )
}

export function Press({ action, calls, slim }: { action: Action; calls: Calls; slim?: boolean }) {
  return (
    <button type="button" className={`btn ${action.kind} ${slim ? 'slim' : ''}`} onClick={() => calls.press(action)}>
      {action.label}
    </button>
  )
}

interface OptionProps {
  tick: Tick
  calls: Calls
  /** group makes it one of several of which one is chosen. */
  group?: string
}

export function Option({ tick, calls, group }: OptionProps) {
  return (
    <label className="option">
      <input
        type={group ? 'radio' : 'checkbox'}
        name={group}
        checked={tick.on}
        onChange={(e) => calls.tick(tick.name, e.target.checked)}
      />
      <span className={`check ${group ? 'round' : ''}`} />
      <span>{tick.label}</span>
    </label>
  )
}

export function Boxes({ boxes, calls }: { boxes?: Box[]; calls: Calls }) {
  return <>{boxes?.map((box, i) => <OneBox key={i} box={box} calls={calls} />)}</>
}

function OneBox({ box, calls }: { box: Box; calls: Calls }) {
  const lines = box.lines ?? []
  return (
    <div className={`box ${box.warn ? 'warn' : ''}`}>
      {box.title && (box.big ? <p>{box.title}</p> : <b className="boxtitle">{box.title}</b>)}
      {box.big ? lines.map((line) => <div key={line} className="addr">{line}</div>) : <Lines lines={lines} />}
      {box.words && (
        <p className={box.title ? 'lead small' : ''}>
          <Words>{box.words}</Words>
        </p>
      )}
      {box.action && <Press action={box.action} calls={calls} slim />}
    </div>
  )
}

function Lines({ lines }: { lines: string[] }) {
  if (lines.length === 0) return null
  const items: ReactNode[] = lines.map((line) => (
    <li key={line}>
      <Words>{line}</Words>
    </li>
  ))
  // Lines that open with the word they explain need no dots before them.
  return <ul className={lines.every((line) => line.startsWith('*')) ? 'plain' : ''}>{items}</ul>
}

export function StepList({ steps }: { steps?: string[] }) {
  if (!steps) return null
  return (
    <ol>
      {steps.map((step) => (
        <li key={step}>
          <Words>{step}</Words>
        </li>
      ))}
    </ol>
  )
}
