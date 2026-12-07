import { afterEach, describe, expect, it } from 'vitest'
import Settings from './Settings.svelte'
import { botSettings, cleanup, fakeServer, settle, show, type } from './screenTesting'

afterEach(cleanup)

describe('экран «Настройки»', () => {
  it('ключей своих экранов нет, деньги в рублях, флаг переключателем, ключ мелко', async () => {
    const calls = fakeServer({
      '/settings': () => ({ body: { items: botSettings } }),
      '/settings/set': () => ({ body: { pending: false, confirm_id: 0, expires_at: null } }),
    })
    const root = show(Settings)
    await settle()
    const keys = [...root.querySelectorAll('.setting code')].map((c) => c.textContent)
    expect(keys).toEqual(['bot.polling', 'trial.days', 'stars.rate'])
    expect(root.querySelector('a[href="#/bot"]')?.textContent).toBe('Бот')
    expect(root.querySelector('input[role="switch"]')).not.toBeNull()
    expect(root.textContent).toContain('применится после перезапуска')

    const money = root.querySelector('#set-stars\\.rate') as HTMLInputElement
    expect(money.value).toBe('1,50')
    type(money, '2')
    const form = money.closest('form') as HTMLFormElement
    ;(form.querySelector('button.primary') as HTMLButtonElement).click()
    await settle()
    expect(calls.find((c) => c.path === '/settings/set')?.body).toEqual({ key: 'stars.rate', value: '200' })
  })

  it('поиск по описанию: чужой ключ ведёт в свой раздел', async () => {
    fakeServer({ '/settings': () => ({ body: { items: botSettings } }) })
    const root = show(Settings)
    await settle()
    type(root.querySelector('input[type="search"]') as HTMLInputElement, 'connect')
    expect(root.querySelectorAll('.setting')).toHaveLength(0)
    expect(root.textContent).toContain('connect.apps')
    expect(root.querySelector('a[href="#/bot"]')).not.toBeNull()
  })
})
