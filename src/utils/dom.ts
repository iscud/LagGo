type Child = Node | string | null | false | undefined
type Props = Record<string, unknown>

export function h<K extends keyof HTMLElementTagNameMap>(tag: K, props: Props = {}, ...children: Child[]): HTMLElementTagNameMap[K] {
  const el = document.createElement(tag)
  for (const [k, v] of Object.entries(props)) {
    if (v === undefined || v === null || v === false) continue
    if (k.startsWith('on')) el.addEventListener(k.slice(2), v as EventListener)
    else if (k === 'class') el.className = v as string
    else if (k in el && !k.startsWith('aria')) (el as unknown as Props)[k] = v
    else el.setAttribute(k, v === true ? '' : String(v))
  }
  el.append(...children.filter((c): c is Node | string => c !== null && c !== undefined && c !== false))
  return el
}

const paths = {
  home: 'M3 12h4l3-8 4 16 3-8h4',
  settings: 'M4 7h9M17 7h3M4 17h3M11 17h9M15 4.500v5M9 14.500v5',
  sun: 'M12 16a4 4 0 100-8 4 4 0 000 8zM12 2v2M12 20v2M2 12h2M20 12h2M5 5l1.400 1.400M17.600 17.600L19 19M5 19l1.400-1.400M17.600 6.400L19 5',
  moon: 'M20 14.500A8.500 8.500 0 119.500 4a7 7 0 0010.500 10.500z',
  tick: 'M5 12.500l4.500 4.500L19 7.500',
  close: 'M6 6l12 12M18 6L6 18',
  power: 'M12 4v8M7 6.500a7.500 7.500 0 1010 0',
  next: 'M9 5l7 7-7 7',
  share: 'M12 15V3.500M7.500 8L12 3.500 16.500 8M5 13v7h14v-7',
  alert: 'M12 4l9 16H3zM12 10v4.500M12 17.300v.1',
  hand: 'M12 21a9 9 0 100-18 9 9 0 000 18zM12 7.500v5.500M12 16.300v.1',
  pc: 'M3.500 5h17v11h-17zM9 20h6M12 16v4',
  router: 'M3.500 14h17v6h-17zM7 17v.1M10.500 17v.1M17 14V9M14 7.500a4.200 4.200 0 016 0M12 5a7.400 7.400 0 0110 0',
  isp: 'M12 9v12M8.500 21h7M12 9a1.500 1.500 0 100-3 1.500 1.500 0 000 3zM8 11.500a5.600 5.600 0 010-8M16 11.500a5.600 5.600 0 000-8',
  net: 'M12 21a9 9 0 100-18 9 9 0 000 18zM3 12h18M12 3c5 5 5 13 0 18M12 3c-5 5-5 13 0 18',
  game: 'M7.500 7h9a5 5 0 014.800 6.300l-1 3.500a2.300 2.300 0 01-4 .8L14.500 15.500h-5l-1.800 2.100a2.300 2.300 0 01-4-.8l-1-3.500A5 5 0 017.500 7zM8 10v3M6.500 11.500h3M16 10.500v.1M17.500 12.500v.1',
  load: 'M8 4v14M4 14l4 4 4-4M16 20V6M12.500 9.500L16 6l3.500 3.500',
  chip: 'M7 7h10v10H7zM10 3.500V7M14 3.500V7M10 17v3.500M14 17v3.500M3.500 10H7M3.500 14H7M17 10h3.500M17 14h3.500',
  card: 'M3.500 6.500h17v9h-17zM3.500 3.500v17M7 15.500v3M11 15.500v3M15 13.500a2.500 2.500 0 100-5 2.500 2.500 0 000 5z',
  memory: 'M3 8h18v8H3zM7 8v4M11 8v4M15 8v4M6 16v2.500M10 16v2.500M14 16v2.500M18 16v2.500',
  board: 'M4 4h16v16H4zM8 8h5v5H8zM16 8v5M8 16.500h8',
  disk: 'M4 5h16v14H4zM4 14h16M16.500 16.500v.1',
  window: 'M4 5h16v14H4zM4 9.500h16M12 9.500V19M4 14.200h16',
  copy: 'M9 9h11v11H9zM5 15H4V4h11v1',
  unknown: 'M9 9a3 3 0 116 0c0 2-3 2.300-3 4.500M12 17v.1M12 21a9 9 0 100-18 9 9 0 000 18z',
} as const
export type Icon = keyof typeof paths

export function icon(name: Icon, flip = false): SVGSVGElement {
  const ns = 'http://www.w3.org/2000/svg'
  const svg = document.createElementNS(ns, 'svg')
  svg.setAttribute('viewBox', '0 0 24 24')
  svg.setAttribute('class', flip ? 'icon flip' : 'icon')
  svg.setAttribute('aria-hidden', 'true')
  const p = document.createElementNS(ns, 'path')
  p.setAttribute('d', paths[name])
  svg.append(p)
  return svg
}

export const iconButton = (name: Icon, label: string, onclick: (e: MouseEvent) => void, props: Props = {}, flip = false) =>
  h('button', { type: 'button', class: 'icon-btn', title: label, 'aria-label': label, onclick, ...props }, icon(name, flip))
