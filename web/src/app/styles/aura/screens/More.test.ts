import { afterEach, describe, expect, it, vi } from 'vitest'
import { golden } from '../../../../lib/testing/golden'
import { fakeApp, flushSync, render } from '../../../../lib/testing/mountTexts'
import type { MeResponse, RefResponse } from '../../../../lib/types.gen'
import { MORE_MONEY, visibleSections } from '../../../model/sections'
import More from './More.svelte'

const dict = {
  'app.home_balance': 'Баланс',
  'app.home_topup': 'Пополнить',
  'app.aura_invite': 'Пригласить',
  'app.tile_ref': 'Пригласить друзей',
  'app.tile_support': 'Поддержка',
  'app.money': '{amount} ₽',
}

let stop: (() => void) | undefined
afterEach(() => {
  stop?.()
  window.location.hash = ''
  vi.restoreAllMocks()
})

async function show(me: MeResponse, over: Record<string, unknown> = {}, mode: Partial<RefResponse> = {}) {
  const ep = { ref: vi.fn(async () => ({ ...golden<RefResponse>('ref'), invited: 4, earned: 3490, ...mode })) }
  const f = fakeApp(me, ep as never, { style: 'aura', ...over })
  await f.loader.reload()
  const r = render(More, {}, dict, f.extra)
  stop = r.unmount
  await Promise.resolve()
  await Promise.resolve()
  flushSync()
  return { ...r, ep }
}

function press(root: ParentNode, label: string) {
  const b = [...root.querySelectorAll('button')].find((x) => x.textContent?.trim() === label)
  if (!b) throw new Error(`нет кнопки ${label}`)
  b.click()
  flushSync()
}

const text = (el: Element | null | undefined) => el?.textContent?.replace(/\s+/g, ' ').trim() ?? ''
const row = (root: Element, label: string) => [...root.querySelectorAll('button')].find((b) => text(b).includes(label))
const withSub = (over: Partial<MeResponse> = {}): MeResponse => ({ ...golden<MeResponse>('me_with_sub'), bot_link: 'https://t.me/bot', ...over })

describe('«Ещё» «Свет»', () => {
  it('друзья в режиме дней: полученные дни вместо денег', async () => {
    const { root } = await show(withSub(), {}, { earned: 0, reward: 'days', days: 7, earned_days: 21 })
    expect(text(root.querySelector('.friends .stats p:last-child'))).toBe('21app.ref_earned_days')
  })

  it('баланс, друзья с цифрами, разделы строками и поддержка', async () => {
    const me = golden<MeResponse>('me_with_sub')
    const { root } = await show(me)
    expect(root.querySelector('.purse')?.textContent).toContain('Баланс')
    expect(root.querySelector('.friends .stats')?.textContent).toContain('34,90 ₽')
    expect(root.textContent).toContain('Поддержка')
    press(root, 'Пополнить')
    expect(window.location.hash).toBe('#/topup')
    press(root, 'Пригласить')
    expect(window.location.hash).toBe('#/ref')
    const rows = [...root.querySelectorAll('.first .au-row')]
    expect(rows.length).toBeGreaterThan(1)
    ;(rows[0] as HTMLButtonElement).click()
    expect(window.location.hash).toBe('#' + visibleSections(MORE_MONEY, me.features)[0]?.to)
  })

  it('выключенные разделы не видны и не грузятся', async () => {
    const { root, ep } = await show({ ...golden<MeResponse>('me_with_sub'), features: ['app'] })
    expect(root.querySelector('.purse')).toBeNull()
    expect(root.querySelector('.friends')).toBeNull()
    expect(ep.ref).not.toHaveBeenCalled()
    expect(root.textContent).not.toContain('Пригласить друзей')
  })

  it('поддержка на сайте прямой ссылкой без подписи «в чате бота»', async () => {
    const open = vi.spyOn(window, 'open').mockImplementation(() => null)
    const { root } = await show(withSub({ support_url: 'https://help.example' }))
    const r = row(root, 'Поддержка')
    expect(text(r)).not.toContain('app.aura_in_chat')
    r?.click()
    expect(open).toHaveBeenCalledWith('https://help.example', '_blank', 'noopener,noreferrer')
  })

  it('поддержка в чате бота подписана, свои ссылки владельца строками', async () => {
    const open = vi.spyOn(window, 'open').mockImplementation(() => null)
    const { root } = await show(withSub({ links: [{ text: 'Личный кабинет', url: 'https://cabinet.example' }] }))
    expect(text(row(root, 'Поддержка'))).toContain('app.aura_in_chat')
    row(root, 'Личный кабинет')?.click()
    expect(open).toHaveBeenCalledWith('https://cabinet.example', '_blank', 'noopener,noreferrer')
  })

  it('фото профиля из Telegram, без него буква имени', async () => {
    const tg = { initDataUnsafe: { user: { photo_url: 'https://t.me/i/userpic/1.jpg' } } }
    const photo = await show(withSub(), { tg })
    expect(photo.root.querySelector('img.ava')?.getAttribute('src')).toBe('https://t.me/i/userpic/1.jpg')
    stop?.()
    const plain = await show(withSub())
    expect(plain.root.querySelector('img.ava')).toBeNull()
    expect(text(plain.root.querySelector('span.ava'))).not.toBe('')
  })
})
