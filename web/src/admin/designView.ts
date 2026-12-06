import type { AdminDesignButton } from '../lib/types.gen'

// Правила раскладки те же, что проверяет сервер (bot/layout.go): здесь ошибка видна до сохранения.
export const maxRows = 12
export const maxInRow = 3
export const maxCustom = 10
export const maxPhotoBytes = 5 * 1024 * 1024

// Меню без раскладки владельца, как в боте.
export const defaultMenu: string[][] = [['trial'], ['sub', 'con'], ['buy', 'bal'], ['ref', 'promo'], ['help', 'gf'], ['lang']]

// Draft это несохранённые правки вкладок «Оформления». Пустое поле значит «как сохранено».
export interface Draft {
  buttons?: string
  menu?: string
  custom?: string
  features: Record<string, boolean>
}

export const styles: { id: string; title: string }[] = [
  { id: '', title: 'Как в приложении' },
  { id: 'primary', title: 'Синий' },
  { id: 'success', title: 'Зелёный' },
  { id: 'danger', title: 'Красный' },
]

const screenTitles: Record<string, string> = {
  default: 'Общий баннер',
  menu: 'Главное меню',
  sub: 'Моя подписка',
  buy: 'Тарифы',
  period: 'Сроки тарифа',
  pay: 'Оплата',
  balance: 'Баланс',
  topup: 'Пополнение',
  ref: 'Рефералы',
  gifts: 'Подарки',
  devices: 'Устройства',
  connect: 'Подключение',
  help: 'Поддержка',
  lang: 'Язык',
  legal: 'Оферта',
  maintenance: 'Техработы',
  page: 'Свои страницы',
  app: 'Открыть приложение (режим Mini App)',
}

export function screenTitle(key: string): string {
  if (key.startsWith('page:')) return `Страница ${key.slice(5)}`
  return screenTitles[key] ?? key
}

const featureTitles: Record<string, string> = {
  app: 'Кабинет и Mini App',
  balance: 'Баланс и пополнение',
  devices: 'Устройства',
  gifts: 'Подарки',
  lang: 'Выбор языка',
  promo: 'Промокоды',
  referrals: 'Рефералы',
  support: 'Поддержка',
  trial: 'Пробный период',
}

export function featureTitle(name: string): string {
  return featureTitles[name] ?? name
}

// Look это оформление одной кнопки, как в настройке bot.buttons.
export interface Look {
  emoji?: string
  icon?: string
  style?: string
  hide?: boolean
}

export type Looks = Record<string, Look>

export function parseLooks(raw: string): Looks {
  if (!raw.trim()) return {}
  try {
    const v = JSON.parse(raw)
    return v && typeof v === 'object' && !Array.isArray(v) ? (v as Looks) : {}
  } catch {
    return {}
  }
}

// looksJSON пишет оформление без пустых полей и пустых кнопок, ключи по порядку: одинаковое оформление даёт
// одинаковую строку, и «есть несохранённое» видно сравнением строк.
export function looksJSON(m: Looks): string {
  const out: Looks = {}
  for (const key of Object.keys(m).sort()) {
    const l = m[key] ?? {}
    const c: Look = {}
    if (l.emoji) c.emoji = l.emoji
    if (l.icon) c.icon = l.icon
    if (l.style) c.style = l.style
    if (l.hide) c.hide = true
    if (Object.keys(c).length) out[key] = c
  }
  return Object.keys(out).length ? JSON.stringify(out) : ''
}

