import { afterAll, afterEach, beforeEach, describe, expect, it, vi, type MockInstance } from 'vitest'
import { loadScreens as cardScreens } from '../app/styles/card/load'
import { loadScreens as walletScreens } from '../app/styles/wallet/load'
import { golden } from '../lib/testing/golden'
import type { AdminDesign, AdminMe, AdminTariffList, AdminTextList } from '../lib/types.gen'
import { ApiError } from './api'
import MiniApp from './MiniApp.svelte'
import { appState, modeProblem, modeWords, readiness, shownName, STYLES, styleTitle } from './miniappView'
import { setting } from './screenTesting'
import { session } from './session.svelte'
import { button, fakeServer, settle, showScreen, type, unmountScreen, type Call } from './testServer'

const items = (mode: string, menu = 'false', style = 'card') => [
  setting('bot.mode', mode, { screen: 'miniapp' }),
  setting('app.miniapp', menu, { kind: 'bool', screen: 'miniapp' }),
  setting('app.name', 'Север VPN', { screen: 'miniapp' }),
  setting('app.style', style, { screen: 'miniapp' }),
  setting('app.fullscreen', 'true', { kind: 'bool', screen: 'miniapp', desc: 'На весь экран' }),
  setting('feature.app', 'true', { kind: 'bool', group: 'features', screen: 'design' }),
  setting('feature.promo', 'false', { kind: 'bool', group: 'features', screen: 'design' }),
  setting('support.contact', '@help'),
]

function server(mode: string, extra: Record<string, unknown> = {}) {
  return fakeServer({
    'GET /settings': { items: items(mode) },
    'GET /app-icon': { custom: false, updated_at: null },
    'GET /design': golden<AdminDesign>('admin_design'),
    'GET /texts': golden<AdminTextList>('admin_texts'),
    'GET /tariffs': golden<AdminTariffList>('admin_tariffs'),
    ...extra,
  })
}

let openSpy: MockInstance
let xhrSpy: MockInstance
beforeEach(() => {
  session.me = golden<AdminMe>('admin_me_owner')
  openSpy = vi.spyOn(window, 'open').mockReturnValue(null)
  xhrSpy = vi.spyOn(XMLHttpRequest.prototype, 'open')
})
afterEach(() => {
  unmountScreen()
  vi.restoreAllMocks()
  session.me = null
})
// Главные «Карты» и «Кошелька» заранее грузят свои экраны: тест ждёт эти куски, чтобы не оборвать их загрузку.
afterAll(() => Promise.all([cardScreens(), walletScreens()]))

const posts = (calls: Call[], path: string) => calls.filter((c) => c.method === 'POST' && c.path === path)
const modeButton = (root: HTMLElement) => root.querySelector('.turn button') as HTMLButtonElement
const chat = (root: HTMLElement) => root.querySelector('[data-mock="chat"]')?.textContent ?? ''
const showChat = async (root: HTMLElement) => {
  button(root, root.querySelector('.stage .seg button')!.textContent!.trim()).click()
  await settle()
}
const kab = (root: HTMLElement) => root.querySelector('.kab-host')?.shadowRoot?.querySelector<HTMLElement>('.kab') ?? null
const radio = (root: HTMLElement, title: string) =>
  [...root.querySelectorAll<HTMLLabelElement>('.opt')].find((l) => l.querySelector('b')?.textContent === title)!.querySelector('input')!
const saveStyle = (root: HTMLElement) => root.querySelector<HTMLButtonElement>('.savebar button.primary')
const savedMark = (root: HTMLElement) => root.querySelector('.opt .now')?.closest('.opt')?.querySelector('b')?.textContent

/** Ждёт, пока телефон покажет главную вида: кусок вида грузится отдельно. */
async function phoneShows(root: HTMLElement, style: string) {
  await vi.waitFor(
    () => {
      const k = kab(root)
      expect(k?.dataset.style).toBe(style)
      expect(k?.querySelector('.home')).not.toBeNull()
    },
    { timeout: 5000, interval: 20 },
  )
}

