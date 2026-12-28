import type { Hat, Shell } from '../services/api'
import { hats } from './hats'

const ns = 'http://www.w3.org/2000/svg'

function make(tag: string, attrs: Record<string, string | number>, ...children: SVGElement[]): SVGElement {
  const el = document.createElementNS(ns, tag) as SVGElement
  for (const [k, v] of Object.entries(attrs)) el.setAttribute(k, String(v))
  el.append(...children)
  return el
}

let shell = ['#ff7a59', '#b63f2c']
export const shells: Record<Shell, string[]> = { coral: ['#ff7a59', '#b63f2c'], mint: ['#4cc7a0', '#1f7a62'], violet: ['#a88bf0', '#5f41ad'], blue: ['#5aa9f0', '#2460a5'], gold: ['#ffc04d', '#b06c12'], rose: ['#ff8fb3', '#b83a6d'], night: ['#5868a6', '#232b52'], lime: ['#a9cf4a', '#5c7d18'], snow: ['#e9eef5', '#8296b4'] }
export const freeShells: Shell[] = ['coral', 'mint', 'violet', 'blue', 'gold']
let hat: Hat = ''
export const setHat = (name: Hat) => { hat = name in hats ? name : '' }
export const setShell = (name: Shell) => { shell = shells[name] ?? shells.coral }

const line = { fill: 'none', stroke: '#4a1a35', 'stroke-width': 9, 'stroke-linecap': 'round', 'stroke-linejoin': 'round' }
const art = (paint = shell, wear: Hat = hat) => [
  make('g', { class: 'stalks' },
    make('path', { d: 'M98 -14L88 -62M124 -14L138 -60', fill: 'none', stroke: '#ffd9b0', 'stroke-width': 13, 'stroke-linecap': 'round' }),
    make('g', { class: 'awake' }, make('circle', { cx: 87, cy: -70, r: 17, fill: '#fff' }), make('circle', { cx: 139, cy: -68, r: 17, fill: '#fff' }), make('circle', { cx: 91, cy: -68, r: 8, fill: '#4a1a35' }), make('circle', { cx: 143, cy: -66, r: 8, fill: '#4a1a35' })),
    make('g', { class: 'asleep' }, make('circle', { cx: 87, cy: -70, r: 17, fill: '#ffd9b0' }), make('circle', { cx: 139, cy: -68, r: 17, fill: '#ffd9b0' }), make('path', { ...line, 'stroke-width': 6, d: 'M78 -69q9 8 18 0M130 -67q9 8 18 0' }))),
  make('path', { d: 'M-150 104C-120 104 -108 74 -70 74H66C84 74 80 40 82 8C84 -30 142 -32 144 6C146 62 128 104 88 104Z', fill: '#ffd9b0' }),
  make('path', { ...line, 'stroke-width': 6, d: 'M112 26q10 9 20 -1' }),
  make('circle', { cx: -18, cy: 2, r: 88, fill: paint[0] }),
  make('path', { d: 'M-18 2a12 12 0 0 1 24 0a25 25 0 0 1 -50 0a38 38 0 0 1 76 0a51 51 0 0 1 -92 30', fill: 'none', stroke: paint[1], 'stroke-width': 14, 'stroke-linecap': 'round' }),
  ...(wear ? hats[wear].map(([d, fill]) => make('path', { d, fill, class: 'hat' })) : []),
]

export const model = (name: Shell, wear: Hat) => make('svg', { viewBox: '-158 -194 320 306', class: 'snail awake', 'aria-hidden': 'true' }, ...art(shells[name], wear))

export const snail = (state: 'awake' | 'asleep' = 'asleep') => make('svg', { viewBox: '-158 -98 320 210', class: `snail ${state}`, 'aria-hidden': 'true' }, ...art())

export const logo = () => make('svg', { viewBox: '96 366 820 292', class: 'logo is-awake', role: 'img', 'aria-label': 'LagGo' },
  make('g', { transform: 'translate(272 514) scale(1.06)', class: 'snail awake' }, ...art()),
  make('path', { class: 'logo-word', d: 'M659.5 437.5A66 104 0 1 0 678 524H626' }),
  make('ellipse', { class: 'logo-word', cx: 828, cy: 512, rx: 66, ry: 104 }))

export function snailImage(): Promise<HTMLImageElement> {
  const el = snail('awake')
  el.setAttribute('xmlns', ns)
  el.setAttribute('width', '960')
  el.setAttribute('height', '918')
  el.setAttribute('viewBox', '-158 -194 320 306')
  el.querySelector('.asleep')?.remove()
  const img = new Image()
  img.src = `data:image/svg+xml;charset=utf-8,${encodeURIComponent(el.outerHTML)}`
  return img.decode().then(() => img)
}
