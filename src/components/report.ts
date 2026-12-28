import { api, type Report } from '../services/api'
import { clock, dayName, dayOf, errorText, full, isolate, lang, ms, span, t, type Key } from '../services/i18n'
import { h } from '../utils/dom'
import { toast } from './overlay'
import { snailImage } from './snail'

const W = 1240, H = 1754, scale = 1.4, side = 80, wide = W - side * 2
const ink = '#2c1826', soft = '#6d5866', line = '#e2d8dd', plum = '#4a1c36', gold = '#ffb35c', blue = '#2f74cf', pale = '#f5f0f2', green = '#167a58'
export interface Holder { company: string; number: string }

class Page {
  canvas = h('canvas', { width: W * scale, height: H * scale })
  g = this.canvas.getContext('2d')!
  rtl = lang === 'ar'

  constructor() {
    this.g.scale(scale, scale)
    this.g.fillStyle = '#fff'
    this.g.fillRect(0, 0, W, H)
    this.g.direction = this.rtl ? 'rtl' : 'ltr'
  }

  x(x: number, width = 0) { return this.rtl ? W - x - width : x }

  text(s: string, x: number, y: number, size: number, weight = 400, color = ink, width = wide, align: CanvasTextAlign = 'start') {
    this.g.textAlign = align
    this.g.font = `${weight} ${size}px Rubik`
    this.g.fillStyle = color
    this.g.fillText(s, this.x(x), y, width)
  }

  box(x: number, y: number, width: number, height: number, color: string, r = 0) {
    this.g.fillStyle = color
    this.g.beginPath()
    this.g.roundRect(this.x(x, width), y, width, height, r)
    this.g.fill()
  }

  lines(s: string, x: number, y: number, size: number, width: number, color = ink, weight = 400): number {
    this.g.font = `${weight} ${size}px Rubik`
    let row = ''
    for (const word of s.split(' ')) {
      if (row && this.g.measureText(`${row} ${word}`).width > width) {
        this.text(row, x, y, size, weight, color)
        y += size * 1.6
        row = word
      } else row = row ? `${row} ${word}` : word
    }
    this.text(row, x, y, size, weight, color)
    return y + size * 1.6
  }
}

function bars(p: Page, y: number, height: number, values: number[], label: (i: number) => string, step: number, seen: (i: number) => boolean, numbers: boolean) {
  const most = Math.max(...values, 1), gap = values.length > 20 ? 8 : 26, w = (wide - gap * (values.length - 1)) / values.length
  p.box(side, y + height, wide, 2, line)
  values.forEach((n, i) => {
    const x = side + i * (w + gap), v = n ? Math.max(6, (n / most) * (height - 34)) : 0
    if (n) p.box(x, y + height - v, w, v, blue, Math.min(6, w / 3))
    else if (!seen(i)) p.text('–', x + w / 2, y + height - 12, 18, 400, '#a8949f', w, 'center')
    if (n && numbers) p.text(full(n), x + w / 2, y + height - v - 10, 18, 700, ink, w + gap, 'center')
    if (i % step === 0) p.text(label(i), x + w / 2, y + height + 30, 17, 400, soft, (w + gap) * step, 'center')
  })
}

