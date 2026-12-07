import type { AdminSetting } from '../lib/types.gen'
import { ApiError, errText } from './api'

// Раздел «Mini App»: режим бота, кнопка меню, название, полный экран. Что включается вместе с режимом, решает ядро
// (core.SetAppMode), здесь только состояние из настроек и подписи.

export interface AppState {
  on: boolean // bot.mode=app: бот открывает Mini App
  menu: boolean // app.miniapp: кнопка меню бота открывает Mini App
  name: string // app.name
  fullscreen: boolean // app.fullscreen
  hints: Record<string, string> // описание настройки по ключу
}

/** Состояние раздела из списка настроек. */
export function appState(items: AdminSetting[]): AppState {
  const by = new Map(items.map((s) => [s.key, s]))
  const val = (k: string) => by.get(k)?.value ?? ''
  return {
    on: val('bot.mode') === 'app',
    menu: val('app.miniapp') === 'true',
    name: val('app.name'),
    fullscreen: val('app.fullscreen') !== 'false',
    hints: Object.fromEntries(items.filter((s) => s.screen === 'miniapp').map((s) => [s.key, s.desc])),
  }
}

/** Состояние режима словами: что сейчас видит абонент. */
export function modeWords(on: boolean): { title: string; note: string } {
  return on
    ? {
        title: 'Бот открывает Mini App',
        note: 'На /start и любой экран меню бот присылает одно сообщение с кнопкой «Открыть», остальное абонент делает в Mini App.',
      }
    : {
        title: 'Бот отвечает кнопками в чате',
        note: 'Абонент пользуется меню бота в чате. Включение заодно включит раздел Mini App и кнопку меню бота.',
      }
}

export interface Problem {
  text: string
  hint: string
}

/** Отказ переключения по-человечески: что не так и что сделать. Остальные ошибки текстом сервера. */
export function modeProblem(e: unknown): Problem {
  const code = e instanceof ApiError ? e.body.code : ''
  if (code === 'E1061') {
    return {
      text: 'Для Mini App нужен адрес сервиса на https',
      hint: 'Впишите PUBLIC_URL с https:// в .env на сервере и перезапустите службу. Ни одна настройка не изменилась.',
    }
  }
  return { text: errText(e), hint: '' }
}

/** Название для макета: пустое поле показывает, как будет без названия. */
export function shownName(name: string): string {
  return name.trim() || 'Кабинет'
}
