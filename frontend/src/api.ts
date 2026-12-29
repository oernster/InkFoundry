// The one place that knows how the program is called.
//
// A call can be refused; none of them rejects here. It answers null for "it did not happen" and
// hands the reason to the handler it was given, so a caller without one does not compile.

import type { About, Scene } from './wire'

/** Refused is told why a call did not happen. */
export type Refused = (why: string) => void

interface Program {
  Scene(): Promise<Scene>
  Choose(page: number, key: string, text: string): Promise<void>
  Tick(page: number, name: string, on: boolean): Promise<void>
  CheckForUpdates(): Promise<void>
  UpdateNow(): Promise<void>
  About(): Promise<About>
  Donate(): Promise<void>
}

declare global {
  interface Window {
    go?: { main: { App: Program } }
    runtime?: { EventsOn(name: string, heard: (scene: Scene) => void): () => void }
  }
}

async function settled<T>(ask: (program: Program) => Promise<T>, refused: Refused): Promise<T | null> {
  const program = window.go?.main.App
  if (!program) {
    refused('This page belongs inside InkFoundry.')
    return null
  }
  try {
    return await ask(program)
  } catch (why) {
    refused(why instanceof Error ? why.message : String(why))
    return null
  }
}

export const readScene = (refused: Refused) => settled((p) => p.Scene(), refused)
export const choose = (page: number, key: string, text: string, refused: Refused) =>
  settled((p) => p.Choose(page, key, text), refused)
export const tick = (page: number, name: string, on: boolean, refused: Refused) =>
  settled((p) => p.Tick(page, name, on), refused)
export const checkForUpdates = (refused: Refused) => settled((p) => p.CheckForUpdates(), refused)
export const updateNow = (refused: Refused) => settled((p) => p.UpdateNow(), refused)
export const readAbout = (refused: Refused) => settled((p) => p.About(), refused)
export const donate = (refused: Refused) => settled((p) => p.Donate(), refused)

/** onScene hears every scene the program shows, until the function it gives is called. */
export function onScene(heard: (scene: Scene) => void): () => void {
  return window.runtime?.EventsOn('scene', heard) ?? (() => {})
}
