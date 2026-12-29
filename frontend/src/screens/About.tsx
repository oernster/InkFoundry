// Who made InkFoundry, what it installs and whose work it stands on (FR-114).

import donateIcon from '../assets/donate.png'
import type { About as Words } from '../wire'

export function About({ about, donate }: { about: Words; donate: () => void }) {
  return (
    <div className="aboutpage">
      <div>
        <div className="overseen">
          <h1>{about.name} {about.version}</h1>
          <p className="lead">{about.by}</p>
          <p className="lead">{about.disclaimer}</p>
        </div>
        {about.credits.map((credit) => (
          <div key={credit.title} className="box">
            <b className="boxtitle">{credit.title}</b>
            {credit.lines.map((line) => <div key={line}>{line}</div>)}
          </div>
        ))}
      </div>
      <button type="button" className="choice donate" onClick={donate}>
        <img src={donateIcon} alt="Donate" />
      </button>
    </div>
  )
}

export function Licence({ text }: { text: string }) {
  return (
    <>
      <div className="overseen centred"><h1>Licence</h1></div>
      <div className="licence"><pre>{text}</pre></div>
    </>
  )
}
