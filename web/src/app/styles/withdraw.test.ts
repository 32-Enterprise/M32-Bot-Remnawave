import { afterEach, describe, expect, it, vi } from 'vitest'
import { NetworkError } from '../../lib/api'
import { golden } from '../../lib/testing/golden'
import { fakeApp, flushSync, render } from '../../lib/testing/mountTexts'
import type { MeResponse, RefResponse, RefWithdraw } from '../../lib/types.gen'
import AuraRef from './aura/screens/Ref.svelte'
import CardRef from './card/Ref.svelte'
import WalletRef from './wallet/Ref.svelte'

// Вывод денег за друзей в «Друзьях» каждого вида: сколько можно вывести, «Вывести» открывает шторку с суммой
// и реквизитами, после проверки заявка уходит на сервер; открытую заявку можно отменить, решённые видны историей.

let stop: (() => void) | undefined
afterEach(() => {
  stop?.()
  document.body.querySelectorAll('[role=dialog]').forEach((d) => d.closest('.layer')?.remove())
  vi.restoreAllMocks()
})

const base = golden<RefResponse>('ref')
const on: RefWithdraw = { on: true, min: 50000, available: 150000, later: 0, later_at: null, paid: 0, open: null, history: [] }
const views = [
  ['card', CardRef],
  ['wallet', WalletRef],
  ['aura', AuraRef],
] as const

async function settle() {
  for (let i = 0; i < 3; i++) await new Promise((r) => setTimeout(r, 0))
  flushSync()
}

async function show(style: (typeof views)[number][0], comp: unknown, ep: Record<string, unknown>) {
  const f = fakeApp(golden<MeResponse>('me_with_sub'), ep as never, { style })
  await f.loader.reload()
  const r = render(comp as never, {}, { 'app.money': '{amount} ₽' }, f.extra)
  stop = r.unmount
  await settle()
  return r
}

const button = (text: string) => [...document.body.querySelectorAll('button')].find((b) => b.textContent?.trim() === text)

