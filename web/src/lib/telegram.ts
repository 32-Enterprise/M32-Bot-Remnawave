// Мост к Telegram Mini App. Скрипт Telegram грузится только внутри Telegram: в браузере его нет совсем.
import type { Router } from './router'

export const SCRIPT_URL = 'https://telegram.org/js/telegram-web-app.js'

export type InvoiceStatus = 'paid' | 'cancelled' | 'failed' | 'pending'

/** То, что страница берёт у Telegram.WebApp. */
export interface TgWebApp {
  initData: string
  // Разобранные данные запуска без проверки подписи: только для показа, например фото профиля.
  initDataUnsafe?: { user?: { photo_url?: string } }
  colorScheme: 'light' | 'dark'
  ready(): void
  expand(): void
  openInvoice(url: string, cb: (status: InvoiceStatus) => void): void
  openLink(url: string): void
  openTelegramLink(url: string): void
  onEvent(name: string, fn: (e?: unknown) => void): void
  offEvent(name: string, fn: (e?: unknown) => void): void
  BackButton: { show(): void; hide(): void; onClick(fn: () => void): void; offClick(fn: () => void): void }
  // Дальше то, чего у старых клиентов нет: перед вызовом проверяется версия и сам метод.
  platform?: string
  version?: string
  isVersionAtLeast?(version: string): boolean
  requestFullscreen?(): void
  safeAreaInset?: Inset
  contentSafeAreaInset?: Inset
  setHeaderColor?(color: string): void
  setBackgroundColor?(color: string): void
  setBottomBarColor?(color: string): void
  enableVerticalSwipes?(): void
  disableVerticalSwipes?(): void
  close?(): void
  showAlert?(message: string, cb?: () => void): void
  showConfirm?(message: string, cb?: (ok: boolean) => void): void
  MainButton?: {
    setText(text: string): void
    show(): void
    hide(): void
    enable(): void
    disable(): void
    showProgress(leaveActive?: boolean): void
    hideProgress(): void
    onClick(fn: () => void): void
    offClick(fn: () => void): void
  }
  HapticFeedback?: {
    impactOccurred(style: 'light' | 'medium' | 'heavy' | 'rigid' | 'soft'): void
    notificationOccurred(type: 'error' | 'success' | 'warning'): void
  }
}

/** Отступ Telegram с каждой стороны в пикселях. */
export interface Inset {
  top: number
  right: number
  bottom: number
  left: number
}

type TgWindow = Window & { Telegram?: { WebApp?: TgWebApp } }

/** Открыта ли страница внутри Telegram: в адресе есть данные запуска или они сохранены с прошлой загрузки. */
export function inTelegram(win: Window): boolean {
  const { hash, search } = win.location
  if (hash.includes('tgWebAppData=') || search.includes('tgWebAppData=')) return true
  try {
    return win.sessionStorage.getItem('__telegram__initParams') !== null
  } catch {
    return false
  }
}

/** Подключает скрипт Telegram и отдаёт WebApp. Не в Telegram: null, скрипт не грузится. */
export async function loadTelegram(
  win: Window,
  loadScript: (src: string) => Promise<void> = (src) => addScript(win.document, src),
): Promise<TgWebApp | null> {
  if (!inTelegram(win)) return null
  try {
    await loadScript(SCRIPT_URL)
  } catch {
    return null
  }
  const app = (win as TgWindow).Telegram?.WebApp
  if (!app) return null
  app.ready()
  openWide(app, fullscreenOn(win.document))
  return app
}

function addScript(doc: Document, src: string): Promise<void> {
  return new Promise((resolve, reject) => {
    const s = doc.createElement('script')
    s.src = src
    s.async = true
    s.onload = () => resolve()
    s.onerror = () => reject(new Error('telegram script'))
    doc.head.appendChild(s)
  })
}

/**
 * Тема Telegram выбирает сторону палитры бренда: светлую или тёмную. Сами цвета Telegram в страницу не переносятся,
 * все цвета берутся из палитры (theme.css и стиль, который вшивает сервер).
 */
