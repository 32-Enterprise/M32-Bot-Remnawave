import { afterEach, describe, expect, it } from 'vitest'
import { golden } from '../lib/testing/golden'
import type { AdminMe, AdminPromoList, AdminTariffList } from '../lib/types.gen'
import Promos from './Promos.svelte'
import { session } from './session.svelte'
import { fakeServer, settle, showScreen, unmountScreen } from './testServer'

afterEach(unmountScreen)

describe('экран «Промокоды»', () => {
  it('без права tariffs список тарифов не просит: сервер отказал бы и разбудил тревогу', async () => {
    session.me = { ...golden<AdminMe>('admin_me_helper'), perms: ['promo'] }
    const calls = fakeServer({ 'GET /promos': golden<AdminPromoList>('admin_promos') })
    await showScreen(Promos)
    expect(calls.map((c) => c.path)).toEqual(['/promos'])
  })

  it('с правом tariffs тарифы нужны для кода на дни', async () => {
    session.me = golden<AdminMe>('admin_me_owner')
    const calls = fakeServer({ 'GET /promos': golden<AdminPromoList>('admin_promos'), 'GET /tariffs': golden<AdminTariffList>('admin_tariffs') })
    await showScreen(Promos)
    expect(calls.map((c) => c.path)).toContain('/tariffs')
  })

  it('форма не обещает код без лимита активаций: сервер такой не сохранит', async () => {
    session.me = golden<AdminMe>('admin_me_owner')
    fakeServer({ 'GET /promos': golden<AdminPromoList>('admin_promos'), 'GET /tariffs': golden<AdminTariffList>('admin_tariffs') })
    const root = await showScreen(Promos)
    root.querySelector<HTMLButtonElement>('button.primary')!.click()
    await settle()
    const field = root.querySelector('#pc-uses')!.closest('.field')!
    expect(field.textContent).toContain('Активаций')
    expect(field.textContent).not.toContain('без лимита')
  })
})
