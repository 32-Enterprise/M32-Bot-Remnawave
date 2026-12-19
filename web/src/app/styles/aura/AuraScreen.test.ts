import { afterEach, describe, expect, it, vi } from 'vitest'
import { golden } from '../../../lib/testing/golden'
import { fakeApp, flushSync, render } from '../../../lib/testing/mountTexts'
import type { MeResponse } from '../../../lib/types.gen'
import AuraScreen from './AuraScreen.svelte'

let stop: (() => void) | undefined
afterEach(() => {
  stop?.()
  window.location.hash = ''
})

describe('свой экран вида по адресу', () => {
  it('приходит отдельным куском и меняется вместе с адресом', async () => {
    window.location.hash = '#/promo'
    const f = fakeApp(golden<MeResponse>('me_with_sub'), {} as never, { style: 'aura' })
    await f.loader.reload()
    const r = render(AuraScreen, { params: {} }, { 'app.promo_title': 'Промокод', 'app.topup_title': 'Пополнение' }, f.extra)
    stop = r.unmount
    // Первый показ ждёт отдельный кусок сборки: под нагрузкой его загрузка дольше секунды по умолчанию.
    await vi.waitFor(() => expect(r.root.querySelector('h1')?.textContent).toBe('Промокод'), { timeout: 5000 })
    window.location.hash = '#/topup'
    await vi.waitFor(() => {
      flushSync()
      expect(r.root.querySelector('h1')?.textContent).toBe('Пополнение')
    }, { timeout: 5000 })
    expect(r.root.querySelector('.enter')).not.toBeNull()
  })
})
