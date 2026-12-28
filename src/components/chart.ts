import type { Tick } from '../services/api'
import { clock, ms, t } from '../services/i18n'
import { h } from '../utils/dom'

const span = 180

export class Chart {
  root: HTMLElement
  private canvas = h('canvas', {})
  private tip = h('div', { class: 'tip', hidden: true })
  private now = h('b', {})
  private usual = h('small', {})
  private empty = h('p', { class: 'chart-empty' }, t('chartEmpty'))
  private ticks: Tick[]
  private hover = -1

  constructor(ticks: Tick[]) {
    this.ticks = ticks.slice(-span)
    const box = h('div', { class: 'plot' }, this.canvas, this.tip, this.empty)
    this.root = h('section', { class: 'chart' }, h('div', { class: 'chart-head' }, h('h2', {}, t('chart')), h('span', { class: 'spacer' }), this.usual, this.now), box)
    box.addEventListener('pointermove', (e) => { const b = this.canvas.getBoundingClientRect(); this.hover = (e.clientX - b.x) / b.width; this.draw() })
    box.addEventListener('pointerleave', () => { this.hover = -1; this.draw() })
    new ResizeObserver(() => this.draw()).observe(box)
  }

  add(k: Tick) {
    this.ticks.push(k)
    if (this.ticks.length > span) this.ticks.shift()
    this.draw()
  }

  draw() {
    const c = this.canvas, w = c.clientWidth, hgt = c.clientHeight, ratio = devicePixelRatio
    if (!w || !hgt) return
    if (c.width !== Math.round(w * ratio) || c.height !== Math.round(hgt * ratio)) { c.width = Math.round(w * ratio); c.height = Math.round(hgt * ratio) }
    const g = c.getContext('2d')!, css = getComputedStyle(this.root), color = (n: string) => css.getPropertyValue(n).trim()
    g.setTransform(ratio, 0, 0, ratio, 0, 0)
    g.clearRect(0, 0, w, hgt)
    const list = this.ticks, good = list.filter((k) => k.net.state === 'ok').map((k) => k.net.ms)
    this.empty.hidden = list.length > 1
    const top = Math.max(100, Math.ceil((Math.max(0, ...good) * 1.15) / 100) * 100), pad = 22, base = hgt - 4
    const x = (i: number) => 44 + ((span - list.length + i) / (span - 1)) * (w - 50), y = (v: number) => base - (v / top) * (base - pad)
    g.font = `12px Rubik`
    g.fillStyle = color('--soil-soft')
    g.strokeStyle = color('--soil-line')
    g.lineWidth = 1
    g.textAlign = 'right'
    for (const v of [0, top / 2, top]) {
      g.beginPath(); g.moveTo(44, Math.round(y(v)) + 0.5); g.lineTo(w, Math.round(y(v)) + 0.5); g.stroke()
      g.fillText(String(v), 36, y(v) + (v ? 4 : 0))
    }
    const step = (w - 50) / (span - 1)
    const shade = (k?: Tick) => (!k ? 0 : k.net.state === 'lost' || !k.connected ? 0.5 : k.lag ? 0.16 : 0)
    g.fillStyle = '#ff6f5e'
    for (let i = 0; i < list.length;) {
      const a = shade(list[i])
      let j = i
      while (j < list.length && shade(list[j]) === a) j++
      if (a) {
        const from = Math.round(x(i) - step / 2)
        g.globalAlpha = a
        g.fillRect(from, pad, Math.round(x(j - 1) + step / 2) - from, base - pad)
      }
      i = j
    }
    g.globalAlpha = 1
    g.strokeStyle = color('--gold')
    g.lineWidth = 2
    g.lineJoin = 'round'
    g.beginPath()
    let pen = false
    list.forEach((k, i) => {
      if (k.net.state !== 'ok') { pen = false; return }
      if (pen) g.lineTo(x(i), y(k.net.ms)); else g.moveTo(x(i), y(k.net.ms))
      pen = true
    })
    g.stroke()
    const last = list.at(-1)
    this.now.textContent = last ? (last.net.state === 'ok' ? t('chartNow', ms(last.net.ms)) : t('chartLost')) : ''
    const sorted = [...good].sort((a, b) => a - b)
    this.usual.textContent = sorted.length > 10 ? t('steady', ms(sorted[sorted.length >> 1])) : ''
    if (last?.net.state === 'ok') {
      g.fillStyle = color('--soil'); g.beginPath(); g.arc(x(list.length - 1), y(last.net.ms), 6, 0, 7); g.fill()
      g.fillStyle = color('--gold'); g.beginPath(); g.arc(x(list.length - 1), y(last.net.ms), 4, 0, 7); g.fill()
    }
    const at = Math.round(((this.hover * w - 44) / (w - 50)) * (span - 1)) - (span - list.length), k = this.hover < 0 ? undefined : list[at]
    this.tip.hidden = !k
    if (k) {
      g.strokeStyle = color('--soil-soft'); g.lineWidth = 1; g.beginPath(); g.moveTo(x(at), pad); g.lineTo(x(at), base); g.stroke()
      this.tip.textContent = `${clock(k.time)} · ${k.net.state === 'ok' ? ms(k.net.ms) : t('chartLost')}`
      this.tip.style.left = `${Math.min(Math.max(x(at), 80), w - 80)}px`
    }
  }
}
