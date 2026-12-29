// A stand-in for the program: it shows the scenes the real one made in its own tests and notes
// what it is asked.

import type { About, Scene } from '../wire'
import kept from './scenes.json'

export const scenes = kept as unknown as Record<string, Scene>

const words: About = {
  name: 'InkFoundry',
  version: '1.0.0',
  by: 'By its author.',
  licence: 'The whole licence.',
  credits: [{ title: 'Installed on your tablet', lines: ['one library', 'another library'] }],
  disclaimer: 'Not made or endorsed by reMarkable.',
}

export interface Program {
  /** asked is every call, in words. */
  asked: string[]
  /** refuse makes every later call fail with these words. */
  refuse: (why: string) => void
  /** show sends the page a scene, newer than the one before unless serial says otherwise. */
  show: (scene: Scene, change?: Partial<Scene>) => void
}

export function standIn(first: Scene, licence = words.licence): Program {
  const asked: string[] = []
  let serial = 1
  let refusal = ''
  let hear: (scene: Scene) => void = () => {}
  const answer = async <T>(what: string, value: T): Promise<T> => {
    asked.push(what)
    if (refusal) throw new Error(refusal)
    return value
  }
  window.go = {
    main: {
      App: {
        Scene: async () => ({ ...first, serial, page: 1 }),
        Choose: (page, key, text) => answer(`choose ${page} ${key} [${text}]`, undefined),
        Tick: (page, name, on) => answer(`tick ${page} [${name}] ${on}`, undefined),
        CheckForUpdates: () => answer('check', undefined),
        UpdateNow: () => answer('update', undefined),
        About: () => answer('about', { ...words, licence }),
        Donate: () => answer('donate', undefined),
      },
    },
  }
  window.runtime = {
    EventsOn: (_name, heard) => {
      hear = heard
      return () => {}
    },
  }
  return {
    asked,
    refuse: (why) => (refusal = why),
    show: (scene, change) => hear({ ...scene, serial: ++serial, page: serial, ...change }),
  }
}
