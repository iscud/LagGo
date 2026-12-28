import closing from '../sounds/close.webm?url&no-inline'
import error from '../sounds/error.webm?url&no-inline'
import note from '../sounds/note.webm?url&no-inline'
import off from '../sounds/off.webm?url&no-inline'
import open from '../sounds/open.webm?url&no-inline'
import pet from '../sounds/pet.webm?url&no-inline'
import tab from '../sounds/tab.webm?url&no-inline'
import tap from '../sounds/tap.webm?url&no-inline'
import theme from '../sounds/theme.webm?url&no-inline'
import tick from '../sounds/tick.webm?url&no-inline'
import turnOn from '../sounds/on.webm?url&no-inline'

const files = { close: closing, error, note, off, open, pet, tab, tap, theme, tick, on: turnOn }
export type Sound = keyof typeof files

let context: AudioContext | undefined
let master: GainNode
let enabled = true
let volume = 60
let touched = -1e9
let last = 0
let sleep = 0
const ready = new Map<Sound, AudioBuffer>()

export function setSounds(allowed: boolean, amount: number) {
  enabled = allowed
  volume = amount
  if (context) master.gain.value = volume / 60
}

async function wake() {
  if (context) return
  context = new AudioContext({ latencyHint: 'interactive' })
  master = context.createGain()
  master.gain.value = volume / 60
  master.connect(context.destination)
  await Promise.all(Object.entries(files).map(async ([name, url]) => {
    const data = await (await fetch(url)).arrayBuffer()
    ready.set(name as Sound, await context!.decodeAudioData(data))
  }))
}

export function play(name: Sound, rate = 1) {
  if (!enabled || !volume || document.hidden) return
  void wake().then(async () => {
    const buffer = ready.get(name)
    if (!buffer || !context) return
    if (context.state !== 'running') await Promise.race([context.resume(), new Promise((r) => setTimeout(r, 300))])
    if (context.state !== 'running') return
    const from = context.createBufferSource()
    from.buffer = buffer
    from.playbackRate.value = rate * (1 + (Math.random() - .5) * .035)
    from.connect(master)
    from.start()
    clearTimeout(sleep)
    sleep = window.setTimeout(() => void context?.suspend(), 6000)
  }).catch(() => undefined)
}

const steps = [1, 1.125, 1.25, 1.5, 1.6875, 2, 2.25]

export function listen() {
  const touch = () => { touched = performance.now(); if (enabled) void wake().catch(() => undefined) }
  addEventListener('pointerdown', touch, true)
  addEventListener('keydown', touch, true)
  addEventListener('click', (e) => {
    const el = (e.target as Element | null)?.closest?.('button, summary')
    if (!el || (el as HTMLButtonElement).disabled) return
    if (el.matches('.tab')) play('tab', steps[[...el.parentElement!.children].indexOf(el)] ?? 1)
    else if (el.matches('.orb')) play('theme')
    else if (el.matches('.about-pet')) play('pet')
    else if (!el.matches('.icon-btn')) play('tap')
  }, true)
  addEventListener('change', (e) => {
    const el = e.target
    if (el instanceof HTMLInputElement && el.type === 'checkbox') play(el.checked ? 'on' : 'off')
  }, true)
  addEventListener('input', (e) => {
    const el = e.target
    if (!(el instanceof HTMLInputElement) || el.type !== 'range' || performance.now() - last < 55) return
    last = performance.now()
    play('tick', .85 + (Number(el.value) - Number(el.min)) / (Number(el.max) - Number(el.min)) * .5)
  }, true)
  new MutationObserver((list) => {
    if (performance.now() - touched > 1500) return
    for (const m of list) if (m.target instanceof HTMLDialogElement && !m.target.classList.contains('still')) play(m.target.open ? 'open' : 'close')
  }).observe(document.body, { subtree: true, attributeFilter: ['open'] })
}
