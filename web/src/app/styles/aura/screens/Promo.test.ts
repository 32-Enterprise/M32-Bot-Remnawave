import { afterEach, describe, expect, it, vi } from 'vitest'
import { ApiError } from '../../../../lib/api'
import { golden } from '../../../../lib/testing/golden'
import { fakeApp, flushSync, render } from '../../../../lib/testing/mountTexts'
import type { ErrorBody, MeResponse, PromoResponse } from '../../../../lib/types.gen'
import Promo from './Promo.svelte'

const dict = { 'app.promo_apply': 'Применить', 'app.aura_promo_money': 'На баланс зачислено {amount}', 'app.aura_promo_days': '+{days|день|дня|дней} к подписке', 'app.money': '{amount} ₽' }

let stop: (() => void) | undefined
afterEach(() => stop?.())

async function show(promo: (code: string) => Promise<PromoResponse>) {
  const ep = { promo: vi.fn(promo) }
  const f = fakeApp(golden<MeResponse>('me_with_sub'), ep as never, { style: 'aura' })
  await f.loader.reload()
  const r = render(Promo, {}, dict, f.extra)
  stop = r.unmount
  flushSync()
  return { ...r, ep }
}

function send(root: HTMLElement, code: string) {
  const input = root.querySelector('input') as HTMLInputElement
  input.value = code
  input.dispatchEvent(new Event('input'))
  flushSync()
  ;(root.querySelector('button[type=submit]') as HTMLButtonElement).click()
  flushSync()
}

describe('промокод «Свет»', () => {
  it('пустой код не отправить, верный код: начисление строкой с галкой', async () => {
    const { root, ep } = await show(async () => golden<PromoResponse>('promo_money'))
    expect((root.querySelector('button[type=submit]') as HTMLButtonElement).disabled).toBe(true)
    send(root, '  SPRING ')
    await vi.waitFor(() => expect(root.querySelector('[role=status]')?.textContent).toContain('На баланс зачислено 150 ₽'))
    expect(ep.promo).toHaveBeenCalledWith('SPRING')
  })

  it('отказ: текст с кодом', async () => {
    const e = { ...golden<ErrorBody>('error_not_found'), code: 'E4001', text: 'Код не найден' }
    const { root } = await show(async () => Promise.reject(new ApiError(404, e)))
    send(root, 'NOPE')
    await vi.waitFor(() => expect(root.querySelector('[role=alert]')?.textContent).toContain('E4001'))
  })
})
