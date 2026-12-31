import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { golden } from '../lib/testing/golden'
import type { AdminDesign, AdminMe, AdminMenu, AdminSetup, AdminTariffList, AdminTextList } from '../lib/types.gen'
import App from './App.svelte'
import { resetMenu } from './menuState.svelte'
import { session } from './session.svelte'
import { setting } from './screenTesting'
import { button, fakeServer, settle, showScreen, type, unmountScreen } from './testServer'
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
  shell.menu = false
  localStorage.clear()
  location.hash = ''
})

describe('каркас', () => {
  it('меню плоское: одиночные разделы сверху, остальные группами с подписью, «Настройки» внизу, крошка и название страницы', async () => {
    const { root } = await open('#/money/payments')
    expect(navText(root)).toEqual([
      'Сводка',
      'Абоненты',
      'Платежи3',
      'Выводы',
      'Кассы',
      'Тарифы',
      'Промокоды',
      'Кампании',
      'Рассылки',
      'Бренд',
      'Профиль бота',
      'Меню и кнопки',
      'Тексты',
      'Уведомления',
      'Команда',
      'Журнал',
      'Техработы',
      'Перенос',
    ])
    expect([...root.querySelectorAll('.side .grp-t')].map((g) => g.textContent)).toEqual(['Деньги', 'Продажи и акции', 'Бот и оформление', 'Система'])
    expect(root.querySelector('.side a[aria-current="page"]')?.textContent).toBe('Платежи3')
    expect(root.querySelector('.page-head .crumbs')?.textContent).toBe('Деньги')
    expect(root.querySelector('.page-head h1')?.textContent).toBe('Платежи')
    expect(root.querySelector('.side .foot a[href="#/settings"]')?.textContent).toContain('Настройки')
  })

  it('в меню только счётчик ждущих платежей, без фраз и других чисел', async () => {
    const { root } = await open('#/users')
    const counts = [...root.querySelectorAll('.side .count')]
    expect(counts.map((c) => [c.closest('a')?.querySelector('.t')?.textContent, c.textContent])).toEqual([['Платежи', '3']])
    expect(root.querySelector('.side')?.textContent).not.toMatch(/ждут|вкл|выкл|идёт/)
  })

  it('помощник с правом абонентов видит только Абонентов, без «Настроек»', async () => {
    const { root } = await open('#/users', helper)
    expect(navText(root)).toEqual(['Абоненты'])
    expect(root.querySelector('.side .grp')).toBeNull()
    expect(root.querySelector('.side .foot a[href="#/settings"]')).toBeNull()
  })

  it('старые закладки #/palette и #/look/miniapp открывают «Бренд», в меню выбран «Бренд»', async () => {
    for (const hash of ['#/palette', '#/look/miniapp']) {
      const { root } = await open(hash)
      await settle()
      expect(location.hash, hash).toBe('#/look/brand')
      expect(root.querySelector('.side a[aria-current="page"]')?.textContent, hash).toBe('Бренд')
      expect(root.querySelector('.page-head h1')?.textContent, hash).toBe('Бренд')
      unmountScreen()
    }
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

  it('название с «Бренда» сразу в меню и шапке, пустое показывает то, что видит абонент', async () => {
    location.hash = '#/look/brand'
    fakeServer({
      'GET /me': { ...owner, name: 'Север', name_fallback: 'Бот Севера' },
      'GET /menu': golden<AdminMenu>('admin_menu'),
      'GET /confirms': { items: [] },
      'GET /settings': { items: [setting('app.name', 'Север', { screen: 'miniapp' })] },
      'GET /app-icon': { custom: false, updated_at: null },
      'GET /tariffs': golden<AdminTariffList>('admin_tariffs'),
      'GET /design': golden<AdminDesign>('admin_design'),
      'GET /texts': golden<AdminTextList>('admin_texts'),
      'POST /settings/set': { pending: false, confirm_id: 0, expires_at: null },
    })
    const root = await showScreen(App)
    await settle()
    await settle()
    const side = () => root.querySelector('.side .ws-t b')?.textContent
    const top = () => root.querySelector('.mtop b')?.textContent
    expect([side(), top()]).toEqual(['Север', 'Север'])
    const input = root.querySelector('#app-name') as HTMLInputElement
    type(input, 'Тундра')
    expect(side()).toBe('Север') // до сохранения прежнее
    button(root, 'Сохранить').click()
    await settle()
    expect([side(), top()]).toEqual(['Тундра', 'Тундра'])
    type(input, '')
    button(root, 'Сохранить').click()
    await settle()
    expect([side(), top()]).toEqual(['Бот Севера', 'Бот Севера'])
  })

  it('иконка в меню и шапке по адресу с версией, после сброса или загрузки новая без перезагрузки', async () => {
    location.hash = '#/look/brand'
    fakeServer({
      'GET /me': { ...owner, icon: '/app/icon.png?v=own-1' },
      'GET /menu': golden<AdminMenu>('admin_menu'),
      'GET /confirms': { items: [] },
      'GET /settings': { items: [setting('app.name', 'Север', { screen: 'miniapp' })] },
      'GET /app-icon': { custom: true, updated_at: '2026-12-01T10:00:00Z', url: '/app/icon.png?v=own-1' },
      'POST /app-icon/reset': { custom: false, updated_at: null, url: '/app/icon.png?v=default-2' },
      'GET /tariffs': golden<AdminTariffList>('admin_tariffs'),
      'GET /design': golden<AdminDesign>('admin_design'),
      'GET /texts': golden<AdminTextList>('admin_texts'),
    })
    const root = await showScreen(App)
    await settle()
    await settle()
    const icons = () => [root.querySelector('.side .mark img'), root.querySelector('.mtop .mark img')].map((i) => i?.getAttribute('src'))
    expect(icons()).toEqual(['/app/icon.png?v=own-1', '/app/icon.png?v=own-1'])
    button(root, 'Сбросить').click()
    await settle()
    expect(icons()).toEqual(['/app/icon.png?v=default-2', '/app/icon.png?v=default-2'])
  })

  it('«Выйти», когда сессия уже закрыта (401): сразу форма входа, без перезагрузки', async () => {
    location.hash = '#/users'
    fakeServer({
      'GET /me': owner,
      'GET /menu': golden<AdminMenu>('admin_menu'),
      'GET /confirms': { items: [] },
      'POST /logout': [401, { code: 'E6008', text: 'Вы вышли из кабинета. Войдите снова' }],
    })
    const root = await showScreen(App)
    await settle()
    ;(root.querySelector('.side .me .more') as HTMLButtonElement).click()
    await settle()
    ;(root.querySelector('.me-pop .out') as HTMLButtonElement).click()
    await settle()
    expect(session.me).toBeNull()
    expect(root.querySelector('.login-page')).not.toBeNull()
    expect(root.querySelector('.side')).toBeNull()
  })

  it('«Выйти» без ответа сервера: админка остаётся на месте с сообщением, повторный «Выйти» выходит', async () => {
    location.hash = '#/users'
    let tries = 0
    fakeServer({
      'GET /me': owner,
      'GET /menu': golden<AdminMenu>('admin_menu'),
      'GET /confirms': { items: [] },
      'POST /logout': () => (++tries === 1 ? new Response('<html>502</html>', { status: 502 }) : {}),
    })
    const root = await showScreen(App)
    await settle()
    const out = async () => {
      if (!root.querySelector('.me-pop .out')) {
        ;(root.querySelector('.side .me .more') as HTMLButtonElement).click()
        await settle()
      }
      ;(root.querySelector('.me-pop .out') as HTMLButtonElement).click()
      await settle()
    }
    await out()
    expect(root.querySelector('.err')).toBeNull()
    expect(root.querySelector('.side')).not.toBeNull()
    expect(root.querySelector('.page .note.danger')?.textContent).toContain('Сервер не ответил, код 502')
    await out()
    expect(tries).toBe(2)
    expect(session.me).toBeNull()
    expect(root.querySelector('.login-page')).not.toBeNull()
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

  // Вход по ссылке без адреса экрана: пока первая настройка показывается, владелец попадает в неё, а не на «Сводку».
  // Число шагов приходит в /menu, адрес экрана в ссылке открывает свой экран как обычно.
  it('вход владельца без адреса открывает первую настройку, пока она показывается', async () => {
    const enter = async (hash: string, menu: AdminMenu, me = owner) => {
      unmountScreen()
      session.me = null
      session.loaded = false
      resetMenu()
      location.hash = hash
      fakeServer({ 'GET /me': me, 'GET /menu': menu, 'GET /confirms': { items: [] }, 'GET /setup': golden<AdminSetup>('admin_setup') })
      const root = await showScreen(App)
      await settle()
      await settle()
      return root
    }
    const menu = golden<AdminMenu>('admin_menu')
    const root = await enter('', { ...menu, setup_left: 3 })
    expect(location.hash).toBe('#/setup')
    expect(root.querySelector('.page-head h1')?.textContent).toBe('Первая настройка')
    expect(root.querySelector('.side a[aria-current="page"]')).toBeNull()

    await enter('#/', { ...menu, setup_left: 3 })
    expect(location.hash).toBe('#/setup')
    await enter('', menu)
    expect(location.hash).toBe('#/overview')
    await enter('#/users', { ...menu, setup_left: 3 })
    expect(location.hash).toBe('#/users')
    await enter('', golden<AdminMenu>('admin_menu_helper'), helper)
    expect(location.hash).toBe('#/users')
  })

  it('телефон: меню за кнопкой в шапке выезжает слева со всеми пунктами, переход его закрывает', async () => {
    const { root } = await open('#/overview')
    expect(root.querySelector('.drawer')).toBeNull()
    const btn = root.querySelector<HTMLButtonElement>('.mtop button[aria-label="Меню"]')!
    btn.click()
    await settle()
    const drawer = root.querySelector('.drawer[role=dialog]')
    expect(drawer?.textContent).toContain('Бренд')
    expect(drawer?.querySelector('a[href="#/settings"]')).not.toBeNull()
    expect(btn.getAttribute('aria-expanded')).toBe('true')
    drawer!.querySelector<HTMLAnchorElement>('a[href="#/users"]')!.click()
    await settle()
    expect(shell.menu).toBe(false)
    expect(root.querySelector('.drawer')).toBeNull()
  })
})
