import type { HomeKind } from '../app/model/home'
import { createTexts, plural } from '../lib/texts'
import type { AdminDesignArchive, AdminDesignZipLimits, AdminTextList } from '../lib/types.gen'
import { api, ApiError, errText } from './api'
import { dt } from './format'

// Карточка «Свой» раздела «Mini App»: строки архивов, отказы проверки архива по-человечески, переключатели и журнал
// превью. Архив проверяет ядро (core/design_archive.go), здесь только подписи и размер файла до загрузки.

/** Архив своего дизайна строкой списка. */
export interface ArchiveRow {
  sha: string
  short: string // первые 7 знаков sha, как короткий номер коммита
  at: string
  who: string
  size: string
  /** Архив у абонентов: он в app.design_sha и источник архив. */
  active: boolean
  url: string
}

/** Размер файла по-русски: байты, КБ или МБ. */
export function bytes(n: number): string {
  if (n < 1024) return `${n} Б`
  if (n < 1024 * 1024) return `${Math.round(n / 1024)} КБ`
  const mb = n / 1024 / 1024
  return `${Number.isInteger(mb) ? mb : mb.toFixed(1).replace('.', ',')} МБ`
}

/** Строки списка: кто загрузил (вы или Telegram ID), размер с числом файлов, активный только при источнике архив. */
export function archiveRows(items: AdminDesignArchive[], me: number, source: 'archive' | 'url'): ArchiveRow[] {
  return items.map((a) => ({
    sha: a.sha,
    short: a.sha.slice(0, 7),
    at: dt(a.created_at),
    who: a.by_tg === me ? 'вы' : a.by_tg ? String(a.by_tg) : '—',
    size: `${bytes(a.size)}, ${a.files} ${plural(a.files, ['файл', 'файла', 'файлов'])}`,
    active: a.active && source === 'archive',
    url: a.url,
  }))
}

/** Тексты кабинета, какие увидит абонент: со своими правками владельца. Нужны макету вида и превью своего дизайна. */
export async function cabinetTexts(): Promise<ReturnType<typeof createTexts>> {
  const list = await api<AdminTextList>('GET', '/texts')
  const texts = createTexts()
  texts.set({ lang: 'ru', texts: Object.fromEntries(list.items.map((x) => [x.key, x.ru || x.default_ru])) })
  return texts
}

/** Что показывает превью: страница архива на своём адресе или свой хостинг. origin как у хоста моста. */
export interface PreviewTarget {
  source: 'archive' | 'url'
  url: string
  origin: string
}

/** Превью архива: страница /design/<sha>/index.html в песочнице с непрозрачным источником. */
export const archiveTarget = (url: string): PreviewTarget => ({ source: 'archive', url, origin: 'null' })

/** Превью своего хостинга: только https с хостом. Иначе null. */
export function hostingTarget(url: string): PreviewTarget | null {
  try {
    const u = new URL(url)
    return u.protocol === 'https:' && u.hostname ? { source: 'url', url: u.href, origin: u.origin } : null
  } catch {
    return null
  }
}

/** Отказ загрузки: какой архив, что сказал сервер (текст, пояснение с именем файла, код) и что сделать. */
export interface UploadProblem {
  title: string
  text: string
  detail: string
  hint: string
  code: string
}

/** Что сделать с архивом по коду отказа ядра. */
const FIX: Record<string, string> = {
  E7060: 'Уберите из архива лишнее: исходники, карты .map и тяжёлые картинки.',
  E7061: 'Сожмите папку дизайна заново обычным zip, без пароля.',
  E7062: 'Уберите этот файл или переименуйте его: латиница, цифры и знаки . _ - без пробелов; подходят html, js, css, json, картинки и шрифты.',
  E7063: 'Сожмите саму папку дизайна: index.html нужен в корне архива или в единственной папке.',
  E7064: "Сделайте пути относительными: ./style.css вместо /style.css. В сборке Vite поставьте base: './'.",
}

export function uploadProblem(e: unknown, file: string): UploadProblem {
  const title = `Архив «${file}» не загружен`
  if (!(e instanceof ApiError)) return { title, text: errText(e), detail: '', hint: '', code: '' }
  return { title, text: e.message, detail: e.detail, hint: FIX[e.body.code] ?? '', code: e.body.code }
}

