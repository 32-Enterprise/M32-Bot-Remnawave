import { afterEach, describe, expect, it } from 'vitest'
import { golden } from '../lib/testing/golden'
import type { AdminMenu, AdminSetup, AdminSetupCheck } from '../lib/types.gen'
import { menuLive, resetMenu } from './menuState.svelte'
import Setup from './Setup.svelte'
import { button, fakeServer, settle, showScreen, unmountScreen } from './testServer'
import { shell } from './ui/shell.svelte'

const setup = golden<AdminSetup>('admin_setup')
const check = golden<AdminSetupCheck>('admin_setup_check')
const text = (el: Element | null | undefined) => el?.textContent?.replace(/\s+/g, ' ').trim() ?? ''
const cls = (el: Element) => el.className.replace(/svelte-\S+/g, '').trim()

afterEach(() => {
  unmountScreen()
  resetMenu()
  location.hash = ''
})

describe('экран «Первая настройка»', () => {
  it('шаги списком по порядку: номер, название, что сделать, «Готово» или «Нужно» и кнопка на экран шага', async () => {
    fakeServer({ 'GET /setup': setup })
    const root = await showScreen(Setup)
    expect(shell.head).toEqual({ title: 'Первая настройка', note: 'Сделано 2 из 5, осталось 3 шага' })
    const steps = [...root.querySelectorAll('ol.steps > li')]
    expect(steps.map((li) => text(li.querySelector('b')))).toEqual(['Бренд', 'Тарифы', 'Касса', 'Поддержка', 'Проверка бота'])
    expect(steps.map((li) => text(li.querySelector('.pill')))).toEqual(['Готово', 'Нужно', 'Готово', 'Нужно', 'Нужно'])
    expect(steps.map((li) => li.classList.contains('done'))).toEqual([true, false, true, false, false])
    const links = steps.map((li) => li.querySelector<HTMLAnchorElement>('a.btn'))
    expect(links.map((a) => a && [text(a), a.getAttribute('href')])).toEqual([
      ['Задать название', '#/look/miniapp'],
      ['Открыть тарифы', '#/sales/tariffs'],
      ['Открыть кассы', '#/money/gateways'],
      ['Указать контакт', '#/settings/support.contact'],
      null,
    ])
    // Цветом бренда только кнопка следующего шага: шаги не одинаковые плитки.
    expect(root.querySelectorAll('.primary')).toHaveLength(1)
    expect(links[1]?.classList.contains('primary')).toBe(true)
    expect(root.querySelector('.note')).toBeNull()
    expect(root.textContent).not.toMatch(/[\u00b7\u2014]/)
  })

  it('«Проверить» показывает итог по частям под шагом, шаги берутся из ответа', async () => {
    const calls = fakeServer({ 'GET /setup': setup, 'POST /setup/check': check })
    const root = await showScreen(Setup)
    button(root, 'Проверить').click()
    await settle()
    expect(calls.map((c) => `${c.method} ${c.path}`)).toEqual(['GET /setup', 'POST /setup/check'])
    const parts = [...root.querySelectorAll('ol.steps > li:last-child .parts li')]
    expect(parts.map((li) => [cls(li), text(li)])).toEqual([
      ['err', 'Панель не отвечает. Проверьте, что она работает, и нажмите «Проверить» ещё раз'],
      ['ok', 'Сообщение ушло, загляните в Telegram'],
    ])
    // Ответ проверки несёт шаги: название в нём не задано, строка под заголовком это показывает.
    expect(shell.head?.note).toBe('Сделано 1 из 5, осталось 4 шага')
  })

  it('проверка прошла и всё сделано: шаги отмечены, пояснение вместо «Скрыть настройку»', async () => {
    const done: AdminSetup = { steps: setup.steps.map((s) => ({ ...s, done: true })), left: 0, shown: false }
    const ok: AdminSetupCheck = { ok: true, parts: check.parts.map((p) => ({ ...p, ok: true, reason: '' })), setup: done }
    fakeServer({ 'GET /setup': setup, 'POST /setup/check': ok })
    const root = await showScreen(Setup)
    button(root, 'Проверить').click()
    await settle()
    expect([...root.querySelectorAll('.parts li')].map(cls)).toEqual(['ok', 'ok'])
    expect(text(root.querySelector('.note'))).toBe('Все шаги сделаны, на «Сводке» первой настройки больше нет.')
    expect(root.querySelectorAll('.pill.ok')).toHaveLength(5)
    expect([...root.querySelectorAll('button')].map(text)).not.toContain('Скрыть настройку')
  })

  it('«Скрыть настройку» скрывает её и ведёт на «Сводку», меню больше не зовёт сюда', async () => {
    menuLive.data = { ...golden<AdminMenu>('admin_menu'), setup_left: 3 }
    const calls = fakeServer({ 'GET /setup': setup, 'POST /setup/hide': { ...setup, shown: false } })
    const root = await showScreen(Setup)
    button(root, 'Скрыть настройку').click()
    await settle()
    expect(calls.at(-1)).toMatchObject({ method: 'POST', path: '/setup/hide' })
    expect(location.hash).toBe('#/overview')
    expect(menuLive.data?.setup_left).toBeNull()
  })

  it('скрытая настройка открывается по адресу: пояснение, шаги можно доделать', async () => {
    fakeServer({ 'GET /setup': { ...setup, shown: false } })
    const root = await showScreen(Setup)
    expect(text(root.querySelector('.note'))).toBe('Первая настройка скрыта, на «Сводке» её нет. Шаги можно доделать здесь.')
    expect(root.querySelectorAll('ol.steps > li')).toHaveLength(5)
    expect([...root.querySelectorAll('button')].map(text)).toEqual(['Проверить'])
  })

  it('ошибка сервера словами', async () => {
    fakeServer({ 'GET /setup': [500, { code: 'E9000', text: 'Сервер занят' }] })
    const root = await showScreen(Setup)
    expect(text(root.querySelector('.note.danger'))).toContain('Сервер занят')
  })
})
