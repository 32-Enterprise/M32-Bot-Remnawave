// Вид «Кошелёк» для реестра: главная, вкладки и свои экраны. Главная в основной сборке, остальные экраны
// отдельным куском (load.ts) за одним экраном-проводником.
import type { Component } from 'svelte'
import Home from './Home.svelte'
import { OWN, type OwnPattern } from './routes'
import WalletScreen from './WalletScreen.svelte'
import './common.css'

export { TABS } from './tabs'

type Screen = Component<{ params: Record<string, string> }>

export const HOME = Home as unknown as Screen
export const SCREEN = WalletScreen as unknown as Screen
export const SCREENS = Object.fromEntries(OWN.map((p) => [p, SCREEN])) as Record<OwnPattern, Screen>
