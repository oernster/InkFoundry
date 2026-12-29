// What crosses from the program to the page, stated from the page's side. The Go structs in
// internal/window/scene.go and about.go state it from the other; tests/structural/wire_test.go
// compares the two, since no compiler sees both.

export interface Scene {
  serial: number
  page: number
  screen: string
  title: string
  lead: string
  note: string
  actions: Action[]
  wait: string
  setup: boolean
  guide?: Guide
  choices?: Box[]
  steps?: string[]
  drawing?: string
  field?: Field
  boxes?: Box[]
  change?: Change
  list?: List
  tick?: Tick
  options?: Tick[]
  ticks?: Tick[]
  progress?: Progress
  verdict?: Verdict
  facts?: Fact[]
  icon?: string
  update: Update
}

export interface Update {
  running: string
  state: string
  words: string
  apps: string
  check: string
  renew: string
}

export interface Action {
  key: string
  label: string
  kind: string
}

export interface Guide {
  step: number
  of: number
}

export interface Field {
  label: string
  value: string
  secret: boolean
  send: Action
  hint: string
  problem: string
}

export interface Box {
  title: string
  words: string
  lines?: string[]
  action?: Action
  big: boolean
  warn: boolean
}

export interface Change {
  from: string
  to: string
}

export interface Tick {
  name: string
  label: string
  on: boolean
  warning: string
}

export interface List {
  rows?: Row[]
  news: string
  prepared: string
  ready?: Action
}

export interface Row {
  id: string
  name: string
  line: string
  icon: string
  state?: string[]
  standing: string
  on: boolean
  more?: Action
}

export interface Progress {
  percent: number
  measured: boolean
  status: string
  stages?: Stage[]
}

export interface Stage {
  words: string
  state: string
}

export interface Verdict {
  good: boolean
  results?: Result[]
  log: string
}

export interface Result {
  name: string
  words: string
  ok: boolean
}

export interface Fact {
  name: string
  value: string
  action?: Action
}

export interface About {
  name: string
  version: string
  by: string
  credits: Credit[]
  disclaimer: string
}

export interface Credit {
  title: string
  lines: string[]
}
