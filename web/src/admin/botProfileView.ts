import type { AdminBotProfile, AdminBotProfileLang } from '../lib/types.gen'
import { sizeText } from './designView'

// Экран «Профиль бота»: тексты профиля в Telegram по языкам и аватар. Что менять, решает сервер: он сверяет
// с Telegram и зовёт смену только для изменённого. Здесь только черновик, счётчики и подписи.

export type ProfileKey = 'name' | 'short_description' | 'description'

const LANG_TITLES: Record<string, string> = { '': 'По умолчанию', ru: 'Русский', en: 'English' }

/** Подпись языка профиля. Пустой: для всех, у кого нет своего текста. */
export function langTitle(lang: string): string {
  return LANG_TITLES[lang] ?? lang
}

const LANG_HINTS: Record<string, string> = {
  '': 'Видят все, для чьего языка Telegram нет своего текста',
  ru: 'Для Telegram на русском. Пустое поле: текст «По умолчанию»',
  en: 'Для Telegram на английском. Пустое поле: текст «По умолчанию»',
}

const PREVIEW_CAPTIONS: Record<string, string> = { ru: 'Так увидят в Telegram на русском', en: 'Так увидят в Telegram на английском' }

/** Подпись превью: на каком языке его видят. */
export function previewCaption(lang: string): string {
  return PREVIEW_CAPTIONS[lang] ?? 'Так увидят в Telegram'
}

/** Кто видит тексты языка. */
export function langHint(lang: string): string {
  return LANG_HINTS[lang] ?? ''
}

/** Поля профиля в порядке экрана: где их видно в Telegram и сколько строк дать полю. */
export const FIELDS: { key: ProfileKey; label: string; hint: string; rows: number }[] = [
  { key: 'name', label: 'Имя', hint: 'В списке чатов, в шапке чата и в профиле. Telegram разрешает менять его нечасто', rows: 1 },
  { key: 'short_description', label: 'Короткое описание', hint: 'В профиле бота и в превью ссылки на него', rows: 2 },
  { key: 'description', label: 'Описание', hint: 'В пустом чате с ботом, пока абонент не нажал «Старт»', rows: 6 },
]

/** Черновик правок: копия текстов из Telegram, её правит форма. */
export function draftOf(st: AdminBotProfile): AdminBotProfileLang[] {
  return st.langs.map((l) => ({ ...l }))
}

function changedKeys(a: AdminBotProfileLang, b: AdminBotProfileLang): number {
  return FIELDS.filter((f) => a[f.key].trim() !== b[f.key].trim()).length
}

/** Сколько полей черновика отличается от Telegram. Пробелы по краям не в счёт: сервер их тоже убирает. */
export function changes(saved: AdminBotProfileLang[], draft: AdminBotProfileLang[]): number {
  return draft.reduce((n, d) => n + changesIn(saved, draft, d.lang), 0)
}

/** Сколько полей изменено на одном языке: число на вкладке. */
export function changesIn(saved: AdminBotProfileLang[], draft: AdminBotProfileLang[], lang: string): number {
  const a = saved.find((l) => l.lang === lang)
  const b = draft.find((l) => l.lang === lang)
  return a && b ? changedKeys(a, b) : 0
}

/** Текст поля для превью: свой на языке, пустой берётся у «По умолчанию», как в Telegram. */
export function shown(draft: AdminBotProfileLang[], lang: string, key: ProfileKey): string {
  const own = draft.find((l) => l.lang === lang)?.[key].trim() ?? ''
  return own || (draft.find((l) => l.lang === '')?.[key].trim() ?? '')
}

/** Длиннее предела Telegram. Знаки как у строки JS (UTF-16): так же считают Telegram и сервер. */
export function overLimit(value: string, limit: number): boolean {
  return value.trim().length > limit
}

/** Итог сохранения: сколько полей поменял Telegram. */
export function savedNote(n: number): string {
  if (n === 0) return 'Без изменений: в Telegram всё так же'
  const word = n % 10 === 1 && n % 100 !== 11 ? 'поле' : [2, 3, 4].includes(n % 10) && ![12, 13, 14].includes(n % 100) ? 'поля' : 'полей'
  return `Сохранено в Telegram: ${n} ${word}`
}

/** Чем файл аватара не подходит, или пусто. Сервер проверяет то же, здесь отказ приходит до отправки. */
export function photoProblem(file: { type: string; size: number }, max: number): string {
  if (file.type !== 'image/jpeg' && file.type !== 'image/png') return 'Нужен файл JPG или PNG'
  if (file.size > max) return `Файл тяжелее ${sizeText(max)}`
  return ''
}
