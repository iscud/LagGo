import { api, on, type Check, type Load, type Region } from '../services/api'
import { errorText, ms, t, type Key } from '../services/i18n'
import { toast } from '../components/overlay'
import { h, icon } from '../utils/dom'
import { changesPart } from '../components/changes'

const say = (e: unknown) => toast(errorText(e), undefined, true)
let checks: Check[] | null = null
let load: Load | null = null
let regions: Region[] | null = null
let working = ''
let paint = () => undefined as void

on<Load>('load', (r) => { if (working === 'load') { load = r; paint() } })

async function run<T>(name: string, work: () => Promise<T>, keep: (v: T) => void) {
  if (working) { say(new Error('busy')); return }
  working = name
  if (name === 'load') load = null
  paint()
  try { keep(await work()) } catch (e) { if (name === 'load') load = null; say(e) }
  working = ''
  paint()
}

function checkList(list: Check[]) {
  const poor = list.filter((c) => c.state !== 'good')
  const order = { bad: 0, warn: 1, good: 2 }
  return h('div', {}, h('p', { class: `result ${poor.length ? 'some' : 'fine'}` }, icon(poor.length ? 'alert' : 'tick'), poor.length ? t('someWarn', poor.length) : t('allGood')),
    h('div', { class: 'check-list' }, ...[...list].sort((a, b) => order[a.state] - order[b.state]).map((c) => h('div', { class: `check ${c.state}` }, h('span', { class: 'check-mark' }, icon(c.state === 'good' ? 'tick' : 'alert')),
      h('span', { class: 'check-text' }, h('b', {}, t(`k.${c.id}` as Key)), h('small', {}, c.id === 'uptime' && !c.value ? t('today') : t(`${c.state === 'good' ? 'g' : 'b'}.${c.id}` as Key, c.value), c.state !== 'good' && c.programs?.length ? h('span', { class: 'programs' }, ...c.programs.map((p) => h('span', { dir: 'ltr' }, `${p.name} · ${p.cpu >= 8 ? `${p.cpu}% CPU` : `${(p.mb / 1024).toFixed(1)} GB`}`))) : null)),
      c.state !== 'good' && c.fix ? h('button', { type: 'button', class: 'btn', onclick: () => void api.openFix(c.fix).catch(say) }, t('fix')) : null))))
}

function loadView(r: Load) {
  const top = Math.max(100, r.idle, r.down, r.up)
  const row = (label: string, value: number, speed: number, state: boolean) => {
    const fill = h('i', {})
    fill.style.width = `${(value / top) * 100}%`
    return h('div', { class: `bar-row ${state ? '' : 'wait'}` }, h('span', {}, label), h('span', { class: 'bar' }, fill), h('b', {}, state ? ms(value) : '–'), h('small', {}, speed ? t('mbps', (speed / 1000).toFixed(1)) : ''))
  }
  const done = r.stage === 'done'
  return h('div', {}, done ? h('div', { class: `grade g-${r.grade}` }, h('b', {}, r.grade), h('div', {}, h('h3', {}, t(`grade${r.grade}` as Key)), r.grade > 'B' ? h('p', {}, t('gradeFix')) : null)) : h('p', { class: 'result' }, h('i', { class: 'spin' }), t(r.stage === 'idle' ? 'stageIdle' : r.stage === 'down' ? 'stageDown' : 'stageUp')),
    row(t('quiet'), r.idle, 0, r.idle > 0), row(t('whileDown'), r.down, r.downK, r.down > 0), row(t('whileUp'), r.up, r.upK, r.up > 0))
}

function regionView(list: Region[]) {
  const top = Math.max(150, ...list.map((r) => r.ms))
  return h('div', {}, h('p', { class: 'result fine' }, icon('tick'), t('best', t(`r.${list[0].id}` as Key))),
    h('div', { class: 'regions' }, ...list.map((r) => {
      const fill = h('i', {})
      fill.style.width = `${(Math.max(r.ms, 0) / top) * 100}%`
      return h('div', { class: `bar-row ${r.ms < 0 ? 'wait' : ''}` }, h('span', {}, t(`r.${r.id}` as Key)), h('span', { class: 'bar' }, fill), h('b', {}, r.ms < 0 ? t('noReply') : ms(r.ms)))
    })))
}

export function labPage(): HTMLElement {
  const root = h('div', { class: 'lab' }), changes = changesPart()
  paint = () => {
    if (root.dataset.used && !root.isConnected) return
    const part = (id: string, title: string, text: string, label: string, start: () => void, view: HTMLElement | null) => h('section', { class: `lab-part part-${id}` },
      h('div', { class: 'page-head' }, h('div', {}, h('h2', {}, title), h('p', { class: 'muted' }, text)), h('span', { class: 'spacer' }), h('button', { type: 'button', class: 'btn primary', disabled: !!working, onclick: start }, working === id ? t('running') : label)), view)
    root.replaceChildren(
      part('check', t('labCheck'), t('labCheckText'), t('run'), () => void run('check', api.checkup, (v) => { checks = v }), checks && checkList(checks)),
      part('load', t('labLoad'), t('labLoadText'), t('start'), () => void run('load', api.loadTest, (v) => { load = v }), load && loadView(load)),
      part('regions', t('labRegions'), t('labRegionsText'), t('start'), () => void run('regions', api.regions, (v) => { regions = v }), regions && regionView(regions)), changes)
    root.dataset.used = 'yes'
  }
  paint()
  return root
}
