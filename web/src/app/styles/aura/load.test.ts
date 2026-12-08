import { describe, expect, it } from 'vitest'
import { BUY_ROUTES, SCREEN_ROUTES } from '..'
import { STYLE } from '.'
import { loadScreens, pick } from './load'
import { OWN } from './routes'

describe('свои экраны вида «Свет»', () => {
  it('у каждого своего образца есть экран, и свои образцы покрывают все маршруты видов', async () => {
    const screens = await loadScreens()
    expect(Object.keys(screens).sort()).toEqual([...OWN].sort())
    expect([...OWN].sort()).toEqual([...BUY_ROUTES, ...SCREEN_ROUTES].sort())
  })

  it('реестр отдаёт свой экран по каждому образцу', () => {
    for (const p of SCREEN_ROUTES) expect(STYLE.screens[p], p).toBe(STYLE.buy)
  })

  it('экран по адресу: параметры не мешают, чужой адрес без экрана', async () => {
    const screens = await loadScreens()
    expect(pick(screens, '/buy/2/90')).toBe(screens['/buy/:tariff/:days'])
    expect(pick(screens, '/topup')).toBe(screens['/topup'])
    expect(pick(screens, '/nowhere')).toBeNull()
  })
})
