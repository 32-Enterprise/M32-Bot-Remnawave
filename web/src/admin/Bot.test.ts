import { afterEach, describe, expect, it } from 'vitest'
import { ApiError } from './api'
import Bot from './Bot.svelte'
import { botState, formChanges, gateNote, modeProblem } from './botView'
import { botSettings, button, cleanup, fakeServer, settle, show, type } from './screenTesting'

afterEach(cleanup)

const err = (code: string, text: string) => new ApiError(409, { code, text })

describe('экран «Бот»: помощники', () => {
  it('состояние из настроек и изменённые поля формы', () => {
    const st = botState(botSettings)
    expect(st.mode).toBe('text')
    expect(st.miniapp).toBe(false)
    expect(st.form).toEqual({ name: 'Kivic', contact: '@help', apps: 'happ' })
    expect(formChanges({ ...st.form, name: ' Kivic VPN ' }, st.form)).toEqual([{ key: 'app.name', value: 'Kivic VPN' }])
    expect(formChanges(st.form, st.form)).toEqual([])
  })

  it('отказы режима Mini App по-человечески с подсказкой', () => {
    const feature = modeProblem(err('E1060', 'для режима Mini App включите раздел Mini App'))
    expect(feature.text).toBe('Сначала включите раздел Mini App')
    expect(feature.href).toBe('#/design')
    expect(modeProblem(err('E1061', 'x')).hint).toContain('PUBLIC_URL')
    expect(modeProblem(err('E1062', 'x')).hint).toContain('«Текст»')
    expect(modeProblem(err('E9999', 'что-то другое'))).toEqual({ text: 'что-то другое', hint: '' })
  })

  it('после смены ссылки входа: новая ссылка или ворота выключены', () => {
    expect(gateNote({ url: 'https://x/admin/g/abc', on: true })).toContain('Сохраните её')
    expect(gateNote({ url: 'https://x/admin/', on: false })).toContain('выключены')
  })
})

describe('экран «Бот»', () => {
  it('режим Mini App без раздела: подсказка и ссылка на «Оформление», выбор вернулся на «Текст»', async () => {
    fakeServer({
      '/settings': () => ({ body: { items: botSettings } }),
      '/settings/set': () => ({ status: 409, body: { code: 'E1060', text: 'для режима Mini App включите раздел Mini App' } }),
    })
    const root = show(Bot)
    await settle()
    const app = root.querySelector('input[value="app"]') as HTMLInputElement
    app.click()
    await settle()
    expect(root.textContent).toContain('Сначала включите раздел Mini App')
    expect(root.querySelector('a[href="#/design"]')).not.toBeNull()
    expect((root.querySelector('input[value="text"]') as HTMLInputElement).checked).toBe(true)
  })

  it('название и поддержка одной правкой, токен через проверку, ссылку входа показывает после смены', async () => {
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

    type(root.querySelector('#bot-name') as HTMLInputElement, 'Kivic VPN')
    button(root, 'Сохранить').click()
    await settle()
    expect(calls.find((c) => c.path === '/settings/set_many')?.body).toEqual({ items: [{ key: 'app.name', value: 'Kivic VPN' }] })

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
