import { afterEach, describe, expect, it } from 'vitest'
import { golden } from '../lib/testing/golden'
import type { AdminDesign } from '../lib/types.gen'
import { ApiError } from './api'
import MiniApp from './MiniApp.svelte'
import { appState, modeProblem, modeWords, shownName } from './miniappView'
import { setting } from './screenTesting'
import { button, fakeServer, settle, showScreen, type, unmountScreen, type Call } from './testServer'

afterEach(unmountScreen)

const items = (mode: string, menu = 'false') => [
  setting('bot.mode', mode, { screen: 'miniapp' }),
  setting('app.miniapp', menu, { kind: 'bool', screen: 'miniapp' }),
  setting('app.name', 'Север VPN', { screen: 'miniapp' }),
  setting('app.fullscreen', 'true', { kind: 'bool', screen: 'miniapp', desc: 'На весь экран' }),
  setting('support.contact', '@help'),
]

function server(mode: string, extra: Record<string, unknown> = {}) {
  return fakeServer({
    'GET /settings': { items: items(mode) },
    'GET /app-icon': { custom: false, updated_at: null },
    'GET /design': golden<AdminDesign>('admin_design'),
    ...extra,
  })
}

const posts = (calls: Call[], path: string) => calls.filter((c) => c.method === 'POST' && c.path === path)
const sw = (root: HTMLElement) => root.querySelector('.mode-switch input') as HTMLInputElement
const chat = (root: HTMLElement) => root.querySelector('[data-mock="chat"]')?.textContent ?? ''

describe('раздел «Mini App»: помощники', () => {
  it('состояние из настроек и слова режима', () => {
    expect(appState(items('app', 'true'))).toMatchObject({ on: true, menu: true, name: 'Север VPN', fullscreen: true })
    expect(appState(items('text')).on).toBe(false)
    expect(appState([]).fullscreen).toBe(true) // по умолчанию полный экран
    expect(modeWords(true).title).toBe('Бот открывает Mini App')
    expect(modeWords(false).title).toBe('Бот отвечает кнопками в чате')
    expect(shownName('  ')).toBe('Кабинет')
  })

  it('отказ без https по-человечески, остальное текстом сервера', () => {
    expect(modeProblem(new ApiError(409, { code: 'E1061', text: 'x' })).hint).toContain('PUBLIC_URL')
    expect(modeProblem(new ApiError(409, { code: 'E9999', text: 'другое' }))).toEqual({ text: 'другое', hint: '' })
  })
})

describe('раздел «Mini App»', () => {
  it('включение одной правкой ядра: состояние словами, в макете кнопка «Открыть»', async () => {
    const calls = server('text', { 'POST /miniapp/mode': {} })
    const root = await showScreen(MiniApp)
    expect(root.querySelector('.mode-state')?.textContent).toBe('Бот отвечает кнопками в чате')
    expect(chat(root)).toContain('Главное меню')
    expect(chat(root)).toContain('Меню')

    sw(root).click()
    await settle()
    expect(posts(calls, '/miniapp/mode').map((c) => c.body)).toEqual([{ on: true }])
    expect(posts(calls, '/settings/set')).toHaveLength(0) // раздел, кнопку и режим включает ядро
    expect(root.querySelector('.mode-state')?.textContent).toBe('Бот открывает Mini App')
    expect(chat(root)).toContain('Открыть Север VPN')
    // Вместе с режимом ядро включило кнопку меню: переключатель и макет это показывают.
    expect((root.querySelector('input[role="switch"]:not(.mode-switch input)') as HTMLInputElement).checked).toBe(true)
  })

  it('нет https: отказ E1061 с подсказкой, переключатель вернулся', async () => {
    const calls = server('text', { 'POST /miniapp/mode': [409, { code: 'E1061', text: 'нужен https' }] })
    const root = await showScreen(MiniApp)
    sw(root).click()
    await settle()
    expect(root.textContent).toContain('нужен адрес сервиса на https')
    expect(root.textContent).toContain('PUBLIC_URL')
    expect(sw(root).checked).toBe(false)
    expect(root.querySelector('.mode-state')?.textContent).toBe('Бот отвечает кнопками в чате')
    expect(posts(calls, '/settings/set')).toHaveLength(0)
  })

  it('выключение: бот снова отвечает кнопками', async () => {
    const calls = server('app', { 'POST /miniapp/mode': {} })
    const root = await showScreen(MiniApp)
    expect(sw(root).checked).toBe(true)
    sw(root).click()
    await settle()
    expect(posts(calls, '/miniapp/mode').map((c) => c.body)).toEqual([{ on: false }])
    expect(root.querySelector('.mode-state')?.textContent).toBe('Бот отвечает кнопками в чате')
    expect(chat(root)).toContain('Главное меню')
  })

  it('название: макет меняется сразу, сохраняется кнопкой', async () => {
    const calls = server('app', { 'POST /settings/set': { pending: false, confirm_id: 0, expires_at: null } })
    const root = await showScreen(MiniApp)
    expect(button(root, 'Сохранить').disabled).toBe(true)
    type(root.querySelector('#app-name') as HTMLInputElement, 'Тундра')
    expect(root.querySelector('[data-mock="app"] .mock-title')?.textContent).toBe('Тундра')
    expect(chat(root)).toContain('Открыть Тундра')
    expect(posts(calls, '/settings/set')).toHaveLength(0)

    button(root, 'Сохранить').click()
    await settle()
    expect(posts(calls, '/settings/set').map((c) => c.body)).toEqual([{ key: 'app.name', value: 'Тундра' }])
  })

  it('полный экран и кнопка меню сохраняются сразу', async () => {
    const calls = server('text', { 'POST /settings/set': { pending: false, confirm_id: 0, expires_at: null } })
    const root = await showScreen(MiniApp)
    const toggles = [...root.querySelectorAll('.toggle input')] as HTMLInputElement[]
    expect(toggles).toHaveLength(2)
    toggles[1]!.click()
    await settle()
    toggles[0]!.click()
    await settle()
    expect(posts(calls, '/settings/set').map((c) => c.body)).toEqual([
      { key: 'app.fullscreen', value: 'false' },
      { key: 'app.miniapp', value: 'true' },
    ])
    expect(chat(root)).not.toContain('Меню')
  })
})
