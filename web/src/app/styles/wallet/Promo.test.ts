import { afterEach, describe, expect, it, vi } from 'vitest'
import { ApiError } from '../../../lib/api'
import { golden } from '../../../lib/testing/golden'
import { fakeApp, flushSync, render } from '../../../lib/testing/mountTexts'
import type { ErrorBody, MeResponse, PromoResponse } from '../../../lib/types.gen'
import Promo from './Promo.svelte'

const dict = { 'app.money': '{amount} ₽', 'app.promo_money': 'Начислено {amount}', 'app.promo_days': 'Дней: {days}' }

let stop: (() => void) | undefined
afterEach(() => stop?.())

async function show(promo: (code: string) => Promise<PromoResponse>) {
  const ep = { promo: vi.fn(promo) }
  const f = fakeApp(golden<MeResponse>('me_with_sub'), ep as never, { style: 'wallet' })
  await f.loader.reload()
  const r = render(Promo, {}, dict, f.extra)
  stop = r.unmount
  flushSync()
  return { ...r, ep }
}

function type(root: HTMLElement, code: string) {
  const input = root.querySelector('input') as HTMLInputElement
  input.value = code
  input.dispatchEvent(new Event('input'))
  flushSync()
}

const submit = (root: HTMLElement) => root.querySelector('.w-mainbar button') as HTMLButtonElement

describe('промокод «Кошелька»', () => {
  it('пустой код не отправить, код без пробелов по краям, результат строкой с отметкой', async () => {
    const { root, ep } = await show(async () => golden<PromoResponse>('promo_money'))
    expect(submit(root).disabled).toBe(true)
    type(root, '  WINTER ')
    submit(root).click()
    await vi.waitFor(() => {
      flushSync()
      expect(root.querySelector('[role="status"]')?.textContent).toContain('Начислено')
    })
    expect(ep.promo).toHaveBeenCalledWith('WINTER')
    expect((root.querySelector('input') as HTMLInputElement).value).toBe('')
  })

  it('дни: число дней в результате', async () => {
    const { root } = await show(async () => ({ kind: 'days', value: 7 }) as PromoResponse)
    type(root, 'DAYS')
    submit(root).click()
    await vi.waitFor(() => {
      flushSync()
      expect(root.querySelector('[role="status"]')?.textContent).toContain('Дней: 7')
    })
  })

  it('ошибка с кодом, поле подсвечено', async () => {
    const e = golden<ErrorBody>('error_not_found')
    const { root } = await show(() => Promise.reject(new ApiError(404, e)))
    type(root, 'NOPE')
    submit(root).click()
    await vi.waitFor(() => {
      flushSync()
      expect(root.querySelector('[role="alert"]')?.textContent).toContain('E1001')
    })
    expect(root.querySelector('input')?.getAttribute('aria-invalid')).toBe('true')
  })
})
