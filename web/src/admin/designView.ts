import type { AdminSettingProblem } from '../lib/types.gen'

// Здесь только разбор и сборка настроек оформления и перенос пунктов. Правила проверяет сервер: превью отвечает
// списком проблем черновика, пределы, пункты меню и меню по умолчанию приходят в GET /api/admin/design.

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

// parseMenu разбирает bot.menu. Пусто или не разобралось: меню бота по умолчанию из ответа сервера.
export function parseMenu(raw: string, defaults: string[][]): string[][] {
  if (raw.trim()) {
    try {
      const v = JSON.parse(raw)
      if (Array.isArray(v) && v.every((r) => Array.isArray(r) && r.every((x) => typeof x === 'string'))) return v
    } catch {
      // разбор не вышел: меню как было
    }
  }
  return defaults.map((r) => [...r])
}

export function menuJSON(rows: string[][]): string {
  return JSON.stringify(rows)
}

// moveItem переносит пункт в ряд to на место at. Ряд полон (inRow из пределов сервера): раскладка та же и подсказка.
export function moveItem(rows: string[][], item: string, to: number, at: number, inRow: number): { rows: string[][]; hint: string } {
  const from = rows.findIndex((r) => r.includes(item))
  if (from !== to && rows[to] && rows[to].length >= inRow) return { rows, hint: `В ряду до ${inRow} кнопок` }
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

// nextCustomID это свободный номер для нового пункта или 0, если мест нет. max из пределов сервера.
export function nextCustomID(items: Custom[], max: number): number {
  for (let i = 1; i <= max; i++) if (!items.some((c) => c.id === i)) return i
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

// photoProblem говорит, чем файл не подходит для фото экрана, до загрузки: тяжёлый файл не уходит на сервер зря.
// Предел приходит с сервера, тип по содержимому проверит сервер.
export function photoProblem(file: { type: string; size: number }, maxBytes: number): string {
  if (file.type !== 'image/jpeg' && file.type !== 'image/png') return 'Нужен JPEG или PNG'
  if (file.size > maxBytes) return `Файл тяжелее ${sizeText(maxBytes)}`
  return ''
}

export function sizeText(bytes: number): string {
  return bytes >= 1024 * 1024 ? `${(bytes / 1024 / 1024).toFixed(1)} МБ` : `${Math.max(1, Math.round(bytes / 1024))} КБ`
}

// Настройки, которые пишут вкладки «Кнопки» и «Меню». Ключи разделов приходят с сервера (features[].key).
export const buttonKeys = ['bot.buttons', 'bot.button_emoji']
export const menuKeys = ['bot.menu', 'bot.custom']

// problemsOf отбирает проблемы черновика по ключам настроек вкладки.
export function problemsOf(problems: AdminSettingProblem[], keys: string[]): AdminSettingProblem[] {
  return problems.filter((p) => keys.includes(p.key))
}

// saveItems это правка вкладки одной записью POST /settings/set_many: «Меню» пишет bot.menu и bot.custom вместе,
// «Разделы» все переключатели сразу. undefined значит «как сохранено» и не пишется.
export function saveItems(values: Record<string, string | undefined>): { key: string; value: string }[] {
  return Object.entries(values)
    .filter((e): e is [string, string] => e[1] !== undefined)
    .map(([key, value]) => ({ key, value }))
}

// resetMenuItems это «Меню по умолчанию»: пустые bot.menu и bot.custom, свои пункты тоже уходят.
export function resetMenuItems(): { key: string; value: string }[] {
  return menuKeys.map((key) => ({ key, value: '' }))
}
