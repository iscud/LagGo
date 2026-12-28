import { api, on, type Update } from '../services/api'
import { errorText, t } from '../services/i18n'
import { h } from '../utils/dom'
import { toast } from './overlay'

const say = (e: unknown) => toast(errorText(e), undefined, true)
let now: Update = { state: '', version: '', percent: 0 }
let told = ''
const watchers = new Set<() => void>()

const next = () => (now.state === 'ready' ? api.installUpdate() : api.getUpdate())

export function watchUpdates() {
  const take = (u: Update) => {
    now = u
    for (const w of watchers) w()
    const key = `${u.state}${u.version}`
    if ((u.state === 'found' || u.state === 'ready') && key !== told) {
      told = key
      toast(t(u.state === 'ready' ? 'upReady' : 'upFound', u.version), { label: t(u.state === 'ready' ? 'upInstall' : 'upGet'), run: () => void next().catch(say) })
    }
  }
  on<Update>('update', take)
  void api.update().then(take).catch(say)
}

export function updateRow(version: string): HTMLElement {
  const text = h('small', {}), button = h('button', { type: 'button', class: 'btn' }), row = h('div', { class: 'setting' }, h('span', {}, t('version', version), text), button)
  const paint = () => {
    if (row.dataset.used && !row.isConnected) { watchers.delete(paint); return }
    const s = now.state
    text.textContent = s === 'found' ? t('upFound', now.version) : s === 'downloading' ? t('upLoading', now.percent) : s === 'ready' ? t('upReady', now.version) : s === 'none' ? t('upNone') : ''
    button.textContent = t(s === 'found' ? 'upGet' : s === 'ready' ? 'upInstall' : 'upCheck')
    button.disabled = s === 'downloading'
    button.classList.toggle('primary', s === 'found' || s === 'ready')
  }
  button.addEventListener('click', () => { row.dataset.used = 'yes'; void (now.state === 'found' || now.state === 'ready' ? next() : api.checkUpdate()).catch(say) })
  watchers.add(paint)
  paint()
  return row
}
