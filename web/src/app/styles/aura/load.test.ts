import { describe, expect, it } from 'vitest'
import { styleOf } from '..'
import { loadScreens, pick } from './load'
import { OWN } from './routes'

const routes = import.meta.glob<string>('../../Routes.svelte', { query: '?raw', import: 'default', eager: true })['../../Routes.svelte'] ?? ''

describe('свои экраны вида «Свет»', () => {
  it('у каждого своего образца есть экран, и каждый образец знают маршруты', async () => {
    const screens = await loadScreens()
    expect(Object.keys(screens).sort()).toEqual([...OWN].sort())
    for (const p of OWN) expect(routes, p).toContain(`['${p}',`)
  })

  it('реестр отдаёт свой экран по каждому образцу', () => {
    const view = styleOf('aura')
    for (const p of OWN) expect(view.screens?.[p], p).toBe(view.buy)
  })

  it('экран по адресу: параметры не мешают, чужой адрес без экрана', async () => {
    const screens = await loadScreens()
    expect(pick(screens, '/buy/2/90')).toBe(screens['/buy/:tariff/:days'])
    expect(pick(screens, '/topup')).toBe(screens['/topup'])
    expect(pick(screens, '/nowhere')).toBeNull()
  })
})
