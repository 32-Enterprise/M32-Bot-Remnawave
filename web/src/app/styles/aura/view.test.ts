import { describe, expect, it } from 'vitest'
import { golden } from '../../../lib/testing/golden'
import { amount, format } from '../../../lib/texts'
import type { HistoryItem, MeResponse, SubView } from '../../../lib/types.gen'
import { byDay, countParts, dayMonth, dialShare, initial, moneyParts, orbsOf, planDots, renewTile, statusOf } from './view'

const withSub = golden<MeResponse>('me_with_sub')
const sub = (over: Partial<SubView>): MeResponse => ({ ...withSub, sub: { ...(withSub.sub as SubView), ...over } })

describe('«Свет»: подача по данным абонента', () => {
  it('пилюля состояния: подпись и тон по подписке', () => {
    expect(statusOf(withSub)).toEqual({ key: 'app.home_status_active', tone: 'ok' })
    expect(statusOf(sub({ trial: true }))).toEqual({ key: 'app.home_status_trial', tone: 'ok' })
    expect(statusOf(sub({ ending: true }))).toEqual({ key: 'app.aura_status_ending', tone: 'warn' })
    expect(statusOf(golden<MeResponse>('me_grace'))).toEqual({ key: 'app.home_status_grace', tone: 'warn' })
    expect(statusOf(sub({ state: 'expired' }))).toEqual({ key: 'app.home_status_expired', tone: 'danger' })
    expect(statusOf(golden<MeResponse>('me_no_sub'))).toEqual({ key: 'app.aura_status_none', tone: 'idle' })
  })

  it('дуга циферблата: 30 дней вперёд, у кончившейся и без подписки пусто', () => {
    expect(dialShare(sub({ days_left: 15 }))).toBe(0.5)
    expect(dialShare(sub({ days_left: 90 }))).toBe(1)
    expect(dialShare(sub({ state: 'expired', days_left: 0 }))).toBe(0)
    expect(dialShare(golden<MeResponse>('me_no_sub'))).toBe(0)
  })

  it('дата словами и сумма крупно по языку', () => {
    expect(dayMonth('2026-12-30T12:00:00Z', 'ru')).toBe('30 декабря')
    expect(dayMonth('2026-12-30T12:00:00Z', 'en')).toBe('December 30')
    const t = (key: string, vars?: Record<string, string | number>) => format(key === 'app.money' ? '{amount} ₽' : key, vars)
    expect(moneyParts(t, 3200000, 'ru')).toEqual({ value: amount(3200000, 'ru'), unit: '₽' })
    expect(moneyParts(t, 32050, 'ru').value).toBe('320,50')
  })

  it('число крупно отдельно от слова в нужной форме; число не в начале текста: текст целиком', () => {
    const tr = (tpl: string) => (_: string, vars?: Record<string, string | number>) => format(tpl, vars)
    const forms = tr('{n|устройство|устройства|устройств}')
    expect(countParts(forms, 'app.aura_devices_count', 1)).toEqual({ value: '1', unit: 'устройство' })
    expect(countParts(forms, 'app.aura_devices_count', 3)).toEqual({ value: '3', unit: 'устройства' })
    expect(countParts(forms, 'app.aura_devices_count', 11)).toEqual({ value: '11', unit: 'устройств' })
    expect(countParts(tr('подключено {n|устройство|устройства|устройств}'), 'k', 2)).toEqual({ value: '', unit: 'подключено 2 устройства' })
  })

  it('выписка по дням: подряд идущие движения одного дня вместе, порядок прежний', () => {
    const op = (at: string, amount: number): HistoryItem => ({ created_at: at, amount, reason: 'topup' })
    const days = byDay([op('2026-12-08T12:00:00', 500), op('2026-12-08T09:30:00', -250), op('2026-12-04T18:00:00', 100)], 'ru')
    expect(days.map((d) => [d.label, d.items.map((x) => x.amount)])).toEqual([
      ['8 декабря', [500, -250]],
      ['4 декабря', [100]],
    ])
  })

  it('буква аватара', () => {
    expect(initial('@ivan')).toBe('I')
    expect(initial('анна')).toBe('А')
    expect(initial('')).toBe('?')
  })

  it('точки тарифа: по устройству, от 10 и без лимита две строки по пять', () => {
    for (const n of [1, 2, 3, 4, 5, 6, 7, 9]) expect(planDots(n), String(n)).toHaveLength(n)
    expect(planDots(0)).toHaveLength(10)
    expect(planDots(25)).toHaveLength(10)
    for (const [x, y, r] of planDots(10)) {
      expect(x - r).toBeGreaterThanOrEqual(0)
      expect(x + r).toBeLessThanOrEqual(24)
      expect(y).toBeGreaterThan(0)
    }
  })
})

describe('«Свет»: действия и плитки главной', () => {
  const all = ['balance', 'gifts', 'support', 'devices']
  const kinds = (me: MeResponse, main: { kind: string; to: string; key: string }) => orbsOf(me, main).map((o) => `${o.kind}${o.lead ? '!' : ''}`)
  const connect = { kind: 'connect', to: '/connect', key: 'app.home_connect' }

  it('подписка идёт: главное подключить, дальше продлить, пополнить, подарить', () => {
    expect(kinds({ ...withSub, features: all }, connect)).toEqual(['connect!', 'renew', 'topup', 'gift'])
  })

  it('пробная: купить вместо продлить', () => {
    expect(kinds({ ...sub({ trial: true }), features: all }, connect)).toEqual(['connect!', 'buy', 'topup', 'gift'])
  })

  it('кончилась: главное продлить, подключения нет, есть поддержка', () => {
    const me = { ...sub({ state: 'expired' }), features: all }
    expect(kinds(me, { kind: 'renew', to: '/buy', key: 'app.home_renew' })).toEqual(['renew!', 'topup', 'gift', 'support'])
  })

  it('выключенные разделы не показываются', () => {
    expect(kinds({ ...withSub, features: [] }, connect)).toEqual(['connect!', 'renew'])
    expect(orbsOf(golden<MeResponse>('me_no_sub'), connect)).toEqual([])
  })

  it('третья плитка по продлению: запланировано ли продление и чем, говорит сервер', () => {
    const at = '2026-04-07T12:00:00Z'
    expect(renewTile(withSub)).toBe('renew')
    expect(renewTile(sub({ auto_renew: true, renew_at: at }))).toBe('autorenew')
    expect(renewTile(sub({ auto_renew: true, renew_at: at, renew_autopay: true }))).toBe('autopay')
    // Автопродление включено, а продлить с баланса уже нельзя (мягкий доступ): плитка продления.
    expect(renewTile(sub({ auto_renew: true, renew_at: null }))).toBe('renew')
    expect(renewTile(sub({ trial: true }))).toBe('buy')
    expect(renewTile(sub({ imported: true }))).toBe('buy')
  })
})
