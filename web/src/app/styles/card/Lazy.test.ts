import { afterEach, describe, expect, it, vi } from 'vitest'
import { golden } from '../../../lib/testing/golden'
import { fakeApp, render } from '../../../lib/testing/mountTexts'
import type { MeResponse } from '../../../lib/types.gen'
import { STYLE } from '.'

let stop: (() => void) | undefined
afterEach(() => stop?.())

describe('экраны вида из отдельного куска', () => {
  it('экран по маршруту подгружается и получает параметры адреса', async () => {
    const f = fakeApp(golden<MeResponse>('me_with_sub'))
    await f.loader.reload()
    const r = render(STYLE.screens['/topup/:amount'], { params: { amount: '15000' } }, { 'app.money': '{amount} ₽' }, f.extra)
    stop = r.unmount
    await vi.waitFor(() => expect(r.root.querySelector('.chip.on')?.textContent).toBe('150 ₽'))
  })

  it('у всех маршрутов экрана один и тот же экран', () => {
    expect(STYLE.screens['/topup']).toBe(STYLE.screens['/topup/:amount'])
    expect(STYLE.screens['/trial']).toBe(STYLE.screens['/trial/:tariff/:days'])
  })
})
