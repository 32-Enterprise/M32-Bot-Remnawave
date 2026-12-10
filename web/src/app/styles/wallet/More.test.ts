import { afterEach, describe, expect, it, vi } from 'vitest'
import { golden } from '../../../lib/testing/golden'
import { fakeApp, flushSync, render } from '../../../lib/testing/mountTexts'
import type { HistoryResponse, MeResponse, RefResponse } from '../../../lib/types.gen'
import More from './More.svelte'

let stop: (() => void) | undefined
afterEach(() => {
  stop?.()
  document.querySelectorAll('[role="dialog"]').forEach((d) => d.closest('.layer')?.remove())
  window.location.hash = ''
  vi.restoreAllMocks()
})

const ref: RefResponse = { link: 'https://t.me/bot?start=ref_A', invited: 4, bought: 2, earned: 30000, reward: 'money', days: 0, earned_days: 0, withdraw: null }

async function show(m: MeResponse, over: Record<string, unknown> = {}, friends = ref) {
  const ep = { history: vi.fn(async () => golden<HistoryResponse>('history')), ref: vi.fn(async () => friends) }
  const logout = vi.fn(async () => {})
  const f = fakeApp(m, ep as never, { style: 'wallet', session: { logout } as never, ...over })
  await f.loader.reload()
  const r = render(More, {}, { 'app.money': '{amount} ₽' }, f.extra)
  stop = r.unmount
  await new Promise((res) => setTimeout(res, 0))
  flushSync()
  return { ...r, ep, logout }
}

const text = (el: Element | null | undefined) => el?.textContent?.replace(/\s+/g, ' ').trim() ?? ''
const button = (root: Element, label: string) => [...root.querySelectorAll('button')].find((b) => text(b).includes(label))
const me = (over: Partial<MeResponse> = {}): MeResponse => ({ ...golden<MeResponse>('me_with_sub'), bot_link: 'https://t.me/bot', ...over })

describe('«Ещё» в «Кошельке»', () => {
  it('друзья в режиме дней: подпись о днях подписки и полученные дни вместо денег', async () => {
    const { root } = await show(me(), {}, { ...ref, earned: 0, reward: 'days', days: 7, earned_days: 14 })
    expect(text(root.querySelector('.head small'))).toBe('app.wallet_ref_hint_days')
    expect([...root.querySelectorAll('.stats dt')].map((d) => d.textContent)).toEqual(['app.ref_invited', 'app.ref_earned_days'])
    expect([...root.querySelectorAll('.stats dd')].map((d) => d.textContent)).toEqual(['4', '14'])
  })

  it('кошелёк с пополнением и историей, друзья с числами, разделы ведут куда надо', async () => {
    const { root } = await show(me())
    button(root, 'app.home_topup')?.click()
    expect(window.location.hash).toBe('#/topup')
    expect(text(root)).toContain('app.wallet_last_op')
    button(root, 'app.wallet_history_row')?.click()
    expect(window.location.hash).toBe('#/history')
    expect([...root.querySelectorAll('dd')].map((d) => d.textContent)).toEqual(['4', '300 ₽'])
    button(root, 'app.wallet_friends')?.click()
    expect(window.location.hash).toBe('#/ref')
    for (const [label, to] of [
      ['app.tile_sub', '#/sub'],
      ['app.tile_promo', '#/promo'],
      ['app.tile_gift', '#/gift'],
      ['app.tile_link', '#/link'],
    ] as const) {
      button(root, label)?.click()
      expect(window.location.hash).toBe(to)
    }
  })

  it('поддержка открывает чат бота, документы шторкой со ссылками', async () => {
    const open = vi.spyOn(window, 'open').mockImplementation(() => null)
    const { root } = await show(me({ legal: { offer_url: 'https://x.test/offer', privacy_url: '', version: '1', accepted: true } }))
    button(root, 'app.tile_support')?.click()
    expect(open).toHaveBeenCalledWith('https://t.me/bot', '_blank', 'noopener,noreferrer')
    button(root, 'app.wallet_docs')?.click()
    flushSync()
    const dialog = document.querySelector('[role="dialog"]') as HTMLElement
    expect(button(dialog, 'app.legal_privacy')).toBeUndefined()
    button(dialog, 'app.legal_offer')?.click()
    expect(open).toHaveBeenCalledWith('https://x.test/offer', '_blank', 'noopener,noreferrer')
  })

  it('свои ссылки владельца открываются из списка', async () => {
    const open = vi.spyOn(window, 'open').mockImplementation(() => null)
    const { root } = await show(me({ links: [{ text: 'Личный кабинет', url: 'https://cabinet.example' }] }))
    button(root, 'Личный кабинет')?.click()
    expect(open).toHaveBeenCalledWith('https://cabinet.example', '_blank', 'noopener,noreferrer')
  })

  it('выключенные разделы пропадают и не грузятся', async () => {
    const { root, ep } = await show(me({ features: ['app'], bot_link: '' }))
    expect(ep.history).not.toHaveBeenCalled()
    expect(ep.ref).not.toHaveBeenCalled()
    for (const label of ['app.home_balance', 'app.wallet_friends', 'app.tile_promo', 'app.tile_gift', 'app.tile_support', 'app.wallet_docs']) {
      expect(text(root)).not.toContain(label)
    }
    expect(text(root)).toContain('app.tile_sub')
  })

  it('в браузере выход, «выйти везде» через шторку; в Telegram выхода нет', async () => {
    const { root, logout } = await show(me())
    button(root, 'app.logout_all')?.click()
    flushSync()
    button(document.querySelector('[role="dialog"]')!, 'app.logout_all')?.click()
    expect(logout).toHaveBeenCalledWith(true)
    stop?.()
    const inTg = await show(me(), { tg: {} })
    expect(button(inTg.root, 'app.logout')).toBeUndefined()
  })
})
