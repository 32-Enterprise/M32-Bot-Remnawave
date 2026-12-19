import { afterEach, describe, expect, it } from 'vitest'
import { golden } from '../lib/testing/golden'
import type { AdminMenu, AdminMe, AdminUserCard, AdminUserList } from '../lib/types.gen'
import { menuLive } from './menuState.svelte'
import { session } from './session.svelte'
import { button, fakeServer, settle, showScreen, type, unmountScreen } from './testServer'
import { shell } from './ui/shell.svelte'
import Users from './Users.svelte'

afterEach(() => {
  unmountScreen()
  menuLive.data = null
})

const buttons = (root: HTMLElement) => [...root.querySelectorAll('button')].map((b) => b.textContent?.trim())
const list = golden<AdminUserList>('admin_users_list')

describe('экран «Абоненты»', () => {
  it('под заголовком число активных подписок из живого состояния меню', async () => {
    session.me = golden<AdminMe>('admin_me_owner')
    menuLive.data = { ...golden<AdminMenu>('admin_menu'), active_subs: 18 }
    fakeServer({ 'GET /users': list })
    await showScreen(Users)
    expect(shell.head?.note).toBe('18 активных подписок')
  })

  it('виды вкладками, поиск по Enter, строки с подписями и меткой состояния', async () => {
    session.me = golden<AdminMe>('admin_me_owner')
    menuLive.data = golden<AdminMenu>('admin_menu')
    const calls = fakeServer({ 'GET /users': list })
    const root = await showScreen(Users)
    expect(calls[0]?.path).toBe('/users')
    expect([...root.querySelectorAll('a[href^="#/users/"] .who-name')].map((a) => a.textContent)).toContain('@ivan')
    // Состояние цветной меткой, бан опасным цветом.
    const pills = [...root.querySelectorAll('.pill')].map((p) => `${p.className.replace(/svelte-\S+/g, '').trim()}:${p.textContent}`)
    expect(pills.length).toBeGreaterThan(0)
    for (const p of pills) expect(p).toMatch(/^pill (ok|info|warn|danger|muted):/)
    for (const td of root.querySelectorAll('td')) expect(td.hasAttribute('data-label')).toBe(true)
    // Число у «Активных» из живого состояния меню, у остальных видов чисел нет.
    const tabs = [...root.querySelectorAll('[role=tablist][aria-label="Виды"] [role=tab]')].map((b) => b.textContent)
    expect(tabs).toEqual(['Все', 'Активные1', 'Пробные', 'Истекли', 'Без подписки', 'Забанены'])
    expect(root.querySelector('[role=tab][aria-selected="true"]')?.textContent).toBe('Все')

    type(root.querySelector('input[type=search]') as HTMLInputElement, 'ivan')
    root.querySelector('form[role=search]')!.dispatchEvent(new Event('submit', { cancelable: true }))
    await settle()
    expect(calls.at(-1)?.path).toBe('/users?q=ivan')

    button(root, 'Забанены').click()
    await settle()
    expect(calls.at(-1)?.path).toBe('/users?q=ivan&filter=banned')
    expect(root.querySelector('[role=tab][aria-selected="true"]')?.textContent).toBe('Забанены')
  })

  it('«Ещё» дописывает следующую страницу к списку', async () => {
    session.me = golden<AdminMe>('admin_me_owner')
    const calls = fakeServer({ 'GET /users': (_: unknown, path: string) => (path.includes('cursor') ? { items: [{ ...list.items[0]!, id: 99, username: 'olga' }], next: 0 } : { ...list, next: 5 }) })
    const root = await showScreen(Users)
    button(root, 'Ещё').click()
    await settle()
    expect(calls.at(-1)?.path).toBe('/users?cursor=5')
    expect(root.querySelectorAll('tbody tr')).toHaveLength(3)
    expect(root.querySelector('.dt-foot')?.textContent).toContain('Показано 3')
  })
})

// Вкладка карточки по названию: у «Платежей» и «Устройств» справа число.
const tab = (root: HTMLElement, title: string) =>
  [...root.querySelectorAll<HTMLButtonElement>('[role=dialog] [role=tab]')].find((t) => t.firstChild?.textContent === title)!

