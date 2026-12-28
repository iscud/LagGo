import { api, type Week } from '../services/api'
import { dayName, dayOf, lang, ms, span, t } from '../services/i18n'
import { h } from '../utils/dom'
import { shareImage } from './card'
import { snailImage } from './snail'

type Shape = 'story' | 'wide'

async function loadPicture(src: string): Promise<HTMLImageElement | null> {
  if (!src.startsWith('data:image/png;base64,')) return null
  const i = new Image()
  i.src = src
  return i.decode().then(() => i, () => null)
}

export async function drawWeek(w: Week, shape: Shape): Promise<HTMLCanvasElement> {
  await Promise.all(['400 40px Rubik', '800 40px Rubik'].map((f) => document.fonts.load(f, 'أسبوع Week 123')))
  const tall = shape === 'story', W = tall ? 1080 : 1600, H = tall ? 1920 : 900
  const c = h('canvas', { width: W, height: H }), g = c.getContext('2d')!, rtl = lang === 'ar', weekday = (i: number) => { const d = new Date(dayOf(w.from)); d.setDate(d.getDate() + i); return d.toLocaleDateString(rtl ? 'ar-IQ' : 'en-GB', { weekday: 'short' }) }
  g.direction = rtl ? 'rtl' : 'ltr'
  const px = (x: number, width = 0) => (rtl ? W - x - width : x)
  const text = (s: string, x: number, y: number, size: number, weight = 700, color = '#fff', width = 900, align: CanvasTextAlign = 'start') => { g.textAlign = align; g.font = `${weight} ${size}px Rubik`; g.fillStyle = color; g.fillText(s, px(x), y, width) }
  const box = (x: number, y: number, width: number, height: number, r: number, color: string) => { g.fillStyle = color; g.beginPath(); g.roundRect(px(x, width), y, width, height, r); g.fill() }
  g.fillStyle = '#b9dfe0'; g.fillRect(0, 0, W, H)
  const land = tall ? 720 : 330
  const hill = (color: string, y: number, a: number) => { g.fillStyle = color; g.beginPath(); g.moveTo(0, y); g.bezierCurveTo(W * 0.25, y - a, W * 0.4, y + a * 0.7, W * 0.62, y - a * 0.3); g.bezierCurveTo(W * 0.8, y - a, W * 0.9, y, W, y - a * 0.4); g.lineTo(W, H); g.lineTo(0, H); g.fill() }
  g.fillStyle = '#ffd36b'; g.beginPath(); g.arc(px(tall ? 900 : 1040), tall ? 190 : 110, tall ? 74 : 56, 0, 7); g.fill()
  hill('#9acdbf', land - 40, 90); hill('#6fb49b', land + 20, 60)
  g.fillStyle = '#4a1c36'; g.fillRect(0, land + 70, W, H)
  const ink = '#2c1826', soft = '#dcbccb', gold = '#ffb35c'
  text(t('wkTitle'), 80, tall ? 170 : 90, tall ? 48 : 38, 700, ink)
  text(span(w.seconds), 80, tall ? 310 : 200, tall ? 118 : 100, 800, ink, tall ? 760 : 860)
  text(`${dayName(dayOf(w.from))} – ${dayName(dayOf(w.to))}`, 80, tall ? 380 : 256, tall ? 38 : 34, 400, ink)
  const pic = await snailImage(), pw = tall ? 440 : 330, ph = pw * 306 / 320
  const sx = tall ? 560 : 1130, sy = land + 82 - ph * 0.975
  g.save()
  if (rtl) { g.translate(W, 0); g.scale(-1, 1) }
  g.drawImage(pic, sx, sy, pw, ph)
  g.restore()
  const cols = tall ? 2 : 4, cw = tall ? 440 : 344, facts: [string, string][] = [[`\u2066${w.steady}%\u2069`, t('steadyNow')], [w.fps ? String(w.fps) : '–', t('wkFPS')], [w.ping ? ms(w.ping) : '–', t('ovPing')], [w.best ? new Date(dayOf(w.best)).toLocaleDateString(rtl ? 'ar-IQ' : 'en-GB', { weekday: 'long' }) : '–', t('wkBest')]]
  const fy = land + (tall ? 170 : 140)
  facts.forEach(([v, l], i) => { const x = 80 + (i % cols) * (cw + 20), y = fy + Math.floor(i / cols) * 170; text(v, x, y + 40, tall ? 68 : 54, 800, '#fff', cw); text(l, x, y + 90, tall ? 34 : 28, 400, soft, cw) })
  const gy = fy + (tall ? 370 : 160)
  const images = await Promise.all(w.games.map((x) => loadPicture(x.icon)))
  text(t('wkGames'), 80, gy, tall ? 36 : 28, 400, soft)
  w.games.forEach((x, i) => {
    const y = gy + (tall ? 34 : 22) + i * (tall ? 118 : 62), s = tall ? 92 : 50, im = images[i], left = px(80, s)
    g.save(); g.beginPath(); g.roundRect(left, y, s, s, s / 4); g.clip(); g.fillStyle = '#6b3451'; g.fillRect(left, y, s, s); if (im) g.drawImage(im, left, y, s, s); g.restore()
    text(x.name, 80 + s + 24, y + s * 0.64, tall ? 42 : 30, 700, '#fff', tall ? 520 : 440)
    text(span(x.seconds), tall ? 1000 : 780, y + s * 0.64, tall ? 34 : 26, 400, soft, 260, 'end')
  })
  const by = tall ? H - 160 : H - 100, most = Math.max(...w.days, 1), bx = tall ? 80 : 880, bw = tall ? 92 : 62, gap = tall ? 46 : 30, bh = tall ? 95 : 120
  w.days.forEach((n, i) => {
    const x = bx + i * (bw + gap), v = n ? Math.max(8, (n / most) * bh) : 4
    box(x, by - v, bw, v, 8, n === most && n ? gold : '#8c5a76')
    text(weekday(i), x + bw / 2, by + (tall ? 44 : 34), tall ? 26 : 22, 400, soft, bw + gap - 6, 'center')
  })
  g.direction = 'ltr'
  g.textAlign = 'center'; g.font = `800 ${tall ? 46 : 34}px Rubik`; g.fillStyle = gold
  g.fillText('LagGo', W / 2, H - (tall ? 40 : 16))
  return c
}

export async function shareWeek() {
  const w = await api.week()
  if (w.seconds < 60) throw new Error('no_week')
  const shapes: [Shape, string][] = [['story', 'TikTok'], ['wide', 'Discord']]
  const show = async (shape: Shape) => {
    const pick = h('div', { class: 'segments' }, ...shapes.map(([id, name]) => h('button', { type: 'button', 'aria-pressed': String(id === shape), onclick: () => { close(); void show(id) } }, name)))
    const close = shareImage(await drawWeek(w, shape), `LagGo-week-${w.to}-${shape}.png`, t('wkCard'), t('cardText'), pick)
  }
  await show('story')
}
