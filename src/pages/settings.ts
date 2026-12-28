import { api, type Boot, type Live, type Settings } from '../services/api'
import { errorText, t, type Key } from '../services/i18n'
import { toast } from '../components/overlay'
import { freeShells, shells } from '../components/snail'
import { updateRow } from '../components/update'
import { h, icon, iconButton } from '../utils/dom'

const say = (e: unknown) => toast(errorText(e), undefined, true)
type Flag = 'background' | 'autostart' | 'hotkey' | 'overlay' | 'detail' | 'cpu' | 'clock' | 'sound' | 'only' | 'names' | 'discord' | 'ping' | 'fps' | 'low' | 'gpu' | 'memory' | 'graph' | 'labels' | 'summary' | 'map' | 'stats' | 'toast' | 'updates' | 'autoUpdate' | 'boostAuto' | 'intro' | 'taps' | 'hog' | 'heat' | 'heatTell'

export class SettingsPanel {
  private root: HTMLDialogElement
  private body: HTMLElement
  private note = h('small', { class: 'server-note' })
  private frames = h('div', { class: 'setting', hidden: true })
  private frameState = ''
  private discord = h('small', { class: 'server-note' })
  private discordRow = h('div', { class: 'setting', hidden: true }, this.discord)

  constructor(private boot: Boot, save: (s: Partial<Settings>, redraw: boolean) => Promise<void>, closed: () => void, pick: () => void) {
    const s = boot.settings
    const segments = <K extends keyof Settings>(key: K, options: [Settings[K], string][], redraw: boolean, show: boolean) => {
      const box = h('div', { class: 'segments', role: 'group' }, ...options.map(([value, text]) => h('button', { type: 'button', 'aria-pressed': String(s[key] === value), onclick: (e: Event) => void save({ [key]: value } as Partial<Settings>, redraw).then(() => {
        for (const b of box.children) b.setAttribute('aria-pressed', String(b === e.currentTarget || b === (e.target as Element).closest('button')))
        if (show) return api.previewBadge()
      }).catch(say) }, text)))
      return box
    }
    const group = <K extends keyof Settings>(key: K, label: string, options: [Settings[K], string][], redraw = false, hint = '', show = false) => h('div', { class: 'setting' }, h('span', {}, label, hint ? h('small', {}, hint) : null), segments(key, options, redraw, show))
    const toggle = (key: Flag, label: string, hint = '') => {
      const box = h('input', { type: 'checkbox', class: 'switch', checked: s[key], onchange: async () => {
        try { await save({ [key]: box.checked }, false) } catch (e) { box.checked = !box.checked; say(e) }
      } })
      return h('label', { class: 'setting' }, h('span', {}, label, hint ? h('small', {}, hint) : null), box)
    }
    const block = (title: string, ...children: (Node | null)[]) => h('section', { class: 'block' }, h('h2', {}, title), ...children)
    const text = (key: 'server' | 'discordID', place: string, label: string, max: number) => {
      const input = h('input', { class: 'field', dir: 'ltr', value: s[key], placeholder: place, 'aria-label': label, spellcheck: false, maxLength: max })
      const store = async (value: string) => { try { await save({ [key]: value.trim() }, false); input.value = s[key]; toast(t('saved')) } catch (e) { say(e) } }
      return h('form', { class: 'server-form', onsubmit: (e: Event) => { e.preventDefault(); void store(input.value) } }, input, h('button', { type: 'submit', class: 'btn primary' }, t('save')), h('button', { type: 'button', class: 'btn', onclick: () => void store('') }, t('clear')))
    }
    const picker = (key: 'corner' | 'toastPlace', places: string[], show: () => Promise<void>) => {
      const box = h('div', { class: `screen ${places.length === 4 ? 'four' : ''}`, dir: 'ltr', role: 'group', 'aria-label': t('ovPlace') }, ...places.map((p) => h('button', { type: 'button', title: t(`p.${p}` as Key), 'aria-label': t(`p.${p}` as Key), 'aria-pressed': String(s[key] === p), onclick: () => void save({ [key]: p }, false).then(() => {
        for (const b of box.children) b.setAttribute('aria-pressed', String(b.getAttribute('aria-label') === t(`p.${p}` as Key)))
        return show()
      }).catch(say) }, h('i', {}))))
      return box
    }
    const screen = picker('corner', ['top-left', 'top-center', 'top-right', 'bottom-left', 'bottom-center', 'bottom-right'], api.previewBadge)
    const slider = (key: 'opacity' | 'shiftX' | 'shiftY' | 'volume', label: string, min: number, max: number, unit: string) => {
      const amount = h('b', { class: 'amount' }, `\u2066${s[key]}${unit}\u2069`)
      const range = h('input', { type: 'range', min: String(min), max: String(max), step: key === 'opacity' || key === 'volume' ? '5' : '2', value: String(s[key]), 'aria-label': label, oninput: () => { amount.textContent = `\u2066${range.value}${unit}\u2069` }, onchange: () => void save({ [key]: Number(range.value) }, false).then(() => (key === 'volume' ? undefined : api.previewBadge())).catch(say) })
      return h('div', { class: 'setting' }, h('span', {}, label), range, amount)
    }
    const live = (...items: HTMLElement[]) => { for (const i of items) i.addEventListener('change', () => setTimeout(() => void api.previewBadge().catch(say), 120)); return items }
    const lists = h('div', {})
    const showLists = () => lists.replaceChildren(...(['added', 'ignored'] as const).flatMap((key) => s[key].map((exe) => h('div', { class: 'setting' }, h('span', {}, h('bdi', {}, exe), h('small', {}, key === 'added' ? t('added') : t('ignoredGames'))), h('button', { type: 'button', class: 'btn', onclick: () => void save({ [key]: s[key].filter((x) => x !== exe) }, false).then(showLists).catch(say) }, key === 'added' ? t('clear') : t('bringBack'))))))
    showLists()
    const colours = h('div', { class: 'setting' }, h('span', {}, t('shell')), h('div', { class: 'swatches' }, ...[...freeShells, ...(freeShells.includes(s.shell) ? [] : [s.shell])].map((name) => {
      const el = h('button', { type: 'button', class: 'swatch', 'aria-label': name, 'aria-pressed': String(s.shell === name), onclick: () => void save({ shell: name }, true).catch(say) })
      el.style.background = shells[name][0]
      return el
    })))
    this.body = h('div', { class: 'panel-body' },
      block(t('ovTitle'), toggle('overlay', t('ovOn'), `${t('ovHint')} ${s.hotkey ? t('ovKey') : ''}`), h('div', { class: 'setting' }, h('span', {}, t('ovPlace')), screen), slider('shiftX', t('ovX'), 0, 400, ' px'), slider('shiftY', t('ovY'), 0, 400, ' px'),
        group('style', t('ovStyle'), [['card', t('styleCard')], ['light', t('styleLight')], ['text', t('styleText')]], false, '', true), group('column', t('ovLayout'), [[false, t('row')], [true, t('column')]], false, '', true), group('size', t('ovSize'), [['small', t('small')], ['medium', t('medium')], ['large', t('large')]], false, '', true), slider('opacity', t('ovOpacity'), 20, 100, '%'), group('when', t('ovWhen'), [['always', t('ovAlways')], ['lag', t('ovLag')]]),
        h('div', { class: 'setting' }, h('button', { type: 'button', class: 'btn primary', onclick: () => void api.previewBadge().catch(say) }, t('ovPreview')))),
      block(t('ovShow'), ...live(toggle('ping', t('ovPing')), toggle('fps', t('ovFPS'), t('ovFPSHint'))), this.frames, ...live(toggle('low', t('ovLow'), t('ovLowHint')), toggle('gpu', t('ovGPU')), toggle('heat', t('ovHeat')), toggle('cpu', t('ovCPU')), toggle('memory', t('ovMemory')), toggle('detail', t('ovDetail')), toggle('graph', t('ovGraph')), toggle('clock', t('ovClock')), toggle('labels', t('ovLabels')))),
      block(t('toastTitle'), toggle('toast', t('toastOn'), t('toastHint')), toggle('summary', t('ovSummary'), t('ovSummaryHint')), toggle('hog', t('hogOn'), t('hogHint')), toggle('heatTell', t('heatOn'), t('heatHint')), h('div', { class: 'setting' }, h('span', {}, t('ovPlace')), picker('toastPlace', ['top-left', 'top-right', 'bottom-left', 'bottom-right'], api.previewToast)),
        h('div', { class: 'setting' }, h('button', { type: 'button', class: 'btn primary', onclick: () => void api.previewToast().catch(say) }, t('toastPreview')))),
      block('Discord', toggle('discord', t('dcOn'), t('dcHint')), toggle('map', t('dcMap')), toggle('stats', t('dcStats')), boot.needID ? h('div', { class: 'setting column' }, h('span', {}, t('dcID'), h('small', {}, t('dcIDHint'))), text('discordID', '123456789012345678', t('dcID'), 20), this.discord) : this.discordRow),
      block(t('setGames'), toggle('names', t('setNames'), t('setNamesHint')), toggle('only', t('setOnly')), lists, h('div', { class: 'setting' }, h('button', { type: 'button', class: 'btn', onclick: pick }, t('addGame')))),
      block(t('sdTitle'), toggle('taps', t('sdOn'), t('sdHint')), slider('volume', t('sdVolume'), 5, 100, '%')),
      block(t('setAlerts'), toggle('sound', t('setSound')), group('sense', t('setSense'), [['high', t('senseHigh')], ['normal', t('senseNormal')], ['low', t('senseLow')]], false, t('senseHint')), toggle('hotkey', t('hotkey'), s.hotkey && !boot.hotkeyOK ? t('hotkeyBusy') : t('hotkeyHint'))),
      block(t('server'), h('div', { class: 'setting column' }, h('small', {}, t('serverHint')), text('server', t('serverPlace'), t('server'), 253), this.note)),
      block(t('appearance'), group('theme', t('appearance'), [['light', t('light')], ['dark', t('dark')], ['system', t('system')]], true), group('language', t('language'), [['ar', 'العربية'], ['en', 'English'], ['system', t('system')]], true), colours),
      block(t('setApp'), toggle('background', t('background'), t('backgroundHint')), toggle('autostart', t('autostart')), toggle('intro', t('introOn'), t('introHint'))),
      block(t('upTitle'), updateRow(boot.version), toggle('updates', t('upTell'), t('upTellHint')), toggle('autoUpdate', t('upAuto'), t('upAutoHint'))),
      h('div', { class: 'block' }, h('button', { type: 'button', class: 'btn', onclick: () => void api.quit() }, icon('power'), t('quit'))))
    this.root = h('dialog', { class: 'panel', onclose: () => { closed(); setTimeout(() => this.root.remove(), 320) }, onclick: (e: Event) => { if (e.target === this.root) this.root.close() } },
      h('div', { class: 'panel-head' }, h('h1', {}, t('settings')), iconButton('close', t('close'), () => this.root.close())), this.body)
  }

