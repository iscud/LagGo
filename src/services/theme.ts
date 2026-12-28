import type { Settings } from './api'

const dark = matchMedia('(prefers-color-scheme: dark)')
let choice: Settings['theme'] = 'system'

export const current = () => (choice === 'system' ? (dark.matches ? 'dark' : 'light') : choice)

function apply() {
  document.documentElement.dataset.theme = current()
  if (choice === 'system') window.runtime?.WindowSetSystemDefaultTheme?.()
  else if (choice === 'dark') window.runtime?.WindowSetDarkTheme?.()
  else window.runtime?.WindowSetLightTheme?.()
}

export function setTheme(next: Settings['theme']) {
  choice = next
  apply()
}

dark.addEventListener('change', apply)
