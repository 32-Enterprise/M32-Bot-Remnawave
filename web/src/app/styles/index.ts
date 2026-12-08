// Реестр видов: у вида своя главная, свои вкладки, свой выбор тарифа и свои экраны по маршрутам; общий у всех
// видов только /link. Каждый вид лежит отдельным куском сборки: страница грузит только вид, выбранный владельцем.
import type { Component } from 'svelte'
import type { Readable } from 'svelte/store'
import type { Tab } from '../ui/tabs'
import { styleName, type DesignPage, type StyleName } from './names'

export { applyStyle, CUSTOM_STYLE, DEFAULT_STYLE, pageDesign, pageStyle, STYLE_NAMES, styleName, type DesignPage, type StyleName } from './names'

/** Экран по маршруту: параметры из адреса. */
export type Screen = Component<{ params: Record<string, string> }>

/** Образцы маршрутов выбора тарифа: экран buy вида. */
export const BUY_ROUTES = ['/buy', '/buy/:tariff', '/buy/:tariff/:days'] as const

/** Образцы маршрутов, чьи экраны даёт вид. Порядок важен: /gift/claim раньше /gift/:tariff. */
export const SCREEN_ROUTES = [
  '/connect',
  '/topup',
  '/topup/:amount',
  '/pay/:id',
  '/sub',
  '/devices',
  '/ref',
  '/promo',
  '/history',
  '/more',
  '/trial',
  '/trial/:tariff',
  '/trial/:tariff/:days',
  '/gift/claim',
  '/gift',
  '/gift/:tariff',
  '/gift/:tariff/:days',
] as const

export type ScreenRoute = (typeof SCREEN_ROUTES)[number]

export interface Style {
  name: StyleName
  /** Главная вида. */
  home: Screen
  /** Вкладки нижней панели по порядку. */
  tabs: Tab[]
  /** Выбор тарифа и срока: /buy, /buy/:tariff, /buy/:tariff/:days. */
  buy: Screen
  /** Экраны вида по образцу маршрута. */
  screens: Record<ScreenRoute, Screen>
}

const STYLES: Record<StyleName, () => Promise<{ STYLE: Style }>> = {
  card: () => import('./card'),
  wallet: () => import('./wallet'),
  aura: () => import('./aura'),
}

/** Вид по имени своим куском сборки; неизвестное имя: вид по умолчанию. Кусок не загрузился: ошибка. */
export async function loadStyle(name: string | null | undefined): Promise<Style> {
  return (await STYLES[styleName(name)]()).STYLE
}

/** Тексты страницы для своего дизайна: все разом и язык. */
export interface DesignTexts {
  dict: Readable<Record<string, string>>
  lang: Readable<string>
}

export interface DesignShellProps {
  /** Встроенный вид: его экраны оплаты и получения подарка Worker рисует поверх дизайна. */
  view: Style
  page: DesignPage
  texts: DesignTexts
  /** Дизайн не ответил: кабинет рисует встроенный вид. */
  onFallback(): void
}

/** Свой дизайн на странице: оболочка моста (app/design) и что ей нужно. */
export interface DesignMount {
  Shell: Component<DesignShellProps>
  page: DesignPage
  texts: DesignTexts
  /** Откат на встроенный вид: кнопки Telegram снова ведёт роутер кабинета. */
  onFallback(): void
}

/** Вид «Свой»: оболочка моста своим куском сборки, грузится только при своём дизайне. */
export async function loadDesign(): Promise<Component<DesignShellProps>> {
  return (await import('../design')).Shell
}
