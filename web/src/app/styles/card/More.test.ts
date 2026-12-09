import { afterEach, describe, expect, it, vi } from 'vitest'
import { golden } from '../../../lib/testing/golden'
import { fakeApp, flushSync, render } from '../../../lib/testing/mountTexts'
import type { TgWebApp } from '../../../lib/telegram'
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

async function more(m: MeResponse, tg: TgWebApp | null = null, days = 0) {
  const open = vi.fn()
  const win = { navigator: { userAgent: '' }, open } as unknown as Window
  const mode = days > 0 ? { reward: 'days', days, earned_days: 14 } : {}
  const ref = vi.fn(async () => ({ ...golden<RefResponse>('ref'), invited: 4, earned: 60000, ...mode }))
  const f = fakeApp(m, { ref } as never, { win, tg })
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
    expect(root.querySelector('.friends .p')?.textContent).toBe('app.ref_hint')
    expect(rows(root)).toEqual(['Подписка', 'Подарить подписку', 'Промокод', 'История', 'Поддержка', 'Вход и привязка', 'Документы'])
    press(root, 'Пополнить')
    expect(window.location.hash).toBe('#/topup')
  })

  it('друзья в режиме дней: подсказка о днях и полученные дни вместо денег', async () => {
    const { root } = await more(me(), null, 7)
    await vi.waitFor(() => expect(root.querySelector('.friends .p')?.textContent).toBe('app.ref_hint_days'))
    expect([...root.querySelectorAll('.friends .stats span')].map((s) => s.textContent)).toEqual(['app.ref_invited', 'app.ref_earned_days'])
    expect(root.querySelector('.friends .stats p:last-child b')?.textContent).toBe('14')
  })

  it('документы шторкой открывают ссылки', async () => {
    const { root, open } = await more(me({ legal: { offer_url: 'https://o.test', privacy_url: '', version: '1', accepted: true } }))
    press(root, 'Документы')
    const sheet = document.querySelector('.sheet')!
    expect(rows(sheet as HTMLElement)).toEqual(['Оферта'])
    press(sheet, 'Оферта')
    expect(open).toHaveBeenCalledWith('https://o.test', '_blank', 'noopener,noreferrer')
  })

  it('фото профиля из Telegram вместо буквы, не загрузилось: снова буква', async () => {
    const photo = 'https://t.me/i/userpic/320/abc.svg'
    const tg = { initDataUnsafe: { user: { photo_url: photo } }, openTelegramLink: vi.fn() } as unknown as TgWebApp
    const { root } = await more(me(), tg)
    const img = root.querySelector<HTMLImageElement>('.me img.ava')
    expect(img?.getAttribute('src')).toBe(photo)
    img!.dispatchEvent(new Event('error'))
    flushSync()
    expect(root.querySelector('.me img')).toBeNull()
    expect(root.querySelector('.me .ava')?.textContent).toBe('I')
  })

  it('чужой адрес фото не показывается', async () => {
    const tg = { initDataUnsafe: { user: { photo_url: 'http://evil.test/a.jpg' } } } as unknown as TgWebApp
    const { root } = await more(me(), tg)
    expect(root.querySelector('.me img')).toBeNull()
  })

  it('«Поддержка» ведёт на контакт поддержки, без него в чат бота', async () => {
    const withContact = await more(me({ support_url: 'https://t.me/example_support' }))
    press(withContact.root, 'Поддержка')
    expect(withContact.open).toHaveBeenCalledWith('https://t.me/example_support', '_blank', 'noopener,noreferrer')
    stop?.()
    const plain = await more(me())
    press(plain.root, 'Поддержка')
    expect(plain.open).toHaveBeenCalledWith(me().bot_link, '_blank', 'noopener,noreferrer')
  })

  it('свои ссылки владельца строками после поддержки, открываются по нажатию', async () => {
    const links = [
      { text: 'Личный кабинет', url: 'https://cabinet.example' },
      { text: 'Канал', url: 'https://t.me/example_news' },
    ]
    const { root, open } = await more(me({ links }))
    expect(rows(root)).toEqual(['Подписка', 'Подарить подписку', 'Промокод', 'История', 'Поддержка', 'Личный кабинет', 'Канал', 'Вход и привязка'])
    press(root, 'Личный кабинет')
    expect(open).toHaveBeenCalledWith('https://cabinet.example', '_blank', 'noopener,noreferrer')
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
