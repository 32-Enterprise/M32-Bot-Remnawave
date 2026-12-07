import { afterEach, describe, expect, it } from 'vitest'
import { golden } from '../lib/testing/golden'
import type { AdminMe, AdminUserCard, AdminUserList } from '../lib/types.gen'
import { session } from './session.svelte'
import { button, fakeServer, settle, showScreen, type, unmountScreen } from './testServer'
import Users from './Users.svelte'

afterEach(unmountScreen)

const buttons = (root: HTMLElement) => [...root.querySelectorAll('button')].map((b) => b.textContent?.trim())

describe('экран «Абоненты»', () => {
  it('таблица с поиском: Enter и фильтр шлют запрос, ячейки с подписями', async () => {
    session.me = golden<AdminMe>('admin_me_owner')
    const calls = fakeServer({ 'GET /users': golden<AdminUserList>('admin_users_list') })
    const root = await showScreen(Users)
    expect(calls[0]?.path).toBe('/users')
    expect([...root.querySelectorAll('a[href^="#/users/"] .who-name')].map((a) => a.textContent)).toContain('@ivan')
    // Состояние цветной меткой, бан опасным цветом.
    const pills = [...root.querySelectorAll('.pill')].map((p) => `${p.className.replace(/svelte-\S+/g, '').trim()}:${p.textContent}`)
    expect(pills.length).toBeGreaterThan(0)
    for (const p of pills) expect(p).toMatch(/^pill (ok|info|warn|danger|muted):/)
    for (const td of root.querySelectorAll('td')) expect(td.hasAttribute('data-label')).toBe(true)

    type(root.querySelector('input[type=search]') as HTMLInputElement, 'ivan')
    button(root, 'Найти').click()
    await settle()
    expect(calls.at(-1)?.path).toBe('/users?q=ivan')

    type(root.querySelector('select') as HTMLSelectElement, 'banned')
    await settle()
    expect(calls.at(-1)?.path).toBe('/users?q=ivan&filter=banned')
  })
})

describe('карточка абонента', () => {
  const card = golden<AdminUserCard>('admin_user_card')

  it('владелец видит все действия, коды словами', async () => {
    session.me = golden<AdminMe>('admin_me_owner')
    fakeServer({ [`GET /users/${card.id}`]: card })
    const root = await showScreen(Users, { arg: String(card.id) })
    const b = buttons(root)
    for (const t of ['Начислить', 'Списать', 'Выдать дни', 'Отправить', 'Сбросить устройства', 'Перевыпустить ссылку', 'Забанить']) expect(b).toContain(t)
    expect(root.textContent).toContain('правка админом')
    expect(root.textContent).toContain('правка баланса')
    expect(root.textContent).not.toContain('balance.adjust')
  })

  it('помощник с users и support: только сообщение, без денег и бана', async () => {
    session.me = golden<AdminMe>('admin_me_helper')
    fakeServer({ [`GET /users/${card.id}`]: card })
    const root = await showScreen(Users, { arg: String(card.id) })
    const b = buttons(root)
    expect(b).toContain('Отправить')
    for (const t of ['Начислить', 'Выдать дни', 'Сбросить устройства', 'Забанить']) expect(b).not.toContain(t)
    expect(root.querySelector('.danger-zone')).toBeNull()
  })

  it('начисление в рублях уходит копейками с ключом повтора', async () => {
    session.me = golden<AdminMe>('admin_me_owner')
    const calls = fakeServer({ [`GET /users/${card.id}`]: card, [`POST /users/${card.id}/balance`]: {} })
    const root = await showScreen(Users, { arg: String(card.id) })
    type(root.querySelector('#amount') as HTMLInputElement, '150,5')
    button(root, 'Начислить').click()
    await settle()
    const post = calls.find((c) => c.method === 'POST')
    expect(post?.body).toMatchObject({ amount: 15050, comment: '' })
    expect((post?.body as { key: string }).key).toBeTruthy()
  })
})
