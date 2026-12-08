// Свои экраны вида «Кошелёк» кроме главной: отдельный кусок сборки (load.ts), грузится только у этого вида.
import type { Component } from 'svelte'
import Buy from './Buy.svelte'
import Claim from './Claim.svelte'
import Connect from './Connect.svelte'
import Devices from './Devices.svelte'
import Gift from './Gift.svelte'
import History from './History.svelte'
import More from './More.svelte'
import Pay from './Pay.svelte'
import Promo from './Promo.svelte'
import Ref from './Ref.svelte'
import Sub from './Sub.svelte'
import type { OwnPattern } from './routes'
import Topup from './Topup.svelte'
import Trial from './Trial.svelte'
import './forms.css'
import './screens.css'
import './sheet.css'

type Screen = Component<{ params: Record<string, string> }>

const buy = Buy as unknown as Screen
const topup = Topup as unknown as Screen
const trial = Trial as unknown as Screen
const gift = Gift as unknown as Screen

export const SCREENS: Record<OwnPattern, Screen> = {
  '/buy': buy,
  '/buy/:tariff': buy,
  '/buy/:tariff/:days': buy,
  '/topup': topup,
  '/topup/:amount': topup,
  '/pay/:id': Pay as unknown as Screen,
  '/promo': Promo as unknown as Screen,
  '/trial': trial,
  '/trial/:tariff': trial,
  '/trial/:tariff/:days': trial,
  '/connect': Connect as unknown as Screen,
  '/devices': Devices as unknown as Screen,
  '/sub': Sub as unknown as Screen,
  '/history': History as unknown as Screen,
  '/ref': Ref as unknown as Screen,
  '/gift/claim': Claim as unknown as Screen,
  '/gift': gift,
  '/gift/:tariff': gift,
  '/gift/:tariff/:days': gift,
  '/more': More as unknown as Screen,
}
