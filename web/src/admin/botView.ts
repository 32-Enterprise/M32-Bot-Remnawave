import type { AdminGateLink, AdminSetting } from '../lib/types.gen'

// Поля формы «Бот» и их ключи настроек.
export const FORM_KEYS = { contact: 'support.contact', apps: 'connect.apps' } as const
export type BotForm = Record<keyof typeof FORM_KEYS, string>

export interface BotState {
  form: BotForm
  token: string // маска токена из настроек или пусто: токен из .env
  hints: Record<string, string> // описание настройки по ключу
}

/** Состояние экрана «Бот» из списка настроек. */
export function botState(items: AdminSetting[]): BotState {
  const by = new Map(items.map((s) => [s.key, s]))
  const val = (k: string) => by.get(k)?.value ?? ''
  return {
    form: { contact: val(FORM_KEYS.contact), apps: val(FORM_KEYS.apps) },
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

/** Что сказать после смены ссылки входа в админку. */
export function gateNote(g: AdminGateLink): string {
  return g.on
    ? 'Ссылка сменилась. Сохраните её: старая и вход по ней у остальных больше не работают'
    : 'Ворота выключены: админка открывается по обычному адресу'
}
