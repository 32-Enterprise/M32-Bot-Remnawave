import { flushSync } from 'svelte'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { golden } from '../lib/testing/golden'
import type { AdminDesign, AdminMe, AdminPalette } from '../lib/types.gen'
import { makeShots } from './brandShots'
import BrandScreens from './BrandScreens.svelte'
import { screenTitle } from './designView'
import { session } from './session.svelte'
import { button, fakeServer, settle, showScreen, unmountScreen, type Call } from './testServer'

// Раздел «Картинки экранов бота» на «Бренде»: сделать, показать, поставить на экраны без фото или заменить все.
// Холст в happy-dom не рисует: картинки отдаёт подменённый makeShots (адрес data: с ключом экрана), сам холст
// проверяет brandShots.test.ts.
vi.mock('./brandShots', async (orig) => {
  const real = await orig<typeof import('./brandShots')>()
  return {
    ...real,
    loadFonts: async () => {},
    loadIcon: async () => null,
    makeShots: vi.fn(async (keys: string[]) => keys.map((key) => ({ key, caption: real.cardCaption(key), url: `data:image/jpeg;base64,${btoa(key)}` }))),
  }
})

const design = golden<AdminDesign>('admin_design')
const keys = design.screens.map((s) => s.key)
const own = { mime: 'image/jpeg', size: 120_000, updated_at: '2026-12-01T10:00:00Z' }
const withPay = (): AdminDesign => ({ ...design, screens: design.screens.map((s) => (s.key === 'pay' ? { ...s, photo: own } : s)) })
const ocean = golden<AdminPalette>('admin_palette').sets.find((x) => x.name === 'ocean')!
const refused = [400, { code: 'E1002', text: 'Неверные данные', detail: 'Telegram не принял фото' }]

const sent = (calls: Call[]) => calls.filter((c) => c.method === 'POST' && c.path === '/design/photo').map((c) => (c.body as { screen: string }).screen)
const status = (root: HTMLElement) => root.querySelector('[role=status]')?.textContent ?? ''
const alert = (root: HTMLElement) => root.querySelector('[role=alert]')?.textContent ?? ''
const thumbs = (root: HTMLElement) => [...root.querySelectorAll<HTMLButtonElement>('.shots button')]
const thumb = (root: HTMLElement, title: string) => thumbs(root).find((b) => b.querySelector('span')?.textContent === title)!
const big = (root: HTMLElement) => root.querySelector('.big img')?.getAttribute('src')
const dialog = (root: HTMLElement) => root.querySelector<HTMLElement>('[role=alertdialog]')

beforeEach(() => {
  session.me = golden<AdminMe>('admin_me_owner')
  vi.mocked(makeShots).mockClear()
})
afterEach(() => {
  unmountScreen()
  session.me = null
})

/** Блок с картинками: у «Оплаты» своё фото, остальные без фото. */
async function made(routes: Record<string, unknown> = {}, props: Record<string, unknown> = {}) {
  const calls = fakeServer({ 'GET /design': withPay(), 'POST /design/photo': {}, ...routes })
  const root = await showScreen(BrandScreens, { name: '', palette: null, ...props })
  button(root, 'Сделать картинки из бренда').click()
  await settle()
  return { calls, root }
}

