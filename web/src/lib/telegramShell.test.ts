import { describe, expect, it, vi } from 'vitest'
import { createRouter } from './router'
import { bindSwipes, fullscreenOn, haptic, openWide, paintBars, watchSafeArea, watchTheme, type Inset, type TgWebApp } from './telegram'

const zero: Inset = { top: 0, right: 0, bottom: 0, left: 0 }

// Клиент Telegram версии version на платформе platform. Без версии это старый клиент без новых методов.
function client(platform: string, version: string, over: Partial<TgWebApp> = {}) {
  const handlers = new Map<string, ((e?: unknown) => void)[]>()
  const atLeast = (v: string) => {
    const [a, b] = version.split('.').map(Number)
    const [x, y] = v.split('.').map(Number)
    return a! > x! || (a === x && (b ?? 0) >= (y ?? 0))
  }
  const app = {
    initData: 'x',
    colorScheme: 'light',
    platform,
    version,
    isVersionAtLeast: atLeast,
    ready: vi.fn(),
    expand: vi.fn(),
    requestFullscreen: vi.fn(),
    safeAreaInset: { ...zero },
    contentSafeAreaInset: { ...zero },
    setHeaderColor: vi.fn(),
    setBackgroundColor: vi.fn(),
    setBottomBarColor: vi.fn(),
    enableVerticalSwipes: vi.fn(),
    disableVerticalSwipes: vi.fn(),
    HapticFeedback: { impactOccurred: vi.fn(), notificationOccurred: vi.fn() },
    onEvent: (n: string, fn: (e?: unknown) => void) => handlers.set(n, [...(handlers.get(n) ?? []), fn]),
    offEvent: (n: string, fn: (e?: unknown) => void) => handlers.set(n, (handlers.get(n) ?? []).filter((f) => f !== fn)),
    fire: (n: string, e?: unknown) => (handlers.get(n) ?? []).forEach((f) => f(e)),
    ...over,
  }
  return app as unknown as TgWebApp & typeof app
}

describe('полный экран', () => {
  it('телефон с Telegram 8.0: просит полный экран', () => {
    for (const p of ['ios', 'android', 'android_x']) {
      const app = client(p, '8.0')
      openWide(app, true)
      expect(app.requestFullscreen, p).toHaveBeenCalled()
      expect(app.expand, p).not.toHaveBeenCalled()
    }
  })

  it('компьютер и веб: только разворачивается', () => {
    for (const p of ['tdesktop', 'macos', 'weba', 'unknown']) {
      const app = client(p, '8.0')
      openWide(app, true)
      expect(app.requestFullscreen, p).not.toHaveBeenCalled()
      expect(app.expand, p).toHaveBeenCalled()
    }
  })

  it('старый клиент 6.x: только разворачивается', () => {
    const app = client('ios', '6.9', { requestFullscreen: undefined })
    openWide(app, true)
    expect(app.expand).toHaveBeenCalled()
  })

  it('владелец выключил полный экран: только разворачивается', () => {
    const app = client('android', '8.0')
    openWide(app, false)
    expect(app.requestFullscreen).not.toHaveBeenCalled()
    expect(app.expand).toHaveBeenCalled()
  })

  it('отказ полного экрана не ломает: Mini App разворачивается', () => {
    const warn = vi.spyOn(console, 'warn').mockImplementation(() => {})
    const app = client('ios', '8.0')
    openWide(app, true)
    app.fire('fullscreenFailed', { error: 'UNSUPPORTED' })
    expect(app.expand).toHaveBeenCalled()
    expect(warn).toHaveBeenCalled()
    const throws = client('ios', '8.0', {
      requestFullscreen: vi.fn(() => {
        throw new Error('WebAppMethodUnsupported')
      }),
    })
    expect(() => openWide(throws, true)).not.toThrow()
    expect(throws.expand).toHaveBeenCalled()
    warn.mockRestore()
  })

  it('настройка из метатега страницы, без метатега включена', () => {
    const doc = document.implementation.createHTMLDocument('')
    expect(fullscreenOn(doc)).toBe(true)
    doc.head.innerHTML = '<meta name="worker-fullscreen" content="false">'
    expect(fullscreenOn(doc)).toBe(false)
    doc.head.innerHTML = '<meta name="worker-fullscreen" content="true">'
    expect(fullscreenOn(doc)).toBe(true)
  })
})

