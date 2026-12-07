import { describe, expect, it } from 'vitest'
import { golden } from '../../lib/testing/golden'
import type { MeResponse, PaidTrialView, SubView } from '../../lib/types.gen'
import { homeActions, homeBlocks, homeKind, isLive, termShare, untilOf } from './home'

const withSub = golden<MeResponse>('me_with_sub')
const noSub = golden<MeResponse>('me_no_sub')
const sub = (over: Partial<SubView>): MeResponse => ({ ...withSub, sub: { ...(withSub.sub as SubView), ...over } })
const paid = (free_too: boolean): PaidTrialView => ({ price: 1000, days: 3, free_too })
const kinds = (me: MeResponse) => homeActions(me).map((a) => `${a.kind}${a.main ? '!' : ''}`)

describe('главная: состояние подписки', () => {
  it('идёт, скоро кончится, кончилась, нет', () => {
    expect(homeKind(withSub)).toBe('active')
    expect(homeKind(sub({ ending: true }))).toBe('ending')
    expect(homeKind(golden<MeResponse>('me_grace'))).toBe('ending') // мягкий доступ кончается скоро
    expect(homeKind(sub({ state: 'expired', days_left: 0 }))).toBe('expired')
    expect(homeKind(noSub)).toBe('none')
  })

  it('доступ есть у живой подписки, пробной и в мягком доступе', () => {
    expect(isLive(withSub.sub)).toBe(true)
    expect(isLive(sub({ state: 'trial' }).sub)).toBe(true)
    expect(isLive(sub({ state: 'grace' }).sub)).toBe(true)
    expect(isLive(sub({ state: 'expired' }).sub)).toBe(false)
    expect(isLive(null)).toBe(false)
  })

  it('полоса срока на 30 дней и дата конца доступа', () => {
    expect(termShare(15)).toBe(0.5)
    expect(termShare(90)).toBe(1)
    expect(termShare(-1)).toBe(0)
    const grace = golden<MeResponse>('me_grace').sub as SubView
    expect(untilOf(grace)).toBe(grace.grace_until)
    expect(untilOf(withSub.sub as SubView)).toBe(withSub.sub?.expires_at)
  })
})

describe('главная: действия', () => {
  const cases: [string, MeResponse, string[]][] = [
    ['подписка идёт', withSub, ['connect!']],
    ['мягкий доступ', sub({ state: 'grace' }), ['connect!']],
    ['кончилась платная', sub({ state: 'expired' }), ['renew!']],
    ['кончилась пробная', sub({ state: 'expired', trial: true }), ['buy!']],
    ['нет, бесплатный пробный', { ...noSub, trial_available: true, paid_trial: null }, ['trial!']],
    ['нет, только платный пробный', { ...noSub, trial_available: true, paid_trial: paid(false) }, ['trial_paid!']],
    ['нет, оба пробных', { ...noSub, trial_available: true, paid_trial: paid(true) }, ['trial!', 'trial_paid']],
    ['нет, пробного нет', { ...noSub, trial_available: false, paid_trial: paid(true) }, ['buy!']],
  ]
  for (const [name, me, want] of cases) {
    it(name, () => expect(kinds(me)).toEqual(want))
  }

  it('куда ведут и цена платного пробного', () => {
    const [free, pay] = homeActions({ ...noSub, trial_available: true, paid_trial: paid(true) })
    expect(free).toMatchObject({ to: '', key: 'app.home_trial' })
    expect(pay).toMatchObject({ to: '/trial', key: 'app.home_trial_paid', price: 1000 })
    expect(homeActions(withSub)[0]).toMatchObject({ to: '/connect', key: 'app.home_connect' })
  })

  it('блоки: доступ у живой подписки, продление ещё и без подписки с пробным', () => {
    expect(homeBlocks(withSub)).toEqual({ access: true, renew: true })
    expect(homeBlocks(sub({ state: 'expired' }))).toEqual({ access: false, renew: false })
    expect(homeBlocks({ ...noSub, trial_available: true })).toEqual({ access: false, renew: true })
    expect(homeBlocks({ ...noSub, trial_available: false })).toEqual({ access: false, renew: false })
  })
})
