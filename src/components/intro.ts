import { api } from '../services/api'
import { t } from '../services/i18n'
import { h } from '../utils/dom'
import { logo } from './snail'
import { hills } from './stations'

const ns = 'http://www.w3.org/2000/svg'
const calm = matchMedia('(prefers-reduced-motion: reduce)')
let open = false

function line(): SVGSVGElement {
  const el = document.createElementNS(ns, 'svg'), path = document.createElementNS(ns, 'path')
  el.setAttribute('viewBox', '0 0 1200 120')
  el.setAttribute('preserveAspectRatio', 'none')
  el.setAttribute('class', 'intro-line')
  path.setAttribute('d', 'M-10 74H250l16-22 20 40 18-74 24 92 18-36H560l14-16 16 30 14-14H830l18-44 22 78 18-34H1210')
  path.setAttribute('pathLength', '1')
  path.setAttribute('stroke-dasharray', '1')
  el.append(path)
  return el
}

export async function intro(): Promise<void> {
  if (calm.matches || open) return
  open = true
  await Promise.race([api.introSound(true).catch(() => undefined), new Promise((r) => setTimeout(r, 200))])
  const mark = logo(), snail = mark.querySelector('.snail')!, words = [...mark.querySelectorAll('.logo-word')], stalks = mark.querySelector('.stalks')!
  const trail = line(), day = h('div', { class: 'intro-day' }), land = h('div', { class: 'intro-land' }, hills() as unknown as HTMLElement, h('i', {}))
  const title = h('p', {}, t('abTag')), maker = h('small', {}, t('abMade', 'iscud')), text = h('div', { class: 'intro-text' }, title, maker)
  const root = h('div', { class: 'intro', 'aria-hidden': 'true' }, day, land, trail as unknown as HTMLElement, mark as unknown as HTMLElement, text)
  document.body.append(root)
  const box = mark.getBoundingClientRect(), away = -(box.right / box.width) * 820
  const soft = 'cubic-bezier(.22, .8, .24, 1)', fill = 'both' as const
  for (const w of words) { w.setAttribute('pathLength', '1'); w.setAttribute('stroke-dasharray', '1') }
  land.animate([{ transform: 'translateY(100%)' }, { transform: 'none' }], { duration: 620, easing: soft, fill })
  trail.firstElementChild!.animate([{ strokeDashoffset: 1 }, { strokeDashoffset: 0 }], { duration: 1150, delay: 180, easing: 'cubic-bezier(.4, 0, .3, 1)', fill })
  trail.animate([{ opacity: 1 }, { opacity: 0 }], { duration: 420, delay: 1500, fill })
  snail.animate([{ translate: `${away}px 16px` }, { translate: '0 16px' }], { duration: 1150, delay: 120, easing: 'cubic-bezier(.3, .1, .2, 1)', fill })
  snail.animate([{ scale: '1 1' }, { scale: '1.06 1' }, { scale: '1 1' }], { duration: 290, iterations: 4, delay: 120 })
  stalks.animate([{ transform: 'rotate(0)' }, { transform: 'rotate(11deg)' }, { transform: 'rotate(-6deg)' }, { transform: 'rotate(0)' }], { duration: 620, delay: 1300, easing: 'ease-in-out' })
  day.animate([{ clipPath: 'circle(0 at 50% 30%)' }, { clipPath: 'circle(125% at 50% 30%)' }], { duration: 900, delay: 820, easing: 'cubic-bezier(.4, 0, .2, 1)', fill })
  words.forEach((w, i) => w.animate([{ strokeDashoffset: 1, opacity: 0 }, { opacity: 1, offset: .08 }, { strokeDashoffset: 0, opacity: 1 }], { duration: 620, delay: 980 + i * 170, easing: soft, fill }))
  title.animate([{ opacity: 0, transform: 'translateY(16px)' }, { opacity: 1, transform: 'none' }], { duration: 420, delay: 1380, easing: soft, fill })
  maker.animate([{ opacity: 0 }, { opacity: 1 }], { duration: 420, delay: 1560, fill })
  await new Promise<void>((done) => {
    const end = (e?: Event) => { if (e) void api.introSound(false).catch(() => undefined); clearTimeout(timer); removeEventListener('keydown', end); root.removeEventListener('pointerdown', end); done() }
    const timer = setTimeout(() => end(), 2350)
    addEventListener('keydown', end)
    root.addEventListener('pointerdown', end)
  })
  root.style.pointerEvents = 'none'
  const home = document.querySelector<HTMLElement>('header .logo')
  const to = home?.getBoundingClientRect(), from = mark.getBoundingClientRect(), quick = { duration: 480, easing: 'cubic-bezier(.4, 0, .2, 1)', fill }
  for (const el of [day, land, trail, text]) el.animate([{}, { opacity: 0 }], { ...quick, duration: 340 })
  root.animate([{}, { backgroundColor: 'transparent' }], { ...quick, duration: 340 })
  if (home && to?.width) {
    home.style.visibility = 'hidden'
    await mark.animate([{ transform: 'none' }, { transform: `translate(${to.x - from.x}px, ${to.y - from.y}px) scale(${to.width / from.width})` }], quick).finished.catch(() => undefined)
    home.style.visibility = ''
  }
  root.remove()
  open = false
}
