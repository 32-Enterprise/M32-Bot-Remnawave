import { afterEach, describe, expect, it } from 'vitest'
import ChatMock from './ChatMock.svelte'
import { fakeServer, showScreen, unmountScreen } from './testServer'

// Чат с ботом в превью «Бренда»: фото над кнопкой «Открыть» приходит из склада фото экранов JSON-ом (mime и
// base64), картинка показывает его как data-адрес. Адрес склада в img не работал: он отдаёт JSON, а не файл.

const props = { title: 'Север', on: true, menu: false, icon: 1 }
const img = (root: HTMLElement) => root.querySelector<HTMLImageElement>('img.photo')

afterEach(() => unmountScreen())

describe('превью чата: фото над кнопкой «Открыть»', () => {
  it('своё фото показывается картинкой из ответа склада', async () => {
    const calls = fakeServer({ 'GET /design/photo/app': { mime: 'image/png', data_base64: 'QUJD' } })
    const root = await showScreen(ChatMock, { ...props, photo: 1 })
    expect(calls.map((c) => `${c.method} ${c.path}`)).toEqual(['GET /design/photo/app'])
    expect(img(root)?.getAttribute('src')).toBe('data:image/png;base64,QUJD')
  })

  it('фото нет: картинки нет и склад не спрашивается', async () => {
    const calls = fakeServer({})
    const root = await showScreen(ChatMock, { ...props, photo: 0 })
    expect(calls).toEqual([])
    expect(img(root)).toBeNull()
  })

  it('склад не ответил: превью без фото, без ошибки на экране', async () => {
    fakeServer({ 'GET /design/photo/app': [500, { code: 'E1000', text: 'сбой' }] })
    const root = await showScreen(ChatMock, { ...props, photo: 2 })
    expect(img(root)).toBeNull()
  })
})
