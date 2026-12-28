const calm = matchMedia('(prefers-reduced-motion: reduce)')
export const ease = 'cubic-bezier(.22, .8, .24, 1)'

function run(el: Element, frames: Keyframe[], options: KeyframeAnimationOptions): Promise<unknown> {
  if (calm.matches || !el.isConnected) return Promise.resolve()
  return el.animate(frames, { easing: ease, ...options }).finished.catch(() => undefined)
}

const sign = () => (document.documentElement.dir === 'rtl' ? -1 : 1)

export type Motion = 'forward' | 'back' | 'fade'

export function enter(el: Element, motion: Motion) {
  const from = {
    forward: `translateX(${28 * sign()}px)`, back: `translateX(${-28 * sign()}px)`, fade: 'translateY(6px)',
  }[motion]
  void run(el, [{ opacity: 0, transform: from }, { opacity: 1, transform: 'none' }], { duration: motion === 'fade' ? 240 : 340 })
}

export const arrive = (el: Element, index: number) =>
  void run(el, [{ opacity: 0, transform: 'translateY(14px)' }, { opacity: 1, transform: 'none' }], { duration: 380, delay: index * 24, fill: 'backwards' })

export function reveal(origin: Element | null, change: () => void) {
  if (calm.matches || !document.startViewTransition) return change()
  const box = origin?.getBoundingClientRect()
  const x = box ? box.x + box.width / 2 : innerWidth / 2
  const y = box ? box.y + box.height / 2 : 0
  const radius = Math.hypot(Math.max(x, innerWidth - x), Math.max(y, innerHeight - y))
  const t = document.startViewTransition(change)
  t.ready.then(() => document.documentElement.animate(
    { clipPath: [`circle(0 at ${x}px ${y}px)`, `circle(${radius}px at ${x}px ${y}px)`] },
    { duration: 560, easing: 'cubic-bezier(.4, 0, .2, 1)', pseudoElement: '::view-transition-new(root)' })).catch(() => undefined)
}
