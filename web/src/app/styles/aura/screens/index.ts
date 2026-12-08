// Экраны вида «Свет» кроме главной по образцу маршрута. Этот файл и всё, что он тянет, один кусок сборки
// (load.ts): у других видов он не грузится. Подарок и его получение общие (app/Gift.svelte, app/GiftClaim.svelte).
import Gift from '../../../Gift.svelte'
import GiftClaim from '../../../GiftClaim.svelte'
import type { Screens } from '../load'
import Buy from './Buy.svelte'
import Connect from './Connect.svelte'
import Devices from './Devices.svelte'
import History from './History.svelte'
import More from './More.svelte'
import Pay from './Pay.svelte'
import Promo from './Promo.svelte'
import Ref from './Ref.svelte'
import Sub from './Sub.svelte'
import Topup from './Topup.svelte'
import Trial from './Trial.svelte'

const s = <T>(c: T) => c as unknown as Screens[keyof Screens]

export const SCREENS: Screens = {
  '/connect': s(Connect),
  '/topup': s(Topup),
  '/topup/:amount': s(Topup),
  '/pay/:id': s(Pay),
  '/sub': s(Sub),
  '/devices': s(Devices),
  '/ref': s(Ref),
  '/promo': s(Promo),
  '/history': s(History),
  '/more': s(More),
  '/buy': s(Buy),
  '/buy/:tariff': s(Buy),
  '/buy/:tariff/:days': s(Buy),
  '/trial': s(Trial),
  '/trial/:tariff': s(Trial),
  '/trial/:tariff/:days': s(Trial),
  '/gift/claim': s(GiftClaim),
  '/gift': s(Gift),
  '/gift/:tariff': s(Gift),
  '/gift/:tariff/:days': s(Gift),
}
