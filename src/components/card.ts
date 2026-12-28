import { api, type Day } from '../services/api'
import { dayName, dayOf, errorText, lang, span, t } from '../services/i18n'
import { h } from '../utils/dom'
import { causeIcon, tally } from './causes'
import { icon } from '../utils/dom'
import { toast } from './overlay'
import { snailImage } from './snail'

const colors = { isp: '#4b8fe6', home: '#23a276', server: '#e0a020', load: '#9a7be0', pc: '#e66767', unknown: '#b99aa6' }

export async function drawCard(day: Day, today: boolean): Promise<HTMLCanvasElement> {
  await Promise.all(['400 40px Rubik', '700 40px Rubik'].map((f) => document.fonts.load(f, 'لاك Lag 123')))
  const c = h('canvas', { width: 1080, height: 1350 }), g = c.getContext('2d')!, rtl = lang === 'ar'
  const start = rtl ? 990 : 90, end = rtl ? 90 : 990, dir = rtl ? -1 : 1
  g.direction = rtl ? 'rtl' : 'ltr'
  g.textAlign = 'start'
  g.fillStyle = '#4a1a35'; g.fillRect(0, 0, 1080, 1350)
  const text = (s: string, x: number, y: number, size: number, weight = 700, color = '#fff', width = 900) => { g.font = `${weight} ${size}px Rubik`; g.fillStyle = color; g.fillText(s, x, y, width) }
  const sum = tally(day.events), pic = await snailImage()
  g.drawImage(pic, rtl ? 70 : 590, -36, 420, 402)
  if (!day.events.length) {
    text(t('cardClean'), start, 640, 110)
  } else {
    text(String(day.events.length), start, 310, 260, 800, '#ffb35c', 460)
    text(today ? t('cardLags') : t('cardLagsOn', dayName(dayOf(day.date))), start, 450, 62)
    text(`${t('cardFirst')}:`, start, 560, 44, 400, '#e3c0cf')
    const top = sum[0]
    text(t(`c.${top.cause}`), start, 652, 88)
    const most = Math.max(...sum.map((s) => s.count))
    sum.slice(0, 5).forEach((s, i) => {
      const y = 730 + i * 100
      g.fillStyle = colors[s.cause]
      g.beginPath(); g.arc(start + dir * 30, y + 30, 30, 0, 7); g.fill()
      const p = icon(causeIcon[s.cause]).querySelector('path')!.getAttribute('d')!
      g.save(); g.translate(start + dir * 30 - 18, y + 12); g.scale(1.5, 1.5); g.strokeStyle = '#fff'; g.lineWidth = 1.9; g.lineCap = g.lineJoin = 'round'; g.stroke(new Path2D(p)); g.restore()
      text(t(`c.${s.cause}`), start + dir * 84, y + 26, 36, 500)
      const full = 720, w = Math.max(14, (s.count / most) * full), x = start + dir * 84
      g.fillStyle = 'rgb(255 255 255 / .14)'; g.beginPath(); g.roundRect(rtl ? x - full : x, y + 42, full, 16, 8); g.fill()
      g.fillStyle = colors[s.cause]; g.beginPath(); g.roundRect(rtl ? x - w : x, y + 42, w, 16, 8); g.fill()
      g.textAlign = 'end'; text(String(s.count), end, y + 58, 48); g.textAlign = 'start'
    })
  }
  text(t('cardWatched', span(day.seconds)), start, 1282, 36, 400, '#e3c0cf', 620)
  g.textAlign = 'end'
  text('LagGo', end, 1282, 50, 800, '#ffb35c')
  return c
}

export const shareDay = async (day: Day, today: boolean) => void shareImage(await drawCard(day, today), `LagGo-${day.date}.png`, t('cardTitle'), t('cardText'))

export function shareImage(canvas: HTMLCanvasElement, file: string, title: string, about: string, extra: HTMLElement | null = null): () => void {
  const blob = () => new Promise<Blob>((ok, no) => canvas.toBlob((b) => (b ? ok(b) : no(new Error('failed'))), 'image/png'))
  const say = (e: unknown) => toast(errorText(e), undefined, true)
  const save = async () => {
    if (await api.saveCard(t('cardSave'), file, canvas.toDataURL('image/png').split(',')[1])) { box.close(); toast(t('cardSaved')) }
  }
  const copy = async () => {
    await navigator.clipboard.write([new ClipboardItem({ 'image/png': blob() })])
    box.close()
    toast(t('cardCopied'))
  }
  canvas.className = `card-image ${canvas.width > canvas.height ? 'wide' : ''}`
  const box = h('dialog', { class: `dialog share-box ${canvas.width > canvas.height ? 'wide' : ''}`, onclose: () => setTimeout(() => box.remove(), 260), onclick: (e: Event) => { if (e.target === box) box.close() } },
    canvas, h('div', { class: 'share-side' }, h('h2', {}, title), h('p', {}, about), extra,
      h('button', { type: 'button', class: 'btn primary', onclick: () => void copy().catch(say) }, t('cardCopy')), h('button', { type: 'button', class: 'btn', onclick: () => void save().catch(say) }, t('cardSave')), h('button', { type: 'button', class: 'text-btn', onclick: () => box.close() }, t('close'))))
  document.body.append(box)
  box.showModal()
  return () => box.close()
}
