// The window: a header that stays, the screen the program asks for and the buttons that go with it.
// It decides nothing. Every press goes to the program, which answers with the next screen.

import { useEffect, useRef, useState, type ReactNode } from 'react'
import licence from '../../LICENSE?raw'
import * as api from './api'
import darkIcon from './assets/dark-mode.png'
import mark from './assets/icon.png'
import lightIcon from './assets/light-mode.png'
import { useKeyboard } from './keyboard'
import { Press, type Calls } from './parts'
import { About, Licence } from './screens/About'
import { Plain, Welcome } from './screens/asking'
import { Apps, Tablet } from './screens/lists'
import { Ending, Working } from './screens/working'
import { useTheme } from './theme'
import { useAutoScroll } from './useAutoScroll'
import { useFullBar } from './useFullBar'
import type { About as AboutWords, Action, Scene } from './wire'

/** Over is what lies over the program's screen: nothing, About or the licence. */
type Over = 'about' | 'licence' | null

export function App() {
  const shell = useRef<HTMLDivElement>(null)
  const reading = useRef<HTMLElement>(null)
  const [theme, switchTheme] = useTheme()
  const [newest, setNewest] = useState<Scene | null>(null)
  const scene = useFullBar(newest)
  const [typed, setTyped] = useState({ page: 0, text: '' })
  const [refusal, setRefusal] = useState('')
  const [about, setAbout] = useState<AboutWords | null>(null)
  const [over, setOver] = useState<Over>(null)
  useKeyboard(shell)

  useEffect(() => {
    // Scenes can arrive out of order: the first is asked for, the rest are sent.
    const show = (next: Scene | null) => {
      if (!next) return
      setNewest((now) => (now && now.serial > next.serial ? now : next))
      setRefusal('')
    }
    const stop = api.onScene(show)
    void api.readScene(setRefusal).then(show)
    return stop
  }, [])

  const page = scene?.page ?? 0
  // What is only there to be read reads itself. A screen with something to choose never moves.
  useAutoScroll(reading, over ?? (scene?.screen === 'verdict' ? `verdict ${page}` : null))
  const text = typed.page === page ? typed.text : (scene?.field?.value ?? '')
  const type = (next: string) => setTyped({ page, text: next })
  const calls: Calls = {
    press: (action, words = '') => void api.choose(page, action.key, words, setRefusal),
    tick: (name, on) => void api.tick(page, name, on, setRefusal),
  }

  const openAbout = async () => {
    const words = await api.readAbout(setRefusal)
    if (!words) return
    setAbout(words)
    setOver('about')
  }

  useEffect(() => {
    if (!over) return
    const leave = (event: KeyboardEvent) => event.key === 'Escape' && setOver(null)
    window.addEventListener('keydown', leave)
    return () => window.removeEventListener('keydown', leave)
  }, [over])

  let body: ReactNode = null
  let foot: ReactNode = null
  // Setup has a licence and no About to go back to.
  const setup = scene?.setup ?? false
  if (over) {
    body = over === 'licence' ? <Licence text={licence} /> : about && <About about={about} donate={() => void api.donate(setRefusal)} />
    foot = (
      <>
        {over === 'about' && <button type="button" className="btn" onClick={() => setOver('licence')}>Licence</button>}
        {over === 'licence' && !setup && <button type="button" className="btn" onClick={() => setOver('about')}>Back</button>}
        <button type="button" className="btn primary" onClick={() => setOver(null)}>Close</button>
      </>
    )
  } else if (scene) {
    body = <Screen scene={scene} calls={calls} text={text} type={type} />
    foot = <Foot scene={scene} calls={calls} text={text} />
  }
  const update = scene?.update
  const check = () => {
    setRefusal('')
    void api.checkForUpdates(setRefusal)
  }
  const renew = () => {
    setRefusal('')
    setOver(null)
    void api.updateNow(setRefusal)
  }
  const note = refusal || (over ? '' : scene?.wait || scene?.note)

  return (
    <div className="shell" ref={shell}>
      <header className="head">
        <img className="mark" src={mark} alt="" />
        <div className="who">
          <div className="name">InkFoundry</div>
          <div className="sub">Your gateway to the PaperDev ecosystem.</div>
          {update && !setup && (
            <div className="version" aria-live="polite">
              <span className={update.state}>Version {update.running}{update.words && ` · ${update.words}`}</span>
              {update.renew && <button type="button" className="btn slim primary" onClick={renew}>{update.renew}</button>}
              {update.apps && <div>{update.apps}</div>}
            </div>
          )}
        </div>
        {update?.check && <button type="button" className="btn" onClick={check}>{update.check}</button>}
        {!over && !setup && <button type="button" className="btn" onClick={() => void openAbout()}>About</button>}
        {!over && setup && <button type="button" className="btn" onClick={() => setOver('licence')}>Licence</button>}
        <button
          type="button"
          className="themebtn"
          onClick={switchTheme}
          aria-label={theme === 'dark' ? 'Switch to light' : 'Switch to dark'}
        >
          <img src={theme === 'dark' ? lightIcon : darkIcon} alt="" />
        </button>
      </header>
      {/* A new page starts afresh: at its top, with nothing picked out. */}
      <main className="body" key={over ?? page} ref={reading} data-scrolls="">
        <div className="middle">{body}</div>
      </main>
      <footer className="footer" key={`foot ${over ?? page}`}>
        <span className={`note ${refusal ? 'refused' : ''}`} role={refusal || scene?.wait ? 'alert' : undefined}>{note}</span>
        {foot}
      </footer>
    </div>
  )
}

interface ScreenParts {
  scene: Scene
  calls: Calls
  text: string
  type: (text: string) => void
}

function Screen(parts: ScreenParts) {
  switch (parts.scene.screen) {
    case 'welcome':
      return <Welcome {...parts} />
    case 'apps':
      return <Apps {...parts} />
    case 'tablet':
      return <Tablet {...parts} />
    case 'progress':
      return <Working {...parts} />
    case 'verdict':
      return <Ending {...parts} />
    default:
      return <Plain {...parts} />
  }
}

/** Foot is the screen's own buttons, with the field's button last when that is the way on. */
function Foot({ scene, calls, text }: { scene: Scene; calls: Calls; text: string }) {
  const send = scene.field?.send
  const onward: Action[] = send?.kind === 'primary' ? [send] : []
  return (
    <>
      {scene.actions.map((action) => <Press key={action.key} action={action} calls={calls} />)}
      {onward.map((action) => (
        <Press key={action.key} action={action} calls={{ ...calls, press: (one) => calls.press(one, text) }} />
      ))}
    </>
  )
}
