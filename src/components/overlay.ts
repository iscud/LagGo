import { play } from '../services/sound'
import { h } from '../utils/dom'

let host: HTMLElement | undefined
let timer = 0

export function toast(text: string, action?: { label: string; run: () => void }, isError = false) {
  if (!host?.isConnected) {
    host = h('div', { class: 'toast', role: 'status', 'aria-live': 'polite' })
    document.body.append(host)
  }
  clearTimeout(timer)
  const hide = () => host?.classList.remove('show')
  host.classList.toggle('error', isError)
  host.replaceChildren(h('span', {}, text), ...(action ? [h('button', { type: 'button', onclick: () => { hide(); action.run() } }, action.label)] : []))
  host.classList.add('show')
  if (document.hasFocus()) play(isError ? 'error' : 'note')
  timer = window.setTimeout(hide, action || isError ? 7000 : 3000)
}

export interface Choice { id: string; label: string; kind?: 'primary' | 'danger' }

export function dialog(title: string, text: string, choices: Choice[], input?: { label: string; value: string }): Promise<{ id: string; value: string }> {
  return new Promise((resolve) => {
    const field = input && h('input', { class: 'field', value: input.value, 'aria-label': input.label, dir: 'ltr' })
    const main = choices.find((c) => c.kind)
    const box = h('dialog', { class: 'dialog', onclose: () => { resolve({ id: box.returnValue, value: field ? field.value.trim() : '' }); setTimeout(() => box.remove(), 260) } },
      h('form', { onsubmit: (e: Event) => { e.preventDefault(); box.close(main?.id ?? '') } },
        h('h2', {}, title), text ? h('p', {}, text) : null, field || null,
        h('div', { class: 'dialog-actions' }, ...choices.map((c) =>
          h('button', { type: c === main ? 'submit' : 'button', class: `btn ${c.kind ?? ''}`, onclick: c === main ? undefined : () => box.close(c.id) }, c.label)))))
    document.body.append(box)
    box.showModal()
    field?.focus()
  })
}
