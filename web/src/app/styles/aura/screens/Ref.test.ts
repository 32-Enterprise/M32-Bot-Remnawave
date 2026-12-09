import { afterEach, describe, expect, it, vi } from 'vitest'
import { golden } from '../../../../lib/testing/golden'
import { fakeApp, flushSync, render } from '../../../../lib/testing/mountTexts'
import type { HistoryResponse, MeResponse, RefResponse } from '../../../../lib/types.gen'
import History from './History.svelte'
import Ref from './Ref.svelte'

const dict = { 'app.ref_share': 'Поделиться', 'app.money': '{amount} ₽', 'app.history_empty': 'Операций пока нет' }

let stop: (() => void) | undefined
afterEach(() => {
  stop?.()
  vi.restoreAllMocks()
})

async function show(comp: typeof Ref | typeof History, ep: Record<string, unknown>) {
  const f = fakeApp(golden<MeResponse>('me_with_sub'), ep as never, { style: 'aura' })
  await f.loader.reload()
  const r = render(comp, {}, dict, f.extra)
  stop = r.unmount
  await Promise.resolve()
  await Promise.resolve()
  flushSync()
  return r
}

describe('друзья и история «Свет»', () => {
  it('друзья: ссылка, «Поделиться» открывает отправку ссылки, цифры плитками', async () => {
    const open = vi.spyOn(window, 'open').mockReturnValue(null)
    const ref = { ...golden<RefResponse>('ref'), invited: 3, bought: 1, earned: 3490 }
    const { root } = await show(Ref, { ref: vi.fn(async () => ref) })
    expect(root.querySelector('.link')?.textContent).toBe(ref.link)
    expect(root.querySelector('.stats')?.textContent).toContain('34,90 ₽')
    ;[...root.querySelectorAll('button')].find((b) => b.textContent?.trim() === 'Поделиться')?.click()
    expect(open).toHaveBeenCalledWith(expect.stringContaining(encodeURIComponent(ref.link)), '_blank', expect.any(String))
    expect(root.querySelector('.copy')?.getAttribute('aria-label')).toBeTruthy()
  })

  it('друзья: подсказка о днях, когда за друга положены дни', async () => {
    const { root } = await show(Ref, { ref: vi.fn(async () => ({ ...golden<RefResponse>('ref'), days: 7 })) })
    expect(root.textContent).toContain('app.ref_hint_days')
  })

  it('друзья: кнопка копирования кладёт свою ссылку в буфер', async () => {
    const writeText = vi.fn(async () => {})
    vi.spyOn(navigator, 'clipboard', 'get').mockReturnValue({ writeText } as unknown as Clipboard)
    const ref = golden<RefResponse>('ref')
    const { root } = await show(Ref, { ref: vi.fn(async () => ref) })
    ;(root.querySelector('.copy') as HTMLButtonElement).click()
    await vi.waitFor(() => expect(writeText).toHaveBeenCalledWith(ref.link))
  })

  it('история: строка на движение со знаком суммы, пустая: свой текст', async () => {
    const { root } = await show(History, { history: vi.fn(async () => golden<HistoryResponse>('history')) })
    const rows = root.querySelectorAll('.list li')
    expect(rows).toHaveLength(3)
    expect(rows[0]?.textContent).toContain('−250 ₽')
    stop?.()
    const empty = await show(History, { history: vi.fn(async () => ({ items: [] })) })
    expect(empty.root.textContent).toContain('Операций пока нет')
  })
})
