import type { LagEvent, Trace } from '../services/api'
import { clock, headline, ms, rate, t, type Key } from '../services/i18n'
import { h } from '../utils/dom'
import { shareImage } from './card'
import { snailImage } from './snail'

interface Colors { ink: string; soft: string; line: string; mark: string; bad: string; ground: string }
interface Row { label: string; values: number[]; color: string; top: number; show: (v: number) => string }
const tones = { ping: '#c98500', fps: '#23a276', cpu: '#d8568a', down: '#4b8fe6' }

function rows(k: Trace): Row[] {
  const most = (list: number[], least: number) => Math.max(least, ...list) * 1.08
  const list: Row[] = [{ label: t('ovPing'), values: k.ping, color: tones.ping, top: most(k.ping, 80), show: (v) => (v === -1 ? t('lost') : ms(v)) }]
  if (k.fps.some((v) => v > 0)) list.push({ label: t('fps'), values: k.fps.map((v) => v || -2), color: tones.fps, top: most(k.fps, 30), show: (v) => String(v) })
  list.push({ label: t('ovCPU'), values: k.cpu, color: tones.cpu, top: 105, show: (v) => `\u2066${v}%\u2069` })
  const up = Math.max(...k.up) > Math.max(...k.down)
  list.push({ label: t(up ? 'rpUp' : 'rpDown'), values: up ? k.up : k.down, color: tones.down, top: most(up ? k.up : k.down, 200), show: (v) => rate(v * 1000) })
  return list
}

export const firstText = (e: LagEvent) => (e.first ? t(`f.${e.first}` as Key) : '')

export function paintReplay(g: CanvasRenderingContext2D, e: LagEvent, k: Trace, x: number, y: number, w: number, hgt: number, size: number, c: Colors, hover = -1) {
  const list = rows(k), rtl = document.documentElement.dir === 'rtl', foot = size * 2, each = (hgt - foot) / list.length, last = Math.max(1, k.times.at(-1) ?? 1)
  const at = (s: number) => x + (s / last) * w, second = (time: number) => (time - k.from) / 1000
  const from = Math.max(0, second(e.start)), to = Math.min(last, second(e.end))
  g.textBaseline = 'alphabetic'
  g.fillStyle = c.bad
  g.globalAlpha = 0.15
  g.fillRect(at(from), y, Math.max(4, at(to) - at(from)), hgt - foot)
  g.globalAlpha = 1
  const near = hover < 0 ? -1 : k.times.reduce((best, s, i) => (Math.abs(s - hover * last) < Math.abs(k.times[best] - hover * last) ? i : best), 0)
  list.forEach((r, n) => {
    const top = y + n * each, head = size * 1.7, base = top + each - size * 0.5
    const py = (v: number) => base - (Math.min(v, r.top) / r.top) * (base - top - head)
    g.strokeStyle = c.line; g.lineWidth = Math.max(1, size / 13)
    g.beginPath(); g.moveTo(x, base); g.lineTo(x + w, base); g.stroke()
    g.font = `500 ${size}px Rubik`
    g.fillStyle = c.soft
    g.textAlign = rtl ? 'right' : 'left'
    g.fillText(r.label, rtl ? x + w : x, top + size * 1.2)
    const seen = r.values.filter((v) => v >= 0), value = near >= 0 ? r.values[near] : n === 1 && k.fps.some((v) => v > 0) ? Math.min(...seen) : Math.max(-1, ...seen)
    g.fillStyle = c.ink
    g.font = `700 ${size}px Rubik`
    g.textAlign = rtl ? 'left' : 'right'
    g.fillText(value === -2 || value === -Infinity ? '–' : r.show(value), rtl ? x : x + w, top + size * 1.2)
    g.strokeStyle = r.color; g.lineWidth = Math.max(2, size / 6); g.lineJoin = 'round'
    g.beginPath()
    let pen = false
    r.values.forEach((v, i) => {
      if (v < 0) { pen = false; return }
      if (pen) g.lineTo(at(k.times[i]), py(v)); else g.moveTo(at(k.times[i]), py(v))
      pen = true
    })
    g.stroke()
    if (!n) {
      g.fillStyle = c.bad
      k.times.forEach((s, i) => { if (k.ping[i] === -1 || k.frozen[i]) { g.beginPath(); g.arc(at(s), base - size * 0.5, size / 3.4, 0, 7); g.fill() } })
    }
    if (near >= 0 && r.values[near] >= 0) {
      g.fillStyle = c.ground; g.beginPath(); g.arc(at(k.times[near]), py(r.values[near]), size / 2.2, 0, 7); g.fill()
      g.fillStyle = r.color; g.beginPath(); g.arc(at(k.times[near]), py(r.values[near]), size / 3, 0, 7); g.fill()
    }
  })
  const line = (s: number, color: string, dash: number[]) => { g.strokeStyle = color; g.setLineDash(dash); g.lineWidth = Math.max(1.5, size / 9); g.beginPath(); g.moveTo(at(s), y); g.lineTo(at(s), y + hgt - foot); g.stroke(); g.setLineDash([]) }
  if (e.since) line(Math.max(0, second(e.since)), c.mark, [size / 2.5, size / 3])
  if (near >= 0) line(k.times[near], c.soft, [])
  g.fillStyle = c.soft
  g.font = `400 ${size * 0.92}px Rubik`
  const seconds = (s: number) => new Date(k.from + s * 1000).toLocaleTimeString('en-GB')
  for (const [s, align] of [[0, 'left'], [last, 'right']] as const) { g.textAlign = align; g.fillText(seconds(s), at(s), y + hgt - size * 0.5) }
  if (near >= 0) { g.textAlign = 'center'; g.fillStyle = c.ink; g.fillText(seconds(k.times[near]), Math.min(Math.max(at(k.times[near]), x + size * 9), x + w - size * 9), y + hgt - size * 0.5) }
}