export function applyTheme(app: TgWebApp, root: HTMLElement): void {
  root.dataset.theme = app.colorScheme === 'dark' ? 'dark' : 'light'
}

/**
 * Тема Telegram меняется на лету: подписка на смену, отписка возвращается. После выбора стороны палитры шапка,
 * фон и нижняя полоса Telegram красятся её цветами (read отдаёт цвет токена палитры, по умолчанию из CSS страницы).
 */
export function watchTheme(app: TgWebApp, root: HTMLElement, read: (token: string) => string = cssToken(root)): () => void {
  const on = () => {
    applyTheme(app, root)
    paintBars(app, read)
  }
  app.onEvent('themeChanged', on)
  on()
  return () => app.offEvent('themeChanged', on)
}

/** Кнопка «Назад» Telegram: видна на всех экранах кроме главной, ведёт назад по истории страницы. */
export function bindBackButton(app: TgWebApp, router: Router): () => void {
  const click = () => router.back()
  app.BackButton.onClick(click)
  const off = router.path.subscribe(() => (router.canBack() ? app.BackButton.show() : app.BackButton.hide()))
  return () => {
    off()
    app.BackButton.offClick(click)
    app.BackButton.hide()
  }
}

function atLeast(app: TgWebApp, version: string): boolean {
  return app.isVersionAtLeast?.(version) ?? false
}

const PHONES = ['ios', 'android', 'android_x']

/** Настройка app.fullscreen, которую сервер вшил в страницу метатегом. Метатега нет: полный экран включён. */
export function fullscreenOn(doc: Document | undefined): boolean {
  return doc?.querySelector('meta[name="worker-fullscreen"]')?.getAttribute('content') !== 'false'
}

/**
 * Открывает Mini App во всю высоту. На телефоне с Telegram 8.0 и новее при включённой настройке просит полный экран,
 * на компьютере, в вебе и в старых клиентах только разворачивает. Отказ полного экрана пишется в консоль,
 * Mini App тогда просто разворачивается.
 */
export function openWide(app: TgWebApp, fullscreen: boolean): void {
  if (!fullscreen || !PHONES.includes(app.platform ?? '') || !atLeast(app, '8.0') || !app.requestFullscreen) {
    app.expand()
    return
  }
  const failed = (e?: unknown) => {
    console.warn('Telegram не дал полный экран', e)
    app.expand()
  }
  app.onEvent('fullscreenFailed', failed)
  try {
    app.requestFullscreen()
  } catch (e) {
    failed(e)
  }
}

const SIDES = ['top', 'right', 'bottom', 'left'] as const

function insetOf(i: Inset | undefined, side: (typeof SIDES)[number]): number {
  const v = i?.[side]
  return typeof v === 'number' && Number.isFinite(v) && v > 0 ? v : 0
}

/** Безопасные отступы Telegram: вырез экрана и кнопки Telegram вместе. Клиент без отступов: нули. */
export function safeInsets(app: TgWebApp): Inset {
  const a = app.safeAreaInset
  const c = app.contentSafeAreaInset
  const out = { top: 0, right: 0, bottom: 0, left: 0 }
  for (const side of SIDES) out[side] = insetOf(a, side) + insetOf(c, side)
  return out
}

/**
 * Безопасные отступы в CSS-переменных --safe-top, --safe-right, --safe-bottom, --safe-left: вырез экрана
 * и кнопки Telegram вместе. Обновляются по событиям Telegram. Клиент без отступов переменные не трогает:
 * тогда действуют env(safe-area-inset-*) из base.css. Отписка возвращается.
 */
export function watchSafeArea(app: TgWebApp, root: HTMLElement): () => void {
  const set = () => {
    const a = app.safeAreaInset
    const c = app.contentSafeAreaInset
    if (!a && !c) return
    const i = safeInsets(app)
    for (const side of SIDES) root.style.setProperty('--safe-' + side, i[side] + 'px')
  }
  const events = ['safeAreaChanged', 'contentSafeAreaChanged', 'fullscreenChanged']
  for (const ev of events) app.onEvent(ev, set)
  set()
  return () => events.forEach((ev) => app.offEvent(ev, set))
}

