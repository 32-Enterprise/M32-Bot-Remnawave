import { afterEach, describe, expect, it } from 'vitest'
import { flushSync } from 'svelte'
import { golden } from '../lib/testing/golden'
import type { AdminMe, AdminPalette, AdminPalettePreview } from '../lib/types.gen'
import Palette from './Palette.svelte'
import { applyAccent, applyPalette, paletteDraft, paletteItems, paletteVars, previewProblem } from './paletteView'
import { button, cleanup, fakeServer, settle, show, type } from './screenTesting'
import { session } from './session.svelte'
import { applyTheme } from './theme.svelte'

// Имена переменных, поставленных элементу прямо в style.
const inline = (el: HTMLElement) => Array.from({ length: el.style.length }, (_, i) => el.style.item(i)).sort()

afterEach(() => {
  cleanup()
  session.me = null
  document.documentElement.removeAttribute('style')
  document.documentElement.dataset.theme = 'dark'
})

describe('экран «Палитра»: помощники', () => {
  it('переменные CSS из стороны палитры и перекраска элемента', () => {
    const side = golden<AdminPalette>('admin_palette').sets[0]!.light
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

describe('экран «Палитра»', () => {
  // Превью готового набора отдаёт сам набор, своего цвета: эталон превью (или отказ контраста на #777777).
  function palServer() {
    const good = golden<AdminPalettePreview>('admin_palette_preview')
    const bad = golden<AdminPalettePreview>('admin_palette_preview_problems')
    const sets = golden<AdminPalette>('admin_palette').sets
    const reply = (b: { palette: string; accent: string }) =>
      b.palette !== 'custom' ? { palette: sets.find((x) => x.name === b.palette)!, problems: [] } : b.accent === '#777777' ? bad : good
    return fakeServer({
      '/palette': () => ({ body: golden<AdminPalette>('admin_palette') }),
      '/palette/preview': (b) => ({ body: reply(b as { palette: string; accent: string }) }),
      '/settings/set_many': () => ({ body: { pending: false, confirm_id: 0, expires_at: null } }),
      '/app-icon': () => ({ body: { custom: false, updated_at: null, url: '/app/icon.png?v=default-c2410c-ffffff' } }),
    })
  }

  it('выбор набора красит только превью: сохранённая палитра и админка прежние до «Сохранить цвет»', async () => {
    session.me = golden<AdminMe>('admin_me_owner')
    const before = JSON.stringify(session.me.palette)
    const ocean = golden<AdminPalette>('admin_palette').sets.find((x) => x.name === 'ocean')!
    const calls = palServer()
    const root = show(Palette)
    await settle()
    ;(root.querySelector('input[value="ocean"]') as HTMLInputElement).click()
    flushSync()
    await settle(300)
    const sample = root.querySelector('.sample') as HTMLElement
    expect(sample.style.getPropertyValue('--accent')).toBe(ocean.light.accent)
    expect(JSON.stringify(session.me.palette)).toBe(before)
    expect(inline(document.documentElement)).toEqual([])
    expect(calls.some((c) => c.path === '/settings/set_many')).toBe(false)

    button(root, 'Сохранить цвет').click()
    await settle()
    expect(calls.find((c) => c.path === '/settings/set_many')?.body).toEqual({ items: [{ key: 'brand.palette', value: 'ocean' }] })
    expect(session.me.palette.name).toBe('ocean')
    expect(document.documentElement.style.getPropertyValue('--accent')).toBe(ocean.dark.accent)
  })

  it('«Сохранить цвет» ждёт превью именно этого черновика: старое превью не сохраняется как новое', async () => {
    palServer()
    const root = show(Palette)
    await settle()
    const other = golden<AdminPalette>('admin_palette').sets.find((x) => x.name !== golden<AdminPalette>('admin_palette').name)!
    ;(root.querySelector(`input[value="${other.name}"]`) as HTMLInputElement).click()
    flushSync()
    expect(button(root, 'Сохранить цвет').disabled).toBe(true)
    await settle(300)
    expect(button(root, 'Сохранить цвет').disabled).toBe(false)
  })

  it('свой цвет: живой пример в двух сторонах, после сохранения админка перекрашена', async () => {
    session.me = golden<AdminMe>('admin_me_owner')
    const calls = palServer()
    const root = show(Palette)
    await settle()
    expect(root.querySelectorAll('.sample')).toHaveLength(2)
    ;(root.querySelector('input[value="custom"]') as HTMLInputElement).click()
    flushSync()
    type(root.querySelector('#accent-hex') as HTMLInputElement, '#c2410c')
    await settle(300)
    const sample = root.querySelector('.sample') as HTMLElement
    expect(sample.style.getPropertyValue('--accent')).toBe('#c2410c')
    button(root, 'Сохранить цвет').click()
    await settle()
    expect(calls.find((c) => c.path === '/settings/set_many')?.body).toEqual({
      items: [
        { key: 'brand.palette', value: 'custom' },
        { key: 'brand.accent', value: '#c2410c' },
      ],
    })
    // Тёмная админка берёт акцент тёмной стороны, фоны и текст не трогаются; смена темы берёт акцент своей стороны.
    const page = document.documentElement
    const preview = golden<AdminPalettePreview>('admin_palette_preview').palette!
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
    const blue = { ...good, palette: { ...good.palette!, light: { ...good.palette!.light, accent: '#1e6ff5' } } }
    fakeServer({
      '/palette': () => ({ body: golden<AdminPalette>('admin_palette') }),
      '/palette/preview': () => ({ body: blue }),
      '/settings/set_many': () => ({ body: { pending: false, confirm_id: 0, expires_at: null } }),
    })
    const root = show(Palette)
    await settle()
    ;(root.querySelector('input[value="custom"]') as HTMLInputElement).click()
    flushSync()
    type(root.querySelector('#accent-hex') as HTMLInputElement, '#3b82f6')
    await settle(300)
    button(root, 'Сохранить цвет').click()
    await settle(300)
    expect(root.textContent).toContain('Сохранено')
    expect((root.querySelector('#accent-hex') as HTMLInputElement).value).toBe('#3b82f6')
    expect(button(root, 'Сохранить цвет').disabled).toBe(true)
  })

  it('нечитаемый цвет: текст сервера, сохранить нельзя', async () => {
    palServer()
    const root = show(Palette)
    await settle()
    ;(root.querySelector('input[value="custom"]') as HTMLInputElement).click()
    flushSync()
    type(root.querySelector('#accent-hex') as HTMLInputElement, '#777777')
    await settle(300)
    expect(root.textContent).toContain('не читается ни белый, ни тёмный текст')
    expect(button(root, 'Сохранить цвет').disabled).toBe(true)
  })
})
