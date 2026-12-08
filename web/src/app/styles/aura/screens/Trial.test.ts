import { afterEach, describe, expect, it, vi } from 'vitest'
import { golden } from '../../../../lib/testing/golden'
import { fakeApp, flushSync, render } from '../../../../lib/testing/mountTexts'
import type { MeResponse, TariffsResponse } from '../../../../lib/types.gen'
import Trial from './Trial.svelte'

const dict = {
  'app.trial_title': 'Пробный период',
  'app.trial_unavailable': 'Платный пробный период сейчас недоступен',
  'app.trial_intro': 'Пробный на {days} дней за {price}',
  'app.trial_confirm': 'Пробный {days} дней, затем {tariff}',
  'app.trial_pay': 'Оплатить {price}',
  'app.aura_months': '{n|месяц|месяца|месяцев}',
  'app.money': '{amount} ₽',
}

let stop: (() => void) | undefined
afterEach(() => {
  stop?.()
  window.location.hash = ''
})

async function show(me: MeResponse, ep: Record<string, unknown> = {}) {
  const all = { tariffs: vi.fn(async () => golden<TariffsResponse>('tariffs')), ...ep }
  const f = fakeApp(me, all as never, { style: 'aura' })
  await f.loader.reload()
  const r = render(Trial, { params: {} }, dict, f.extra)
  stop = r.unmount
  await new Promise((res) => setTimeout(res, 0))
  flushSync()
  return r
}

const offer = { price: 9900, days: 7, free_too: false }

describe('платный пробный «Свет»', () => {
  it('предложения нет: так и сказано, оплаты нет', async () => {
    const { root } = await show(golden<MeResponse>('me_no_sub'))
    expect(root.textContent).toContain('сейчас недоступен')
    expect(root.querySelector('.au-dock')).toBeNull()
  })

  it('тариф после пробного и оплата цены предложения, дальше подключение', async () => {
    const paidTrial = vi.fn(async () => ({}))
    const { root } = await show({ ...golden<MeResponse>('me_no_sub'), paid_trial: offer }, { paidTrial })
    expect(root.textContent).toContain('Пробный на 7 дней за 99 ₽')
    expect(root.querySelector('.au-dock')?.textContent).toContain('Пробный 7 дней, затем Месяц')
    const pay = [...root.querySelectorAll('button')].find((b) => b.textContent?.trim() === 'Оплатить 99 ₽')
    pay?.click()
    flushSync()
    await vi.waitFor(() => expect(window.location.hash).toBe('#/connect'))
    expect(paidTrial).toHaveBeenCalledWith(1, 30, 9900, expect.any(String))
  })
})
