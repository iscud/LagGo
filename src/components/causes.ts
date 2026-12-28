import type { Cause, LagEvent } from '../services/api'
import type { Icon } from '../utils/dom'

export const causeIcon: Record<Cause, Icon> = { home: 'router', isp: 'isp', server: 'game', load: 'load', pc: 'pc', unknown: 'unknown' }
const order: Cause[] = ['isp', 'home', 'server', 'load', 'pc', 'unknown']
export interface Tally { cause: Cause; count: number; seconds: number }

export function tally(events: LagEvent[]): Tally[] {
  const found = new Map<Cause, Tally>()
  for (const e of events) {
    const one = found.get(e.cause) ?? { cause: e.cause, count: 0, seconds: 0 }
    one.count++
    one.seconds += (e.end - e.start) / 1000
    found.set(e.cause, one)
  }
  return [...found.values()].sort((a, b) => b.count - a.count || b.seconds - a.seconds || order.indexOf(a.cause) - order.indexOf(b.cause))
}
