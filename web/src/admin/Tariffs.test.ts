import { afterEach, describe, expect, it } from 'vitest'
import { golden } from '../lib/testing/golden'
import type { AdminTariffList } from '../lib/types.gen'
import Tariffs from './Tariffs.svelte'
import { button, fakeServer, settle, showScreen, unmountScreen } from './testServer'

afterEach(() => unmountScreen())

const changed = { code: 'E3062', text: 'Тариф уже изменили: откройте его заново и повторите правку' }

describe('Тарифы: версия формы', () => {
  it('правка уходит с версией тарифа из списка', async () => {
    const list = golden<AdminTariffList>('admin_tariffs')
    const t = list.tariffs[0]!
    const calls = fakeServer({ 'GET /tariffs': list, [`POST /tariffs/${t.id}`]: t, 'GET /confirms': { items: [] } })
    const root = await showScreen(Tariffs)
    button(root, 'Править').click()
    await settle()
    button(root, 'Сохранить').click()
    await settle()
    expect(t.version).not.toBe('')
    expect(calls.find((c) => c.method === 'POST')?.body).toMatchObject({ id: t.id, version: t.version })
  })

  it('тариф успели изменить: текст сервера, список перечитан, «Править» открывает новую версию', async () => {
    const list = golden<AdminTariffList>('admin_tariffs')
    const t = list.tariffs[0]!
    const fresh = { ...t, version: 'v2', name: 'Месяц плюс' }
    let reads = 0
    const calls = fakeServer({
      'GET /tariffs': () => (reads++ === 0 ? list : { ...list, tariffs: [fresh] }),
      [`POST /tariffs/${t.id}`]: [409, changed],
      'GET /confirms': { items: [] },
    })
    const root = await showScreen(Tariffs)
    button(root, 'Править').click()
    await settle()
    button(root, 'Сохранить').click()
    await settle()
    expect(root.textContent).toContain(changed.text)
    button(root, 'Отмена').click()
    await settle()
    expect(root.textContent).toContain('Месяц плюс')
    button(root, 'Править').click()
    await settle()
    button(root, 'Сохранить').click()
    await settle()
    const sent = calls.filter((c) => c.method === 'POST').map((c) => (c.body as { version: string }).version)
    expect(sent).toEqual([t.version, 'v2'])
  })
})