/** Цвет токена палитры из CSS-переменных страницы: --bg, --surface. */
export function cssToken(root: HTMLElement): (token: string) => string {
  return (token) => root.ownerDocument.defaultView?.getComputedStyle(root).getPropertyValue('--' + token).trim() ?? ''
}

const HEX = /^#[0-9a-f]{6}$/i

/** Шапка и фон Telegram цвета bg палитры, нижняя полоса цвета surface (Telegram 7.10 и новее). Цвета темы Telegram не берутся. */
export function paintBars(app: TgWebApp, read: (token: string) => string): void {
  if (!atLeast(app, '7.10')) return
  const bg = read('bg')
  const surface = read('surface')
  if (HEX.test(bg)) {
    app.setHeaderColor?.(bg)
    app.setBackgroundColor?.(bg)
  }
  if (HEX.test(surface)) app.setBottomBarColor?.(surface)
}

/** Свайп вниз закрывает Mini App только с главного экрана: на остальных (оплата тоже) он выключен. */
export function bindSwipes(app: TgWebApp, router: Router): () => void {
  if (!atLeast(app, '7.7')) return () => {}
  return router.path.subscribe((path) => (path === '/' ? app.enableVerticalSwipes?.() : app.disableVerticalSwipes?.()))
}

/** Отклик вибрацией: light на нажатие, success, error и warning по итогу действия. Без Telegram и без поддержки ничего. */
export function haptic(app: TgWebApp | null, kind: 'light' | 'success' | 'error' | 'warning'): void {
  const h = app?.HapticFeedback
  if (!app || !h || !atLeast(app, '6.1')) return
  if (kind === 'light') h.impactOccurred('light')
  else h.notificationOccurred(kind)
}

/** Счёт Stars: Telegram сам показывает окно оплаты и отвечает статусом. */
export function openInvoice(app: TgWebApp, link: string): Promise<InvoiceStatus> {
  return new Promise((resolve) => app.openInvoice(link, resolve))
}

/** Внешняя ссылка: в Telegram через openLink, в браузере новой вкладкой без доступа к странице. */
export function openExternal(app: TgWebApp | null, win: Window, url: string): void {
  if (app) app.openLink(url)
  else win.open(url, '_blank', 'noopener,noreferrer')
}

/** Фото профиля из данных запуска: только https с t.me или telesco.pe, иначе пусто. */
export function tgPhoto(app: TgWebApp | null): string {
  const raw = app?.initDataUnsafe?.user?.photo_url ?? ''
  try {
    const u = new URL(raw)
    return u.protocol === 'https:' && (u.hostname === 't.me' || u.hostname.endsWith('.telesco.pe')) ? u.href : ''
  } catch {
    return ''
  }
}

/** Чат в Telegram: внутри Telegram открывается в приложении, в браузере в новой вкладке. Ссылка не на t.me
 * (контакт поддержки сайтом) открывается браузером. */
export function openChat(app: TgWebApp | null, win: Window, url: string): void {
  if (app && url.startsWith('https://t.me/')) app.openTelegramLink(url)
  else openExternal(app, win, url)
}

/**
 * Окно для оплаты в браузере открывается сразу в обработчике нажатия, до ответа сервера: Safari и другие браузеры
 * блокируют окно, открытое после await. Адрес выставляется потом (finishPopup). В Telegram окно не нужно.
 */
export function openPopup(app: TgWebApp | null, win: Window): Window | null {
  if (app) return null
  return win.open('about:blank', '_blank')
}

/** Ведёт заранее открытое окно на адрес. Окна нет (заблокировано): обычное открытие. */
export function finishPopup(popup: Window | null, app: TgWebApp | null, win: Window, url: string): void {
  if (!popup) return openExternal(app, win, url)
  popup.opener = null // страница кассы не получает доступа к кабинету
  popup.location.href = url
}

/** Ответ не нужен окну (ошибка, реквизиты вместо ссылки): закрыть. */
export function closePopup(popup: Window | null): void {
  popup?.close()
}
