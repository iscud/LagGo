import { api, on, type Boot, type LagEvent, type Live, type Settings } from './services/api'
import { dayName, dayOf, dayTitle, errorText, headline, setLanguage, t } from './services/i18n'
import { current, setTheme } from './services/theme'
import { shareDay } from './components/card'
import { shareReport } from './components/report'
import { NetUsers } from './components/users'
import { shareWeek } from './components/week'
import { watchUpdates } from './components/update'
import { dayView, showEvent } from './components/day'
import { hoursView } from './components/hours'
import { pickGame } from './components/playing'
import { toast } from './components/overlay'
import { Scene } from './components/scene'
import { logo, setHat, setShell } from './components/snail'
import { gamesPage } from './pages/games'
import { labPage } from './pages/lab'
import { boostPage } from './pages/boost'
import { aboutPage } from './pages/about'
import { intro } from './components/intro'
import { snailPage } from './pages/snail'
import { SettingsPanel } from './pages/settings'
import { listen, setSounds } from './services/sound'
import { h, icon, iconButton } from './utils/dom'
import { enter, reveal } from './utils/motion'

const root = document.getElementById('app')!
let boot: Boot
let live: Live
let scene: Scene
let users: NetUsers
let panel: SettingsPanel | null = null
let picked = ''
type Tab = 'now' | 'games' | 'boost' | 'lab' | 'log' | 'snail' | 'about'
let tab: Tab = 'now'
let strip: HTMLElement, view: HTMLElement, main: HTMLElement, world: HTMLElement
const tabs = new Map<Tab, HTMLElement>()
let shown = ''
const say = (e: unknown) => toast(errorText(e), undefined, true)

async function save(patch: Partial<Settings>, redraw: boolean) {
  Object.assign(boot.settings, await api.saveSettings({ ...boot.settings, ...patch }))
  if (patch.hotkey) boot.hotkeyOK = true
  setSounds(boot.settings.taps, boot.settings.volume)
  if (!redraw) return
  setLanguage(boot.settings.language)
  setTheme(boot.settings.theme)
  setShell(boot.settings.shell)
  setHat(boot.settings.hat)
  boot.recent = (await api.boot()).recent
  const scroll = panel?.close()
  draw()
  if (scroll !== undefined) openSettings(scroll, false)
}

function openSettings(scroll = 0, motion = true) {
  panel = new SettingsPanel(boot, save, () => { panel = null }, pick)
  panel.update(live)
  panel.open(scroll, motion)
}

async function days() {
  const list = await api.days()
  if (!list.some((d) => d.date === live.date)) list.unshift({ date: live.date, seconds: 0, count: live.count })
  const chosen = picked || live.date
  strip.replaceChildren(...list.map((d) => h('button', { type: 'button', class: 'day-chip', 'aria-pressed': String(d.date === chosen), onclick: () => { picked = d.date === live.date ? '' : d.date; void refresh(true).catch(say) } },
    h('span', {}, d.date === live.date || dayTitle(dayOf(d.date)) === t('yesterday') ? dayTitle(dayOf(d.date)) : dayName(dayOf(d.date))), h('b', { class: d.count ? '' : 'zero' }, String(d.count)))))
}

const pick = () => void pickGame(async (exe) => { await save({ added: [...boot.settings.added, exe], ignored: boot.settings.ignored.filter((x) => x !== exe) }, false); if (panel) { const at = panel.close(); openSettings(at, false) } }).catch(say)

async function refresh(motion = false) {
  if (tab !== 'now' && tab !== 'log') return
  const at = tab, day = await api.day(tab === 'now' ? '' : picked)
  if (at !== tab) return
  const next = dayView(day, tab === 'now' || !picked)
  if (tab === 'log') next.append(hoursView(await api.hours()))
  view.replaceChildren(next)
  if (motion) enter(next, 'fade')
  if (tab === 'log') await days()
}

