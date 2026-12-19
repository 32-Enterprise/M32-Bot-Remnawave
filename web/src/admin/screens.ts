import type { Component } from 'svelte'
import Audit from './Audit.svelte'
import BotProfile from './BotProfile.svelte'
import Broadcasts from './Broadcasts.svelte'
import Campaigns from './Campaigns.svelte'
import Design from './Design.svelte'
import Gateways from './Gateways.svelte'
import MaintenanceScreen from './MaintenanceScreen.svelte'
import MigrateScreen from './MigrateScreen.svelte'
import MiniApp from './MiniApp.svelte'
import Notify from './Notify.svelte'
import Overview from './Overview.svelte'
import Palette from './Palette.svelte'
import Payments from './Payments.svelte'
import Promos from './Promos.svelte'
import Settings from './Settings.svelte'
import Setup from './Setup.svelte'
import Tariffs from './Tariffs.svelte'
import Team from './Team.svelte'
import Texts from './Texts.svelte'
import Users from './Users.svelte'
import Withdrawals from './Withdrawals.svelte'

type Screen = Component<{ arg?: string }>

// Экран без вложенных адресов не берёт arg, но App отдаёт его всем экранам одинаково.
const plain = (c: unknown) => c as Screen

// Экран раздела по его номеру в меню, первая настройка без пункта меню. arg это вторая часть адреса: #/users/<arg>.
export const screens: Record<string, Screen> = {
  overview: plain(Overview),
  users: Users,
  payments: plain(Payments),
  withdrawals: Withdrawals,
  tariffs: plain(Tariffs),
  promos: plain(Promos),
  campaigns: plain(Campaigns),
  broadcasts: plain(Broadcasts),
  miniapp: plain(MiniApp),
  profile: plain(BotProfile),
  design: plain(Design),
  palette: plain(Palette),
  texts: plain(Texts),
  gateways: plain(Gateways),
  notifications: plain(Notify),
  team: plain(Team),
  audit: plain(Audit),
  maintenance: plain(MaintenanceScreen),
  migrate: plain(MigrateScreen),
  settings: plain(Settings),
  setup: plain(Setup),
}