describe('карточка абонента панелью справа', () => {
  const card = golden<AdminUserCard>('admin_user_card')
  const routes = { 'GET /users': list, [`GET /users/${card.id}`]: card }

  it('список остаётся, строка отмечена, соседние абоненты стрелками', async () => {
    session.me = golden<AdminMe>('admin_me_owner')
    fakeServer(routes)
    const r = await showScreen(Users, { arg: String(card.id) })
    expect(r.querySelectorAll('tbody tr')).toHaveLength(2)
    expect(r.querySelector('tr.sel .who-name')?.textContent).toBe('@ivan')
    expect(r.querySelector('[role=dialog][aria-label="Карточка абонента"] h1')?.textContent).toBe('@ivan')
    expect(r.querySelector('[role=dialog] .pos')?.textContent).toBe('2 / 2')
    expect(r.querySelector('a[aria-label="Предыдущий"]')?.getAttribute('href')).toBe('#/users/14')
    expect(r.querySelector('a[aria-label="Следующий"]')?.hasAttribute('href')).toBe(false)
  })

  it('панель без затемнения: список под ней живой, другая строка открывает свою карточку', async () => {
    session.me = golden<AdminMe>('admin_me_owner')
    fakeServer(routes)
    const r = await showScreen(Users, { arg: String(card.id) })
    expect(r.querySelector('.scrim')).toBeNull()
    expect(r.querySelector('[role=dialog]')?.hasAttribute('aria-modal')).toBe(false)
    const other = [...r.querySelectorAll<HTMLAnchorElement>('tbody a.row-link')].find((a) => !a.closest('tr.sel'))!
    expect(other.getAttribute('href')).toBe('#/users/14')
  })

  it('Esc закрывает карточку, если курсор не в поле', async () => {
    session.me = golden<AdminMe>('admin_me_owner')
    fakeServer(routes)
    location.hash = '#/users/7'
    await showScreen(Users, { arg: String(card.id) })
    dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape' }))
    expect(location.hash).toBe('#/users')
  })

  it('владелец видит все действия, формы открываются кнопкой, коды словами', async () => {
    session.me = golden<AdminMe>('admin_me_owner')
    fakeServer(routes)
    const root = await showScreen(Users, { arg: String(card.id) })
    expect(buttons(root)).toEqual(expect.arrayContaining(['Выдать дни', 'Баланс', 'Написать']))
    expect(root.querySelector('.acts-row button.primary')?.textContent).toBe('Выдать дни')
    ;(root.querySelector('button[aria-label="Ещё"]') as HTMLButtonElement).click()
    await settle()
    for (const t of ['Сбросить устройства', 'Перевыпустить ссылку', 'Забанить']) expect(buttons(root)).toContain(t)
    button(root, 'Баланс').click()
    await settle()
    for (const t of ['Начислить', 'Списать']) expect(buttons(root)).toContain(t)
    tab(root, 'Платежи').click()
    await settle()
    expect(root.textContent).toContain('правка админом')
    tab(root, 'Журнал').click()
    await settle()
    expect(root.textContent).toContain('правка баланса')
    expect(root.textContent).not.toContain('balance.adjust')
  })

  it('помощник с users и support: только сообщение, без денег и бана', async () => {
    session.me = golden<AdminMe>('admin_me_helper')
    fakeServer(routes)
    const root = await showScreen(Users, { arg: String(card.id) })
    const b = buttons(root)
    expect(b).toContain('Написать')
    for (const t of ['Выдать дни', 'Баланс', 'Начислить']) expect(b).not.toContain(t)
    tab(root, 'Устройства').click()
    await settle()
    expect(buttons(root)).not.toContain('Сбросить все')
    expect(root.querySelector('button[aria-label="Ещё"]')).toBeNull()
    button(root, 'Написать').click()
    await settle()
    expect(buttons(root)).toContain('Отправить')
    expect(root.querySelector('.danger-zone')).toBeNull()
  })

  it('начисление в рублях уходит копейками с ключом повтора', async () => {
    session.me = golden<AdminMe>('admin_me_owner')
    const calls = fakeServer({ ...routes, [`POST /users/${card.id}/balance`]: {} })
    const root = await showScreen(Users, { arg: String(card.id) })
    button(root, 'Баланс').click()
    await settle()
    type(root.querySelector('#amount') as HTMLInputElement, '150,5')
    button(root, 'Начислить').click()
    await settle()
    const post = calls.find((c) => c.method === 'POST')
    expect(post?.body).toMatchObject({ amount: 15050, comment: '' })
    expect((post?.body as { key: string }).key).toBeTruthy()
    expect(root.textContent).toContain('Начислено')
  })

  it('бан только с причиной', async () => {
    session.me = golden<AdminMe>('admin_me_owner')
    const calls = fakeServer({ ...routes, [`POST /users/${card.id}/ban`]: {} })
    const root = await showScreen(Users, { arg: String(card.id) })
    ;(root.querySelector('button[aria-label="Ещё"]') as HTMLButtonElement).click()
    await settle()
    button(root, 'Забанить').click()
    await settle()
    const ban = root.querySelector('.danger-zone button.danger') as HTMLButtonElement
    expect(ban.disabled).toBe(true)
    type(root.querySelector('.danger-zone input') as HTMLInputElement, 'спам')
    ban.click()
    await settle()
    expect(calls.find((c) => c.method === 'POST')).toMatchObject({ path: `/users/${card.id}/ban`, body: { comment: 'спам' } })
  })
})