describe('безопасные отступы', () => {
  it('сумма safeAreaInset и contentSafeAreaInset, обновляются по событиям', () => {
    const root = document.createElement('html')
    const app = client('ios', '8.0', {
      safeAreaInset: { top: 47, right: 0, bottom: 34, left: 0 },
      contentSafeAreaInset: { top: 46, right: 0, bottom: 0, left: 0 },
    })
    const stop = watchSafeArea(app, root)
    expect(root.style.getPropertyValue('--safe-top')).toBe('93px')
    expect(root.style.getPropertyValue('--safe-bottom')).toBe('34px')
    expect(root.style.getPropertyValue('--safe-left')).toBe('0px')
    for (const ev of ['safeAreaChanged', 'contentSafeAreaChanged', 'fullscreenChanged']) {
      app.safeAreaInset!.top++
      app.fire(ev)
    }
    expect(root.style.getPropertyValue('--safe-top')).toBe('96px')
    stop()
    app.safeAreaInset!.top = 0
    app.fire('safeAreaChanged')
    expect(root.style.getPropertyValue('--safe-top')).toBe('96px')
  })

  it('старый клиент без отступов: переменные не трогаются, работают env() из base.css', () => {
    const root = document.createElement('html')
    watchSafeArea(client('ios', '6.9', { safeAreaInset: undefined, contentSafeAreaInset: undefined }), root)
    expect(root.style.getPropertyValue('--safe-top')).toBe('')
  })
})

describe('цвета Telegram', () => {
  const colors: Record<string, string> = { bg: '#121413', surface: '#1b1e1c' }
  const read = (n: string) => colors[n] ?? ''

  it('7.10 и новее: шапка и фон цвета bg, нижняя полоса цвета surface', () => {
    const app = client('ios', '8.0')
    paintBars(app, read)
    expect(app.setHeaderColor).toHaveBeenCalledWith('#121413')
    expect(app.setBackgroundColor).toHaveBeenCalledWith('#121413')
    expect(app.setBottomBarColor).toHaveBeenCalledWith('#1b1e1c')
  })

  it('смена темы Telegram перекрашивает шапку цветом новой стороны палитры', () => {
    const root = document.createElement('html')
    const app = client('ios', '8.0', { colorScheme: 'dark' })
    const side = { dark: '#121413', light: '#f3f0ea' }
    const stop = watchTheme(app, root, (n) => (n === 'bg' ? side[root.dataset.theme as 'dark' | 'light'] : ''))
    expect(app.setHeaderColor).toHaveBeenLastCalledWith('#121413')
    app.colorScheme = 'light'
    app.fire('themeChanged')
    expect(app.setHeaderColor).toHaveBeenLastCalledWith('#f3f0ea')
    expect(app.setBackgroundColor).toHaveBeenLastCalledWith('#f3f0ea')
    stop()
  })

  it('старый клиент и негодный цвет: ничего не зовётся', () => {
    const old = client('ios', '7.0')
    paintBars(old, read)
    expect(old.setHeaderColor).not.toHaveBeenCalled()
    const app = client('ios', '8.0')
    paintBars(app, () => 'var(--x)')
    expect(app.setHeaderColor).not.toHaveBeenCalled()
    expect(app.setBottomBarColor).not.toHaveBeenCalled()
  })
})

describe('свайп вниз', () => {
  it('на главном экране закрывает Mini App, на остальных выключен', async () => {
    window.location.hash = ''
    const router = createRouter(window)
    const app = client('android', '8.0')
    const stop = bindSwipes(app, router)
    expect(app.enableVerticalSwipes).toHaveBeenCalledTimes(1)
    router.go('/pay/1')
    await new Promise((r) => setTimeout(r, 0))
    expect(app.disableVerticalSwipes).toHaveBeenCalledTimes(1)
    stop()
    window.location.hash = ''
  })

  it('старый клиент: методов нет, ничего не падает', () => {
    const app = client('ios', '6.9', { enableVerticalSwipes: undefined, disableVerticalSwipes: undefined })
    expect(() => bindSwipes(app, createRouter(window))()).not.toThrow()
  })
})

describe('вибрация', () => {
  it('лёгкий отклик и итог действия', () => {
    const app = client('ios', '8.0')
    haptic(app, 'light')
    haptic(app, 'success')
    haptic(app, 'error')
    expect(app.HapticFeedback!.impactOccurred).toHaveBeenCalledWith('light')
    expect(app.HapticFeedback!.notificationOccurred).toHaveBeenNthCalledWith(1, 'success')
    expect(app.HapticFeedback!.notificationOccurred).toHaveBeenNthCalledWith(2, 'error')
  })

  it('без Telegram и в клиенте без вибрации ничего не делает', () => {
    expect(() => haptic(null, 'light')).not.toThrow()
    const old = client('ios', '6.0')
    haptic(old, 'light')
    expect(old.HapticFeedback!.impactOccurred).not.toHaveBeenCalled()
    expect(() => haptic(client('ios', '8.0', { HapticFeedback: undefined }), 'error')).not.toThrow()
  })
})

describe('экраны', () => {
  // Telegram только через lib/telegram.ts: проверки версии и поддержки живут в одном месте.
  const files = import.meta.glob(['../app/*.svelte', '../app/*.ts', '!../app/*.test.ts', './*.svelte'], {
    query: '?raw',
    eager: true,
    import: 'default',
  }) as Record<string, string>
  it('не трогают window.Telegram', () => {
    expect(Object.keys(files).length).toBeGreaterThan(10)
    for (const [name, src] of Object.entries(files)) expect(src, name).not.toMatch(/Telegram\.WebApp|HapticFeedback/)
  })
})
