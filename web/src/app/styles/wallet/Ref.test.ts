import { afterEach, describe, expect, it, vi } from 'vitest'
import { golden } from '../../../lib/testing/golden'
import { fakeApp, flushSync, render } from '../../../lib/testing/mountTexts'
import type { MeResponse, RefResponse } from '../../../lib/types.gen'
import Ref from './Ref.svelte'

let stop: (() => void) | undefined
afterEach(() => {
  stop?.()
  vi.restoreAllMocks()
})

async function show(ref: RefResponse) {
  const ep = { ref: vi.fn(async () => ref) }
  const f = fakeApp(golden<MeResponse>('me_with_sub'), ep as never, { style: 'wallet' })
  await f.loader.reload()
  const r = render(Ref, {}, { 'app.money': '{amount} ₽' }, f.extra)
  stop = r.unmount
  await new Promise((res) => setTimeout(res, 0))
  flushSync()
  return r
}

describe('друзья «Кошелька»', () => {
  it('три числа, своя ссылка и «Пригласить друга» отправляет ссылку через Telegram', async () => {
    const open = vi.spyOn(window, 'open').mockImplementation(() => null)
    const { root } = await show({ link: 'https://t.me/bot?start=ref_A', invited: 4, bought: 2, earned: 30000, days: 0 })
    expect(root.querySelector('header p')?.textContent).toBe('app.ref_hint')
    const dd = [...root.querySelectorAll('dd')].map((d) => d.textContent)
    expect(dd).toEqual(['4', '2', '300 ₽'])
    expect(root.textContent).toContain('t.me/bot?start=ref_A')
    ;[...root.querySelectorAll('button')].find((b) => b.textContent?.includes('app.wallet_invite'))?.click()
    expect(open).toHaveBeenCalledWith('https://t.me/share/url?url=' + encodeURIComponent('https://t.me/bot?start=ref_A'), '_blank', 'noopener,noreferrer')
  })

  it('за друга положены дни: подсказка о днях', async () => {
    const { root } = await show({ link: 'https://t.me/bot?start=ref_A', invited: 0, bought: 0, earned: 0, days: 7 })
    expect(root.querySelector('header p')?.textContent).toBe('app.ref_hint_days')
  })
})
