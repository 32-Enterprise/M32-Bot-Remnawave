import { afterEach, describe, expect, it, vi } from 'vitest'
import { golden } from '../../../lib/testing/golden'
import { fakeApp, flushSync, render } from '../../../lib/testing/mountTexts'
import type { MeResponse, RefResponse } from '../../../lib/types.gen'
import controls from './controls.css?raw'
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

const money: RefResponse = { link: 'https://t.me/bot?start=ref_A', invited: 0, bought: 0, earned: 0, reward: 'money', days: 0, earned_days: 0, withdraw: null }

describe('друзья «Кошелька»', () => {
  it('три числа, своя ссылка и «Пригласить друга» отправляет ссылку через Telegram', async () => {
    const open = vi.spyOn(window, 'open').mockImplementation(() => null)
    const { root } = await show({ ...money, invited: 4, bought: 2, earned: 30000 })
    expect(root.querySelector('header p')?.textContent).toBe('app.ref_hint')
    expect(root.querySelector('.head small')?.textContent).toBe('app.wallet_ref_hint')
    const dd = [...root.querySelectorAll('dd')].map((d) => d.textContent)
    expect(dd).toEqual(['4', '2', '300 ₽'])
    expect(root.textContent).toContain('t.me/bot?start=ref_A')
    ;[...root.querySelectorAll('button')].find((b) => b.textContent?.includes('app.wallet_invite'))?.click()
    expect(open).toHaveBeenCalledWith('https://t.me/share/url?url=' + encodeURIComponent('https://t.me/bot?start=ref_A'), '_blank', 'noopener,noreferrer')
  })

  it('режим дней: подсказка и плитка о днях, полученные дни вместо денег', async () => {
    const { root } = await show({ ...money, invited: 2, bought: 1, reward: 'days', days: 7, earned_days: 7 })
    expect(root.querySelector('header p')?.textContent).toBe('app.ref_hint_days')
    expect(root.querySelector('.head small')?.textContent).toBe('app.wallet_ref_hint_days')
    expect([...root.querySelectorAll('dt')].map((d) => d.textContent)).toEqual(['app.ref_invited', 'app.ref_bought', 'app.ref_earned_days'])
    expect([...root.querySelectorAll('dd')].map((d) => d.textContent)).toEqual(['2', '1', '7'])
  })

  // Вёрстку happy-dom не раскладывает: правило держит текст стилей, вид проверяется снимком витрины.
  it('под «Пригласить друга» до низа экрана фон: в зазоре над вкладками не видно прокрученного', () => {
    expect(controls).toMatch(/\.w-mainbar::after\s*{[^}]*inset:\s*100% 0 auto 0;[^}]*height:\s*calc\(var\(--w-tabs\) \+ var\(--safe-bottom\)\);[^}]*background:\s*var\(--bg\)/)
  })
})
