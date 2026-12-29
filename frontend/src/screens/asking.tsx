// The screens that tell the user something and ask something back.

import { Drawing, drawn } from '../drawings'
import { along } from '../keyboard'
import { Boxes, Heading, Option, StepList, type ScreenProps } from '../parts'
import type { Field, Guide } from '../wire'

/** TypingProps is a screen with a place to type in. */
export interface TypingProps extends ScreenProps {
  text: string
  type: (text: string) => void
}

export function Welcome({ scene, calls }: ScreenProps) {
  return (
    <>
      <Heading scene={scene} />
      <div className="two">
        {scene.choices?.map((choice) => (
          <button
            type="button"
            key={choice.title}
            className="choice"
            onClick={() => choice.action && calls.press(choice.action)}
          >
            <b>{choice.title}</b>
            <span>{choice.words}</span>
          </button>
        ))}
      </div>
    </>
  )
}

/** Plain is a heading with whatever else the scene holds, beside a drawing when there is one. */
export function Plain(props: TypingProps) {
  const { scene, calls } = props
  const words = (
    <div>
      {scene.guide && <Dots guide={scene.guide} />}
      {scene.icon ? (
        <div className="appcard">
          <img src={scene.icon} alt="" />
          <div>
            <Heading scene={scene} />
          </div>
        </div>
      ) : (
        <Heading scene={scene} />
      )}
      <StepList steps={scene.steps} />
      {scene.field && <Typing {...props} field={scene.field} />}
      {scene.change && (
        <p className="change">
          <span>{scene.change.from}</span> <i aria-label="to">{'\u2192'}</i> <b>{scene.change.to}</b>
        </p>
      )}
      <Boxes boxes={scene.boxes} calls={calls} />
      {scene.tick &&
        (scene.tick.warning ? (
          <div className="box warn">
            <b>{scene.tick.warning}</b>
            <Option tick={scene.tick} calls={calls} />
          </div>
        ) : (
          <Option tick={scene.tick} calls={calls} />
        ))}
      {scene.ticks && (
        <div className="box gap" {...along}>
          {scene.ticks.map((one) => <Option key={one.name} tick={one} calls={calls} />)}
        </div>
      )}
      {scene.options && (
        <fieldset className="box" {...along}>
          <legend>Several places match. Which one?</legend>
          {scene.options.map((one) => <Option key={one.name} tick={one} calls={calls} group="place" />)}
        </fieldset>
      )}
    </div>
  )
  if (!drawn(scene.drawing)) return words
  return (
    <div className="guide">
      {words}
      <Drawing name={scene.drawing} />
    </div>
  )
}

function Dots({ guide }: { guide: Guide }) {
  return (
    <div className="dots">
      {Array.from({ length: guide.of }, (_, i) => <i key={i} className={i < guide.step ? 'on' : ''} />)}
      <span>Step {guide.step} of {guide.of}</span>
    </div>
  )
}

/** Typing is the field. Its button stands beside it unless it is the way on, which is at the foot. */
function Typing({ field, calls, text, type }: TypingProps & { field: Field }) {
  const send = () => calls.press(field.send, text)
  return (
    <>
      <div className="row">
        <input
          className={field.secret ? 'field' : 'field text'}
          type="text"
          aria-label={field.label}
          placeholder={field.label}
          value={text}
          autoComplete="off"
          autoCapitalize="off"
          spellCheck={false}
          onChange={(e) => type(e.target.value)}
          onKeyDown={(e) => e.key === 'Enter' && send()}
        />
        {field.send.kind !== 'primary' && (
          <button type="button" className="btn" onClick={send}>{field.send.label}</button>
        )}
      </div>
      {field.problem && <p className="refusal" role="alert">{field.problem}</p>}
      <p className="lead small gap">{field.hint}</p>
    </>
  )
}
