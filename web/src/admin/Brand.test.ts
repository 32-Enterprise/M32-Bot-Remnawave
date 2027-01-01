import { afterAll, afterEach, beforeEach, describe, expect, it, vi, type MockInstance } from 'vitest'
import { loadScreens as cardScreens } from '../app/styles/card/load'
import { loadScreens as walletScreens } from '../app/styles/wallet/load'
import { golden } from '../lib/testing/golden'
import type { AdminDesign, AdminMe, AdminPalette, AdminTariffList, AdminTextList } from '../lib/types.gen'
import { ApiError } from './api'
import Brand from './Brand.svelte'
import { makeShots } from './brandShots'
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
// В режиме Mini App ядро держит кнопку меню: app.miniapp приходит с forced, как у сервера.
const forcedMenu = (list: ReturnType<typeof items>) => list.map((s) => (s.key === 'app.miniapp' ? { ...s, forced: 'true' } : s))

// Холст в happy-dom не рисует: картинки экранов отдаёт подменённый makeShots, сам холст проверяет brandShots.test.ts.
vi.mock('./brandShots', async (orig) => {
  const real = await orig<typeof import('./brandShots')>()
  return {
    ...real,
    loadFonts: async () => {},
    loadIcon: async () => null,
    makeShots: vi.fn(async (keys: string[]) => keys.map((key) => ({ key, caption: real.cardCaption(key), url: `data:image/jpeg;base64,${btoa(key)}` }))),
  }
})

const sets = golden<AdminPalette>('admin_palette').sets
const ocean = sets.find((x) => x.name === 'ocean')!