export async function drawReport(r: Report, who: Holder): Promise<HTMLCanvasElement[]> {
  await Promise.all(['400 20px Rubik', '700 20px Rubik', '800 20px Rubik'].map((f) => document.fonts.load(f, 'تقرير Report 123')))
  const pages: Page[] = [], first = new Page(), range = `${dayName(dayOf(r.from))} – ${dayName(dayOf(r.to))} ${r.to.slice(0, 4)}`
  pages.push(first)
  first.box(0, 0, W, 210, plum)
  first.text(t('reTitle'), side, 96, 46, 800, '#fff', 820)
  first.text(range, side, 150, 25, 400, '#e3c0cf', 820)
  const pic = await snailImage(), g = first.g
  g.save()
  if (first.rtl) { g.translate(W, 0); g.scale(-1, 1) }
  g.drawImage(pic, W - side - 190, 26, 190, 190 * 306 / 320)
  g.restore()
  let y = 262
  const about = [who.company ? t('reFor', isolate(who.company)) : '', who.number ? t('reNumber', isolate(who.number)) : '', r.link ? t('reLink', t(r.link === 'wifi' ? 'reWifi' : r.link === 'cable' ? 'reCable' : 'reOther')) : ''].filter(Boolean)
  if (about.length) { first.text(about.join('   ·   '), side, y, 21, 400, soft); y += 44 }
  y = first.lines(t('reLead', full(r.count), span(r.seconds), span(r.watched)), side, y + 10, 27, wide, ink, 700) + 8
  const facts: [string, string][] = [[full(r.count), t('reCount')], [span(r.seconds), t('reTotal')], [span(r.longest), t('reLongest')], [r.worst ? ms(r.worst) : '–', r.normal ? t('reWorst', ms(r.normal)) : t('evWorst')]]
  const cw = (wide - 54) / 4
  facts.forEach(([value, label], i) => {
    const x = side + i * (cw + 18)
    first.box(x, y, cw, 124, pale, 14)
    first.text(value, x + 20, y + 58, 36, 800, plum, cw - 40)
    first.text(label, x + 20, y + 96, 18, 400, soft, cw - 40)
  })
  y += 160
  const proof = r.checks ? Math.floor((r.answered * 100) / r.checks) : 0
  first.box(side, y, wide, 118, '#e6f4ee', 14)
  first.box(side, y, 10, 118, green, 5)
  first.text(t(proof >= 90 ? 'reHomeFine' : 'reHome'), side + 34, y + 46, 25, 700, green, wide - 60)
  first.lines(r.checks ? t('reRouter', proof, full(r.checks), ms(Math.max(1, r.routerMS))) + (proof >= 90 ? ` ${t('reAfter')}` : '') : t('reRule'), side + 34, y + 86, 20, wide - 70)
  y += 172
  first.text(t('reByDay'), side, y, 24, 700)
  bars(first, y + 16, 190, r.days.map((d) => d.count), (i) => (r.days.length > 7 ? dayName(dayOf(r.days[i].date)) : new Date(dayOf(r.days[i].date)).toLocaleDateString(first.rtl ? 'ar-IQ' : 'en-GB', { weekday: 'long' })), r.days.length > 7 ? 5 : 1, (i) => r.days[i].watched > 0, true)
  y += 296
  first.text(t('reByHour'), side, y, 24, 700)
  bars(first, y + 16, 160, r.hours.map((x) => x.lags), (i) => clock(new Date(2026, 0, 1, i).getTime()), 3, (i) => r.hours[i].seconds > 0, true)
  y += 266
  const notes = [r.outages ? t('reOut', full(r.outages), span(r.down)) : '', t('reWhere', full(r.inside), full(r.count - r.inside)), r.others ? t('reOthers', full(r.others)) : '', t('reMethod')].filter(Boolean)
  for (const n of notes) { first.box(side, y - 12, 9, 9, gold, 5); y = first.lines(n, side + 26, y, 19, wide - 26, soft) + 4 }

  const each = 40, columns: [Key, number][] = [['reDay', 0], ['reTime', 190], ['evTime', 350], ['evWorst', 520], ['evLost', 710], ['reRouterMS', 860], ['rePlace', 1000]]
  for (let from = 0; from < r.events.length; from += each) {
    const p = new Page()
    pages.push(p)
    p.text(t('reTable'), side, 96, 30, 800, plum)
    p.text(r.cut ? t('reCut', r.events.length) : range, W - side, 96, 19, 400, soft, 560, 'end')
    p.box(side, 124, wide, 46, plum, 8)
    for (const [key, x] of columns) p.text(t(key), side + 16 + x, 154, 17, 700, '#fff', 150)
    r.events.slice(from, from + each).forEach((e, i) => {
      const top = 176 + i * 36.500, cells = [dayName(e.start), clock(e.start), span(e.seconds), e.worst ? ms(e.worst) : '–', e.lost ? full(e.lost) : '–', e.router >= 0 ? ms(Math.max(1, e.router)) : '–', t(e.detail === 'inside' ? 'reInside' : 'reBeyond')]
      if (i % 2) p.box(side, top - 2, wide, 36.500, pale, 6)
      cells.forEach((c, n) => p.text(c, side + 16 + columns[n][1], top + 23, 17, n === 2 ? 700 : 400, ink, n === 6 ? 80 : 150))
    })
  }
  pages.forEach((p, i) => {
    p.box(side, H - 78, wide, 1, line)
    p.text(t('reFooter'), side, H - 44, 17, 400, soft, 900)
    p.text(`\u2066${i + 1} / ${pages.length}\u2069`, W - side, H - 44, 17, 700, soft, 200, 'end')
  })
  return pages.map((p) => p.canvas)
}

export async function shareReport() {
  const who: Holder = { company: '', number: '' }
  let length = 7, pages: HTMLCanvasElement[] = [], current: Report | null = null, turn = 0
  const say = (e: unknown) => toast(errorText(e), undefined, true)
  const view = h('div', { class: 'report-view' })
  const note = h('p', {}, t('reText'))
  const store = h('button', { type: 'button', class: 'btn primary', disabled: true, onclick: () => void save().catch(say) }, t('reSave'))
  const paint = async () => {
    const mine = ++turn, r = current
    if (!r) return
    store.disabled = !r.count
    if (!r.count) { pages = []; view.replaceChildren(h('p', { class: 'muted' }, t(r.watched ? 'reNone' : 'reNothing'))); return }
    const next = await drawReport(r, who)
    if (mine !== turn) return
    pages = next
    for (const p of pages) p.className = 'card-image'
    view.replaceChildren(...pages)
  }
  const load = async (n: number) => {
    length = n
    for (const [i, b] of [...pick.children].entries()) b.setAttribute('aria-pressed', String([7, 30][i] === n))
    const r = await api.report(n)
    if (n !== length) return
    current = r
    await paint()
  }
  const pick = h('div', { class: 'segments' }, ...[7, 30].map((n) => h('button', { type: 'button', onclick: () => void load(n).catch(say) }, t(n === 7 ? 're7' : 're30'))))
  let wait = 0
  const field = (key: keyof Holder, label: Key) => { const input = h('input', { class: 'field', maxLength: 40, placeholder: t(label), 'aria-label': t(label), spellcheck: false, oninput: () => { who[key] = input.value.trim(); clearTimeout(wait); wait = window.setTimeout(() => void paint().catch(say), 300) } }); return input }
  const save = async () => {
    await paint()
    if (await api.saveReport(t('reSave'), `LagGo-report-${current!.from}-${current!.to}.pdf`, pages.map((p) => p.toDataURL('image/jpeg', 0.9).split(',')[1]))) { box.close(); toast(t('reSaved')) }
  }
  const box = h('dialog', { class: 'dialog share-box report-box', onclose: () => setTimeout(() => box.remove(), 260), onclick: (e: Event) => { if (e.target === box) box.close() } },
    view, h('div', { class: 'share-side' }, h('h2', {}, t('reTitle')), note, pick, field('company', 'reCompany'), field('number', 'reAccount'), h('small', { class: 'muted' }, t('reOptional')), store, h('button', { type: 'button', class: 'text-btn', onclick: () => box.close() }, t('close'))))
  await load(7)
  document.body.append(box)
  box.showModal()
  ;(pick.children[0] as HTMLElement).focus()
}
