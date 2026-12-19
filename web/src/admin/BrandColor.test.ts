import { afterEach, beforeEach, describe, expect, it } from 'vitest'
import { golden } from '../lib/testing/golden'
import type { AdminDesign, AdminMe, AdminPalette, AdminPalettePreview, AdminTextList } from '../lib/types.gen'
import Brand from './Brand.svelte'
import { applyAccent, applyPalette, paletteDraft, paletteItems, paletteVars, previewProblem } from './paletteView'
import { setting } from './screenTesting'
import { session } from './session.svelte'
import { button, fakeServer, settle, showScreen, type, unmountScreen } from './testServer'
import { applyTheme } from './theme.svelte'

// Раздел «Цвет» на «Бренде»: наборы и свой цвет, черновик на телефоне, сохранение перекрашивает админку.

// Имена переменных, поставленных элементу прямо в style.
const inline = (el: HTMLElement) => Array.from({ length: el.style.length }, (_, i) => el.style.item(i)).sort()

const palette = golden<AdminPalette>('admin_palette')
const ok = { pending: false, confirm_id: 0, expires_at: null }

// Превью готового набора отдаёт сам набор, своего цвета: эталон превью (или отказ контраста на #777777).
function server(preview?: (b: { palette: string; accent: string }) => AdminPalettePreview) {
  const good = golden<AdminPalettePreview>('admin_palette_preview')
  const bad = golden<AdminPalettePreview>('admin_palette_preview_problems')
  const reply = (b: { palette: string; accent: string }) =>
    b.palette !== 'custom' ? { palette: palette.sets.find((x) => x.name === b.palette)!, problems: [] } : b.accent === '#777777' ? bad : good
  let saved = false // иконка по умолчанию рисуется цветом бренда: после сохранения у неё новый адрес
  return fakeServer({
    'GET /settings': { items: [setting('bot.mode', 'app', { screen: 'miniapp' }), setting('app.name', 'Север VPN', { screen: 'miniapp' })] },
    'GET /app-icon': () => ({ custom: false, updated_at: null, url: `/app/icon.png?v=default-${saved ? 'c2410c' : '1f6f5c'}-ffffff` }),
    'GET /design': golden<AdminDesign>('admin_design'),
    'GET /texts': golden<AdminTextList>('admin_texts'),
    'GET /tariffs': { tariffs: [] },
    'GET /palette': palette,
    'POST /palette/preview': (b: unknown) => (preview ?? reply)(b as { palette: string; accent: string }),
    'POST /settings/set_many': () => ((saved = true), ok),
  })
}

const pick = async (root: HTMLElement, name: string) => {
  root.querySelector<HTMLInputElement>(`#brand-color input[value="${name}"]`)!.click()
  await settle()
}
const phoneAccent = (root: HTMLElement) => root.querySelector<HTMLElement>('.phone')!.style.getPropertyValue('--accent')
const saveColor = (root: HTMLElement) => button(root, 'Сохранить цвет')

beforeEach(() => {
  session.me = golden<AdminMe>('admin_me_owner')
})
afterEach(() => {
  unmountScreen()
  session.me = null
  document.documentElement.removeAttribute('style')
  document.documentElement.dataset.theme = 'dark'
})

describe('цвет бренда: помощники', () => {
  it('переменные CSS из стороны палитры и перекраска элемента', () => {
    const side = palette.sets[0]!.light
    const vars = paletteVars(side)
    expect(vars).toHaveLength(12)
    expect(vars).toContainEqual(['--surface-2', side.surface2])
    expect(vars).toContainEqual(['--accent-text', side.accent_text])
    const el = document.createElement('div')
    applyPalette(el, side)
    expect(el.style.getPropertyValue('--accent')).toBe(side.accent)
    // Админке только акцент: кнопки, ссылки и фокус, фоны и текст у неё свои.
    const admin = document.createElement('div')
    applyAccent(admin, side)
    expect(inline(admin)).toEqual(['--accent', '--accent-text', '--link'])
    expect(admin.style.getPropertyValue('--accent-text')).toBe(side.accent_text)
  })

  it('черновик и запись: свой цвет только с набором custom', () => {
    expect(paletteDraft('ocean', '#c2410c')).toEqual({ palette: 'ocean', accent: '' })
    expect(paletteDraft('custom', ' #c2410c ')).toEqual({ palette: 'custom', accent: '#c2410c' })
    expect(paletteItems('ocean', '#c2410c')).toEqual([{ key: 'brand.palette', value: 'ocean' }])
    expect(paletteItems('custom', '#c2410c')).toEqual([
      { key: 'brand.palette', value: 'custom' },
      { key: 'brand.accent', value: '#c2410c' },
    ])
  })

  it('отказ контраста текстом сервера', () => {
    const p = golden<AdminPalettePreview>('admin_palette_preview_problems')
    expect(previewProblem(p)).toContain('не читается')
    expect(previewProblem(golden<AdminPalettePreview>('admin_palette_preview'))).toBe('')
  })
})

