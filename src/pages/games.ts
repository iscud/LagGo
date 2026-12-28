import { api, type Cause, type GameStat, type Server } from '../services/api'
import { clock, dayTitle, errorText, ms, span, t } from '../services/i18n'
import { toast } from '../components/overlay'
import { causeIcon } from '../components/causes'
import { picture, steady } from '../components/playing'
import { h, icon } from '../utils/dom'

const main = (g: GameStat) => (Object.entries(g.causes) as [Cause, number][]).sort((a, b) => b[1] - a[1])[0]?.[0]

function meter(value: number) {
  const fill = h('i', { class: value >= 97 ? 'good' : value >= 90 ? 'warn' : 'bad' })
  fill.style.width = `${value}%`
  return h('span', { class: 'meter' }, fill)
}

function serverList(list: Server[]) {
  if (!list.length) return null
  return h('div', {}, h('h3', {}, t('svTitle')), h('p', {}, t('svText')), h('div', { class: 'server-list' }, ...list.map((s) => h('div', { class: `server-row ${s.best ? 'best' : ''}` },
    h('span', {}, h('b', {}, s.here ? t('svHere') : s.best ? t('svBest') : dayTitle(s.last)), h('small', {}, h('bdi', { title: s.address }, s.job.slice(0, 8)), ` · ${clock(s.last)}`)),
    h('span', {}, span(s.seconds)), h('span', { dir: 'ltr' }, s.fps ? `${s.fps} FPS` : ''), h('b', {}, `\u2066${steady(s.seconds, s.lagSeconds)}%\u2069`),
    s.here ? h('span', {}) : h('button', { type: 'button', class: 'btn', onclick: () => void api.rejoin(s.job).then(() => toast(t('svGo'))).catch((e) => toast(errorText(e), undefined, true)) }, t('svJoin'))))))
}

async function details(g: GameStat, ignore: (exe: string) => void) {
  const servers = g.id.startsWith('roblox:') ? await api.servers(g.id) : []
  const box = h('dialog', { class: 'dialog game-box', onclose: () => setTimeout(() => box.remove(), 260), onclick: (e: Event) => { if (e.target === box) box.close() } },
    h('div', { class: 'game-top' }, picture(g.icon), h('div', {}, h('h2', {}, g.name), h('p', {}, t('played', span(g.seconds))))),
    serverList(servers),
    h('h3', {}, t('sessions')),
    h('div', { class: 'session-list' }, ...g.sessions.map((s) => h('div', { class: 'session' }, h('span', {}, h('b', {}, dayTitle(s.start)), h('small', {}, clock(s.start))), h('span', {}, span(s.seconds)), h('span', {}, s.samples ? ms(s.sum / s.samples) : '–'), h('span', { dir: 'ltr' }, s.frameCount ? `${Math.round(s.frames / s.frameCount)} FPS` : ''), h('b', {}, `\u2066${steady(s.seconds, s.lagSeconds)}%\u2069`)))),
    h('div', { class: 'dialog-actions' }, g.id.startsWith('roblox') ? null : h('button', { type: 'button', class: 'btn', onclick: () => { ignore(`${g.id}.exe`); box.close() } }, t('notGame')), h('button', { type: 'button', class: 'btn primary', onclick: () => box.close() }, t('close'))))
  document.body.append(box)
  box.showModal()
}

export async function gamesPage(pick: () => void, ignore: (exe: string) => void, ignored: string[]): Promise<HTMLElement> {
  const games = (await api.games()).filter((g) => !ignored.includes(`${g.id}.exe`))
  const add = h('button', { type: 'button', class: 'btn', onclick: pick }, t('addGame'))
  if (!games.length) return h('div', { class: 'none' }, h('span', { class: 'none-art' }, icon('game')), h('h2', {}, t('gamesNone')), h('p', { class: 'muted' }, t('gamesNoneText')), add)
  return h('div', {}, h('div', { class: 'page-head' }, h('h2', {}, t('gamesTitle')), h('span', { class: 'spacer' }), add),
    h('div', { class: 'game-list' }, ...games.map((g) => {
      const value = steady(g.seconds, g.lagSeconds), cause = main(g)
      return h('button', { type: 'button', class: 'game', onclick: () => void details(g, ignore).catch((e) => toast(errorText(e), undefined, true)) }, picture(g.icon),
        h('span', { class: 'game-text' }, h('b', { class: 'game-title' }, g.name), h('small', {}, `${t('played', span(g.seconds))} · ${dayTitle(g.last)}`)),
        h('span', { class: 'game-steady' }, h('b', {}, t('gameSteady', value)), meter(value)),
        h('span', { class: 'game-side' }, h('span', {}, g.ping ? t('gamePing', ms(g.ping)) : ''), h('small', {}, g.fps ? `${t('gameFPS', g.fps)} · ${t('gameLags', g.lags)}` : t('gameLags', g.lags))),
        h('span', { class: `game-cause ${cause ? `c-${cause}` : ''}` }, cause ? h('span', { class: 'badge' }, icon(causeIcon[cause])) : null, cause ? h('small', {}, t('mostly', t(`c.${cause}`))) : null))
    })))
}