/** Проверка до загрузки: zip и размер в пределе сервера. null: можно отправлять. */
export function zipProblem(file: { name: string; size: number }, limits: AdminDesignZipLimits | null): UploadProblem | null {
  const title = `Архив «${file.name}» не загружен`
  if (!/\.zip$/i.test(file.name)) {
    return { title, text: 'Нужен архив .zip', detail: '', hint: 'Сожмите папку дизайна в zip и выберите получившийся файл.', code: '' }
  }
  if (limits && file.size > limits.zip) {
    return { title, text: `Архив ${bytes(file.size)}, а можно до ${bytes(limits.zip)}`, detail: '', hint: FIX.E7060!, code: 'E7060' }
  }
  return null
}

/** Состояния подписки примера в превью. */
export const PREVIEW_STATES: { kind: HomeKind; title: string }[] = [
  { kind: 'active', title: 'Активна' },
  { kind: 'ending', title: 'Кончается' },
  { kind: 'expired', title: 'Кончилась' },
  { kind: 'none', title: 'Нет подписки' },
]

/** Ширины экрана в превью, точки: маленький телефон, обычный, большой. */
export const PREVIEW_WIDTHS = [320, 375, 430] as const

/** Экран рамки телефона в разделе, точки на странице: под шапкой Telegram. */
const SCREEN = { width: 302, height: 562 }

/** Фрейм дизайна для ширины экрана: размер, который видит дизайн, и уменьшение до экрана рамки. */
export function frameBox(width: number): { width: number; height: number; scale: number } {
  const scale = SCREEN.width / width
  return { width, height: Math.round(SCREEN.height / scale), scale }
}

/** Почему откат на «Карту»: причины хоста и CSP страницы для нового адреса хостинга. */
export type PreviewFail = 'timeout' | 'ready' | 'load' | 'version' | 'csp'

export const FAIL_TEXT: Record<PreviewFail, string> = {
  timeout: 'Дизайн не прислал hello за 15 секунд: абонент увидит «Карту»',
  ready: 'Дизайн не позвал ready за 15 секунд после данных: абонент увидит «Карту»',
  load: 'Страница дизайна не загрузилась: абонент увидит «Карту»',
  version: 'Дизайн не знает версию моста 1: абонент увидит «Карту»',
  csp: 'Эта страница админки открыта до сохранения адреса и пускает во фрейм только прежний: обновите страницу',
}

/** Запись журнала моста на экране. */
export interface LogEntry {
  id: number
  at: string
  tag: string
  text: string
  tone: 'ok' | 'danger' | 'muted'
}

export type LogKind = 'hello' | 'ready' | 'error' | 'request' | 'js' | 'fail'

/** Запись журнала по записи хоста: hello и ready, запрос, отказ кодом с методом и текстом, ошибка JS, откат. */
export function logEntry(id: number, at: Date, kind: LogKind, detail: string, more?: { m?: string; text?: string }): LogEntry {
  const time = at.toLocaleTimeString('ru-RU', { hour: '2-digit', minute: '2-digit', second: '2-digit' })
  const e = (tag: string, text: string, tone: LogEntry['tone']): LogEntry => ({ id, at: time, tag, text, tone })
  switch (kind) {
    case 'hello':
      return e('hello', detail ? `Дизайн подключился, SDK ${detail}` : 'Дизайн подключился', 'ok')
    case 'ready':
      return e('ready', 'Дизайн готов, Worker показал его', 'ok')
    case 'request':
      return e('запрос', detail, 'muted')
    case 'js':
      return e('JS', detail, 'danger')
    case 'fail':
      return e('откат', FAIL_TEXT[detail as PreviewFail] ?? detail, 'danger')
    case 'error': {
      const text = [more?.m, more?.text].filter(Boolean).join(': ')
      // Отказ действия в превью ожидаем: покупок здесь нет.
      return e(detail, text, detail === 'E7007' ? 'muted' : 'danger')
    }
  }
}

/** Последние записи журнала: не больше стольких. */
export const LOG_LIMIT = 200
