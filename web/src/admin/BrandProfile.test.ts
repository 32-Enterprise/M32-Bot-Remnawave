import { afterEach, beforeEach, describe, expect, it } from 'vitest'
import { golden } from '../lib/testing/golden'
import type { AdminMe } from '../lib/types.gen'
import { toBase64 } from './appIconView'
import BrandProfile from './BrandProfile.svelte'
import { session } from './session.svelte'
import { button, fakeServer, settle, showScreen, unmountScreen, type Call } from './testServer'

// Раздел «Профиль бота» на «Бренде»: имя и @имя бота, иконка бренда аватаром тем же запросом, что «Профиль бота».

const PNG = new Uint8Array([0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a, 7, 7, 7])
const icon = () => new Response(PNG, { status: 200, headers: { 'Content-Type': 'image/png' } })
const sent = (calls: Call[]) => calls.filter((c) => c.method === 'POST' && c.path === '/bot-profile/photo')
const avatar = (root: HTMLElement) => root.querySelector('.bot .av')!

beforeEach(() => {
  session.me = { ...golden<AdminMe>('admin_me_owner'), name_fallback: 'Север', bot: 'sever_bot', icon: '/app/icon.png?v=own-1' }
})
afterEach(() => {
  unmountScreen()
  session.me = null
})

describe('«Бренд»: профиль бота', () => {
  it('имя бота в Telegram и @имя, буква вместо аватара, полный профиль ссылкой', async () => {
    fakeServer({})
    const root = await showScreen(BrandProfile)
    expect(root.querySelector('.bot b')?.textContent).toBe('Север')
    expect(root.querySelector('.bot small')?.textContent).toBe('@sever_bot')
    expect(avatar(root).textContent).toBe('С')
    expect(root.querySelector('a[href="#/look/profile"]')?.textContent).toContain('Профиль бота')
  })

  it('иконка аватаром: файл иконки текущей версии уходит тем же запросом, блок показывает новый аватар', async () => {
    const calls = fakeServer({ 'GET /app/icon.png': () => icon(), 'POST /bot-profile/photo': {} })
    const root = await showScreen(BrandProfile)
    button(root, 'Поставить иконку аватаром').click()
    await settle()
    expect(calls.filter((c) => c.method === 'GET').map((c) => c.path)).toEqual(['/app/icon.png?v=own-1'])
    expect(sent(calls).map((c) => c.body)).toEqual([{ data_base64: toBase64(PNG) }])
    expect(avatar(root).querySelector('img')?.getAttribute('src')).toBe('/app/icon.png?v=own-1')
    expect(root.querySelector('[role=status]')?.textContent).toBe('Иконка стала аватаром бота')
  })

  it('отказ сервера или Telegram виден в блоке, аватар прежний', async () => {
    fakeServer({
      'GET /app/icon.png': () => icon(),
      'POST /bot-profile/photo': [400, { code: 'E1002', text: 'Неверные данные', detail: 'бот не подключён к Telegram' }],
    })
    const root = await showScreen(BrandProfile)
    button(root, 'Поставить иконку аватаром').click()
    await settle()
    expect(root.querySelector('[role=alert]')?.textContent).toBe('Неверные данные: бот не подключён к Telegram')
    expect(avatar(root).querySelector('img')).toBeNull()
    expect(button(root, 'Поставить иконку аватаром').disabled).toBe(false)
  })

  it('иконка не скачалась: понятный отказ, в Telegram ничего не уходит', async () => {
    const calls = fakeServer({})
    const root = await showScreen(BrandProfile)
    button(root, 'Поставить иконку аватаром').click()
    await settle()
    expect(root.querySelector('[role=alert]')?.textContent).toBe('Иконка не загрузилась, обновите страницу')
    expect(sent(calls)).toEqual([])
  })
})
