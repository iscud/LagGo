export interface Settings { theme: 'light' | 'dark' | 'system'; language: 'ar' | 'en' | 'system'; server: string; background: boolean; hotkey: boolean; autostart: boolean; overlay: boolean; corner: string; when: 'always' | 'lag'; opacity: number; cpu: boolean; clock: boolean; size: 'small' | 'medium' | 'large'; detail: boolean; sound: boolean; only: boolean; names: boolean; sense: 'high' | 'normal' | 'low'; shell: Shell; added: string[]; ignored: string[]; hog: boolean; heat: boolean; heatTell: boolean; taps: boolean; volume: number; intro: boolean; seen: string; discord: boolean; discordID: string; ping: boolean; fps: boolean; low: boolean; gpu: boolean; memory: boolean; graph: boolean; labels: boolean; style: 'card' | 'light' | 'text'; column: boolean; shiftX: number; shiftY: number; summary: boolean; map: boolean; stats: boolean; toast: boolean; toastPlace: string; hat: Hat; boostAuto: boolean; boostClose: string[]; updates: boolean; autoUpdate: boolean }
export interface Device { windows: string; build: string; cpu: string; cores: number; threads: number; cards: { name: string; driver: string; gb: number }[]; memory: number; memoryKind: string; memorySpeed: number; sticks: number; board: string; screens: { width: number; height: number; hz: number; main: boolean }[]; disk: number; diskFree: number; link: string; mbps: number }
export type Shell = 'coral' | 'mint' | 'violet' | 'blue' | 'gold' | 'rose' | 'night' | 'lime' | 'snow'
export type Hat = '' | 'cap' | 'party' | 'headset' | 'beanie' | 'crown' | 'wizard'
export interface Trace { from: number; times: number[]; ping: number[]; router: number[]; fps: number[]; cpu: number[]; down: number[]; up: number[]; frozen: boolean[] }
export interface BoostApp { exe: string; name: string; icon: string; cpu: number; mb: number; loads: boolean; picked: boolean }
export interface Boost { on: boolean; plan: boolean; since: number; down: number; apps: BoostApp[]; stayed: string[] }
export interface Stretch { seconds: number; lags: number; hourly: number; steady: number; ping: number; fps: number }
export interface Compared { id: number; kind: string; note: string; auto: boolean; from: string; to: string; before: Stretch; after: Stretch; ready: boolean; left: number }
export interface Server { job: string; place: string; address: string; last: number; seconds: number; lagSeconds: number; lags: number; fps: number; best: boolean; here: boolean }
export interface Week { from: string; to: string; seconds: number; previous: number; lags: number; steady: number; ping: number; fps: number; games: { name: string; icon: string; seconds: number }[]; best: string; bestAt: number; days: number[]; level: number }
export interface Pet { level: number; seconds: number; floor: number; next: number; prizes: { id: string; kind: 'hat' | 'shell'; level: number; open: boolean }[] }
export interface Update { state: '' | 'none' | 'found' | 'downloading' | 'ready'; version: string; percent: number }
export interface Playing { id: string; exe: string; name: string; since: number; front: boolean; loading: boolean; reach: '' | 'linked' | 'joining' | 'quiet' | 'menu'; packets: number; pause: number; seconds: number; lags: number; lagSeconds: number }
export interface Title { name: string; icon: string; last: number }
export interface Session { game: string; start: number; end: number; seconds: number; lagSeconds: number; lags: number; sum: number; samples: number; frames: number; frameCount: number }
export interface GameStat { id: string; name: string; icon: string; seconds: number; lagSeconds: number; lags: number; ping: number; fps: number; last: number; times: number; causes: Partial<Record<Cause, number>>; sessions: Session[] }
export interface Hour { seconds: number; lags: number }
export interface Program { name: string; cpu: number; mb: number }
export interface Check { id: string; state: 'good' | 'warn' | 'bad'; value: number; programs?: Program[]; fix: string }
export interface Region { id: string; ms: number }
export interface Load { stage: 'idle' | 'down' | 'up' | 'done'; idle: number; down: number; up: number; downK: number; upK: number; grade: string }
export interface OpenApp { exe: string; name: string; icon: string }
export interface Reading { state: 'off' | 'ok' | 'lost'; ms: number }
export interface Tick { time: number; connected: boolean; link: string; router: Reading; isp: Reading; net: Reading; game: Reading; cpu: number; memory: number; down: number; up: number; lag: boolean; frozen: boolean; heat: number; hot: boolean }
export type Cause = 'home' | 'isp' | 'server' | 'load' | 'pc' | 'unknown'
export interface NetUser { exe: string; name: string; icon: string; down: number; up: number; downShare: number; upShare: number }
export interface Report { from: string; to: string; link: string; watched: number; count: number; seconds: number; outages: number; down: number; longest: number; worst: number; normal: number; inside: number; others: number; checks: number; answered: number; routerMS: number; days: { date: string; watched: number; count: number; seconds: number }[]; hours: Hour[]; events: { start: number; seconds: number; worst: number; lost: number; detail: string; router: number }[]; cut: boolean }
export interface LagEvent { eater?: string; share?: number; heat?: number; start: number; end: number; cause: Cause; detail: string; sure: boolean; lost: number; worst: number; normal: number; app: string; first?: string; since?: number; trace?: Trace }
export interface Live { tick: Tick; status: 'starting' | 'good' | 'lag' | 'offline'; event: LagEvent | null; server: string; via: string; slow: boolean; count: number; date: string; playing: Playing | null; jitter: number; loss: number; testing: boolean; discord: string; fps: number; low: number; gpu: number; frames: string; boost: boolean; level: number; users: NetUser[]; sees: boolean }
export interface Boot { version: string; settings: Settings; recent: Tick[]; live: Live; hotkeyOK: boolean; needID: boolean; away: boolean }
export interface Summary { date: string; seconds: number; count: number }
export interface Day { date: string; seconds: number; events: LagEvent[] }

