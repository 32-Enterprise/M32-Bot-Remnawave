import { afterEach, describe, expect, it } from 'vitest'
import Bot from './Bot.svelte'
import { botState, formChanges, gateNote } from './botView'
import { botSettings, button, cleanup, fakeServer, settle, show, type } from './screenTesting'

afterEach(cleanup)

describe('экран «Бот»: помощники', () => {
  it('состояние из настроек и изменённые поля формы', () => {
    const st = botState(botSettings)
    expect(st.form).toEqual({ contact: '@help', apps: 'happ' })
    expect(formChanges({ ...st.form, contact: ' @vpn_help ' }, st.form)).toEqual([{ key: 'support.contact', value: '@vpn_help' }])
    expect(formChanges(st.form, st.form)).toEqual([])
  })

  it('после смены ссылки входа: новая ссылка или ворота выключены', () => {
    expect(gateNote({ url: 'https://x/admin/g/abc', on: true })).toContain('Сохраните её')
    expect(gateNote({ url: 'https://x/admin/', on: false })).toContain('выключены')
  })
})

describe('экран «Бот»', () => {
  it('режима и кнопки меню нет, есть ссылка «Mini App и режим бота»', async () => {
    fakeServer({ '/settings': () => ({ body: { items: botSettings } }) })
    const root = show(Bot)
    await settle()
    expect(root.querySelector('input[name="bot-mode"]')).toBeNull()
    expect(root.querySelector('input[role="switch"]')).toBeNull()
    expect(root.querySelector('#bot-name')).toBeNull()
    const link = root.querySelector('a[href="#/miniapp"]')
    expect(link?.textContent).toContain('Mini App и режим бота')
  })

  it('поддержка одной правкой, токен через проверку, ссылку входа показывает после смены', async () => {
    const calls = fakeServer({
      '/settings': () => ({ body: { items: botSettings } }),
      '/settings/set_many': () => ({ body: { pending: false, confirm_id: 0, expires_at: null } }),
      '/bot/token': () => ({ body: { pending: true, confirm_id: 9, expires_at: '2030-01-01T12:02:00Z' } }),
      '/gate/rotate': () => ({ body: { url: 'https://vpn.example/admin/g/secret', on: true } }),
    })
    const root = show(Bot)
    await settle()
    expect(root.textContent).toContain('пришлите боту /admin')
    expect(root.querySelector('input[aria-label="Новая ссылка входа"]')).toBeNull()

    type(root.querySelector('#bot-contact') as HTMLInputElement, '@vpn_help')
    button(root, 'Сохранить').click()
    await settle()
    expect(calls.find((c) => c.path === '/settings/set_many')?.body).toEqual({ items: [{ key: 'support.contact', value: '@vpn_help' }] })

    type(root.querySelector('input[aria-label="Новый токен"]') as HTMLInputElement, '123:new')
    button(root, 'Сменить токен').click()
    await settle()
    expect(calls.find((c) => c.path === '/bot/token')?.body).toEqual({ token: '123:new' })
    expect(calls.some((c) => c.path === '/settings/set' && (c.body as { key: string }).key === 'bot.token')).toBe(false)
    expect(root.textContent).toContain('Подтвердите смену в боте')

    button(root, 'Сменить ссылку').click()
    await settle()
    expect((root.querySelector('input[aria-label="Новая ссылка входа"]') as HTMLInputElement).value).toBe('https://vpn.example/admin/g/secret')
  })
})
