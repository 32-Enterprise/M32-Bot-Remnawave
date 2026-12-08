import { afterEach, describe, expect, it, vi } from 'vitest'
import { golden } from '../../../lib/testing/golden'
import { fakeApp, flushSync, render } from '../../../lib/testing/mountTexts'
import type { HistoryResponse, MeResponse } from '../../../lib/types.gen'
import History from './History.svelte'

let stop: (() => void) | undefined
afterEach(() => {
  stop?.()
  window.location.hash = ''
})

async function show(m: MeResponse, list: HistoryResponse) {
  const ep = { history: vi.fn(async () => list) }
  const f = fakeApp(m, ep as never, { style: 'wallet' })
  await f.loader.reload()
  const r = render(History, {}, { 'app.money': '{amount} ₽' }, f.extra)
  stop = r.unmount
  await new Promise((res) => setTimeout(res, 0))
  flushSync()
  return { ...r, ep }
}

const me = golden<MeResponse>('me_with_sub')

describe('история «Кошелька»', () => {
  it('все движения строками, приход зелёным со знаком плюс', async () => {
    const list = golden<HistoryResponse>('history')
    const { root } = await show(me, list)
    expect(root.querySelectorAll('.w-row').length).toBe(list.items.length)
    expect(root.querySelector('.w-plus')?.textContent).toMatch(/^\+/)
  })

  it('пусто: что здесь будет и пополнение', async () => {
    const { root } = await show(me, { items: [] })
    expect(root.textContent).toContain('app.history_empty')
    ;[...root.querySelectorAll('button')].find((b) => b.textContent?.includes('app.home_topup'))?.click()
    expect(window.location.hash).toBe('#/topup')
  })

  it('баланс выключен: не просит историю', async () => {
    const { root, ep } = await show({ ...me, features: ['app'] }, { items: [] })
    expect(ep.history).not.toHaveBeenCalled()
    expect(root.textContent).not.toContain('app.home_topup')
  })
})
