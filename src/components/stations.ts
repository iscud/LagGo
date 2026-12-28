const ns = 'http://www.w3.org/2000/svg'
const p = (d: string, fill: string, extra = '') => `<path d="${d}" fill="${fill}" ${extra}/>`
const line = (d: string, stroke: string, width: number) => `<path d="${d}" fill="none" stroke="${stroke}" stroke-width="${width}" stroke-linecap="round" stroke-linejoin="round"/>`
const dark = '#3f2438', body = '#fff6ea', shade = '#e9d3c3'

const art = {
  pc: p('M8 34h104v68H8z', dark, 'rx="6"') + p('M15 41h90v54H15z', '#79c7c1') + line('M24 74h16l8-18 12 28 9-10h26', '#fff', 5) + p('M50 102h20v14H50z', shade) + p('M34 114h52v8H34z', dark),
  router: line('M30 76V28M90 76V28', dark, 7) + line('M46 46a20 20 0 0 1 28 0M36 34a34 34 0 0 1 48 0', '#ff7a59', 7) + `<rect x="10" y="74" width="100" height="42" rx="11" fill="${body}"/>` + p('M10 98h100v7a11 11 0 0 1-11 11H21a11 11 0 0 1-11-11z', shade) + '<circle cx="28" cy="88" r="4.500" fill="#23a276"/><circle cx="43" cy="88" r="4.500" fill="#ffb35c"/>' + p('M22 116h16v6H22zM82 116h16v6H82z', dark),
  isp: line('M60 26L32 120M60 26L88 120M40 94h40M47 70h26M53 48h14M40 94l33-24M80 94L47 70', dark, 6) + '<circle cx="60" cy="22" r="9" fill="#ff7a59"/>' + line('M40 8a24 24 0 0 0 0 28M80 8a24 24 0 0 1 0 28M27 0a38 38 0 0 0 0 44M93 0a38 38 0 0 1 0 44', '#ff7a59', 6),
  net: '<circle cx="60" cy="56" r="46" fill="#4b9bd0"/>' + p('M30 30c16-12 30-4 28 8s-14 8-14 20-18 6-26 0c0-12 4-20 12-28zM74 54c12-8 28-2 31 6-3 18-14 30-26 36-10-10-2-20-8-26s-4-12 3-16z', '#7fd0a4') + line('M60 102v16M36 120h48', dark, 7),
  game: `<rect x="22" y="14" width="76" height="106" rx="10" fill="${dark}"/><rect x="31" y="24" width="58" height="22" rx="5" fill="#ffb35c"/><rect x="31" y="54" width="58" height="22" rx="5" fill="#79c7c1"/><rect x="31" y="84" width="58" height="22" rx="5" fill="#ff7a59"/>` + line('M44 35h12M44 65h12M44 95h12M76 35h.1M76 65h.1M76 95h.1', body, 6),
}
export type Station = keyof typeof art

export function station(name: Station): SVGElement {
  const el = document.createElementNS(ns, 'svg')
  el.setAttribute('viewBox', '0 -4 120 126')
  el.setAttribute('aria-hidden', 'true')
  el.innerHTML = art[name]
  return el
}

export function hills(): SVGElement {
  const el = document.createElementNS(ns, 'svg')
  el.setAttribute('viewBox', '0 0 1200 200')
  el.setAttribute('preserveAspectRatio', 'none')
  el.setAttribute('class', 'hills')
  el.setAttribute('aria-hidden', 'true')
  el.innerHTML = '<path class="far" d="M0 110C140 30 260 20 400 90S640 150 780 70 1040 20 1200 100V200H0z"/><path class="near" d="M0 160C180 90 300 120 460 150S760 190 900 130 1100 110 1200 140V200H0z"/>'
  return el
}
