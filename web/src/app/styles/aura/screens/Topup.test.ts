import { afterEach, describe, expect, it, vi } from 'vitest'
import { golden } from '../../../../lib/testing/golden'
import { fakeApp, flushSync, render } from '../../../../lib/testing/mountTexts'
import type { MeResponse, TopupResponse } from '../../../../lib/types.gen'
import Topup from './Topup.svelte'

const dict = {
  'app.topup_gateways': 'Как оплатить {amount}',
  'app.topup_bad_amount': 'Целое число рублей до {max}',
  'app.aura_pay': 'Оплатить {price}',
  'app.connect_next': 'Дальше',
  'app.topup_check': 'Я оплатил, проверить',
  'app.money': '{amount} ₽',
}

let stop: (() => void) | undefined
afterEach(() => {
  stop?.()
  window.location.hash = ''
})

function meWith(gateways: string[]): MeResponse {
  const me = golden<MeResponse>('me_no_sub')
  return { ...me, gateways: gateways.map((name) => ({ name, title: name === 'stars' ? 'Telegram Stars' : `Касса ${name}` })) }
}

async function show(params: Record<string, string>, ep: Record<string, unknown> = {}, gateways = ['manual', 'fake', 'stars']) {
  const f = fakeApp(meWith(gateways), ep as never, { style: 'aura' })
  await f.loader.reload()
  const r = render(Topup, { params }, dict, f.extra)
  stop = r.unmount
  await new Promise((res) => setTimeout(res, 0))
  flushSync()
  return r
}

const press = (root: HTMLElement, text: string) => {
  const b = [...root.querySelectorAll('button')].find((x) => x.textContent?.trim().includes(text))
  expect(b, `нет кнопки «${text}»`).toBeDefined()
  b?.click()
  flushSync()
}

describe('пополнение «Свет»', () => {
  it('готовая сумма ведёт к способам оплаты', async () => {
    const { root } = await show({})
    press(root, '100 ₽')
    expect(window.location.hash).toBe('#/topup/10000')
  })

  it('своя сумма: целые рубли, мусор отклоняется', async () => {
    const { root } = await show({})
    const input = root.querySelector('input') as HTMLInputElement
    input.value = '5.5'
    input.dispatchEvent(new Event('input'))
    flushSync()
    expect(root.querySelector('[role=alert]')).not.toBeNull()
    input.value = '700'
    input.dispatchEvent(new Event('input'))
    flushSync()
    press(root, 'Дальше')
    expect(window.location.hash).toBe('#/topup/70000')
  })

  it('способ оплаты строкой на выбор, Stars только в Telegram, «Оплатить» создаёт счёт выбранной кассой', async () => {
    const topup = vi.fn(async () => golden<TopupResponse>('topup_manual'))
    const { root } = await show({ amount: '30000' }, { topup })
    expect(root.textContent).toContain('Как оплатить 300 ₽')
    expect(root.textContent).not.toContain('Telegram Stars')
    press(root, 'Касса fake')
    expect(root.querySelector('[role=radio][aria-checked=true]')?.textContent).toContain('Касса fake')
    press(root, 'Оплатить 300 ₽')
    await vi.waitFor(() => expect(topup).toHaveBeenCalledWith('fake', 30000))
    await vi.waitFor(() => expect(root.textContent).toContain('Карта 0000'))
    press(root, 'Я оплатил, проверить')
    expect(window.location.hash).toBe('#/pay/1')
  })

  it('касс нет: подсказка и без кнопки оплаты', async () => {
    const { root } = await show({ amount: '30000' }, {}, [])
    expect(root.textContent).toContain('app.topup_no_gateways')
    expect(root.querySelector('.au-dock')).toBeNull()
  })
})
