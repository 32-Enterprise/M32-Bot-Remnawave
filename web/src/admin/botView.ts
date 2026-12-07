import type { AdminGateLink, AdminSetting } from '../lib/types.gen'
import { ApiError, errText } from './api'

// Режимы бота (bot.mode). Проверки режима делает ядро, здесь только подписи.
export const MODES = [
  { id: 'text', title: 'Текст', note: 'Абонент пользуется ботом кнопками в чате' },
  { id: 'app', title: 'Mini App', note: 'На любой экран меню бот присылает одно сообщение с кнопкой «Открыть», остальное в Mini App' },
]

// Поля формы «Бот» и их ключи настроек.
export const FORM_KEYS = { name: 'app.name', contact: 'support.contact', apps: 'connect.apps' } as const
export type BotForm = Record<keyof typeof FORM_KEYS, string>

export interface BotState {
  mode: string
  miniapp: boolean
  form: BotForm
  token: string // маска токена из настроек или пусто: токен из .env
  hints: Record<string, string> // описание настройки по ключу
}

/** Состояние экрана «Бот» из списка настроек. */
export function botState(items: AdminSetting[]): BotState {
  const by = new Map(items.map((s) => [s.key, s]))
  const val = (k: string) => by.get(k)?.value ?? ''
  return {
    mode: val('bot.mode') || 'text',
    miniapp: val('app.miniapp') === 'true',
    form: { name: val(FORM_KEYS.name), contact: val(FORM_KEYS.contact), apps: val(FORM_KEYS.apps) },
    token: val('bot.token'),
    hints: Object.fromEntries(items.filter((s) => s.screen === 'bot').map((s) => [s.key, s.desc])),
  }
}

/** Изменённые поля формы для записи одной правкой (set_many). Пусто: сохранять нечего. */
export function formChanges(now: BotForm, was: BotForm): { key: string; value: string }[] {
  return (Object.keys(FORM_KEYS) as (keyof BotForm)[])
    .filter((f) => now[f].trim() !== was[f].trim())
    .map((f) => ({ key: FORM_KEYS[f], value: now[f].trim() }))
}

export interface Problem {
  text: string
  hint: string
  href?: string
  link?: string
}

/** Отказ режима Mini App по-человечески: что не так и что сделать. Остальные ошибки текстом сервера. */
export function modeProblem(e: unknown): Problem {
  const code = e instanceof ApiError ? e.body.code : ''
  switch (code) {
    case 'E1060':
      return {
        text: 'Сначала включите раздел Mini App',
        hint: 'Раздел включается в «Оформлении», блок «Разделы». Потом выберите режим снова.',
        href: '#/design',
        link: 'Открыть «Оформление»',
      }
    case 'E1061':
      return {
        text: 'Для Mini App нужен адрес сервиса на https',
        hint: 'Впишите PUBLIC_URL с https:// в .env на сервере и перезапустите службу.',
      }
    case 'E1062':
      return {
        text: 'Бот в режиме Mini App',
        hint: 'Сначала переключите режим бота на «Текст», потом выключайте раздел Mini App.',
      }
  }
  return { text: errText(e), hint: '' }
}

/** Что сказать после смены ссылки входа в админку. */
export function gateNote(g: AdminGateLink): string {
  return g.on
    ? 'Ссылка сменилась. Сохраните её: старая и вход по ней у остальных больше не работают'
    : 'Ворота выключены: админка открывается по обычному адресу'
}
