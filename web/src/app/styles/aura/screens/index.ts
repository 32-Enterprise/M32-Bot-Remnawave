// Экраны вида «Свет» кроме главной по образцу маршрута. Этот файл и всё, что он тянет, один кусок сборки
// (load.ts): у других видов он не грузится.
import type { Screens } from '../load'
import Buy from './Buy.svelte'
import Pay from './Pay.svelte'
import Promo from './Promo.svelte'
import Topup from './Topup.svelte'
import Trial from './Trial.svelte'

const s = <T>(c: T) => c as unknown as Screens[keyof Screens]

export const SCREENS: Screens = {
  '/topup': s(Topup),
  '/topup/:amount': s(Topup),
  '/pay/:id': s(Pay),
  '/promo': s(Promo),
  '/buy': s(Buy),
  '/buy/:tariff': s(Buy),
  '/buy/:tariff/:days': s(Buy),
  '/trial': s(Trial),
  '/trial/:tariff': s(Trial),
  '/trial/:tariff/:days': s(Trial),
}