// Превью готового набора отдаёт сам набор, как сервер.
function server(mode: string, extra: Record<string, unknown> = {}) {
  return fakeServer({
    'GET /settings': { items: items(mode) },
    'GET /app-icon': { custom: false, updated_at: null },
    'GET /design': golden<AdminDesign>('admin_design'),
    'GET /texts': golden<AdminTextList>('admin_texts'),
    'GET /tariffs': golden<AdminTariffList>('admin_tariffs'),
    'GET /palette': golden<AdminPalette>('admin_palette'),
    'POST /palette/preview': (b: unknown) => ({ palette: sets.find((x) => x.name === (b as { palette: string }).palette), problems: [] }),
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
const toggle = (root: HTMLElement, label: string) =>
  [...root.querySelectorAll<HTMLElement>('.toggle')].find((t) => t.querySelector('.toggle-text span')?.textContent === label)!.querySelector('input')!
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

describe('«Бренд»: помощники Mini App', () => {
  it('состояние из настроек и слова режима', () => {
    expect(appState(items('app', 'true', 'wallet'))).toMatchObject({ on: true, menu: true, name: 'Север VPN', style: 'wallet', fullscreen: true })
    expect(appState(forcedMenu(items('app', 'false')))).toMatchObject({ menu: true, menuLocked: true }) // кнопку держит ядро
    expect(appState(items('text', 'false'))).toMatchObject({ menu: false, menuLocked: false })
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

describe('«Бренд»: режим', () => {
  it('включение одной правкой ядра: состояние словами, в чате кнопка «Открыть»', async () => {
    let mode = 'text'
    const calls = server('text', {
      'POST /miniapp/mode': () => {
        mode = 'app'
        return {}
      },
      'GET /settings': () => ({ items: mode === 'app' ? forcedMenu(items('app', 'true')) : items('text') }),
    })
    const root = await showScreen(Brand)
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
    // Вместе с режимом ядро включило кнопку меню и держит её: переключатель это показывает и недоступен.
    expect(toggle(root, 'Кнопка меню бота открывает Mini App').checked).toBe(true)
    expect(toggle(root, 'Кнопка меню бота открывает Mini App').disabled).toBe(true)
  })

  it('нет https: отказ E1061 с подсказкой, режим прежний', async () => {
    const calls = server('text', { 'POST /miniapp/mode': [409, { code: 'E1061', text: 'нужен https' }] })
    const root = await showScreen(Brand)
    modeButton(root).click()
    await settle()
    expect(root.textContent).toContain('нужен адрес сервиса на https')
    expect(root.textContent).toContain('PUBLIC_URL')
    expect(root.querySelector('.title')?.textContent).toBe('Бот отвечает кнопками в чате')
    expect(posts(calls, '/settings/set')).toHaveLength(0)
  })

  it('выключение: бот снова отвечает кнопками', async () => {
    const calls = server('app', { 'POST /miniapp/mode': {} })
    const root = await showScreen(Brand)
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
    const root = await showScreen(Brand)
    await settle()
    const ready = root.querySelector('.ready')?.textContent ?? ''
    expect(ready).toContain('Название задано')
    expect(ready).toContain('Иконка по умолчанию')
    expect(ready).toMatch(/\d+ тариф/)
  })

  it('свежая установка без названия: готовность честная, телефон с запасным названием', async () => {
    session.me = { ...golden<AdminMe>('admin_me_owner'), name_fallback: 'Бот Севера' }
    server('app', { 'GET /settings': { items: items('app').map((s) => (s.key === 'app.name' ? { ...s, value: '' } : s)) } })
    const root = await showScreen(Brand)
    await settle()
    expect(root.querySelector('.ready')?.textContent).toContain('Нет названия: абонент видит «Бот Севера»')
    expect(root.querySelector('[data-mock="app"] .mock-title')?.textContent).toBe('Бот Севера')
  })
})

describe('«Бренд»: название и флаги', () => {
  it('название в превью: шапка Mini App и кнопка в чате до сохранения, пишется кнопкой', async () => {
    const calls = server('app', { 'POST /settings/set': { pending: false, confirm_id: 0, expires_at: null } })
    const root = await showScreen(Brand)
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
    const root = await showScreen(Brand)
    expect(root.querySelectorAll('.toggle input')).toHaveLength(2)
    toggle(root, 'На весь экран').click()
    await settle()
    toggle(root, 'Кнопка меню бота открывает Mini App').click()
    await settle()
    expect(posts(calls, '/settings/set').map((c) => c.body)).toEqual([
      { key: 'app.fullscreen', value: 'false' },
      { key: 'app.miniapp', value: 'true' },
    ])
    await showChat(root)
    expect(chat(root)).not.toContain('Меню')
  })

  it('в режиме Mini App кнопка меню всегда Mini App: выключатель недоступен с пояснением, телефон с кнопкой Mini App', async () => {
    const calls = server('app', { 'GET /settings': { items: forcedMenu(items('app', 'false')) } })
    const root = await showScreen(Brand)
    const input = toggle(root, 'Кнопка меню бота открывает Mini App')
    expect(input.disabled).toBe(true)
    expect(input.checked).toBe(true)
    const row = input.closest('.toggle')!.textContent ?? ''
    expect(row).toContain('В режиме Mini App кнопка меню всегда открывает Mini App')
    expect(row).not.toContain('список команд')
    await showChat(root)
    expect(root.querySelector('[data-mock="chat"] .menu-btn.app')).not.toBeNull()
    expect(chat(root)).not.toContain('Меню')
    expect(posts(calls, '/settings/set')).toHaveLength(0)
  })
})

describe('«Бренд»: выбор вида', () => {
  it('переключение вида сразу меняет телефон и ничего не пишет, сохранённый вид отмечен', async () => {
    const calls = server('app')
    const root = await showScreen(Brand)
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
    const root = await showScreen(Brand)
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
    const root = await showScreen(Brand)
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
    const root = await showScreen(Brand)
    radio(root, 'Кошелёк').click()
    await settle()
    await phoneShows(root, 'wallet')
    expect(root.querySelector('.savebar')).toBeNull()
  })

  it('телефон в теме админки и палитре бренда, без единого запроса к API кабинета', async () => {
    const calls = server('app')
    document.documentElement.dataset.theme = 'light'
    const root = await showScreen(Brand)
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
    expect(calls.filter((c) => c.method !== 'GET' && c.path !== '/palette/preview')).toEqual([]) // только чтение и превью цвета
    expect(xhrSpy).not.toHaveBeenCalled()
    expect(openSpy).not.toHaveBeenCalled()
    delete document.documentElement.dataset.theme
  })
})

describe('«Бренд»: всё в одном месте', () => {
  it('разделы по порядку, сегменты ведут к ним, каждая настройка прежних «Mini App» и «Цвет бренда» в своём разделе', async () => {
    server('app')
    const scrolled: string[] = []
    vi.spyOn(Element.prototype, 'scrollIntoView').mockImplementation(function (this: Element) {
      scrolled.push(this.id)
    })
    const root = await showScreen(Brand)
    await settle()
    expect([...root.querySelectorAll('.part > h2')].map((h) => h.textContent)).toEqual([
      'Режим',
      'Название и иконка',
      'Цвет',
      'Вид Mini App',
      'Профиль бота',
      'Картинки экранов бота',
    ])
    const nav = root.querySelector<HTMLElement>('nav[aria-label="Разделы экрана"]')!
    button(nav, 'Цвет').click()
    await settle()
    expect(scrolled).toEqual(['brand-color'])
    expect(nav.querySelector('[aria-current="true"]')?.textContent).toBe('Цвет')

    const at = (part: string, sel: string) => root.querySelector(`#${part} ${sel}`)
    expect(at('brand-mode', '.turn button')?.textContent).toBe('Выключить Mini App')
    expect(at('brand-mode', '.toggle')?.textContent).toContain('Кнопка меню бота открывает Mini App')
    expect(at('brand-name', '#app-name')).not.toBeNull()
    expect(at('brand-name', 'input[aria-label="Иконка кабинета, PNG"]')).not.toBeNull()
    expect(root.querySelectorAll('#brand-color input[name="palette"]')).toHaveLength(sets.length + 1) // наборы и свой цвет
    expect(at('brand-color', 'button.primary')?.textContent).toBe('Сохранить цвет')
    expect(root.querySelectorAll('#brand-look input[name="app-style"]')).toHaveLength(4)
    expect(at('brand-look', 'input[aria-label="Фото экрана «Открыть приложение»"]')).not.toBeNull()
    expect(at('brand-look', '.toggle')?.textContent).toContain('На весь экран')
    expect(at('brand-look', 'a[href="#/look/design"]')?.textContent).toContain('1 из 2 включены')
    expect(at('brand-profile', 'button')?.textContent).toBe('Поставить иконку аватаром')
    expect(at('brand-profile', 'a[href="#/look/profile"]')).not.toBeNull()
    expect(at('brand-cards', 'button.primary')?.textContent).toBe('Сделать картинки из бренда')
  })

  it('«Океан» до сохранения: телефон сразу в цветах «Океана», сохранённая палитра и админка прежние', async () => {
    const calls = server('app')
    const before = JSON.stringify(session.me!.palette)
    const root = await showScreen(Brand)
    await settle()
    root.querySelector<HTMLInputElement>('#brand-color input[value="ocean"]')!.click()
    await settle(300)
    expect(root.querySelector<HTMLElement>('.phone')!.style.getPropertyValue('--accent')).toBe(ocean.dark.accent)
    expect(kab(root)!.style.getPropertyValue('--accent')).toBe(ocean.dark.accent)
    expect(JSON.stringify(session.me!.palette)).toBe(before)
    expect(document.documentElement.style.getPropertyValue('--accent')).toBe('')
    expect(posts(calls, '/settings/set_many')).toHaveLength(0)
  })

  it('картинки экранов по тому, что на превью: название из поля и черновик цвета; после записи фото «Открыть» перечитывается', async () => {
    const calls = server('app', { 'POST /design/photo': {} })
    const root = await showScreen(Brand)
    await settle()
    type(root.querySelector('#app-name') as HTMLInputElement, 'Тундра')
    root.querySelector<HTMLInputElement>('#brand-color input[value="ocean"]')!.click()
    await settle(300)
    button(root, 'Сделать картинки из бренда').click()
    await settle()
    expect(vi.mocked(makeShots).mock.lastCall?.[1]).toEqual({ name: 'Тундра', accent: ocean.light.accent, accentText: ocean.light.accent_text, icon: null })
    const reads = calls.filter((c) => c.method === 'GET' && c.path === '/design').length
    button(root, 'Поставить на экраны без фото').click()
    await settle()
    expect(posts(calls, '/design/photo')).toHaveLength(18)
    // Блок перечитал экраны до и после записи, строка «Фото над кнопкой «Открыть»» тоже
    expect(calls.filter((c) => c.method === 'GET' && c.path === '/design').length).toBe(reads + 3)
  })
})
