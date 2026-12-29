// Shows the kept scenes to a person. With ?scene=<name> it is that one, whole; without, a sheet of
// all of them, else of those named in ?only=<a,b>. &theme=<light or dark> chooses the look and
// &rows=<n> fills the list of apps, also while they are installed, with &at=<n> of them under way,
// then in the verdict. It gives About as many credits.

import { createRoot } from 'react-dom/client'
import { App } from '../App'
import icon from '../assets/icon.png'
import '../theme.css'
import '../look.css'
import type { Scene } from '../wire'
import { scenes, standIn } from './program'

// The window less its frame and title bar, as Windows draws them.
const WIDTH = 1084
const HEIGHT = 781
const SCALE = 0.5

const asked = new URLSearchParams(location.search)
const theme = asked.get('theme') ?? 'dark'
const rows = Number(asked.get('rows') ?? 0)
const at = Number(asked.get('at') ?? 0)

function filled(scene: Scene): Scene {
  if (scene.progress?.stages && rows) {
    const stages = Array.from({ length: rows }, (_, i) => ({ words: `App ${i + 1}`, state: i < at ? 'done' : i === at ? 'now' : '' }))
    return { ...scene, progress: { ...scene.progress, stages } }
  }
  if (scene.verdict?.results && rows) {
    const results = Array.from({ length: rows }, (_, i) => ({ name: `App ${i + 1}`, ok: true, words: 'installed' }))
    return { ...scene, verdict: { ...scene.verdict, results } }
  }
  const some = scene.list?.rows
  if (!scene.list || !some?.length || !rows) return scene
  const many = Array.from({ length: rows }, (_, i) => ({ ...some[i % some.length], id: String(i), icon }))
  return { ...scene, list: { ...scene.list, rows: many } }
}

function Sheet() {
  const names = asked.get('only')?.split(',') ?? Object.keys(scenes)
  return (
    <div style={{ display: 'flex', flexWrap: 'wrap', gap: 8, height: '100vh', overflow: 'auto', fontSize: 13 }}>
      {names.map((name) => (
        <figure key={name} style={{ margin: 0, width: WIDTH * SCALE, height: HEIGHT * SCALE + 20 }}>
          {name}
          <iframe
            title={name}
            src={`?scene=${name}&theme=${theme}&rows=${rows}`}
            style={{ display: 'block', border: 0, width: WIDTH, height: HEIGHT, transform: `scale(${SCALE})`, transformOrigin: '0 0' }}
          />
        </figure>
      ))}
    </div>
  )
}

const name = asked.get('scene')
if (name) {
  localStorage.setItem('theme', theme)
  const credits = Array.from({ length: rows }, (_, i) => ({ title: `Credit ${i + 1}`, lines: ['A library by its author, MIT'] }))
  standIn(filled(scenes[name]), rows ? credits : undefined)
}
createRoot(document.getElementById('root')!).render(name ? <App /> : <Sheet />)