describe('«Бренд»: картинки экранов бота', () => {
  it('до нажатия ничего не рисуется и не читается', async () => {
    const calls = fakeServer({})
    const root = await showScreen(BrandScreens, { name: '', palette: null })
    expect(calls).toEqual([])
    expect(thumbs(root)).toEqual([])
    expect(root.textContent).not.toContain('Поставить на экраны без фото')
  })

  it('сделать: картинка на каждый экран, где можно фото, по тому, что на превью: название и черновик цвета', async () => {
    await made({}, { name: 'Север VPN', palette: ocean })
    expect(vi.mocked(makeShots).mock.calls).toEqual([
      [keys, { name: 'Север VPN', accent: ocean.light.accent, accentText: ocean.light.accent_text, icon: null }, design.limits.photo_bytes],
    ])
  })

  it('без своего названия на картинке имя бота, без черновика сохранённый цвет', async () => {
    await made()
    const me = session.me!
    expect(vi.mocked(makeShots).mock.calls[0]![1]).toEqual({ name: me.name_fallback, accent: me.palette.light.accent, accentText: me.palette.light.accent_text, icon: null })
  })

  it('показать: крупно первая, под ней все экраны подписями, экран с фото отмечен; на сервер ничего не ушло', async () => {
    const { calls, root } = await made()
    expect(thumbs(root).map((b) => b.querySelector('span')?.textContent)).toEqual(keys.map(screenTitle))
    expect(thumbs(root).filter((b) => b.querySelector('small')).map((b) => b.querySelector('span')?.textContent)).toEqual(['Оплата'])
    expect(thumb(root, 'Оплата').querySelector('small')?.textContent).toBe('есть фото')
    expect(big(root)).toBe(`data:image/jpeg;base64,${btoa('default')}`)
    thumb(root, 'Оплата').click()
    flushSync()
    expect(big(root)).toBe(`data:image/jpeg;base64,${btoa('pay')}`)
    expect(thumb(root, 'Оплата').getAttribute('aria-pressed')).toBe('true')
    expect(sent(calls)).toEqual([])
  })

  it('свои фото не трогаются: «Поставить на экраны без фото» ставит на все экраны, кроме «Оплаты»', async () => {
    const onput = vi.fn()
    const { calls, root } = await made({}, { onput })
    button(root, 'Поставить на экраны без фото').click()
    await settle()
    expect(sent(calls)).toEqual(keys.filter((k) => k !== 'pay'))
    expect(calls.find((c) => c.path === '/design/photo')?.body).toEqual({ screen: 'default', data_base64: btoa('default') })
    expect(status(root)).toBe('Поставлено 17 картинок, у 1 экрана своё фото оставлено')
    expect(onput).toHaveBeenCalledTimes(1)
  })

  it('своё фото, поставленное после рисования, тоже своё: перед записью список экранов читается заново', async () => {
    let now = design
    const { calls, root } = await made({ 'GET /design': () => now })
    now = withPay()
    button(root, 'Поставить на экраны без фото').click()
    await settle()
    expect(sent(calls)).toEqual(keys.filter((k) => k !== 'pay'))
  })

  it('у всех экранов свои фото: ничего не уходит, сказано словами', async () => {
    const all = { ...design, screens: design.screens.map((s) => ({ ...s, photo: own })) }
    const { calls, root } = await made({ 'GET /design': all })
    button(root, 'Поставить на экраны без фото').click()
    await settle()
    expect(sent(calls)).toEqual([])
    expect(status(root)).toBe('У всех экранов уже свои фото')
  })

  it('«Заменить все»: отказ в подтверждении ничего не меняет', async () => {
    const onput = vi.fn()
    const { calls, root } = await made({}, { onput })
    button(root, 'Заменить все').click()
    flushSync()
    expect(dialog(root)?.querySelector('h2')?.textContent).toBe('Заменить все фото экранов?')
    button(dialog(root)!, 'Не сейчас').click()
    await settle()
    expect(dialog(root)).toBeNull()
    expect(sent(calls)).toEqual([])
    expect(status(root)).toBe('')
    expect(onput).not.toHaveBeenCalled()
  })

  it('«Заменить все» после подтверждения: и своё фото «Оплаты» заменяется', async () => {
    const { calls, root } = await made()
    button(root, 'Заменить все').click()
    flushSync()
    button(dialog(root)!, 'Заменить все').click()
    await settle()
    expect(dialog(root)).toBeNull()
    expect(sent(calls)).toEqual(keys)
    expect(status(root)).toBe('Поставлено 18 картинок')
  })

  it('ошибка одного экрана не останавливает остальные: итог и причина словами', async () => {
    const { calls, root } = await made({ 'POST /design/photo': (b: unknown) => ((b as { screen: string }).screen === 'balance' ? refused : {}) })
    button(root, 'Поставить на экраны без фото').click()
    await settle()
    expect(sent(calls)).toEqual(keys.filter((k) => k !== 'pay'))
    expect(status(root)).toBe('Поставлено 16 картинок, у 1 экрана своё фото оставлено')
    expect(alert(root)).toBe('Экран «Баланс» без картинки. Неверные данные: Telegram не принял фото')
  })

  it('картинка не уложилась в предел: понятный отказ, ставить нечего', async () => {
    vi.mocked(makeShots).mockRejectedValueOnce(new Error('Картинка тяжелее 5.0 МБ даже при сжатии'))
    const { root } = await made()
    expect(alert(root)).toBe('Картинка тяжелее 5.0 МБ даже при сжатии')
    expect(thumbs(root)).toEqual([])
    expect(root.textContent).not.toContain('Поставить на экраны без фото')
  })

  it('бренд поменялся после рисования: поставить можно, только сделав картинки заново', async () => {
    const { calls, root } = await made()
    session.me!.icon = '/app/icon.png?v=own-2'
    flushSync()
    expect(button(root, 'Поставить на экраны без фото').disabled).toBe(true)
    expect(button(root, 'Заменить все').disabled).toBe(true)
    expect(root.querySelector('.msg.warn')?.textContent).toBe('Название, цвет или иконка поменялись: сделайте картинки заново')
    button(root, 'Сделать картинки из бренда').click()
    await settle()
    expect(button(root, 'Поставить на экраны без фото').disabled).toBe(false)
    expect(root.querySelector('.msg.warn')).toBeNull()
    expect(sent(calls)).toEqual([])
  })
})
