import { afterEach, describe, expect, it, vi } from 'vitest'
import { THEME_KEY, applyTheme, chooseTheme, readChoice, sideOf, theme } from './theme.svelte'

// Скрипт первого кадра лежит в public как есть: тест запускает его текст и сверяет с логикой модуля.
const files = import.meta.glob('../../public/admin/theme.js', { query: '?raw', eager: true, import: 'default' }) as Record<string, string>
const firstFrame = Object.values(files)[0] ?? ''

const root = document.documentElement

// Окно с системной темой systemDark: matchMedia отдаёт её и позволяет её сменить.
function fakeSystem(systemDark: boolean) {
  const listeners = new Set<() => void>()
  const mq = {
    matches: systemDark,
    addEventListener: (_: string, f: () => void) => listeners.add(f),
    removeEventListener: (_: string, f: () => void) => listeners.delete(f),
  }
  vi.stubGlobal('matchMedia', () => mq)
  return {
    set(dark: boolean) {
      mq.matches = dark
      for (const f of listeners) f()
    },
    listeners,
  }
}

afterEach(() => {
  localStorage.clear()
  vi.unstubAllGlobals()
  root.dataset.theme = 'dark'
})

describe('тема админки', () => {
  it('по умолчанию тёмная, выбор из хранилища, чужое значение и запрет хранилища дают тёмную', () => {
    expect(readChoice(null)).toBe('dark')
    expect(readChoice({ getItem: () => 'light' })).toBe('light')
    expect(readChoice({ getItem: () => 'system' })).toBe('system')
    expect(readChoice({ getItem: () => 'pink' })).toBe('dark')
    expect(
      readChoice({
        getItem: () => {
          throw new Error('запрещено')
        },
      }),
    ).toBe('dark')
  })

  it('как в системе следует prefers-color-scheme и его смене', () => {
    expect([sideOf('system', true), sideOf('system', false), sideOf('light', true), sideOf('dark', false)]).toEqual(['dark', 'light', 'light', 'dark'])
    const sys = fakeSystem(false)
    applyTheme(window, 'system')
    expect(root.dataset.theme).toBe('light')
    sys.set(true)
    expect(root.dataset.theme).toBe('dark')
    applyTheme(window, 'light')
    expect(sys.listeners.size).toBe(0)
    expect(root.dataset.theme).toBe('light')
  })

  it('выбор запоминается в браузере', () => {
    fakeSystem(true)
    chooseTheme(window, 'light')
    expect(localStorage.getItem(THEME_KEY)).toBe('light')
    expect(theme.choice).toBe('light')
    expect(root.dataset.theme).toBe('light')
  })

  it('выбрал светлую и перезагрузил: скрипт первого кадра ставит светлую до загрузки админки', () => {
    expect(firstFrame).toContain(`'${THEME_KEY}'`)
    for (const [stored, system, want] of [
      ['light', true, 'light'],
      [null, false, 'dark'],
      ['system', false, 'light'],
      ['system', true, 'dark'],
      ['pink', false, 'dark'],
    ] as const) {
      localStorage.clear()
      if (stored) localStorage.setItem(THEME_KEY, stored)
      fakeSystem(system)
      root.removeAttribute('data-theme')
      new Function(firstFrame)()
      expect(root.dataset.theme, `${stored} ${system}`).toBe(want)
      expect(sideOf(readChoice(localStorage), system)).toBe(want)
    }
  })
})
