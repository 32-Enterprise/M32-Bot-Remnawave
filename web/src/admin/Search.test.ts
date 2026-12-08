import { afterEach, describe, expect, it } from 'vitest'
import { flushSync } from 'svelte'
import { golden } from '../lib/testing/golden'
import type { AdminMe, AdminSearch } from '../lib/types.gen'
import { setting } from './screenTesting'
import Search from './Search.svelte'
import { session } from './session.svelte'
import { fakeServer, settle, showScreen, type, unmountScreen } from './testServer'
import { shell } from './ui/shell.svelte'

const owner = golden<AdminMe>('admin_me_owner')
const helper = golden<AdminMe>('admin_me_helper')
const WAIT = 160

afterEach(() => {
  unmountScreen()
  shell.search = false
  session.me = null
  location.hash = ''
})

async function openSearch(me: AdminMe, routes: Record<string, unknown> = {}) {
  session.me = me
  const calls = fakeServer({
    'GET /settings': { items: [setting('support.contact', '@help', { desc: 'Контакт поддержки', screen: '' })] },
    'GET /search': (_: unknown, path: string) => {
      const q = decodeURIComponent(path.split('q=')[1] ?? '')
      if (q.length > 64) return [400, { code: 'E1004', text: 'Запрос длиннее 64 знаков' }]
      return q.startsWith('#') ? golden<AdminSearch>('admin_search_payment') : golden<AdminSearch>('admin_search_nick')
    },
    ...routes,
  })
  const root = await showScreen(Search)
  shell.search = true
  await settle()
  const input = root.querySelector('.cmdk input') as HTMLInputElement
  return { root, input, calls }
}

const press = (el: HTMLElement, key: string, shiftKey = false) => {
  el.dispatchEvent(new KeyboardEvent('keydown', { key, shiftKey, bubbles: true }))
  flushSync()
}
const rows = (root: HTMLElement) => [...root.querySelectorAll('.it')].map((b) => b.querySelector('.main b')?.textContent)
const selected = (root: HTMLElement) => root.querySelector('.it.on .main b')?.textContent

describe('поиск ⌘K', () => {
  it('открывается с фокусом в поле, пустой запрос показывает действия', async () => {
    const { root, input } = await openSearch(owner)
    expect(document.activeElement).toBe(input)
    expect(rows(root)).toContain('Выдать дни')
  })

  it('@ivan: первым абонент ivan, Enter открывает карточку и закрывает окно', async () => {
    const { root, input, calls } = await openSearch(owner)
    type(input, '@ivan')
    await settle(WAIT)
    expect(calls.some((c) => c.path === '/search?q=%40ivan')).toBe(true)
    expect(root.querySelector('.sh')?.textContent).toBe('Абоненты')
    expect(selected(root)).toBe('@ivan')
    press(input, 'Enter')
    expect(location.hash).toBe('#/users/14')
    expect(shell.search).toBe(false)
  })

  it('стрелки двигают выбор по кругу, Tab переключает раздел', async () => {
    const { root, input } = await openSearch(owner)
    type(input, 'ivan')
    await settle(WAIT)
    press(input, 'ArrowDown')
    expect(selected(root)).toBe('@ivan_petrov')
    press(input, 'ArrowUp')
    press(input, 'ArrowUp')
    expect(selected(root)).toBe(rows(root).at(-1))
    press(input, 'Tab')
    expect(root.querySelector('.scopes .on')?.textContent).toContain('Абоненты')
    expect(rows(root)).toEqual(['@ivan', '@ivan_petrov'])
    press(input, 'Tab', true)
    expect(root.querySelector('.scopes .on')?.textContent).toContain('Всё')
  })

  it('#номер платежа: группа «Платежи», путь на новое место', async () => {
    const { root, input } = await openSearch(owner)
    type(input, '#23')
    await settle(WAIT)
    expect([...root.querySelectorAll('.sh')].map((x) => x.textContent)).toEqual(['Платежи'])
    press(input, 'Enter')
    expect(location.hash).toBe('#/money/payments/23')
  })

  it('настройка ищется на странице с текущим значением', async () => {
    const { root, input } = await openSearch(owner)
    type(input, 'поддержк')
    await settle(WAIT)
    const row = [...root.querySelectorAll('.it')].find((b) => b.textContent?.includes('Контакт поддержки')) as HTMLElement
    row.dispatchEvent(new MouseEvent('mousemove', { bubbles: true }))
    flushSync()
    expect(selected(root)).toBe('Контакт поддержки')
    expect(root.querySelector('.pv')?.textContent).toContain('@help')
  })

  it('помощник: реестр настроек не спрашивается, действий владельца нет', async () => {
    const { root, input, calls } = await openSearch(helper)
    expect(calls.some((c) => c.path === '/settings')).toBe(false)
    type(input, 'техработ')
    await settle(WAIT)
    expect(rows(root)).not.toContain('Техработы')
  })

  it('длинный запрос: текст ошибки сервера', async () => {
    const { root, input } = await openSearch(owner)
    type(input, 'я'.repeat(65))
    await settle(WAIT)
    expect(root.querySelector('.note-line.err')?.textContent).toContain('64')
  })

  it('Esc и щелчок мимо закрывают окно', async () => {
    const { root, input } = await openSearch(owner)
    press(input, 'Escape')
    expect(shell.search).toBe(false)
    shell.search = true
    await settle()
    ;(root.querySelector('.scrim') as HTMLButtonElement).click()
    expect(shell.search).toBe(false)
  })
})
