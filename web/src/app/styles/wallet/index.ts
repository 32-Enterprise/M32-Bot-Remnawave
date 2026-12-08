// Вид «Кошелёк» отдельным куском сборки: главная здесь, остальные свои экраны вида своим куском (load.ts)
// за одним экраном-проводником.
import type { Screen, Style } from '..'
import Home from './Home.svelte'
import { OWN, type OwnPattern } from './routes'
import { TABS } from './tabs'
import WalletScreen from './WalletScreen.svelte'
import './common.css'

export { TABS } from './tabs'

export const HOME = Home as unknown as Screen
export const SCREEN = WalletScreen as unknown as Screen
export const SCREENS = Object.fromEntries(OWN.map((p) => [p, SCREEN])) as Record<OwnPattern, Screen>

export const STYLE: Style = { name: 'wallet', home: HOME, tabs: TABS, buy: SCREEN, screens: SCREENS }