// lookProblem говорит, чем оформление кнопки не подходит, теми же правилами, что сервер.
export function lookProblem(b: AdminDesignButton, l: Look): string {
  if (l.icon && !/^\d{1,32}$/.test(l.icon)) return 'id Premium-эмодзи состоит из цифр'
  if (l.icon && b.no_icon) return 'Подтверждения и опасные действия идут без значков'
  if (l.hide && b.no_hide) return 'Эту кнопку скрыть нельзя'
  if (l.emoji && l.emoji !== '-' && (new TextEncoder().encode(l.emoji).length > 16 || /[\p{L}\p{N}<>&"'\s]/u.test(l.emoji)))
    return 'Эмодзи: один-два значка без букв и цифр, «-» убирает эмодзи'
  return ''
}

// Наборы оформления: цвета и эмодзи кнопок. Значки Premium и скрытие владельца набор не трогает.
export const presets: { id: string; title: string; looks: Looks }[] = [
  {
    id: 'classic',
    title: 'Классика',
    looks: {
      'btn.buy': { style: 'success' },
      'btn.trial': { style: 'success' },
      'btn.sub': { style: 'primary' },
      'btn.extend': { style: 'success' },
    },
  },
  {
    id: 'minimal',
    title: 'Строгий',
    looks: {
      'btn.buy': { emoji: '-' },
      'btn.trial': { emoji: '-' },
      'btn.sub': { emoji: '-' },
      'btn.connect': { emoji: '-' },
      'btn.balance': { emoji: '-' },
      'btn.ref': { emoji: '-' },
      'btn.promo': { emoji: '-' },
      'btn.support': { emoji: '-' },
      'btn.gift': { emoji: '-' },
      'btn.lang': { emoji: '-' },
    },
  },
  {
    id: 'bright',
    title: 'Яркий',
    looks: {
      'btn.buy': { emoji: '⚡', style: 'success' },
      'btn.trial': { emoji: '🎁', style: 'success' },
      'btn.sub': { emoji: '🔐', style: 'primary' },
      'btn.connect': { emoji: '🚀', style: 'primary' },
      'btn.balance': { emoji: '💎' },
      'btn.ref': { emoji: '🤝' },
      'btn.support': { emoji: '💬' },
    },
  },
]

// applyPreset кладёт цвета и эмодзи набора поверх оформления: прежние цвета и эмодзи сбрасываются, значки
// и скрытие остаются. Ключи, которых нет у бота, пропускаются.
export function applyPreset(current: Looks, preset: Looks, known: string[]): Looks {
  const out: Looks = {}
  for (const [key, l] of Object.entries(current)) out[key] = { icon: l.icon, hide: l.hide }
  for (const [key, l] of Object.entries(preset)) {
    if (known.includes(key)) out[key] = { ...out[key], emoji: l.emoji, style: l.style }
  }
  return out
}

export const builtinItems = ['trial', 'sub', 'con', 'buy', 'bal', 'ref', 'promo', 'help', 'gf', 'lang', 'app']

export function parseMenu(raw: string): string[][] {
  if (!raw.trim()) return defaultMenu.map((r) => [...r])
  try {
    const v = JSON.parse(raw)
    if (Array.isArray(v) && v.every((r) => Array.isArray(r) && r.every((x) => typeof x === 'string'))) return v
  } catch {
    // разбор не вышел: меню как было
  }
  return defaultMenu.map((r) => [...r])
}

export function menuJSON(rows: string[][]): string {
  return JSON.stringify(rows)
}

function knownItem(it: string): boolean {
  if (builtinItems.includes(it)) return true
  const m = /^c:(\d{1,2})$/.exec(it)
  return !!m && Number(m[1]) >= 1 && Number(m[1]) <= maxCustom
}

// menuProblem говорит, чем раскладка не подходит, или пусто.
export function menuProblem(rows: string[][]): string {
  if (rows.length > maxRows) return `Рядов не больше ${maxRows}`
  const seen = new Set<string>()
  for (const row of rows) {
    if (row.length === 0) return 'Пустой ряд: уберите его или добавьте кнопку'
    if (row.length > maxInRow) return 'В ряду до 3 кнопок'
    for (const it of row) {
      if (!knownItem(it)) return `Пункт не найден: ${it}`
      if (seen.has(it)) return `Пункт повторяется: ${it}`
      seen.add(it)
    }
  }
  if (!seen.has('buy') || !seen.has('sub')) return 'В меню нужны «Купить» и «Моя подписка»'
  return ''
}

// moveItem переносит пункт в ряд to на место at. Ряд полон: раскладка та же и подсказка.
export function moveItem(rows: string[][], item: string, to: number, at: number): { rows: string[][]; hint: string } {
  const from = rows.findIndex((r) => r.includes(item))
  if (from !== to && rows[to] && rows[to].length >= maxInRow) return { rows, hint: 'В ряду до 3 кнопок' }
  const out = rows.map((r) => r.filter((x) => x !== item))
  if (!out[to]) out[to] = []
  const pos = Math.min(Math.max(at, 0), out[to].length)
  out[to].splice(pos, 0, item)
  return { rows: out.filter((r, i) => r.length > 0 || i === to), hint: '' }
}

// Custom это свой пункт меню из bot.custom: ссылка или страница.
export interface Custom {
  id: number
  text: string
  emoji?: string
  style?: string
  url?: string
  title?: string
  body?: string
}

export function parseCustom(raw: string): Custom[] {
  if (!raw.trim()) return []
  try {
    const v = JSON.parse(raw)
    return Array.isArray(v) ? (v as Custom[]) : []
  } catch {
    return []
  }
}

export function customJSON(items: Custom[]): string {
  if (!items.length) return ''
  return JSON.stringify(
    items.map((c) => {
      const o: Custom = { id: c.id, text: c.text }
      if (c.emoji) o.emoji = c.emoji
      if (c.style) o.style = c.style
      if (c.url) o.url = c.url
      else {
        o.title = c.title
        o.body = c.body
      }
      return o
    }),
  )
}

const len = (s?: string) => [...(s ?? '')].length

// customProblem говорит, чем свои пункты не подходят, теми же правилами, что сервер.
export function customProblem(items: Custom[]): string {
  if (items.length > maxCustom) return `Своих пунктов не больше ${maxCustom}`
  const ids = new Set<number>()
  for (const c of items) {
    const name = c.text || `№${c.id}`
    if (ids.has(c.id)) return `Номер ${c.id} повторяется`
    ids.add(c.id)
    if (!c.text.trim() || len(c.text) > 40) return `${name}: текст кнопки от 1 до 40 символов`
    if (c.url) {
      if (!/^(https:\/\/|t\.me\/)[^\s<>"]+$/.test(c.url) || c.url.length > 512) return `${name}: ссылка только https:// или t.me/`
    } else {
      if (!c.title?.trim() || len(c.title) > 64) return `${name}: заголовок страницы от 1 до 64 символов`
      if (!c.body?.trim() || len(c.body) > 3000) return `${name}: текст страницы от 1 до 3000 символов`
    }
  }
  return ''
}

// nextCustomID это свободный номер для нового пункта или 0, если мест нет.
export function nextCustomID(items: Custom[]): number {
  for (let i = 1; i <= maxCustom; i++) if (!items.some((c) => c.id === i)) return i
  return 0
}

// itemTitle это подпись пункта в конструкторе: текст кнопки встроенного или свой пункт.
export function itemTitle(it: string, builtins: Record<string, string>, custom: Custom[]): string {
  const m = /^c:(\d+)$/.exec(it)
  if (m) {
    const c = custom.find((x) => x.id === Number(m[1]))
    return c ? `${c.emoji ? c.emoji + ' ' : ''}${c.text}` : `Пункт ${m[1]} удалён`
  }
  return builtins[it] ?? it
}

// photoProblem говорит, чем файл не подходит для фото экрана. Тип по содержимому проверит сервер.
export function photoProblem(file: { type: string; size: number }): string {
  if (file.type !== 'image/jpeg' && file.type !== 'image/png') return 'Нужен JPEG или PNG'
  if (file.size > maxPhotoBytes) return 'Файл тяжелее 5 МБ'
  return ''
}

export function sizeText(bytes: number): string {
  return bytes >= 1024 * 1024 ? `${(bytes / 1024 / 1024).toFixed(1)} МБ` : `${Math.max(1, Math.round(bytes / 1024))} КБ`
}
