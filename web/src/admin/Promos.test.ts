import { afterEach, describe, expect, it } from 'vitest'
import { golden } from '../lib/testing/golden'
import type { AdminMe, AdminPromoList, AdminTariffList } from '../lib/types.gen'
import Promos from './Promos.svelte'
import { session } from './session.svelte'
import { fakeServer, showScreen, unmountScreen } from './testServer'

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
})