describe('цвет бренда на «Бренде»', () => {
  it('выбор набора красит только телефон: сохранённая палитра и админка прежние до «Сохранить цвет»', async () => {
    const before = JSON.stringify(session.me!.palette)
    const ocean = palette.sets.find((x) => x.name === 'ocean')!
    const calls = server()
    const root = await showScreen(Brand)
    await pick(root, 'ocean')
    await settle(300)
    expect(phoneAccent(root)).toBe(ocean.dark.accent)
    expect(JSON.stringify(session.me!.palette)).toBe(before)
    expect(inline(document.documentElement)).toEqual([])
    expect(calls.some((c) => c.path === '/settings/set_many')).toBe(false)

    saveColor(root).click()
    await settle()
    expect(calls.find((c) => c.path === '/settings/set_many')?.body).toEqual({ items: [{ key: 'brand.palette', value: 'ocean' }] })
    expect(session.me!.palette.name).toBe('ocean')
    expect(document.documentElement.style.getPropertyValue('--accent')).toBe(ocean.dark.accent)
  })

  it('«Сохранить цвет» ждёт превью именно этого черновика: старое превью не сохраняется как новое', async () => {
    server()
    const root = await showScreen(Brand)
    const other = palette.sets.find((x) => x.name !== palette.name)!
    await pick(root, other.name)
    expect(saveColor(root).disabled).toBe(true)
    await settle(300)
    expect(saveColor(root).disabled).toBe(false)
  })

  it('свой цвет: телефон в своём цвете, после сохранения админка перекрашена', async () => {
    const calls = server()
    const root = await showScreen(Brand)
    await pick(root, 'custom')
    type(root.querySelector('#accent-hex') as HTMLInputElement, '#c2410c')
    await settle(300)
    const preview = golden<AdminPalettePreview>('admin_palette_preview').palette!
    expect(phoneAccent(root)).toBe(preview.dark.accent)
    saveColor(root).click()
    await settle()
    expect(calls.find((c) => c.path === '/settings/set_many')?.body).toEqual({
      items: [
        { key: 'brand.palette', value: 'custom' },
        { key: 'brand.accent', value: '#c2410c' },
      ],
    })
    // Тёмная админка берёт акцент тёмной стороны, фоны и текст не трогаются; смена темы берёт акцент своей стороны.
    const page = document.documentElement
    expect(inline(page)).toEqual(['--accent', '--accent-text', '--link'])
    expect(page.style.getPropertyValue('--accent')).toBe(preview.dark.accent)
    expect(page.style.getPropertyValue('--accent-text')).toBe(preview.dark.accent_text)
    applyTheme(window, 'light')
    expect(page.style.getPropertyValue('--accent')).toBe('#c2410c')
    expect(page.style.getPropertyValue('--bg')).toBe('')
    await settle(300)
    expect(root.textContent).toContain('Сохранено')
    // Иконка по умолчанию рисуется цветом бренда: меню и шапка берут её новый адрес без перезагрузки.
    expect(session.me?.icon).toBe('/app/icon.png?v=default-c2410c-ffffff')
  })

  it('кнопки темнее своего цвета ради белого текста: после сохранения в поле свой цвет, правок нет', async () => {
    const good = golden<AdminPalettePreview>('admin_palette_preview')
    server(() => ({ ...good, palette: { ...good.palette!, light: { ...good.palette!.light, accent: '#1e6ff5' } } }))
    const root = await showScreen(Brand)
    await pick(root, 'custom')
    type(root.querySelector('#accent-hex') as HTMLInputElement, '#3b82f6')
    await settle(300)
    saveColor(root).click()
    await settle(300)
    expect(root.textContent).toContain('Сохранено')
    expect((root.querySelector('#accent-hex') as HTMLInputElement).value).toBe('#3b82f6')
    expect(saveColor(root).disabled).toBe(true)
  })

  it('нечитаемый цвет: текст сервера, сохранить нельзя', async () => {
    server()
    const root = await showScreen(Brand)
    await pick(root, 'custom')
    type(root.querySelector('#accent-hex') as HTMLInputElement, '#777777')
    await settle(300)
    expect(root.textContent).toContain('не читается ни белый, ни тёмный текст')
    expect(saveColor(root).disabled).toBe(true)
  })
})
