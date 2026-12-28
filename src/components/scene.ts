import type { Live, Reading, Tick } from '../services/api'
import { explain, headline, ms, rate, t } from '../services/i18n'
import { h, icon } from '../utils/dom'
import { Chart } from './chart'
import { NowPlaying, picture, titleOf } from './playing'
import { snail } from './snail'
import { hills, station, type Station } from './stations'

const names: Station[] = ['pc', 'router', 'isp', 'net', 'game']

export class Scene {
  root: HTMLElement
  private title = h('h1', { 'aria-live': 'polite' })
  private text = h('p', {})
  private pet = snail('asleep')
  private walker = h('div', { class: 'walker' }, this.pet as unknown as HTMLElement)
  private row: HTMLElement
  private stops: { root: HTMLElement; name: HTMLElement; value: HTMLElement }[]
  private cables: HTMLElement[]
  private chart: Chart
  private slow = h('div', { class: 'slow', hidden: true }, icon('alert'), h('p', {}, h('b', {}, t('slowTitle')), ' ', t('slowText')))
  private now: NowPlaying
  private sign = h('span', { class: 'board', hidden: true })
  private signed = ''
  private at = 0
  private held: { text: string; time: number }[] = []
  private rest = 0

  constructor(recent: Tick[], bar: HTMLElement, felt: () => void, server: () => void, pick: () => void, wants: () => boolean, share: () => void) {
    this.now = new NowPlaying(pick, wants, share)
    const labels = [t('nodePc'), t('nodeRouter'), t('nodeIsp'), t('nodeNet'), t('nodeGame')]
    this.stops = names.map((id, i) => {
      const name = h('span', {}, labels[i]), value = h('b', {}, '…')
      const inner = [h('span', { class: 'building' }, station(id) as unknown as HTMLElement), h('span', { class: 'sign' }, name, value)]
      return { name, value, root: id === 'game' ? h('button', { type: 'button', class: 'stop', title: t('server'), onclick: server }, ...inner) : h('div', { class: 'stop' }, ...inner) }
    })
    this.stops[4].root.querySelector('.building')!.append(this.sign)
    this.cables = names.slice(1).map((_, i) => { const c = h('i', { class: 'cable' }, h('i', {})); c.style.setProperty('--n', String(i)); return c })
    this.row = h('div', { class: 'stops' }, hills() as unknown as HTMLElement, ...this.stops.map((s) => s.root), ...this.cables, this.walker)
    this.chart = new Chart(recent)
    this.root = h('section', { class: 'scene' }, bar,
      h('div', { class: 'verdict' }, this.title, this.text, h('div', { class: 'verdict-act' }, h('button', { type: 'button', class: 'btn primary big', onclick: felt }, t('feltButton')), h('small', {}, t('feltHint')))),
      this.row, h('div', { class: 'soil' }, this.slow, h('div', { class: 'soil-row' }, this.now.root, this.chart.root)))
    new ResizeObserver(() => this.place(false)).observe(this.row)
  }

  settle() { this.place(false); this.chart.draw() }

  private place(walk: boolean) {
    const box = this.row.getBoundingClientRect(), stop = this.stops[this.at].root.getBoundingClientRect()
    if (!box.width) return
    const rtl = document.documentElement.dir === 'rtl', half = this.walker.offsetWidth / 2, beside = this.stops[0].root.querySelector<HTMLElement>('.building')!.offsetWidth * 0.44 + half * 0.86
    const middle = stop.x + stop.width / 2 - box.x + (rtl ? beside : -beside)
    this.walker.style.transitionDuration = walk ? '' : '0s'
    this.walker.style.transform = `translateX(${Math.min(Math.max(middle - half, 4), box.width - half * 2 - 4)}px)`
  }

