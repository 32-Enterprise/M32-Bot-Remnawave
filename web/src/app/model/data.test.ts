import { get, type Readable } from 'svelte/store'
import { describe, expect, it, vi } from 'vitest'
import type { Loader, View } from '../../lib/view'
import type { Endpoints } from '../endpoints'
import { connectLoader, devicesLoader, giftsLoader, historyLoader, refGot, refHint, refLoader, refTile, tariffsLoader } from './data'

const settle = () => new Promise((r) => setTimeout(r, 0))

function api() {
  return {
    tariffs: vi.fn(async () => ({ tariffs: [] })),
    devices: vi.fn(async () => ({ devices: [{ hwid: 'a' }] })),
    connect: vi.fn(async () => ({ sub_url: 'https://x/sub', apps: [] })),
    history: vi.fn(async () => ({ items: [{ amount: 1, reason: 'topup', created_at: '' }] })),
    ref: vi.fn(async () => ({ link: 'l', invited: 2, bought: 1, earned: 100, reward: 'money', days: 0, earned_days: 0, withdraw: null })),
    gifts: vi.fn(async () => ({ gifts: [] })),
  }
}

describe('чтение для видов', () => {
  it('каждый загрузчик зовёт свой вызов и отдаёт ответ', async () => {
    const ep = api()
    const d = { ep: ep as unknown as Endpoints }
    const all: Readable<View<unknown>>[] = [tariffsLoader(d), devicesLoader(d), connectLoader(d), historyLoader(d), refLoader(d), giftsLoader(d)]
    await settle()
    for (const [name, fn] of Object.entries(ep)) expect(fn, name).toHaveBeenCalledOnce()
    for (const l of all) expect(get(l).status).toBe('ready')
    expect(get(devicesLoader(d))).toEqual({ status: 'loading' })
  })

  it('выключенный раздел: запроса нет, ответ пустой', async () => {
    const ep = api()
    const d = { ep: ep as unknown as Endpoints }
    const off: Readable<View<unknown>>[] = [devicesLoader(d, false), connectLoader(d, false), historyLoader(d, false), refLoader(d, false), giftsLoader(d, false)]
    await settle()
    for (const name of ['devices', 'connect', 'history', 'ref', 'gifts'] as const) expect(ep[name], name).not.toHaveBeenCalled()
    expect(off.map((l) => get(l))).toEqual([
      { status: 'ready', data: { devices: [] } },
      { status: 'ready', data: { sub_url: '', apps: [] } },
      { status: 'ready', data: { items: [] } },
      { status: 'ready', data: { link: '', invited: 0, bought: 0, earned: 0, reward: 'money', days: 0, earned_days: 0, withdraw: null } },
      { status: 'ready', data: { gifts: [] } },
    ])
  })

  it('без автозапуска: запроса нет до первого reload', async () => {
    const ep = api()
    const d = { ep: ep as unknown as Endpoints }
    const lazy: Loader<unknown>[] = [tariffsLoader(d, { auto: false }), devicesLoader(d, true, { auto: false }), connectLoader(d, true, { auto: false })]
    await settle()
    for (const name of ['tariffs', 'devices', 'connect'] as const) expect(ep[name], name).not.toHaveBeenCalled()
    for (const l of lazy) expect(get(l).status).toBe('loading')
    await Promise.all(lazy.map((l) => l.reload()))
    for (const name of ['tariffs', 'devices', 'connect'] as const) expect(ep[name], name).toHaveBeenCalledOnce()
    for (const l of lazy) expect(get(l).status).toBe('ready')
  })

  // Режимы не смешиваются: в режиме денег ни слова о днях, в режиме дней ни слова о бонусе на баланс.
  const t = (k: string, v?: Record<string, unknown>) => (v ? `${k}:${JSON.stringify(v)}` : k)
  const ref = { link: 'l', invited: 0, bought: 0, earned: 1500, reward: 'money', days: 0, earned_days: 0, withdraw: null }
  const days = { ...ref, earned: 0, reward: 'days', days: 7, earned_days: 14 }
  const wd = { on: true, min: 50000, available: 1500, later: 0, later_at: null, paid: 0, open: null, history: [] }

  it('подсказка приглашения по режиму бонуса; дней ноль или не загрузилось: пусто', () => {
    expect(refHint(ref, t)).toBe('app.ref_hint')
    expect(refHint({ ...ref, withdraw: wd }, t)).toBe('app.ref_hint_withdraw')
    // Вывод выключен, а заявка осталась: подсказка без вывода.
    expect(refHint({ ...ref, withdraw: { ...wd, on: false } }, t)).toBe('app.ref_hint')
    expect(refHint(days, t)).toBe('app.ref_hint_days:{"days":7}')
    expect(refHint({ ...days, days: 0 }, t)).toBe('')
    expect(refHint(null, t)).toBe('')
  })

  it('короткая подпись плитки «Друзья» по режиму бонуса', () => {
    expect(refTile(ref, t, 'app.wallet_ref_hint')).toBe('app.wallet_ref_hint')
    expect(refTile({ ...ref, withdraw: wd }, t, 'app.wallet_ref_hint')).toBe('app.wallet_ref_hint_withdraw')
    expect(refTile(days, t, 'app.wallet_ref_hint')).toBe('app.wallet_ref_hint_days:{"days":7}')
    expect(refTile({ ...days, days: 0 }, t, 'app.wallet_ref_hint')).toBe('')
    expect(refTile(null, t, 'app.wallet_ref_hint')).toBe('')
  })

  it('сколько получено за друзей: деньги или дни подписки с подписью', () => {
    const tm = (k: string, v?: Record<string, unknown>) => (k === 'app.money' ? `${v?.amount} ₽` : k)
    expect(refGot(ref, tm, 'ru')).toEqual({ value: '15 ₽', label: 'app.ref_earned' })
    expect(refGot(days, tm, 'ru')).toEqual({ value: '14', label: 'app.ref_earned_days' })
  })
})
