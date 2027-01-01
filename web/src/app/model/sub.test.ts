import { describe, expect, it, vi } from 'vitest'
import { ApiError } from '../../lib/api'
import { golden } from '../../lib/testing/golden'
import type { ErrorBody, MeResponse, SubView } from '../../lib/types.gen'
import { SubActions } from './sub.svelte'
import { testDeps } from './testDeps'

const me = golden<MeResponse>('me_with_sub')
const sub = golden<SubView>('trial')
const key = expect.stringMatching(/^[A-Za-z0-9_-]{16,64}$/)

describe('подписка: действия', () => {
  it('докупка устройства и трафика: с ключом повтора, вопрос закрыт, главная перечитана', async () => {
    const buyDevice = vi.fn(async (..._a: unknown[]) => sub)
    const buyTraffic = vi.fn(async (..._a: unknown[]) => sub)
    const { d, loader } = testDeps({ buyDevice, buyTraffic }, me)
    const s = new SubActions(d)
    s.asking = 'cancel'
    await s.buyDevice(10000)
    expect(buyDevice).toHaveBeenCalledWith(10000, key)
    expect([s.asking, s.failure, s.busy]).toEqual(['', '', false])
    await s.buyTraffic(50, 50000)
    expect(buyTraffic).toHaveBeenCalledWith(50, 50000, key)
    expect(loader.refresh).toHaveBeenCalledTimes(2)
  })

  it('цена пакета трафика изменилась: отказ E3016 на экране, главная перечитана с новой ценой', async () => {
    const changed = new ApiError(409, { ...golden<ErrorBody>('error_not_found'), code: 'E3016', text: 'Цена изменилась' })
    const buyTraffic = vi.fn(async (..._a: unknown[]) => Promise.reject(changed))
    const { d, loader } = testDeps({ buyTraffic }, me)
    const s = new SubActions(d)
    await s.buyTraffic(10, 15000)
    expect(buyTraffic).toHaveBeenCalledWith(10, 15000, key)
    expect(s.failure).toBe('Цена изменилась (E3016)')
    expect(loader.refresh).toHaveBeenCalledOnce()
  })

  it('цена устройства изменилась: отказ E3016 на экране, главная перечитана с новой ценой', async () => {
    const changed = new ApiError(409, { ...golden<ErrorBody>('error_not_found'), code: 'E3016', text: 'Цена изменилась' })
    const buyDevice = vi.fn(async (..._a: unknown[]) => Promise.reject(changed))
    const { d, loader } = testDeps({ buyDevice }, me)
    const s = new SubActions(d)
    await s.buyDevice(10000)
    expect(buyDevice).toHaveBeenCalledWith(10000, key)
    expect(s.failure).toBe('Цена изменилась (E3016)')
    expect(loader.refresh).toHaveBeenCalledOnce()
  })

  it('автопродление, отмена смены, автоплатёж: свой вызов и главная перечитана', async () => {
    const ep = {
      autorenew: vi.fn(async (..._a: unknown[]) => sub),
      cancelPlan: vi.fn(async (..._a: unknown[]) => sub),
      recurringOff: vi.fn(async () => ({})),
      recurringConfirm: vi.fn(async (..._a: unknown[]) => ({})),
    }
    const { d, loader } = testDeps(ep as never, me)
    const s = new SubActions(d)
    await s.autorenew(true)
    expect(ep.autorenew).toHaveBeenCalledWith(true)
    s.asking = 'cancel'
    await s.cancelPlan()
    expect(ep.cancelPlan).toHaveBeenCalledWith(key)
    expect(s.asking).toBe('')
    await s.autopayOff()
    expect(ep.recurringOff).toHaveBeenCalledOnce()
    await s.confirmAutopay(7, 30000)
    expect(ep.recurringConfirm).toHaveBeenCalledWith(7, 30000)
    expect(loader.refresh).toHaveBeenCalledTimes(4)
  })
})
