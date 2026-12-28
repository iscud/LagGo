import { api, type Compared, type Stretch } from '../services/api'
import { dayName, clock, errorText, ms, span, t, type Key } from '../services/i18n'
import { h, icon } from '../utils/dom'
import { toast } from './overlay'

const kinds = ['cable', 'wifi', 'router', 'provider', 'server', 'pc', 'settings', 'other']
const say = (e: unknown) => toast(errorText(e), undefined, true)
const linkName = (key: string) => { const [kind, speed] = key.split(':'); return speed ? `\u2066${Number(speed) >= 1000 ? `${Number(speed) / 1000} Gbps` : `${speed} Mbps`}\u2069` : t(kind === 'wifi' ? 'ch.wifi' : 'ch.cable') }

function verdict(c: Compared): [string, string] {
  const a = c.before, b = c.after
  if (!c.ready) return ['wait', a.seconds < 900 ? t('chNoBefore') : t('chWait', span(c.left))]
  if (Math.abs(a.hourly - b.hourly) >= 1 && Math.abs(a.hourly - b.hourly) >= Math.max(a.hourly, b.hourly) * 0.2) return [b.hourly < a.hourly ? 'good' : 'bad', t(b.hourly < a.hourly ? 'chLess' : 'chMore', a.hourly, b.hourly)]
  if (Math.abs(a.steady - b.steady) >= 3) return [b.steady > a.steady ? 'good' : 'bad', t(b.steady > a.steady ? 'chSteadier' : 'chLoose', a.steady, b.steady)]
  return ['same', t('chSame')]
}

function table(a: Stretch, b: Stretch) {
  const row = (label: string, x: string, y: string) => h('div', { class: 'change-row' }, h('small', {}, label), h('span', {}, x), h('b', {}, y))
  return h('div', { class: 'change-table' }, h('div', { class: 'change-row' }, h('span', {}), h('small', {}, t('chBefore')), h('small', {}, t('chAfter'))),
    row(t('chHourly'), String(a.hourly), String(b.hourly)), row(t('steadyNow'), `\u2066${a.steady}%\u2069`, `\u2066${b.steady}%\u2069`), row(t('ovPing'), a.ping ? ms(a.ping) : '–', b.ping ? ms(b.ping) : '–'), row(t('fps'), a.fps ? String(a.fps) : '–', b.fps ? String(b.fps) : '–'), row(t('chPlayed'), span(a.seconds), span(b.seconds)))
}

export function changesPart(): HTMLElement {
  const list = h('div', { class: 'change-list' })
  const show = async () => {
    const all = await api.changes()
    list.replaceChildren(...all.map((c) => {
      const [state, text] = verdict(c), name = c.auto ? t('chAuto', linkName(c.from), linkName(c.to)) : c.note || t(`ch.${c.kind}` as Key)
      return h('div', { class: `change ${state}` }, h('div', { class: 'change-head' }, h('span', { class: 'check-mark' }, icon(state === 'good' ? 'tick' : state === 'bad' ? 'alert' : 'next', state !== 'good' && state !== 'bad')),
        h('span', {}, h('b', {}, text), h('small', {}, `${name} · ${dayName(c.id)} ${clock(c.id)}`)), h('span', { class: 'spacer' }), h('button', { type: 'button', class: 'icon-btn', title: t('clear'), 'aria-label': t('clear'), onclick: () => void api.removeChange(c.id).then(show).catch(say) }, icon('close'))),
      c.before.seconds >= 900 || c.after.seconds >= 900 ? table(c.before, c.after) : null)
    }))
  }
  const ask = () => {
    let kind = 'cable'
    const note = h('input', { class: 'field', placeholder: t('chNote'), 'aria-label': t('chNote'), maxLength: 80 })
    const options = h('div', { class: 'choices' }, ...kinds.map((k) => h('button', { type: 'button', class: 'choice', 'aria-pressed': String(k === kind), onclick: (e: Event) => { kind = k; for (const b of options.children) b.setAttribute('aria-pressed', String(b === e.currentTarget)) } }, t(`ch.${k}` as Key))))
    const box = h('dialog', { class: 'dialog', onclose: () => setTimeout(() => box.remove(), 260), onclick: (e: Event) => { if (e.target === box) box.close() } },
      h('form', { onsubmit: (e: Event) => { e.preventDefault(); void api.addChange(kind, note.value).then(() => { box.close(); toast(t('chSaved')); return show() }).catch(say) } }, h('h2', {}, t('chAsk')), h('p', {}, t('chAskText')), options, note,
        h('div', { class: 'dialog-actions' }, h('button', { type: 'button', class: 'btn', onclick: () => box.close() }, t('close')), h('button', { type: 'submit', class: 'btn primary' }, t('chStart')))))
    document.body.append(box)
    box.showModal()
  }
  void show().catch(say)
  return h('section', { class: 'lab-part part-changes' }, h('div', { class: 'page-head' }, h('div', {}, h('h2', {}, t('chTitle')), h('p', { class: 'muted' }, t('chText'))), h('span', { class: 'spacer' }), h('button', { type: 'button', class: 'btn primary', onclick: ask }, t('chAdd'))), list)
}
