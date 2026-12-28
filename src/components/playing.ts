import { api, type Live, type Title } from '../services/api'
import { errorText, ms, span, t } from '../services/i18n'
import { h, icon } from '../utils/dom'
import { toast } from './overlay'

const say = (e: unknown) => toast(errorText(e), undefined, true)
let titles: Record<string, Title> = {}
let asked = 0

export function titleOf(id: string, refresh: () => void): Title | undefined {
  const one = titles[id]
  if (!one?.icon && Date.now() - asked > 4000) {
    asked = Date.now()
    void api.titles().then((all) => { titles = all; if (all[id]?.icon) refresh() }).catch(say)
  }
  return one
}

export const picture = (src: string | undefined, cls = 'game-pic') => src?.startsWith('data:image/png;base64,') ? h('img', { class: cls, src, alt: '' }) : h('span', { class: `${cls} blank` }, icon('game'))
export const steady = (seconds: number, lag: number) => (seconds ? Math.max(0, Math.round(100 - (lag * 100) / seconds)) : 100)

export class NowPlaying {
  root: HTMLElement
  private pic = h('span', { class: 'pic-box' })
  private small = h('small', {}, t('playing'))
  private name = h('b', { class: 'game-name' })
  private meta = h('small', {})
  private data = h('small', { class: 'now-data' })
  private numbers = [t('steadyNow'), t('fps'), t('jitter'), t('loss'), t('heat')].map((label) => ({ value: h('b', {}, '–'), label }))
  private pick: HTMLElement
  private shown = ''
  private discord: HTMLElement

  constructor(pick: () => void, private wants: () => boolean, share: () => void) {
    this.discord = h('button', { type: 'button', class: 'link-btn', onclick: share }, t('showDiscord'))
    this.pick = h('button', { type: 'button', class: 'link-btn', onclick: pick }, t('notShown'))
    this.root = h('div', { class: 'now' }, h('div', { class: 'now-game' }, this.pic, h('div', { class: 'now-text' }, this.small, this.name, this.meta, this.data, this.pick, this.discord)),
      h('div', { class: 'now-numbers' }, ...this.numbers.map((n) => h('div', {}, n.value, h('small', {}, n.label)))))
  }

  update(live: Live) {
    const p = live.playing, title = p ? titleOf(p.id, () => { this.shown = '' }) : undefined
    const key = p ? `${p.id}/${title?.icon.length ?? 0}` : 'none'
    if (key !== this.shown) {
      this.shown = key
      this.pic.replaceChildren(picture(title?.icon))
      this.root.classList.toggle('empty', !p)
    }
    this.small.hidden = !p
    this.pick.hidden = !!p
    this.discord.hidden = !p || live.discord === 'discord_closed' && this.wants()
    this.discord.textContent = t(this.wants() ? 'hideDiscord' : 'showDiscord')
    this.name.textContent = p ? p.name : t('noGame')
    this.meta.textContent = p ? t('since', span((Date.now() - p.since) / 1000)) : t('noGameText')
    this.data.hidden = !p?.packets
    if (p?.packets) this.data.textContent = `${t('dataRate', p.packets)} · ${t('dataPause', ms(p.pause))}`
    this.data.title = t('dataHint')
    const ready = live.status !== 'starting'
    this.numbers[0].value.textContent = p && ready ? `\u2066${steady(p.seconds, p.lagSeconds)}%\u2069` : '–'
    this.numbers[1].value.textContent = live.fps > 0 ? String(live.fps) : '–'
    this.numbers[2].value.textContent = ready ? ms(live.jitter) : '–'
    this.numbers[3].value.textContent = ready ? `\u2066${live.loss}%\u2069` : '–'
    this.numbers[4].value.textContent = live.tick.heat ? `\u2066${live.tick.heat}°\u2069` : '–'
    this.numbers[4].value.classList.toggle('hot', live.tick.hot)
  }
}

export async function pickGame(add: (exe: string) => Promise<void>) {
  const apps = await api.apps()
  const box = h('dialog', { class: 'dialog pick-box', onclose: () => setTimeout(() => box.remove(), 260), onclick: (e: Event) => { if (e.target === box) box.close() } },
    h('h2', {}, t('pickTitle')), h('p', {}, apps.length ? t('pickText') : t('pickNone')),
    h('div', { class: 'pick-list' }, ...apps.map((a) => h('button', { type: 'button', class: 'pick', onclick: () => void add(a.exe).then(() => { box.close(); toast(t('added')) }).catch(say) }, picture(a.icon, 'pick-pic'), h('span', {}, h('b', {}, a.name), h('small', { dir: 'ltr' }, a.exe))))),
    h('div', { class: 'dialog-actions' }, h('button', { type: 'button', class: 'btn', onclick: () => box.close() }, t('close'))))
  document.body.append(box)
  box.showModal()
}
