// Реестр видов: у вида своя главная, свои вкладки и свой выбор тарифа. Любой другой экран вид может заменить
// своим в screens (ключ: образец маршрута из Routes.svelte), остальные экраны общие.
import type { Component } from 'svelte'
import Buy from '../Buy.svelte'
import Home from '../Home.svelte'
import type { Tab } from '../ui/tabs'
import { TABS as auraTabs } from './aura/tabs'
import { TABS as cardTabs } from './card/tabs'
import { styleName, type StyleName } from './names'
import WalletBuy from './wallet/Buy.svelte'
import WalletHome from './wallet/Home.svelte'
import { TABS as walletTabs } from './wallet/tabs'

export { applyStyle, DEFAULT_STYLE, pageStyle, STYLE_NAMES, styleName, type StyleName } from './names'

/** Экран по маршруту: параметры из адреса. */
export type Screen = Component<{ params: Record<string, string> }>

export interface Style {
  name: StyleName
  /** Главная вида. */
  home: Screen
  /** Вкладки нижней панели по порядку. */
  tabs: Tab[]
  /** Выбор тарифа и срока: /buy, /buy/:tariff, /buy/:tariff/:days. */
  buy: Screen
  /** Свои экраны вида вместо общих по образцу маршрута, например '/devices'. */
  screens?: Partial<Record<string, Screen>>
}

const home = Home as unknown as Screen
const buy = Buy as unknown as Screen

const STYLES: Record<StyleName, Style> = {
  card: { name: 'card', home, tabs: cardTabs, buy },
  wallet: { name: 'wallet', home: WalletHome as unknown as Screen, tabs: walletTabs, buy: WalletBuy as unknown as Screen },
  aura: { name: 'aura', home, tabs: auraTabs, buy },
}

/** Вид по имени; неизвестное имя: вид по умолчанию. */
export function styleOf(name: string | null | undefined): Style {
  return STYLES[styleName(name)]
}
