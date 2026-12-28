// Drawings of the tablet, so that nobody has to guess which screen is meant. They are drawn, not
// photographed: a new version of the tablet's software moves things about.

import type { ReactNode } from 'react'

interface Picture {
  head: string
  rows?: string[]
  /** pick is the row to tap. */
  pick?: number
  foot?: string
  art?: ReactNode
}

const greek = (d: string) => <path d={d} className="greek" />

const PASSWORD = (
  <>
    <text x="50" y="104" fontSize="14">General Information</text>
    {greek('M50 124h210M50 142h190M50 160h204M50 178h120')}
    <rect x="42" y="200" width="246" height="86" rx="7" className="pick" />
    <text x="56" y="228" fontSize="14">User name: root</text>
    <text x="56" y="252" fontSize="14">Password:</text>
    <text x="56" y="275" fontSize="19" className="sample">Ab3dE5gH7k</text>
    {greek('M50 312h210M50 330h180M50 348h200')}
  </>
)

const DOCUMENT = (
  <>
    <rect x="96" y="120" width="138" height="170" rx="4" className="line" />
    <path d="M118 160h94M118 184h94M118 208h64" className="line" />
    <circle cx="222" cy="282" r="28" className="seal" />
    <path d="M209 282l9 10 18-20" className="sealmark" />
  </>
)

const CABLE = (
  <>
    <rect x="120" y="150" width="90" height="120" rx="8" className="line" />
    <path d="M165 270v52h-60" className="wire" />
    <rect x="66" y="308" width="40" height="28" rx="5" className="plug" />
  </>
)

const PICTURES: Record<string, Picture> = {
  sync: { head: 'Settings', rows: ['General', 'Cloud', 'Security', 'Help'], pick: 1, foot: 'Cloud, then Check sync' },
  documents: { head: 'Your documents', foot: 'All there, somewhere else', art: DOCUMENT },
  settings: { head: 'Settings', rows: ['General', 'Cloud', 'Security', 'Help'], pick: 0, foot: 'Tap General' },
  software: { head: 'Software', rows: ['Version 3.29', 'Check for updates', 'Advanced'], pick: 2, foot: 'Tap Advanced' },
  advanced: { head: 'Advanced', rows: ['Developer Mode'], pick: 0, foot: 'Tap Developer Mode' },
  enable: { head: 'Developer Mode', rows: ['Enable'], pick: 0, foot: 'This erases the tablet' },
  welcome: { head: 'Welcome', rows: ['Language', 'Wi-Fi', 'Your account'], pick: 1, foot: 'Join your Wi-Fi' },
  cable: { head: 'My files', foot: 'Cable in, tablet awake', art: CABLE },
  password: { head: 'Copyrights and licenses', art: PASSWORD },
  openapp: { head: 'The open app', rows: ['Back', 'About', 'Licence', 'Close'], pick: 3, foot: 'The menu is at the bottom right' },
}

const FIRST_ROW = 118
const ROW = 42

/** Drawing is the tablet with one of its screens; an unknown name draws nothing. */
export function Drawing({ name }: { name?: string }) {
  const picture = name ? PICTURES[name] : undefined
  if (!picture) return null
  return (
    <svg className="tablet" viewBox="0 0 330 440" role="img" aria-label={`The tablet shows ${picture.head}`}>
      <rect x="14" y="8" width="302" height="424" rx="16" className="case" />
      <rect x="18" y="12" width="294" height="416" rx="13" className="bezel" />
      <rect x="32" y="26" width="266" height="376" rx="3" className="paper" />
      <text x="50" y="66" fontSize="21" fontWeight="700">{picture.head}</text>
      {picture.rows?.map((row, i) => {
        const y = FIRST_ROW + i * ROW
        const picked = i === picture.pick
        return (
          <g key={row}>
            {picked && <rect x="44" y={y - 27} width="242" height="38" rx="6" className="pick" />}
            <text x="56" y={y - 2} fontSize="16" fontWeight={picked ? 700 : 400}>{row}</text>
            <line x1="50" x2="280" y1={y + 13} y2={y + 13} className="rule" />
          </g>
        )
      })}
      {picture.art}
      {picture.foot && <text x="50" y="388" fontSize="13" className="foot">{picture.foot}</text>}
    </svg>
  )
}

/** drawn tells whether there is a drawing of that name. */
export const drawn = (name?: string) => Boolean(name && PICTURES[name])
