import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { golden } from '../lib/testing/golden'
import type { AdminMe, AdminMenu } from '../lib/types.gen'
import App from './App.svelte'
import { resetMenu } from './menuState.svelte'
import { session } from './session.svelte'
import { fakeServer, settle, showScreen, unmountScreen } from './testServer'
import { THEME_KEY } from './theme.svelte'
import { shell } from './ui/shell.svelte'

const owner = golden<AdminMe>('admin_me_owner')
const helper = golden<AdminMe>('admin_me_helper')

function server(me: AdminMe, menu = golden<AdminMenu>('admin_menu')) {
  return fakeServer({ 'GET /me': me, 'GET /menu': menu, 'GET /confirms': { items: [] } })
}

async function open(hash: string, me: AdminMe = owner) {
  location.hash = hash
  const calls = server(me, me.owner ? undefined : golden<AdminMenu>('admin_menu_helper'))
  const root = await showScreen(App)
  await settle()
  await settle()
  return { root, calls }
}

const navText = (root: HTMLElement) => [...root.querySelectorAll('.side nav[aria-label="Разделы"] a')].map((a) => a.textContent?.trim())

beforeEach(() => {
  session.me = null
  session.loaded = false
  resetMenu()
})

afterEach(() => {
  unmountScreen()
  shell.search = false
  shell.more = false
  localStorage.clear()
  location.hash = ''
})

describe('каркас «Пульт»', () => {
  it('меню по задачам с живым состоянием, раскрыт раздел открытого экрана, «Настройки» внизу', async () => {
    const { root } = await open('#/money/payments')
    expect(navText(root)).toEqual(['Сводка', 'Деньги', 'Платежи3 ждут', 'Кассы3 вкл', 'Абоненты1', 'Продажи и акции', 'Бот и оформление', 'Система'])
    const on = root.querySelector('.side a[aria-current="page"]')
    expect(on?.textContent).toContain('Платежи')
    expect([...root.querySelectorAll('.crumbs span')].map((x) => x.textContent)).toEqual(['Деньги', '/', 'Платежи'])
    expect(root.querySelector('.side .foot a[href="#/settings"]')?.textContent).toContain('Настройки')
  })

  it('свёрнутый раздел «Деньги» показывает число ждущих платежей цветом проблемы', async () => {
    const { root } = await open('#/users')
    const money = [...root.querySelectorAll('.side a')].find((a) => a.textContent?.startsWith('Деньги'))
    expect(money?.querySelector('.meta.warn')?.textContent).toBe('3')
  })

  it('помощник с правом абонентов видит только Абонентов, без «Настроек»', async () => {
    const { root } = await open('#/users', helper)
    expect(navText(root)).toEqual(['Абоненты1'])
    expect(root.querySelector('.side .foot a[href="#/settings"]')).toBeNull()
    expect([...root.querySelectorAll('.dock a')].map((a) => a.textContent?.trim())).toEqual(['Абоненты'])
  })

  it('старая закладка #/palette открывает «Цвет бренда» на новом месте', async () => {
    await open('#/palette')
    await settle()
    expect(location.hash).toBe('#/look/brand')
  })

  it('экран без права ведёт на первый экран помощника', async () => {
    await open('#/system/team', helper)
    await settle()
    expect(location.hash).toBe('#/users')
  })

  it('состояние меню спрашивается при переходе, но не чаще раза в 15 секунд', async () => {
    const { calls } = await open('#/users')
    const menu = () => calls.filter((c) => c.path === '/menu').length
    expect(menu()).toBe(1)
    location.hash = '#/money/payments'
    await settle()
    expect(menu()).toBe(1)
    vi.spyOn(Date, 'now').mockReturnValue(Date.now() + 16_000)
    location.hash = '#/sales/tariffs'
    await settle()
    vi.restoreAllMocks()
    expect(menu()).toBe(2)
  })

  it('⌘K и Ctrl+K открывают поиск, кнопка поиска в меню тоже', async () => {
    const { root } = await open('#/users')
    dispatchEvent(new KeyboardEvent('keydown', { key: 'k', metaKey: true }))
    expect(shell.search).toBe(true)
    shell.search = false
    dispatchEvent(new KeyboardEvent('keydown', { key: 'k', ctrlKey: true }))
    expect(shell.search).toBe(true)
    shell.search = false
    ;(root.querySelector('.side .find') as HTMLButtonElement).click()
    expect(shell.search).toBe(true)
  })

  it('тема меняется в меню владельца и запоминается', async () => {
    const { root } = await open('#/users')
    ;(root.querySelector('.side .me .more') as HTMLButtonElement).click()
    await settle()
    const light = [...root.querySelectorAll('.me-pop [role="radio"]')].find((b) => b.textContent?.includes('Светлая')) as HTMLButtonElement
    light.click()
    await settle()
    expect(localStorage.getItem(THEME_KEY)).toBe('light')
    expect(document.documentElement.dataset.theme).toBe('light')
    expect(light.getAttribute('aria-checked')).toBe('true')
  })

  it('телефон: нижняя панель Сводка, Абоненты, Деньги с числом, Продажи и «Ещё» со всем меню', async () => {
    const { root } = await open('#/overview')
    const tabs = [...root.querySelectorAll('.dock a, .dock button')].map((a) => a.textContent?.trim())
    expect(tabs).toEqual(['Сводка', 'Абоненты', 'Деньги3', 'Продажи', 'Ещё'])
    ;(root.querySelector('.dock button') as HTMLButtonElement).click()
    await settle()
    const more = root.querySelector('.sheet-more')
    expect(more?.textContent).toContain('Цвет бренда')
    expect(more?.textContent).toContain('Техработы')
    expect(more?.querySelector('a[href="#/settings"]')).not.toBeNull()
  })
})
