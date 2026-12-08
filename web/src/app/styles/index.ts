// Реестр видов: у вида своя главная, свои вкладки, свой выбор тарифа и свои экраны по маршрутам; общий у всех
// видов только /link. Каждый вид лежит отдельным куском сборки: страница грузит только вид, выбранный владельцем.
import type { Component } from 'svelte'
import type { Tab } from '../ui/tabs'
import { styleName, type StyleName } from './names'

export { applyStyle, DEFAULT_STYLE, pageStyle, STYLE_NAMES, styleName, type StyleName } from './names'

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
