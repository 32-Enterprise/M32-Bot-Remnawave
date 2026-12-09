import { afterEach, describe, expect, it, vi } from 'vitest'
import { golden } from '../lib/testing/golden'
import type { AdminReadKeyList, AdminReadKeyNew } from '../lib/types.gen'
import ReadKeys, { forgetShownKey } from './ReadKeys.svelte'
import { button, fakeServer, settle, showScreen, type, unmountScreen } from './testServer'
import { confirms, confirmState } from './ui/confirms.svelte'

afterEach(() => {
  confirms.stop()
  forgetShownKey()
  unmountScreen()
})

const list = golden<AdminReadKeyList>('admin_read_keys')
const created = golden<AdminReadKeyNew>('admin_read_key_new')

describe('«Команда»: ключи для своих сервисов', () => {
  it('список: название, адрес сервера, последний запрос, «Отключить» сразу без «Да»', async () => {
    const id = list.items[0]!.id
    const calls = fakeServer({
      'GET /keys': () => (calls.some((c) => c.method === 'POST') ? { items: [{ ...list.items[0]!, disabled: true }] } : list),
      [`POST /keys/${id}/off`]: {},
    })
    const root = await showScreen(ReadKeys)
    expect(root.querySelector('h2')?.textContent).toBe('Ключи для своих сервисов')
    expect(root.textContent).toContain('Север')
    expect(root.textContent).toContain('198.51.100.7')
    for (const td of root.querySelectorAll('td')) expect(td.hasAttribute('data-label')).toBe(true)
    button(root, 'Отключить').click()
    await settle()
    expect(calls.find((c) => c.method === 'POST')?.path).toBe(`/keys/${id}/off`)
    expect(root.querySelector('[role=status]')?.textContent).toBe('Ключ отключён')
    expect(root.textContent).toContain('отключён')
    expect([...root.querySelectorAll('button')].some((b) => b.textContent === 'Отключить')).toBe(false)
  })

  it('новый ключ: имя и адрес сервера, ключ один раз с «Скопировать», работает после «Да»', async () => {
    const writeText = vi.fn(async () => {})
    vi.stubGlobal('navigator', { clipboard: { writeText } })
    const calls = fakeServer({ 'GET /keys': { items: [] }, 'POST /keys': created, 'GET /confirms': { items: [] } })
    const root = await showScreen(ReadKeys)
    expect(root.textContent).toContain('Ключей пока нет')
    button(root, 'Новый ключ').click()
    await settle()
    type(root.querySelector('#rkname') as HTMLInputElement, 'Север')
    type(root.querySelector('#rkip') as HTMLInputElement, ' 198.51.100.7 ')
    button(root, 'Создать ключ').click()
    await settle()
    expect(calls.find((c) => c.method === 'POST')?.body).toEqual({ name: 'Север', ip: ' 198.51.100.7 ' })
    expect(root.querySelector('.key-once code')?.textContent).toBe(created.token)
    expect(root.textContent).toContain('после «Да» в боте')
    expect(confirmState.wait).toEqual([{ id: created.confirm_id, expiresAt: created.expires_at }])
    expect(root.querySelector('#rkname')).toBeNull()
    button(root, 'Скопировать').click()
    await settle()
    expect(writeText).toHaveBeenCalledWith(created.token)
    expect(root.querySelector('[role=status]')?.textContent).toBe('Ключ скопирован')

    // После «Да» каркас монтирует экран заново: ключ ещё виден, пока владелец не нажмёт «Готово».
    const again = await showScreen(ReadKeys)
    expect(again.querySelector('.key-once code')?.textContent).toBe(created.token)
    button(again, 'Готово').click()
    await settle()
    expect(again.querySelector('.key-once')).toBeNull()
  })

  it('ошибка сервера видна у формы, ключа нет', async () => {
    fakeServer({ 'GET /keys': { items: [] }, 'POST /keys': [400, { code: 'E1003', text: 'Проверьте данные' }] })
    const root = await showScreen(ReadKeys)
    button(root, 'Новый ключ').click()
    await settle()
    type(root.querySelector('#rkname') as HTMLInputElement, 'Север')
    type(root.querySelector('#rkip') as HTMLInputElement, 'example.com')
    button(root, 'Создать ключ').click()
    await settle()
    expect(root.querySelector('[role=alert]')?.textContent).toContain('Проверьте данные')
    expect(root.querySelector('.key-once')).toBeNull()
    expect(root.querySelector('#rkname')).not.toBeNull()
  })
})
