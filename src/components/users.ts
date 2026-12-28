import { api, type Live, type NetUser } from '../services/api'
import { errorText, isolate, rate, t } from '../services/i18n'
import { h, icon } from '../utils/dom'
import { toast } from './overlay'
import { picture } from './playing'

const say = (e: unknown) => toast(errorText(e), undefined, true)
export const userName = (name: string) => (name === 'windows' ? t('usWindows') : isolate(name))

interface Row { root: HTMLElement; bar: HTMLElement; down: HTMLElement; up: HTMLElement; share: HTMLElement }

export class NetUsers {
  root: HTMLElement
  private list = h('div', { class: 'users-list' })
  private empty = h('p', { class: 'muted' })
  private rows = new Map<string, Row>()

  constructor() {
    this.root = h('section', { class: 'users' }, h('h3', {}, t('usTitle')), this.list, this.empty)
  }

  private row(u: NetUser): Row {
    const bar = h('i', {}), down = h('span', {}), up = h('span', {}), share = h('b', { class: 'user-share' })
    const system = u.exe === 'windows'
    const root = h('div', { class: 'user' }, system ? h('span', { class: 'pick-pic blank' }, icon('window')) : picture(u.icon, 'pick-pic'),
      h('span', { class: 'user-main' }, h('span', { class: 'user-name' }, h('b', {}, system ? t('usWindows') : h('bdi', {}, u.name)), system ? h('small', {}, t('usWindowsHint')) : null), h('span', { class: 'user-bar' }, bar)),
      h('small', { class: 'user-speed' }, down, up), share,
      u.exe === 'laggo.exe' ? h('span', {}) : h('button', { type: 'button', class: 'btn', onclick: () => void api.openUser(u.exe).catch(say) }, t('usOpen')))
    return { root, bar, down, up, share }
  }

  update(live: Live) {
    const list = live.users.filter((u) => u.down + u.up >= 20_000).slice(0, 3)
    this.empty.hidden = list.length > 0
    this.empty.textContent = t(live.sees ? 'usQuiet' : 'usBlind')
    for (const [exe, row] of this.rows) if (!list.some((u) => u.exe === exe)) { row.root.remove(); this.rows.delete(exe) }
    list.forEach((u, i) => {
      let row = this.rows.get(u.exe)
      if (!row) this.rows.set(u.exe, (row = this.row(u)))
      if (this.list.children[i] !== row.root) this.list.insertBefore(row.root, this.list.children[i] ?? null)
      const mostly = u.down >= u.up, part = mostly ? u.downShare : u.upShare
      row.bar.style.width = `${part}%`
      row.down.textContent = `↓ ${rate(u.down)}`
      row.up.textContent = `↑ ${rate(u.up)}`
      row.share.textContent = `\u2066${part}%\u2069`
      row.share.title = t(mostly ? 'usOfDown' : 'usOfUp', part)
      row.root.classList.toggle('heavy', part >= 50 && Math.max(u.down, u.up) >= 300_000)
    })
  }
}
