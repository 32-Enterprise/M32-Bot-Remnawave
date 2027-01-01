import { describe, expect, it, vi } from 'vitest'
import { ApiError, NetworkError } from '../../lib/api'
import { golden } from '../../lib/testing/golden'
import type { ErrorBody, MeResponse, SubView } from '../../lib/types.gen'
import { testDeps } from './testDeps'
import { FreeTrial, PaidTrial } from './trial.svelte'

const me = golden<MeResponse>('me_no_sub')

describe('бесплатный пробный', () => {
  it('берётся, главная перечитана, экран подключения', async () => {
    const trial = vi.fn(async () => ({}) as SubView)
    const { d, go, loader } = testDeps({ trial }, me)
    const f = new FreeTrial(d)
    await f.start()
    expect(trial).toHaveBeenCalledOnce()
    expect(loader.refresh).toHaveBeenCalled()
    expect(go).toHaveBeenCalledWith('/connect')
    expect(f.busy).toBe(false)
  })

  it('отказ: текст с кодом, остаёмся на главной', async () => {
    const { d, go } = testDeps({ trial: vi.fn(async () => Promise.reject(new ApiError(409, { code: 'E3003', text: 'Уже брали' } as ErrorBody))) }, me)
    const f = new FreeTrial(d)
    await f.start()
    expect(f.failure).toBe('Уже брали (E3003)')
    expect(f.channel).toBe('')
    expect(go).not.toHaveBeenCalled()
  })

  it('нужна подписка на канал: отказ и ссылка на канал', async () => {
    const e = golden<ErrorBody>('trial_channel')
    const trial = vi.fn(async (): Promise<SubView> => Promise.reject(new ApiError(409, e)))
    const { d, go } = testDeps({ trial }, me)
    const f = new FreeTrial(d)
    await f.start()
    expect(f.failure).toBe(`${e.text} (E3011)`)
    expect(f.channel).toBe('https://t.me/news')
    expect(go).not.toHaveBeenCalled()
    trial.mockResolvedValueOnce({} as SubView)
    await f.start()
    expect(f.channel).toBe('')
    expect(go).toHaveBeenCalledWith('/connect')
  })
})

describe('платный пробный', () => {
  it('оплата с ключом по цене предложения, подключение', async () => {
    const paidTrial = vi.fn(async () => ({ queued: false }) as never)
    const { d, go } = testDeps({ paidTrial }, me)
    await new PaidTrial(d).pay(1, 30, 1000)
    expect(paidTrial).toHaveBeenCalledWith(1, 30, 1000, expect.stringMatching(/^[A-Za-z0-9_-]{16,64}$/))
    expect(go).toHaveBeenCalledWith('/connect')
  })

  it('не хватает: главная перечитана, затем пополнение на разницу', async () => {
    const e = golden<ErrorBody>('buy_need_money')
    const { d, go, loader } = testDeps({ paidTrial: vi.fn(async () => Promise.reject(new ApiError(402, e))) }, me)
    await new PaidTrial(d).pay(1, 30, 1000)
    expect(go).toHaveBeenCalledWith(`/topup/${e.money?.missing}`)
    expect(vi.mocked(loader.refresh).mock.invocationCallOrder[0]).toBeLessThan(go.mock.invocationCallOrder[0]!)
  })

  it('цена изменилась: главная перечитана, текст отказа; нет связи: «нет связи»', async () => {
    const { d, loader } = testDeps({ paidTrial: vi.fn(async () => Promise.reject(new ApiError(409, { code: 'E3016', text: 'Цена другая' } as ErrorBody))) }, me)
    const p = new PaidTrial(d)
    await p.pay(1, 30, 1000)
    expect(p.failure).toBe('Цена другая (E3016)')
    expect(loader.refresh).toHaveBeenCalled()
    const off = new PaidTrial(testDeps({ paidTrial: vi.fn(async () => Promise.reject(new NetworkError())) }, me).d)
    await off.pay(1, 30, 1000)
    expect(off.failure).toBe('app.offline')
  })
})