  open(scroll: number, motion: boolean) {
    if (!motion) this.root.classList.add('still')
    document.body.append(this.root)
    this.root.showModal()
    this.body.scrollTop = scroll
    requestAnimationFrame(() => requestAnimationFrame(() => this.root.classList.remove('still')))
  }

  close(): number {
    const scroll = this.body.scrollTop
    this.root.remove()
    return scroll
  }

  update(live: Live) {
    const key = { server: 'serverServer', route: 'serverRoute', own: 'ownPing', silent: 'serverSilent', missing: 'serverMissing' }[live.via] as Key | undefined
    this.note.textContent = live.server && key ? `\u2068${live.server}\u2069 · ${t(key)}` : ''
    this.note.hidden = !this.note.textContent
    if (live.frames !== this.frameState) {
      this.frameState = live.frames
      this.frames.hidden = !live.frames
      this.frames.replaceChildren(...(live.frames === 'denied' ? [h('span', {}, t('framesDenied'), h('small', {}, t('framesAllowHint'))), h('button', { type: 'button', class: 'btn primary', onclick: () => void api.allowFrames().catch(say) }, t('framesAllow'))] : live.frames ? [h('span', {}, h('small', {}, t('framesFailed')))] : []))
    }
    const s = this.boot.settings
    this.discord.textContent = !s.discord ? '' : this.boot.needID && !s.discordID ? t('dcNeed') : live.discord === 'on' ? t('dcShown') : live.discord === 'discord_id' ? t('dcBad') : live.discord === 'discord_closed' ? t('dcClosed') : t('dcWait')
    this.discord.hidden = !this.discord.textContent
    this.discordRow.hidden = this.discord.hidden
  }
}