export function replay(e: LagEvent): HTMLElement | null {
  const k = e.trace
  if (!k?.times?.length) return null
  const canvas = h('canvas', { role: 'img', 'aria-label': `${t('rpTitle')}. ${firstText(e)}` }), box = h('div', { class: 'replay' }, canvas)
  let hover = -1
  const draw = () => {
    const w = canvas.clientWidth, hgt = canvas.clientHeight, ratio = devicePixelRatio, css = getComputedStyle(box), v = (n: string) => css.getPropertyValue(n).trim()
    if (!w) return
    canvas.width = Math.round(w * ratio); canvas.height = Math.round(hgt * ratio)
    const g = canvas.getContext('2d')!
    g.scale(ratio, ratio)
    paintReplay(g, e, k, 6, 2, w - 12, hgt - 2, 13, { ink: v('--ink'), soft: v('--soft'), line: v('--line'), mark: v('--ink'), bad: v('--red'), ground: v('--surface') }, hover)
  }
  canvas.addEventListener('pointermove', (ev) => { const b = canvas.getBoundingClientRect(); hover = Math.min(1, Math.max(0, (ev.clientX - b.x - 6) / (b.width - 12))); draw() })
  canvas.addEventListener('pointerleave', () => { hover = -1; draw() })
  new ResizeObserver(draw).observe(canvas)
  return box
}

export async function shareReplay(e: LagEvent) {
  const k = e.trace!
  await Promise.all(['400 40px Rubik', '700 40px Rubik'].map((f) => document.fonts.load(f, 'لاك Lag 123')))
  const c = h('canvas', { width: 1080, height: 1350 }), g = c.getContext('2d')!, rtl = document.documentElement.dir === 'rtl', start = rtl ? 1000 : 80
  g.fillStyle = '#2a1024'; g.fillRect(0, 0, 1080, 1350)
  g.direction = rtl ? 'rtl' : 'ltr'
  const text = (s: string, y: number, size: number, weight: number, color: string) => { g.textAlign = 'start'; g.font = `${weight} ${size}px Rubik`; g.fillStyle = color; g.fillText(s, start, y, 920) }
  text(headline(e), 150, 58, 700, '#fff')
  text(`${new Date(e.start).toLocaleDateString('en-GB')} · ${clock(e.start)}`, 214, 34, 400, '#d9c3d1')
  if (e.first) text(`${t('rpFirst')} ${firstText(e)}`, 296, 40, 700, '#ffb35c')
  paintReplay(g, e, k, 80, 350, 920, 850, 30, { ink: '#fff', soft: '#d9c3d1', line: '#5b3a50', mark: '#ffb35c', bad: '#ff7a66', ground: '#2a1024' })
  g.drawImage(await snailImage(), rtl ? 80 : 880, 1210, 120, 115)
  g.direction = 'ltr'; g.textAlign = rtl ? 'right' : 'left'; g.font = '800 46px Rubik'; g.fillStyle = '#ffb35c'; g.fillText('LagGo', start, 1290)
  shareImage(c, `LagGo-replay-${e.start}.png`, t('rpShare'), t('rpShareText'))
}
