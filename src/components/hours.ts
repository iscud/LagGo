import type { Hour } from '../services/api'
import { clock, t } from '../services/i18n'
import { h } from '../utils/dom'

export function hoursView(list: Hour[]): HTMLElement {
  const name = (i: number) => clock(new Date(2026, 0, 1, i).getTime())
  const rate = list.map((x) => (x.seconds >= 1200 ? (x.lags * 3600) / x.seconds : -1))
  const known = rate.filter((x) => x >= 0), top = Math.max(1, ...known)
  const best = known.length >= 3 ? rate.reduce((b, x, i) => (x >= 0 && (b < 0 || x < rate[b] || (x === rate[b] && list[i].seconds > list[b].seconds)) ? i : b), -1) : -1
  const cells = rate.map((x, i) => {
    const text = x < 0 ? t('hourEmpty', name(i)) : t('hourTip', name(i), x < 10 ? x.toFixed(1) : Math.round(x))
    const el = h('span', { class: `hour ${x < 0 ? 'off' : ''} ${i === best ? 'best' : ''}`, title: text, 'aria-label': text, role: 'img' })
    if (x >= 0) el.style.setProperty('--v', `${Math.round(12 + (x / top) * 88)}%`)
    return h('span', { class: 'hour-box' }, el, i % 3 === 0 ? h('small', {}, name(i)) : null)
  })
  return h('section', { class: 'hours-part' }, h('div', { class: 'page-head' }, h('div', {}, h('h3', {}, t('hoursTitle')), h('p', { class: 'muted' }, best >= 0 ? t('hoursBest', name(best)) : t('hoursNone'))), h('span', { class: 'spacer' }), h('span', { class: 'scale' }, h('small', {}, t('calm')), h('i', {}), h('small', {}, t('rough')))), h('div', { class: 'hour-grid' }, ...cells))
}
