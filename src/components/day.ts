import type { Day, LagEvent } from '../services/api'
import { clock, errorText, explain, headline, ms, reason, span, t } from '../services/i18n'
import { h, icon } from '../utils/dom'
import { causeIcon, tally } from './causes'
import { firstText, replay, shareReplay } from './replay'
import { userName } from './users'
import { toast } from './overlay'

export function showEvent(e: LagEvent) {
  const fact = (label: string, value: string) => h('div', {}, h('small', {}, label), h('b', {}, value))
  const film = replay(e)
  const box = h('dialog', { class: `dialog event-box ${film ? 'with-replay' : ''}`, onclose: () => setTimeout(() => box.remove(), 260), onclick: (ev: Event) => { if (ev.target === box) box.close() } },
    h('div', { class: `event-top c-${e.cause}` }, h('span', { class: 'badge' }, icon(causeIcon[e.cause])), h('span', {}, h('h2', {}, headline(e)), h('small', {}, clock(e.start)))),
    h('div', { class: 'event-facts' }, fact(t('evTime'), span((e.end - e.start) / 1000)), e.worst ? fact(t('evWorst'), ms(e.worst)) : null, e.normal ? fact(t('evNormal'), ms(e.normal)) : null, e.lost ? fact(t('evLost'), String(e.lost)) : null, e.heat ? fact(t('heat'), `\u2066${e.heat}°C\u2069`) : null),
    film ? h('h3', {}, t('rpTitle')) : null, film && e.first ? h('p', { class: 'first' }, t('rpFirst'), ' ', h('b', {}, firstText(e))) : null, film,
    h('h3', {}, t('evWhy')), h('p', {}, explain(e, 'w'), e.eater ? h('span', { class: 'busy' }, ' ', t(e.detail === 'up' ? 'usTookUp' : 'usTook', userName(e.eater), e.share ?? 0)) : null, e.app && !e.eater ? h('span', { class: 'busy' }, ' ', t('busiest', `\u2068${e.app}\u2069`)) : null),
    h('h3', {}, t('evDo')), h('p', {}, explain(e, 'a')),
    h('div', { class: 'dialog-actions' }, film ? h('button', { type: 'button', class: 'btn', onclick: () => { box.close(); void shareReplay(e).catch((x) => toast(errorText(x), undefined, true)) } }, icon('share'), t('rpSend')) : null, h('button', { type: 'button', class: 'btn primary', onclick: () => box.close() }, t('close'))))
  document.body.append(box)
  box.showModal()
  box.scrollTop = 0
}

const hour = 3600e3

function timeline(day: Day, live: boolean): HTMLElement {
  const first = day.events[0].start, last = live ? Date.now() : day.events[day.events.length - 1].end
  const round = (n: number, up: boolean) => { const d = new Date(n); if (up && (d.getMinutes() || d.getSeconds())) d.setHours(d.getHours() + 1); d.setMinutes(0, 0, 0); return d.getTime() }
  const from = round(first, false), to = Math.max(round(last, true), from + 2 * hour), hours = Math.round((to - from) / hour), step = Math.max(1, Math.ceil(hours / 8))
  const at = (n: number) => `${((n - from) / (to - from)) * 100}%`
  const marks = day.events.slice(-600).map((e) => {
    const el = h('button', { type: 'button', class: `mark c-${e.cause}`, title: `${clock(e.start)} · ${reason(e)}`, 'aria-label': `${clock(e.start)} ${reason(e)}`, tabIndex: -1, onclick: () => showEvent(e) }, h('i', {}))
    el.style.insetInlineStart = at(e.start)
    return el
  })
  const labels: HTMLElement[] = []
  for (let i = 0; i <= hours; i += step) {
    const el = h('small', {}, clock(from + i * hour))
    el.style.insetInlineStart = at(from + i * hour)
    labels.push(el)
  }
  return h('div', { class: 'timeline' }, h('div', { class: 'track' }, ...marks), h('div', { class: 'hours' }, ...labels))
}

export function dayView(day: Day, live: boolean): HTMLElement {
  const sum = tally(day.events)
  if (!sum.length) return h('div', { class: 'clean' }, h('h2', {}, live ? t('noLagToday') : t('noLag')), h('p', { class: 'muted' }, day.seconds ? t('watched', span(day.seconds)) : t('noLagText')))
  const parts = sum.map((s) => { const el = h('i', { class: `c-${s.cause}`, title: `${t(`c.${s.cause}`)} · ${s.count}` }); el.style.flexGrow = String(s.count); return el })
  const legend = sum.map((s) => h('div', { class: `source c-${s.cause}` }, h('span', { class: 'badge' }, icon(causeIcon[s.cause])), h('b', { class: 'number' }, String(s.count)), h('span', {}, h('b', {}, t(`c.${s.cause}`)), h('small', {}, t('total', span(s.seconds))))))
  const rows = [...day.events].reverse().slice(0, 300).map((e) => h('button', { type: 'button', class: `event c-${e.cause}`, onclick: () => showEvent(e) },
    h('span', { class: 'dot' }), h('time', {}, clock(e.start)), h('span', { class: 'event-name' }, reason(e)), h('small', {}, span((e.end - e.start) / 1000)), h('small', { class: 'event-ms' }, e.detail === 'felt' ? '' : e.worst ? ms(e.worst) : t('lost')), icon('next', true)))
  return h('div', {}, h('div', { class: 'total' }, h('b', {}, String(day.events.length)), h('span', {}, h('h2', {}, t('lags')), h('small', {}, t('watched', span(day.seconds))))),
    h('h3', {}, t('causes')), h('div', { class: 'share-bar', 'aria-hidden': 'true' }, ...parts), h('div', { class: 'sources' }, ...legend),
    h('h3', {}, t('when')), timeline(day, live), h('h3', {}, t('list')), h('div', { class: 'events' }, ...rows))
}