describe.each(views)('вывод за друзей, вид %s', (style, comp) => {
  it('«Вывести»: шторка с суммой и реквизитами, проверка заявки, отправка', async () => {
    const after: RefResponse = { ...base, withdraw: { ...on, available: 49950, open: { id: 1, amount: 100050, details: '•••• 1234', status: 'open', reason: '', created_at: '2026-03-10T12:00:00Z', decided_at: null } } }
    const ref = vi.fn<() => Promise<RefResponse>>().mockResolvedValueOnce({ ...base, withdraw: on }).mockResolvedValue(after)
    const withdraw = vi.fn(async () => after)
    const { root } = await show(style, comp, { ref, withdraw })
    expect(root.textContent?.replace(/\s/g, ' ')).toContain('1 500 ₽')
    button('app.withdraw_btn')!.click()
    flushSync()
    const sheet = document.body.querySelector('[role=dialog]') as HTMLElement
    const amount = sheet.querySelector('input') as HTMLInputElement
    expect(amount.value).toBe('1500')
    amount.value = '1000,5'
    amount.dispatchEvent(new Event('input', { bubbles: true }))
    const details = sheet.querySelector('textarea') as HTMLTextAreaElement
    details.value = 'Карта 0000 0000 0000 1234'
    details.dispatchEvent(new Event('input', { bubbles: true }))
    flushSync()
    sheet.querySelector('form')!.dispatchEvent(new Event('submit', { cancelable: true }))
    flushSync()
    expect(document.body.textContent).toContain('app.withdraw_check')
    expect(document.body.textContent).toContain('Карта 0000 0000 0000 1234')
    expect(withdraw).not.toHaveBeenCalled()
    button('app.withdraw_send')!.click()
    await settle()
    expect(withdraw).toHaveBeenCalledWith(100050, 'Карта 0000 0000 0000 1234', expect.any(String))
    expect(document.body.querySelector('[role=dialog]')).toBeNull()
    expect(root.textContent).toContain('app.withdraw_open')
    expect(button('app.withdraw_cancel')).toBeTruthy()
  })

  it('открытая заявка отменяется, решённые видны историей, ниже порога вместо кнопки строка о пороге', async () => {
    const paid = { id: 2, amount: 60000, details: '•••• 0-00', status: 'paid', reason: '', created_at: '2026-03-01T12:00:00Z', decided_at: '2026-03-02T12:00:00Z' }
    const open = { ...paid, id: 3, status: 'open', decided_at: null }
    const withdrawCancel = vi.fn(async () => ({ ...base, withdraw: { ...on, available: 20000, history: [paid] } }))
    const ref = vi.fn<() => Promise<RefResponse>>()
      .mockResolvedValueOnce({ ...base, withdraw: { ...on, open, history: [open, paid] } })
      .mockResolvedValue({ ...base, withdraw: { ...on, available: 20000, history: [paid] } })
    const { root } = await show(style, comp, { ref, withdrawCancel })
    expect(root.textContent).toContain('app.withdraw_history')
    expect(root.textContent).toContain('app.withdraw_status_paid')
    expect(button('app.withdraw_btn')).toBeUndefined()
    button('app.withdraw_cancel')!.click()
    await settle()
    expect(withdrawCancel).toHaveBeenCalledWith(3)
    expect(root.textContent).toContain('app.withdraw_min')
    expect(button('app.withdraw_cancel')).toBeUndefined()
  })

  it('после заявки и отмены «Друзья» из ответа POST, даже если перечитать их не удалось бы', async () => {
    const open = { id: 4, amount: 150000, details: '•••• 1234', status: 'open', reason: '', created_at: '2026-03-10T12:00:00Z', decided_at: null }
    const ref = vi.fn<() => Promise<RefResponse>>().mockResolvedValueOnce({ ...base, withdraw: on }).mockRejectedValue(new NetworkError())
    const withdraw = vi.fn(async () => ({ ...base, withdraw: { ...on, available: 0, open, history: [open] } }))
    const withdrawCancel = vi.fn(async () => ({ ...base, withdraw: on }))
    const { root } = await show(style, comp, { ref, withdraw, withdrawCancel })
    button('app.withdraw_btn')!.click()
    flushSync()
    const sheet = document.body.querySelector('[role=dialog]') as HTMLElement
    const details = sheet.querySelector('textarea') as HTMLTextAreaElement
    details.value = 'Карта 0000 0000 0000 1234'
    details.dispatchEvent(new Event('input', { bubbles: true }))
    flushSync()
    sheet.querySelector('form')!.dispatchEvent(new Event('submit', { cancelable: true }))
    flushSync()
    button('app.withdraw_send')!.click()
    await settle()
    expect(root.textContent).toContain('app.withdraw_open')
    button('app.withdraw_cancel')!.click()
    await settle()
    expect(withdrawCancel).toHaveBeenCalledWith(4)
    expect(button('app.withdraw_btn')).toBeTruthy()
    expect(ref).toHaveBeenCalledTimes(1)
  })

  it('бонус на удержании: сколько станет доступно позже и с какого дня, кнопки нет', async () => {
    const held = { ...on, available: 0, later: 150000, later_at: '2026-03-24T12:00:00Z' }
    const { root } = await show(style, comp, { ref: vi.fn(async () => ({ ...base, withdraw: held })) })
    const text = root.textContent ?? ''
    expect(text).toMatch(style === 'wallet' ? /app\.withdraw_later_title.*app\.withdraw_later_from/ : /app\.withdraw_later\b/)
    expect(button('app.withdraw_btn')).toBeUndefined()
  })

  it('вывод выключен: блока нет', async () => {
    const { root } = await show(style, comp, { ref: vi.fn(async () => base) })
    expect(root.textContent).not.toContain('app.withdraw_available')
    expect(root.textContent).not.toContain('_withdraw')
  })

  it('режимы не смешиваются: с выводом подсказка о выводе, в днях ни слова о деньгах и выводе', async () => {
    const withWd = await show(style, comp, { ref: vi.fn(async () => ({ ...base, withdraw: on })) })
    expect(withWd.root.textContent).toContain('app.ref_hint_withdraw')
    expect(withWd.root.textContent).not.toMatch(/_days\b|app\.ref_earned_days/)
    stop?.()
    const days = await show(style, comp, { ref: vi.fn(async () => ({ ...base, reward: 'days', days: 7, earned: 0, earned_days: 14 })) })
    expect(days.root.textContent).toContain('app.ref_hint_days')
    expect(days.root.textContent).not.toMatch(/_withdraw|app\.withdraw_|app\.ref_earned\b/)
  })
})
