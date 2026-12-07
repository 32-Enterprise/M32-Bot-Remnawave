import { afterEach, describe, expect, it, vi } from 'vitest'
import { golden } from '../../../../lib/testing/golden'
import { fakeApp, flushSync, render } from '../../../../lib/testing/mountTexts'
import type { MeResponse } from '../../../../lib/types.gen'
import Sub from './Sub.svelte'

const dict = { 'app.home_connect': 'Подключить', 'app.home_renew': 'Продлить', 'app.home_buy': 'Купить', 'app.sub_revoke': 'Выпустить новую ссылку' }

let stop: (() => void) | undefined
afterEach(() => {
  stop?.()
  window.location.hash = ''
})

async function show(me: MeResponse) {
  const ep = { autorenew: vi.fn(async () => ({})), revokeLink: vi.fn(async () => ({})) }
  const f = fakeApp(me, ep as never, { style: 'aura' })
  await f.loader.reload()
  const r = render(Sub, {}, dict, f.extra)
  stop = r.unmount
  flushSync()
  return { ...r, ep }
}

function press(root: ParentNode, label: string) {
  const b = [...root.querySelectorAll('button')].find((x) => x.textContent?.trim() === label)
  if (!b) throw new Error(`нет кнопки ${label}`)
  b.click()
  flushSync()
}

describe('подписка «Свет»', () => {
  it('тариф, факты, действия и автопродление переключателем', async () => {
    const me = golden<MeResponse>('me_with_sub')
    const { root, ep } = await show(me)
    expect(root.querySelector('.hero h2')?.textContent).toBe(me.sub?.tariff)
    expect(root.querySelectorAll('.facts > div')).toHaveLength(3)
    press(root, 'Продлить')
    expect(window.location.hash).toBe('#/buy')
    press(root, 'Подключить')
    expect(window.location.hash).toBe('#/connect')
    const sw = root.querySelector('[role=switch]') as HTMLButtonElement
    expect(sw.getAttribute('aria-checked')).toBe(String(me.sub?.auto_renew))
    sw.click()
    await vi.waitFor(() => expect(ep.autorenew).toHaveBeenCalledWith(!me.sub?.auto_renew))
  })

  it('новая ссылка только вторым нажатием', async () => {
    const { root, ep } = await show(golden<MeResponse>('me_with_sub'))
    press(root, 'Выпустить новую ссылку')
    expect(ep.revokeLink).not.toHaveBeenCalled()
    ;(root.querySelector('.au-row.danger') as HTMLButtonElement).click()
    await vi.waitFor(() => expect(ep.revokeLink).toHaveBeenCalledOnce())
  })

  it('без подписки: подсказка и «Купить»', async () => {
    const { root } = await show(golden<MeResponse>('me_no_sub'))
    expect(root.querySelector('.hero')).toBeNull()
    press(root, 'Купить')
    expect(window.location.hash).toBe('#/buy')
  })
})