describe('раздел «Mini App»: помощники', () => {
  it('состояние из настроек и слова режима', () => {
    expect(appState(items('app', 'true', 'wallet'))).toMatchObject({ on: true, menu: true, name: 'Север VPN', style: 'wallet', fullscreen: true })
    expect(appState(items('text')).features).toEqual({ on: 1, all: 2 })
    expect(appState(items('text', 'false', 'чужой')).style).toBe('card') // неизвестный вид: по умолчанию
    expect(appState([]).fullscreen).toBe(true) // по умолчанию полный экран
    expect(modeWords(true)).toMatchObject({ title: 'Бот открывает Mini App', button: 'Выключить Mini App' })
    expect(modeWords(false)).toMatchObject({ title: 'Бот отвечает кнопками в чате', button: 'Включить Mini App' })
    expect(shownName('  ', 'Бот Севера')).toBe('Бот Севера') // без названия абонент видит имя бота
    expect(shownName(' Север ', 'Бот Севера')).toBe('Север')
    expect(STYLES.map((s) => s.title)).toEqual(['Карта', 'Кошелёк', 'Свет', 'Свой'])
    expect(styleTitle('aura')).toBe('Свет')
  })

  it('готовность: название, иконка, тарифы на витрине', () => {
    expect(readiness('Север', 'Бот Севера', true, 3).map((c) => [c.ok, c.text])).toEqual([
      [true, 'Название задано'],
      [true, 'Своя иконка'],
      [true, '3 тарифа на витрине'],
    ])
    const bad = readiness(' ', 'Бот Севера', false, 0)
    expect(bad.every((c) => !c.ok)).toBe(true)
    expect(bad[0]?.text).toBe('Нет названия: абонент видит «Бот Севера»')
    expect(bad[2]?.href).toBe('#/sales/tariffs')
    expect(readiness('Север', '', null, null)).toHaveLength(1) // ещё не знаем: проверки нет
  })

  it('отказ без https по-человечески, остальное текстом сервера', () => {
    expect(modeProblem(new ApiError(409, { code: 'E1061', text: 'x' })).hint).toContain('PUBLIC_URL')
    expect(modeProblem(new ApiError(409, { code: 'E9999', text: 'другое' }))).toEqual({ text: 'другое', hint: '' })
  })
})

describe('раздел «Mini App»: режим', () => {
  it('включение одной правкой ядра: состояние словами, в чате кнопка «Открыть»', async () => {
    const calls = server('text', { 'POST /miniapp/mode': {} })
    const root = await showScreen(MiniApp)
    expect(root.querySelector('.state')?.textContent).toBe('Сейчас выключен')
    expect(root.querySelector('.title')?.textContent).toBe('Бот отвечает кнопками в чате')
    await showChat(root)
    expect(chat(root)).toContain('Главное меню')
    expect(chat(root)).toContain('Меню')

    modeButton(root).click()
    await settle()
    expect(posts(calls, '/miniapp/mode').map((c) => c.body)).toEqual([{ on: true }])
    expect(posts(calls, '/settings/set')).toHaveLength(0) // раздел, кнопку и режим включает ядро
    expect(root.querySelector('.title')?.textContent).toBe('Бот открывает Mini App')
    expect(modeButton(root).textContent).toBe('Выключить Mini App')
    expect(chat(root)).toContain('Открыть Север VPN')
    // Вместе с режимом ядро включило кнопку меню: переключатель это показывает.
    expect(([...root.querySelectorAll('.toggle input')] as HTMLInputElement[])[1]!.checked).toBe(true)
  })

  it('нет https: отказ E1061 с подсказкой, режим прежний', async () => {
    const calls = server('text', { 'POST /miniapp/mode': [409, { code: 'E1061', text: 'нужен https' }] })
    const root = await showScreen(MiniApp)
    modeButton(root).click()
    await settle()
    expect(root.textContent).toContain('нужен адрес сервиса на https')
    expect(root.textContent).toContain('PUBLIC_URL')
    expect(root.querySelector('.title')?.textContent).toBe('Бот отвечает кнопками в чате')
    expect(posts(calls, '/settings/set')).toHaveLength(0)
  })

  it('выключение: бот снова отвечает кнопками', async () => {
    const calls = server('app', { 'POST /miniapp/mode': {} })
    const root = await showScreen(MiniApp)
    expect(root.querySelector('.state')?.textContent).toBe('Сейчас включён')
    modeButton(root).click()
    await settle()
    expect(posts(calls, '/miniapp/mode').map((c) => c.body)).toEqual([{ on: false }])
    expect(root.querySelector('.title')?.textContent).toBe('Бот отвечает кнопками в чате')
    await showChat(root)
    expect(chat(root)).toContain('Главное меню')
  })

  it('готовность из настроек и тарифов', async () => {
    server('text')
    const root = await showScreen(MiniApp)
    await settle()
    const ready = root.querySelector('.ready')?.textContent ?? ''
    expect(ready).toContain('Название задано')
    expect(ready).toContain('Иконка по умолчанию')
    expect(ready).toMatch(/\d+ тариф/)
  })

  it('свежая установка без названия: готовность честная, телефон с запасным названием', async () => {
    session.me = { ...golden<AdminMe>('admin_me_owner'), name_fallback: 'Бот Севера' }
    server('app', { 'GET /settings': { items: items('app').map((s) => (s.key === 'app.name' ? { ...s, value: '' } : s)) } })
    const root = await showScreen(MiniApp)
    await settle()
    expect(root.querySelector('.ready')?.textContent).toContain('Нет названия: абонент видит «Бот Севера»')
    expect(root.querySelector('[data-mock="app"] .mock-title')?.textContent).toBe('Бот Севера')
  })
})