  update(live: Live, fresh: boolean) {
    this.now.update(live)
    const p = live.playing, title = p ? titleOf(p.id, () => { this.signed = '' }) : undefined, mark = p && title?.icon ? `${p.id}/${title.icon.length}` : ''
    if (mark !== this.signed) { this.signed = mark; this.sign.hidden = !mark; this.sign.replaceChildren(...(mark ? [picture(title!.icon, 'board-pic')] : [])) }
    const k = live.tick, e = live.event, off = live.status === 'offline', early = live.status === 'starting', trouble = !!e || off
    const heading = live.testing ? t('testingTitle') : off ? t('offline') : live.playing?.loading && !e ? t('loadingTitle') : e ? headline(e) : early ? t('starting') : t('good')
    const text = live.testing ? t('testingText') : off ? t('offlineText') : live.playing?.loading && !e ? t('loadingText') : e ? explain(e, 'a') : early ? t('startingText') : t('goodText')
    if (this.title.textContent !== heading) this.title.textContent = heading
    if (this.text.textContent !== text) this.text.textContent = text
    const read = (i: number, r: Reading) => {
      if (r.state === 'ok') { this.held[i] = { text: ms(r.ms), time: k.time }; return this.held[i].text }
      const old = this.held[i]
      if (old && k.time - old.time < 8000 && !e) return old.text
      return r.state === 'lost' ? t('lost') : t('silent')
    }
    const reach = live.playing?.reach
    const far = () => {
      if (k.frozen) return t('frozen')
      if (reach === 'menu' && !live.server) return t('inMenu')
      if (!live.server) return t('noServer')
      if (k.game.state === 'ok') return read(4, k.game)
      if (reach === 'joining') return t('joining')
      if (reach === 'linked') return t('linked')
      if (live.via === 'finding') return t('finding')
      return live.via === 'missing' || live.via === 'silent' ? t('unread') : read(4, k.game)
    }
    const values = [e?.cause === 'load' ? rate(e.detail === 'up' ? k.up : k.down) : t('cpu', `\u2066${k.cpu}%\u2069`), read(1, k.router), read(2, k.isp), read(3, k.net), far()]
    const quiet = [false, k.router.state === 'off', k.isp.state === 'off', k.net.state === 'off', reach !== 'linked' && (!live.server || k.game.state === 'off')]
    const waiting = early && !k.time
    let blame = -1
    if (e?.cause === 'home' || off) blame = 1
    else if (e?.cause === 'isp') blame = e.detail === 'inside' ? 2 : 3
    else if (e?.cause === 'server') blame = 4
    else if (e?.cause === 'pc' || e?.cause === 'load') blame = 0
    this.stops.forEach((s, i) => {
      s.value.textContent = waiting ? '…' : values[i]
      s.root.classList.toggle('quiet', !waiting && quiet[i])
      s.root.classList.toggle('bad', i === blame)
    })
    this.stops[4].name.textContent = live.server && live.via === 'route' && k.game.state === 'ok' ? t('pathTo') : t('nodeGame')
    this.stops[4].value.title = live.via === 'own' ? t('ownPing') : ''
    this.cables.forEach((c, i) => {
      c.classList.toggle('bad', i + 1 === blame || (e?.cause === 'load' && i === 0))
      c.classList.toggle('on', !waiting && k.connected && (blame < 1 || i + 1 < blame) && !(i === 3 && quiet[4]))
    })
    this.root.classList.toggle('trouble', trouble)
    this.slow.hidden = !live.slow
    const to = Math.max(0, blame)
    if (to !== this.at) {
      this.at = to
      this.walker.classList.add('walking')
      clearTimeout(this.rest)
      this.rest = window.setTimeout(() => this.walker.classList.remove('walking'), 1900)
      this.place(true)
    }
    this.pet.setAttribute('class', `snail ${trouble || this.walker.classList.contains('walking') ? 'awake' : 'asleep'}`)
    if (fresh) {
      this.chart.add(k)
      if (document.hasFocus()) this.root.querySelectorAll('.cable.on > i').forEach((el, i) => el.animate([{ transform: 'translateX(-40px)' }, { transform: `translateX(${(el.parentElement as HTMLElement).offsetWidth}px)` }], { duration: 700, delay: i * 60, easing: 'ease-in-out', direction: document.documentElement.dir === 'rtl' ? 'reverse' : 'normal' }))
    }
  }
}
