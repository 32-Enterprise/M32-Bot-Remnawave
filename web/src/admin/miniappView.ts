import { CUSTOM_STYLE, styleName, type StyleName } from '../app/styles/names'
import { plural } from '../lib/texts'
import type { AdminSetting } from '../lib/types.gen'
import { ApiError, errText } from './api'
import { place } from './menu'

// Mini App на «Бренде»: режим бота, кнопка меню, название, вид, полный экран. Что включается вместе с режимом, решает
// ядро (core.SetAppMode), здесь только состояние из настроек и подписи.

/** Вид в разделе: три встроенных и «Свой» (дизайн владельца во фрейме, app/design). */
export type AdminStyle = StyleName | typeof CUSTOM_STYLE

/** Источник своего дизайна из настроек: архив (app.design_sha) или свой хостинг (app.design_url). */
export interface DesignSource {
  source: 'archive' | 'url'
  url: string
  sha: string
}

export interface AppState {
  on: boolean // bot.mode=app: бот открывает Mini App
  menu: boolean // кнопка меню бота открывает Mini App: app.miniapp или значение, которое ядро держит вместо него
  menuLocked: boolean // кнопку меню держит ядро (в режиме Mini App она всегда Mini App): переключатель недоступен
  name: string // app.name
  style: AdminStyle // app.style: вид кабинета
  design: DesignSource
  fullscreen: boolean // app.fullscreen
  features: { on: number; all: number } // разделы кабинета (feature.*): сколько включено
  hints: Record<string, string> // описание настройки по ключу
}

/** Состояние раздела из списка настроек. */
export function appState(items: AdminSetting[]): AppState {
  const by = new Map(items.map((s) => [s.key, s]))
  const val = (k: string) => by.get(k)?.value ?? ''
  const forced = by.get('app.miniapp')?.forced ?? ''
  return {
    on: val('bot.mode') === 'app',
    menu: (forced || val('app.miniapp')) === 'true',
    menuLocked: forced !== '',
    name: val('app.name'),
    style: val('app.style') === CUSTOM_STYLE ? CUSTOM_STYLE : styleName(val('app.style')),
    design: { source: val('app.design_source') === 'url' ? 'url' : 'archive', url: val('app.design_url'), sha: val('app.design_sha') },
    fullscreen: val('app.fullscreen') !== 'false',
    features: { on: items.filter((s) => s.group === 'features' && s.value === 'true').length, all: items.filter((s) => s.group === 'features').length },
    hints: Object.fromEntries(items.filter((s) => s.screen === 'miniapp').map((s) => [s.key, s.desc])),
  }
}

/** Состояние режима словами: что сейчас видит абонент, что изменит переключение и кнопка переключения. */
export function modeWords(on: boolean): { state: string; title: string; button: string; will: string[] } {
  return on
    ? {
        state: 'Сейчас включён',
        title: 'Бот открывает Mini App',
        button: 'Выключить Mini App',
        will: [
          'Бот снова ответит меню кнопками в чате',
          'Кнопка меню и кабинет на сайте останутся, их можно выключить отдельно',
        ],
      }
    : {
        state: 'Сейчас выключен',
        title: 'Бот отвечает кнопками в чате',
        button: 'Включить Mini App',
        will: [
          'На /start и любой пункт меню бот пришлёт одно сообщение с кнопкой «Открыть»',
          'Кнопка меню рядом с полем ввода откроет кабинет',
          'Раздел «Mini App и веб-кабинет» включится сам, если был выключен',
        ],
      }
}

/** Виды кабинета в разделе: название и чем вид отличается. Порядок как в реестре видов (app/styles), «Свой» последним. */
export const STYLES: { name: AdminStyle; title: string; note: string }[] = [
  { name: 'card', title: 'Карта', note: 'Подписка картой бренда, под ней круглые действия и устройства' },
  { name: 'wallet', title: 'Кошелёк', note: 'Сцена цвета бренда со сроком, ниже группы строк' },
  { name: 'aura', title: 'Свет', note: 'Циферблат срока на сцене со светом, ниже плитки' },
  { name: 'custom', title: 'Свой', note: 'Ваш дизайн архивом или со своего хостинга, данные через мост дизайна' },
]

/** Название вида. */
export function styleTitle(name: AdminStyle): string {
  return STYLES.find((s) => s.name === name)?.title ?? name
}

/** Отказ сохранить вид или источник своего дизайна по-человечески: что не так и что сделать. */
export function styleProblem(e: unknown): Problem {
  const code = e instanceof ApiError ? e.body.code : ''
  switch (code) {
    case 'E7050':
      return {
        text: 'У вида «Свой» нет источника',
        hint: 'Загрузите архив и нажмите «Сделать активным» или сохраните адрес своего хостинга. До этого абоненты видят прежний вид.',
      }
    case 'E7051':
      return { text: 'Этот адрес на домене бота', hint: 'Свой дизайн держите на другом домене: поддомен бота слишком близок к его входу и API.' }
    case 'E7052':
      return { text: 'Архив включается кнопкой «Сделать активным»', hint: 'Выберите архив в списке ниже.' }
  }
  return { text: errText(e), hint: '' }
}

/** Проверка готовности к включению: что в порядке и что ещё сделать. */
export interface Check {
  ok: boolean
  text: string
  href?: string // где поправить
}

/** Готовность Mini App: название (fallback: что видит абонент без него), своя иконка, тарифы на витрине. null: ещё не знаем. */
export function readiness(name: string, fallback: string, customIcon: boolean | null, tariffs: number | null): Check[] {
  const none = fallback ? `Нет названия: абонент видит «${fallback}»` : 'Нет названия'
  const out: Check[] = [name.trim() ? { ok: true, text: 'Название задано' } : { ok: false, text: none }]
  if (customIcon !== null) out.push(customIcon ? { ok: true, text: 'Своя иконка' } : { ok: false, text: 'Иконка по умолчанию' })
  if (tariffs !== null) {
    out.push(
      tariffs > 0
        ? { ok: true, text: `${tariffs} ${plural(tariffs, ['тариф', 'тарифа', 'тарифов'])} на витрине` }
        : { ok: false, text: 'Нет тарифов на витрине', href: place('tariffs') },
    )
  }
  return out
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

/** Название для макета: пустое поле показывает то, что абонент увидит без названия (имя бота от сервера). */
export function shownName(name: string, fallback: string): string {
  return name.trim() || fallback
}
