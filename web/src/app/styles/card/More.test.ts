import { afterEach, describe, expect, it, vi } from 'vitest'
import { golden } from '../../../lib/testing/golden'
import { fakeApp, flushSync, render } from '../../../lib/testing/mountTexts'
import type { HistoryResponse, MeResponse, RefResponse } from '../../../lib/types.gen'
import History from './History.svelte'
import More from './More.svelte'

const dict = {
  'app.money': '{amount} ₽',
  'app.home_balance': 'Баланс',
  'app.home_topup': 'Пополнить',
  'app.card_friends': 'Друзья',
  'app.card_invite': 'Пригласить друга',
  'app.tile_sub': 'Подписка',
  'app.card_gift_row': 'Подарить подписку',
  'app.tile_promo': 'Промокод',
  'app.tile_history': 'История',
  'app.tile_support': 'Поддержка',
  'app.tile_link': 'Вход и привязка',
  'app.card_docs': 'Документы',
  'app.legal_offer': 'Оферта',
  'app.legal_privacy': 'Политика конфиденциальности',
  'app.reason_buy': 'Покупка',
  'app.reason_topup': 'Пополнение',
  'app.reason_admin': 'Начисление',
}

let stop: (() => void) | undefined
afterEach(() => {
  stop?.()
  window.location.hash = ''
})

const me = (over: Partial<MeResponse> = {}): MeResponse => ({ ...golden<MeResponse>('me_with_sub'), app_name: 'Север VPN', ...over })

async function more(m: MeResponse) {
  const open = vi.fn()
  const win = { navigator: { userAgent: '' }, open } as unknown as Window
  const ref = vi.fn(async () => ({ ...golden<RefResponse>('ref'), invited: 4, earned: 60000 }))
  const f = fakeApp(m, { ref } as never, { win })
  await f.loader.reload()
  const r = render(More, {}, dict, f.extra)
  stop = r.unmount
  await vi.waitFor(() => expect(r.root.querySelector('.me')).not.toBeNull())
  return { ...r, open, ref }
}

const rows = (root: HTMLElement) => [...root.querySelectorAll('.c-row .t')].map((x) => x.textContent?.trim())
const press = (root: ParentNode, text: string) => {
  const b = [...root.querySelectorAll<HTMLElement>('button')].find((x) => x.textContent?.replace(/\s+/g, ' ').trim().startsWith(text))
  expect(b, `нет кнопки «${text}»`).toBeDefined()
  b!.click()
  flushSync()
}

describe('«Ещё» вида «Карта»', () => {
  it('кто вошёл, карта баланса, друзья и все строки', async () => {
    const { root } = await more(me({ legal: { offer_url: 'https://o.test', privacy_url: 'https://p.test', version: '1', accepted: true } }))
    expect(root.querySelector('.me .n')?.textContent).toBe('ivan11')
    expect(root.querySelector('.wallet')?.textContent).toMatch(/750/)
    await vi.waitFor(() => expect(root.querySelector('.friends')?.textContent).toContain('4'))
    expect(root.querySelector('.friends')?.textContent).toMatch(/600\s₽/)
    expect(rows(root)).toEqual(['Подписка', 'Подарить подписку', 'Промокод', 'История', 'Поддержка', 'Вход и привязка', 'Документы'])
    press(root, 'Пополнить')
    expect(window.location.hash).toBe('#/topup')
  })

  it('документы шторкой открывают ссылки', async () => {
    const { root, open } = await more(me({ legal: { offer_url: 'https://o.test', privacy_url: '', version: '1', accepted: true } }))
    press(root, 'Документы')
    const sheet = document.querySelector('.sheet')!
    expect(rows(sheet as HTMLElement)).toEqual(['Оферта'])
    press(sheet, 'Оферта')
    expect(open).toHaveBeenCalledWith('https://o.test', '_blank', 'noopener,noreferrer')
  })

  it('выключенные разделы пропадают вместе со строками и картой баланса', async () => {
    const { root, ref } = await more(me({ features: ['app', 'devices'] }))
    expect(root.querySelector('.wallet')).toBeNull()
    expect(root.querySelector('.friends')).toBeNull()
    expect(ref).not.toHaveBeenCalled()
    expect(rows(root)).toEqual(['Подписка', 'Вход и привязка'])
  })
})

describe('история вида «Карта»', () => {
  it('приход со знаком плюс, расход с минусом', async () => {
    const f = fakeApp(me(), { history: vi.fn(async () => golden<HistoryResponse>('history')) } as never)
    const r = render(History, {}, dict, f.extra)
    stop = r.unmount
    await vi.waitFor(() => expect(r.root.querySelectorAll('.c-row')).toHaveLength(3))
    const vals = [...r.root.querySelectorAll('.c-row')].map((x) => x.textContent?.replace(/\s+/g, ' '))
    expect(vals[0]).toMatch(/Покупка.*−250 ₽/)
    expect(vals[1]).toMatch(/Начисление.*\+1 000 ₽/)
  })
})