describe('раздел «Mini App»: название и флаги', () => {
  it('название: телефон меняется сразу, сохраняется кнопкой', async () => {
    const calls = server('app', { 'POST /settings/set': { pending: false, confirm_id: 0, expires_at: null } })
    const root = await showScreen(MiniApp)
    expect(button(root, 'Сохранить').disabled).toBe(true)
    type(root.querySelector('#app-name') as HTMLInputElement, 'Тундра')
    expect(root.querySelector('[data-mock="app"] .mock-title')?.textContent).toBe('Тундра')
    await showChat(root)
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
    toggles[0]!.click()
    await settle()
    toggles[1]!.click()
    await settle()
    expect(posts(calls, '/settings/set').map((c) => c.body)).toEqual([
      { key: 'app.fullscreen', value: 'false' },
      { key: 'app.miniapp', value: 'true' },
    ])
    await showChat(root)
    expect(chat(root)).not.toContain('Меню')
  })
})

describe('раздел «Mini App»: выбор вида', () => {
  it('переключение вида сразу меняет телефон и ничего не пишет, сохранённый вид отмечен', async () => {
    const calls = server('app')
    const root = await showScreen(MiniApp)
    await phoneShows(root, 'card')
    expect(savedMark(root)).toBe('Карта')
    const order: [string, string][] = [
      ['Кошелёк', 'wallet'],
      ['Свет', 'aura'],
      ['Карта', 'card'],
    ]
    for (const [title, style] of order) {
      radio(root, title).click()
      await settle()
      await phoneShows(root, style)
      expect(kab(root)?.textContent).toContain('Север VPN')
    }
    expect(savedMark(root)).toBe('Карта')
    expect(posts(calls, '/settings/set')).toHaveLength(0)
  })

  it('«Сохранить» пишет app.style одним /settings/set, отметка сохранённого переезжает', async () => {
    const calls = server('app', { 'POST /settings/set': { pending: false, confirm_id: 0, expires_at: null } })
    const root = await showScreen(MiniApp)
    expect(saveStyle(root)).toBeNull() // выбран сохранённый: сохранять нечего
    radio(root, 'Кошелёк').click()
    await settle()
    expect(root.querySelector('.savebar')?.textContent).toContain('«Кошелёк»')
    saveStyle(root)!.click()
    await settle()
    expect(posts(calls, '/settings/set').map((c) => c.body)).toEqual([{ key: 'app.style', value: 'wallet' }])
    expect(savedMark(root)).toBe('Кошелёк')
    expect(saveStyle(root)).toBeNull()
    await phoneShows(root, 'wallet')
  })

  it('Esc возвращает сохранённый вид в выбор и на телефон', async () => {
    const calls = server('app')
    const root = await showScreen(MiniApp)
    radio(root, 'Свет').click()
    await settle()
    await phoneShows(root, 'aura')
    radio(root, 'Свет').dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }))
    await settle()
    expect(radio(root, 'Карта').checked).toBe(true)
    expect(saveStyle(root)).toBeNull()
    await phoneShows(root, 'card')
    expect(posts(calls, '/settings/set')).toHaveLength(0)
  })

  it('у помощника без права настроек вид только смотрится: полосы сохранения нет', async () => {
    session.me = { ...golden<AdminMe>('admin_me_helper'), perms: ['stats'] }
    server('app')
    const root = await showScreen(MiniApp)
    radio(root, 'Кошелёк').click()
    await settle()
    await phoneShows(root, 'wallet')
    expect(root.querySelector('.savebar')).toBeNull()
  })

  it('телефон в теме админки и палитре бренда, без единого запроса к API кабинета', async () => {
    const calls = server('app')
    document.documentElement.dataset.theme = 'light'
    const root = await showScreen(MiniApp)
    await phoneShows(root, 'card')
    const k = kab(root)!
    const light = golden<AdminMe>('admin_me_owner').palette.light
    expect(k.dataset.theme).toBe('light')
    expect(k.style.getPropertyValue('--accent')).toBe(light.accent)
    radio(root, 'Свет').click()
    await settle()
    await phoneShows(root, 'aura')
    for (const b of k.querySelectorAll('button')) b.click()
    await settle()
    expect(calls.filter((c) => c.path.startsWith('/api/app'))).toEqual([])
    expect(calls.every((c) => c.method === 'GET')).toBe(true)
    expect(xhrSpy).not.toHaveBeenCalled()
    expect(openSpy).not.toHaveBeenCalled()
    delete document.documentElement.dataset.theme
  })
})
