// Вид «Свет»: главная и основа вида в основной сборке (главную рисует и макет вида в админке). Остальные свои
// экраны вида приходят отдельным куском (load.ts) через AuraScreen; у вида «Свет» кусок грузится сразу.
import './base.css'
import './kit.css'
import './boot.css'
import type { Component } from 'svelte'
import { pageStyle } from '../names'
import AuraScreen from './AuraScreen.svelte'
import Home from './Home.svelte'
import { loadScreens } from './load'
import { OWN } from './routes'

export { TABS } from './tabs'

type Screen = Component<{ params: Record<string, string> }>

/** Главная вида. */
export const HOME = Home as unknown as Screen
/** Свой экран вида по адресу. */
export const SCREEN = AuraScreen as unknown as Screen
/** Свои экраны вида: образец маршрута и экран. */
export const SCREENS: Record<string, Screen> = Object.fromEntries(OWN.map((p) => [p, SCREEN]))

if (typeof document !== 'undefined' && pageStyle(document) === 'aura') void loadScreens().catch(() => {})
