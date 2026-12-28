import { api, type Boost, type Live, type Settings } from '../services/api'
import { errorText, rate, t } from '../services/i18n'
import { picture } from '../components/playing'
import { toast } from '../components/overlay'
import { snail } from '../components/snail'
import { h, icon } from '../utils/dom'

const say = (e: unknown) => toast(errorText(e), undefined, true)

export function boostPage(live: () => Live, settings: Settings, save: (s: Partial<Settings>, redraw: boolean) => Promise<void>): HTMLElement {
  const root = h('div', { class: 'boost' })
  let state: Boost | null = null, working = false
  const picked = new Set<string>(settings.boostClose)
  const scan = async () => { state = await api.boostScan(); paint() }
  const start = async () => {
    working = true
    paint()
    try {
      const list = (state?.apps ?? []).filter((a) => picked.has(a.exe)).map((a) => a.exe), b = await api.boostStart(list)
      settings.boostClose = list
      toast(b.stayed.length ? t('bsStayed', b.stayed.length) : t(b.plan ? 'bsOn' : 'bsNoPlan'))
      await scan()
    } catch (e) { say(e) }
    working = false
    paint()
  }
  const stop = async () => { try { await api.boostStop(); await scan() } catch (e) { say(e) } }
  const paint = () => {
    const on = !!state?.on, apps = state?.apps ?? [], down = live().tick.down
    const auto = h('input', { type: 'checkbox', class: 'switch', checked: settings.boostAuto, onchange: () => void save({ boostAuto: auto.checked }, false).catch((e) => { auto.checked = !auto.checked; say(e) }) })
    root.replaceChildren(
      h('section', { class: `boost-hero ${on ? 'on' : ''}` }, h('span', { class: 'boost-snail' }, snail(on ? 'awake' : 'asleep')),
        h('div', {}, h('h2', {}, t(on ? 'bsIsOn' : 'bsTitle')), h('p', {}, t(on ? (state?.plan ? 'bsOnText' : 'bsNoPlan') : 'bsText'))),
        h('button', { type: 'button', class: `btn big ${on ? '' : 'primary'}`, disabled: working || !state, onclick: () => void (on ? stop() : start()) }, working ? t('running') : t(on ? 'bsStop' : 'bsStart'))),
      h('div', { class: 'page-head' }, h('div', {}, h('h2', {}, t('bsApps')), h('p', { class: 'muted' }, t('bsAppsText'))), h('span', { class: 'spacer' }), on && picked.size ? h('button', { type: 'button', class: 'btn primary', disabled: working, onclick: () => void start() }, t('bsClose')) : null, h('button', { type: 'button', class: 'btn', onclick: () => { state = null; paint(); void scan().catch(say) } }, t('bsAgain'))),
      ...(down > 300_000 ? [h('p', { class: 'result some' }, icon('load'), t('bsDown', rate(down)))] : []),
      state ? apps.length ? h('div', { class: 'boost-list' }, ...apps.map((a) => {
        const box = h('input', { type: 'checkbox', class: 'switch', checked: picked.has(a.exe), onchange: () => { if (box.checked) picked.add(a.exe); else picked.delete(a.exe) } })
        return h('label', { class: 'boost-app' }, picture(a.icon, 'pick-pic'), h('span', {}, h('b', {}, h('bdi', {}, a.name)), h('small', {}, [a.mb >= 1024 ? `\u2066${(a.mb / 1024).toFixed(1)} GB\u2069` : `\u2066${a.mb} MB\u2069`, a.cpu ? `\u2066CPU ${a.cpu}%\u2069` : '', a.loads ? t('bsLoads') : ''].filter(Boolean).join(' · '))), box)
      })) : h('p', { class: 'result fine' }, icon('tick'), t('bsClear')) : h('p', { class: 'result' }, h('i', { class: 'spin' }), t('running')),
      h('section', { class: 'block' }, h('h2', {}, t('bsMore')), h('label', { class: 'setting' }, h('span', {}, t('bsAuto'), h('small', {}, t('bsAutoHint'))), auto)))
  }
  paint()
  void scan().catch(say)
  return root
}