declare global {
  interface Window {
    go: { app: { App: Record<string, (...args: unknown[]) => Promise<unknown>> } }
    runtime: {
      EventsOn(name: string, fn: (data: never) => void): () => void
      ClipboardSetText(text: string): Promise<boolean>
      WindowSetSystemDefaultTheme?(): void
      WindowSetDarkTheme?(): void
      WindowSetLightTheme?(): void
    }
  }
}

async function call<T>(method: string, ...args: unknown[]): Promise<T> {
  try {
    return (await window.go.app.App[method](...args)) as T
  } catch (e) {
    throw new Error(typeof e === 'string' ? e : e instanceof Error ? e.message : String(e))
  }
}

export const api = {
  boot: () => call<Boot>('Boot'),
  saveSettings: (s: Settings) => call<Settings>('SaveSettings', s),
  days: () => call<Summary[]>('Days'),
  day: (date: string) => call<Day>('Day', date),
  felt: () => call<LagEvent>('Felt'),
  saveCard: (title: string, name: string, image: string) => call<boolean>('SaveCard', title, name, image),
  titles: () => call<Record<string, Title>>('Titles'),
  games: () => call<GameStat[]>('Games'),
  hours: () => call<Hour[]>('Hours'),
  checkup: () => call<Check[]>('Checkup'),
  regions: () => call<Region[]>('Regions'),
  loadTest: () => call<Load>('LoadTest'),
  openFix: (id: string) => call<void>('OpenFix', id),
  apps: () => call<OpenApp[]>('Apps'),
  allowFrames: () => call<void>('AllowFrames'),
  boostScan: () => call<Boost>('BoostScan'),
  boostStart: (list: string[]) => call<Boost>('BoostStart', list),
  boostStop: () => call<Boost>('BoostStop'),
  changes: () => call<Compared[]>('Changes'),
  addChange: (kind: string, note: string) => call<void>('AddChange', kind, note),
  removeChange: (id: number) => call<void>('RemoveChange', id),
  servers: (game: string) => call<Server[]>('Servers', game),
  rejoin: (job: string) => call<void>('Rejoin', job),
  week: () => call<Week>('Week'),
  snail: () => call<Pet>('Snail'),
  device: () => call<Device>('Device'),
  introSound: (on: boolean) => call<void>('IntroSound', on),
  report: (days: number) => call<Report>('Report', days),
  saveReport: (title: string, name: string, pages: string[]) => call<boolean>('SaveReport', title, name, pages),
  openUser: (exe: string) => call<void>('OpenUser', exe),
  openData: () => call<void>('OpenData'),
  update: () => call<Update>('Update'),
  checkUpdate: () => call<Update>('CheckUpdate'),
  getUpdate: () => call<void>('GetUpdate'),
  installUpdate: () => call<void>('InstallUpdate'),
  previewToast: () => call<void>('PreviewToast'),
  previewBadge: () => call<void>('PreviewBadge'),
  quit: () => call<void>('Quit'),
}

export const on = <T>(event: string, fn: (data: T) => void) => window.runtime.EventsOn(event, fn as (data: never) => void)
