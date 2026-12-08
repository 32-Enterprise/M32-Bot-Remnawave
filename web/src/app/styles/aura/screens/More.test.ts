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
})

async function show(me: MeResponse) {
  const ep = { ref: vi.fn(async () => ({ ...golden<RefResponse>('ref'), invited: 4, earned: 3490 })) }
  const f = fakeApp(me, ep as never, { style: 'aura' })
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

describe('«Ещё» «Свет»', () => {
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
})
