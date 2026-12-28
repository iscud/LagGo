import { api, type Hat, type Settings, type Shell } from '../services/api'
import { errorText, span, t, type Key } from '../services/i18n'
import { toast } from '../components/overlay'
import { freeShells, model } from '../components/snail'
import { h } from '../utils/dom'

const say = (e: unknown) => toast(errorText(e), undefined, true)

export async function snailPage(s: Settings, save: (s: Partial<Settings>, redraw: boolean) => Promise<void>): Promise<HTMLElement> {
  const pet = await api.snail(), fill = h('i', { class: 'good' }), part = (pet.seconds - pet.floor) / (pet.next - pet.floor)
  fill.style.width = `${Math.max(2, part * 100)}%`
  const wear = (patch: Partial<Settings>) => void save(patch, true).catch(say)
  const card = (shell: Shell, hat: Hat, name: string, level: number, open: boolean, on: boolean, patch: Partial<Settings>) => h('button', { type: 'button', class: `prize ${open ? '' : 'locked'}`, disabled: !open, 'aria-pressed': String(on), onclick: () => wear(patch) }, model(shell, hat), h('b', {}, name), h('small', {}, open ? (on ? t('pwOn') : '') : t('pwLevel', level)))
  const hats = pet.prizes.filter((p) => p.kind === 'hat'), extra = pet.prizes.filter((p) => p.kind === 'shell')
  return h('div', { class: 'pet' },
    h('section', { class: 'pet-top' }, h('span', { class: 'pet-model' }, model(s.shell, s.hat)), h('div', { class: 'pet-text' }, h('h2', {}, t('pwLevel', pet.level)), h('p', {}, t('pwNext', span(Math.max(60, pet.next - pet.seconds)))), h('span', { class: 'meter' }, fill), h('small', {}, t('pwText', span(pet.seconds))))),
    h('h2', {}, t('pwHats')), h('div', { class: 'prizes' }, card(s.shell, '', t('hat.none'), 0, true, !s.hat, { hat: '' }), ...hats.map((p) => card(s.shell, p.id as Hat, t(`hat.${p.id}` as Key), p.level, p.open, s.hat === p.id, { hat: p.id as Hat }))),
    h('h2', {}, t('pwShells')), h('div', { class: 'prizes' }, ...freeShells.map((id) => card(id, s.hat, t(`shell.${id}` as Key), 0, true, s.shell === id, { shell: id })), ...extra.map((p) => card(p.id as Shell, s.hat, t(`shell.${p.id}` as Key), p.level, p.open, s.shell === p.id, { shell: p.id as Shell }))))
}