async function go(next: Tab, motion = true) {
  tab = next
  for (const [id, el] of tabs) el.setAttribute('aria-pressed', String(id === tab))
  tabs.get(tab)?.scrollIntoView({ block: 'nearest', inline: 'nearest' })
  world.className = `world on-${tab}`
  if (motion) world.scrollTop = 0
  scene.settle()
  if (tab === 'games') {
    const page = await gamesPage(pick, (exe) => void save({ ignored: [...boot.settings.ignored, exe], added: boot.settings.added.filter((x) => x !== exe) }, false).then(() => go('games')).catch(say), boot.settings.ignored)
    if (tab !== 'games') return
    main.replaceChildren(page)
  } else if (tab === 'lab') main.replaceChildren(labPage())
  else if (tab === 'boost') main.replaceChildren(boostPage(() => live, boot.settings, save))
  else if (tab === 'about') main.replaceChildren(aboutPage(boot))
  else if (tab === 'snail') {
    const page = await snailPage(boot.settings, save)
    if (tab !== 'snail') return
    main.replaceChildren(page)
  }
  else {
    main.replaceChildren(...(tab === 'now' ? [users.root] : []), ...(tab === 'log' ? [h('div', { class: 'day-bar' }, strip, h('button', { type: 'button', class: 'btn', onclick: () => void shareReport().catch(say) }, icon('isp'), t('reButton')), h('button', { type: 'button', class: 'btn primary', onclick: () => void shareWeek().catch(say) }, t('wkCard')), h('button', { type: 'button', class: 'btn', onclick: () => share() }, icon('share'), t('share')))] : [h('div', { class: 'page-head' }, h('h2', {}, t('today')), h('span', { class: 'spacer' }), h('button', { type: 'button', class: 'btn', onclick: () => share() }, icon('share'), t('share')))]), view)
    await refresh()
  }
  if (motion) enter(main, 'fade')
}

const share = () => { const date = tab === 'log' ? picked : ''; void api.day(date).then((d) => shareDay(d, !date)).catch(say) }

function tick(fresh: boolean) {
  scene.update(live, fresh)
  users.update(live)
  panel?.update(live)
  const key = `${live.date}/${live.count}/${live.count ? '' : Math.floor(Date.now() / 60000)}`
  if (key === shown) return
  shown = key
  if (picked && tab === 'log') void days().catch(say)
  else void refresh().catch(say)
}

function draw() {
  const sky = h('button', { type: 'button', class: 'orb', title: t('theme'), 'aria-label': t('theme'), onclick: () => {
    const theme = current() === 'dark' ? 'light' : 'dark'
    reveal(sky, () => setTheme(theme))
    void save({ theme }, false).catch(say)
  } })
  const bar = h('header', {}, logo() as unknown as HTMLElement, h('nav', { class: 'tabs' }, ...([['now', 'tabNow'], ['games', 'tabGames'], ['boost', 'tabBoost'], ['lab', 'tabLab'], ['log', 'tabLog'], ['snail', 'tabSnail'], ['about', 'tabAbout']] as const).map(([id, key]) => {
    const el = h('button', { type: 'button', class: 'tab', onclick: () => void go(id).catch(say) }, t(key))
    tabs.set(id, el)
    return el
  })), h('span', { class: 'spacer' }), sky, iconButton('settings', t('settings'), () => openSettings()))
  scene = new Scene(boot.recent, bar, () => void api.felt().then(showEvent).catch(say), () => openSettings(), pick, () => boot.settings.discord, () => void save({ discord: !boot.settings.discord }, false).then(() => toast(t(boot.settings.discord ? 'discordOn' : 'discordOff'))).catch(say))
  users = new NetUsers()
  strip = h('div', { class: 'day-strip', role: 'group', 'aria-label': t('days') })
  view = h('div', { class: 'day-view' })
  main = h('main', {})
  world = h('div', { class: 'world' }, scene.root, main)
  root.replaceChildren(world)
  shown = ''
  tick(false)
  void go(tab, false).catch(say)
}

function greet() {
  const seen = boot.settings.seen
  if (seen === boot.version) return
  void save({ seen: boot.version }, false).then(() => { if (seen) toast(t('abUpdated', boot.version), { label: t('abNews'), run: () => void go('about').then(() => document.querySelector('.news')?.scrollIntoView({ block: 'center' })).catch(say) }) }).catch(say)
}

export async function run() {
  boot = await api.boot()
  live = boot.live
  setLanguage(boot.settings.language)
  setTheme(boot.settings.theme)
  setShell(boot.settings.shell)
  setHat(boot.settings.hat)
  setSounds(boot.settings.taps, boot.settings.volume)
  listen()
  draw()
  if (boot.settings.intro && !boot.away) void intro().then(greet)
  else if (boot.away) {
    const off = on('shown', () => { off(); if (boot.settings.intro) void intro().then(greet); else greet() })
  } else greet()
  watchUpdates()
  on<Live>('tick', (next) => { live = next; tick(true) })
  on<LagEvent>('felt', (e) => toast(headline(e)))
  const rest = () => root.classList.toggle('idle', !document.hasFocus())
  addEventListener('focus', rest)
  addEventListener('blur', rest)
  rest()
}
