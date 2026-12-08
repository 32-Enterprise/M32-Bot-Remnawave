// Вид «Карта» отдельным куском сборки: главная здесь, остальные экраны вида в своём куске (load.ts).
import './style.css'
import './common.css'
import './boot.css'
import './plate.css'
import type { Screen, Style } from '..'
import Home from './Home.svelte'
import Lazy from './Lazy.svelte'
import type { ScreenName } from './load'
import { TABS } from './tabs'

/** Экран из куска вида: один и тот же для всех маршрутов экрана, чтобы смена параметров не пересоздавала его. */
function lazy(name: ScreenName): Screen {
  return (internals, props) =>
    Lazy(internals, {
      name,
      get params() {
        return props.params
      },
    })
}

const topup = lazy('Topup')
const trial = lazy('Trial')
const gift = lazy('Gift')

export const STYLE: Style = {
  name: 'card',
  home: Home as unknown as Screen,
  tabs: TABS,
  buy: lazy('Buy'),
  screens: {
    '/connect': lazy('Connect'),
    '/sub': lazy('Sub'),
    '/devices': lazy('Devices'),
    '/ref': lazy('Ref'),
    '/history': lazy('History'),
    '/more': lazy('More'),
    '/gift/claim': lazy('Claim'),
    '/gift': gift,
    '/gift/:tariff': gift,
    '/gift/:tariff/:days': gift,
    '/topup': topup,
    '/topup/:amount': topup,
    '/pay/:id': lazy('Pay'),
    '/promo': lazy('Promo'),
    '/trial': trial,
    '/trial/:tariff': trial,
    '/trial/:tariff/:days': trial,
  },
}
