// Вид «Свет» отдельным куском сборки: главная и основа вида здесь (главную рисует и макет вида в админке).
// Остальные свои экраны вида приходят своим куском (load.ts) через AuraScreen; он грузится сразу с видом.
import './base.css'
import './kit.css'
import './boot.css'
import type { Screen, Style } from '..'
import { pageStyle } from '../names'
import AuraScreen from './AuraScreen.svelte'
import Home from './Home.svelte'
import { loadScreens } from './load'
import { OWN, type OwnPattern } from './routes'
import { TABS } from './tabs'

export { TABS } from './tabs'

/** Главная вида. */
export const HOME = Home as unknown as Screen
/** Свой экран вида по адресу. */
export const SCREEN = AuraScreen as unknown as Screen
/** Свои экраны вида: образец маршрута и экран. */
export const SCREENS = Object.fromEntries(OWN.map((p) => [p, SCREEN])) as Record<OwnPattern, Screen>

export const STYLE: Style = { name: 'aura', home: HOME, tabs: TABS, buy: SCREEN, screens: SCREENS }

if (typeof document !== 'undefined' && pageStyle(document) === 'aura') void loadScreens().catch(() => {})
