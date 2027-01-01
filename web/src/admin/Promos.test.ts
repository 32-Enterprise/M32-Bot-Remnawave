import { afterEach, describe, expect, it } from 'vitest'
import { golden } from '../lib/testing/golden'
import type { AdminMe, AdminPromoList, AdminTariffList } from '../lib/types.gen'
import Promos from './Promos.svelte'
import { session } from './session.svelte'
import { button, fakeServer, settle, showScreen, unmountScreen } from './testServer'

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

  it('код успели изменить: текст сервера, список перечитан, «Править» открывает новую версию', async () => {
    session.me = { ...golden<AdminMe>('admin_me_helper'), perms: ['promo'] }
    const list = golden<AdminPromoList>('admin_promos')
    const p = list.items[0]!
    const fresh = { ...p, version: 'v2', active: false }
    const changed = { code: 'E5050', text: 'Промокод уже изменили: откройте его заново и повторите правку' }
    let reads = 0
    const calls = fakeServer({
      'GET /promos': () => (reads++ === 0 ? list : { ...list, items: [fresh] }),
      [`POST /promos/${p.id}`]: [409, changed],
    })
    const root = await showScreen(Promos)
    button(root, 'Править').click()
    await settle()
    button(root, 'Сохранить').click()
    await settle()
    expect(root.textContent).toContain(changed.text)
    expect(reads).toBe(2)
    button(root, 'Отмена').click()
    await settle()
    button(root, 'Править').click()
    await settle()
    button(root, 'Сохранить').click()
    await settle()
    const sent = calls.filter((c) => c.method === 'POST').map((c) => (c.body as { version: string }).version)
    expect(sent).toEqual([p.version, 'v2'])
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
