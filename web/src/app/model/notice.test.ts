import { describe, expect, it } from 'vitest'
import { golden } from '../../lib/testing/golden'
import type { MeResponse, SubView } from '../../lib/types.gen'
import { homeNotice } from './notice'

const withSub = golden<MeResponse>('me_with_sub')
const noSub = golden<MeResponse>('me_no_sub')
const sub = (over: Partial<SubView>): MeResponse => ({ ...withSub, sub: { ...(withSub.sub as SubView), ...over } })
const brief = (me: MeResponse, devices: number | null) => {
  const n = homeNotice(me, devices)
  return n && `${n.kind}:${n.tone}:${n.action.to}`
}

describe('предупреждение главной', () => {
  // Одно, самое срочное: кончилась, мягкий доступ, скоро кончится, ни одного устройства. Без повода ничего.
  const cases: [string, MeResponse, number | null, string | null][] = [
    ['всё в порядке', withSub, 2, null],
    ['устройства не загрузились', withSub, null, null],
    ['нет устройств', withSub, 0, 'no_devices:accent:/connect'],
    ['скоро кончится важнее устройств', sub({ ending: true, days_left: 2 }), 0, 'ending:warn:/buy'],
    ['мягкий доступ', golden<MeResponse>('me_grace'), 3, 'grace:warn:/buy'],
    ['кончилась без устройств', sub({ state: 'expired', days_left: 0 }), 0, 'expired:danger:/buy'],
    ['подписки нет', noSub, 0, null],
  ]
  it.each(cases)('%s', (_, me, devices, want) => {
    expect(brief(me, devices)).toBe(want)
  })

  it('скоро кончится: сколько дней и сколько устройств остановится', () => {
    const n = homeNotice(sub({ ending: true, days_left: 2 }), 3)
    expect(n?.title).toEqual({ key: 'app.notice_ending', vars: { n: 2 } })
    expect(n?.text).toEqual({ key: 'app.notice_ending_devices', vars: { n: 3 } })
    expect(homeNotice(sub({ ending: true, days_left: 0 }), null)?.title.key).toBe('app.notice_ending_today')
    expect(homeNotice(sub({ ending: true, days_left: 2 }), null)?.text.key).toBe('app.notice_ending_hint')
  })

  it('пробная ведёт «Купить», платная «Продлить»', () => {
    expect(homeNotice(sub({ ending: true, trial: true }), 1)?.action.key).toBe('app.home_buy')
    expect(homeNotice(sub({ ending: true }), 1)?.action.key).toBe('app.home_renew')
    expect(homeNotice(withSub, 0)?.action.key).toBe('app.home_connect')
  })
})
