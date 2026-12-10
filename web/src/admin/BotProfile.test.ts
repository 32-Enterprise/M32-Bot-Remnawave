import { afterEach, beforeEach, describe, expect, it } from 'vitest'
import { golden } from '../lib/testing/golden'
import type { AdminBotProfile, AdminMe } from '../lib/types.gen'
import BotProfile from './BotProfile.svelte'
import { session } from './session.svelte'
import { button, fakeServer, settle, showScreen, type, unmountScreen, type Call } from './testServer'

const st = golden<AdminBotProfile>('admin_bot_profile')

beforeEach(() => {
  session.me = golden<AdminMe>('admin_me_owner')
})
afterEach(() => {
  unmountScreen()
  session.me = null
})

const posts = (calls: Call[], path: string) => calls.filter((c) => c.method === 'POST' && c.path === path)
const tab = (root: HTMLElement, title: string) => [...root.querySelectorAll<HTMLButtonElement>('[role="tab"]')].find((b) => b.textContent?.startsWith(title))!
const field = (root: HTMLElement, key: string) => root.querySelector<HTMLInputElement | HTMLTextAreaElement>('#bp-' + key)!
const preview = (root: HTMLElement) => root.querySelector('.stage')?.textContent ?? ''

function pickFile(root: HTMLElement, file: File) {
  const input = root.querySelector<HTMLInputElement>('input[type="file"]')!
  Object.defineProperty(input, 'files', { value: [file], configurable: true })
  input.dispatchEvent(new Event('change', { bubbles: true }))
}

describe('профиль бота', () => {
  it('показывает тексты из Telegram по языкам, превью берёт пустое поле у «По умолчанию»', async () => {
    fakeServer({ 'GET /bot-profile': st })
    const root = await showScreen(BotProfile)
    expect([...root.querySelectorAll('[role="tab"]')].map((t) => t.textContent)).toEqual(['По умолчанию', 'Русский', 'English'])
    expect(field(root, 'name').value).toBe('Sever')
    expect(field(root, 'description').value).toBe(st.langs[0]!.description)
    expect(root.textContent).toContain('5 / 64')
    tab(root, 'Русский').click()
    await settle()
    expect(field(root, 'name').value).toBe('Север')
    expect(preview(root)).toContain('Север')
    expect(preview(root)).toContain('VPN без рекламы')
    expect(button(root, 'Сохранить').disabled).toBe(true)
  })

  it('сохраняет все языки одним запросом, вкладка считает правки, итог словами', async () => {
    const saved = { ...st, langs: st.langs.map((l) => (l.lang === 'ru' ? { ...l, name: 'Север плюс' } : l)), changed: 1 }
    const calls = fakeServer({ 'GET /bot-profile': st, 'POST /bot-profile': saved })
    const root = await showScreen(BotProfile)
    tab(root, 'Русский').click()
    await settle()
    type(field(root, 'name'), 'Север плюс')
    expect(tab(root, 'Русский').textContent).toBe('Русский1')
    expect(preview(root)).toContain('Север плюс')
    button(root, 'Сохранить').click()
    await settle()
    const sent = posts(calls, '/bot-profile')[0]!.body as AdminBotProfile
    expect(sent.langs.map((l) => l.lang)).toEqual(['', 'ru', 'en'])
    expect(sent.langs[1]!.name).toBe('Север плюс')
    expect(root.querySelector('[role="status"]')?.textContent).toBe('Сохранено в Telegram: 1 поле')
    expect(button(root, 'Сохранить').disabled).toBe(true)
  })

  it('отказ Telegram виден текстом с кодом, правки не пропадают', async () => {
    const calls = fakeServer({
      'GET /bot-profile': st,
      'POST /bot-profile': [409, { code: 'E1064', text: 'Telegram просит подождать перед следующей сменой', detail: 'повторить можно через 1 ч 7 мин (код 429)' }],
    })
    const root = await showScreen(BotProfile)
    type(field(root, 'name'), 'Север')
    button(root, 'Сохранить').click()
    await settle()
    expect(root.querySelector('[role="alert"]')?.textContent).toBe(
      'Telegram просит подождать перед следующей сменой: повторить можно через 1 ч 7 мин (код 429)',
    )
    expect(field(root, 'name').value).toBe('Север')
    expect(calls.filter((c) => c.method === 'GET' && c.path === '/bot-profile')).toHaveLength(2)
    button(root, 'Отменить правки').click()
    await settle()
    expect(field(root, 'name').value).toBe('Sever')
  })

  it('аватар: чужой файл не уходит, JPG уходит в Telegram, «Убрать» снимает', async () => {
    const calls = fakeServer({ 'GET /bot-profile': st, 'POST /bot-profile/photo': {}, 'POST /bot-profile/photo/remove': {} })
    const root = await showScreen(BotProfile)
    pickFile(root, new File(['GIF89a'], 'a.gif', { type: 'image/gif' }))
    await settle()
    expect(root.querySelector('.err')?.textContent).toBe('Нужен файл JPG или PNG')
    expect(posts(calls, '/bot-profile/photo')).toHaveLength(0)
    pickFile(root, new File([new Uint8Array([0xff, 0xd8, 0xff, 1])], 'a.jpg', { type: 'image/jpeg' }))
    await settle(10)
    expect(posts(calls, '/bot-profile/photo')[0]!.body).toEqual({ data_base64: '/9j/AQ==' })
    expect(root.textContent).toContain('Аватар поставлен')
    // Превью адресом data:, политика картинок админки blob: не пускает.
    expect(root.querySelector('.av img')?.getAttribute('src')).toBe('data:image/jpeg;base64,/9j/AQ==')
    button(root, 'Убрать').click()
    await settle()
    expect(posts(calls, '/bot-profile/photo/remove')).toHaveLength(1)
    expect(root.textContent).toContain('Аватар убран')
    expect(root.querySelector('.av img')).toBeNull()
  })
})
