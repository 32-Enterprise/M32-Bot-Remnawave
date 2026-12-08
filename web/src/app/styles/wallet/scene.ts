// Что рисует сцена главной «Кошелька»: подпись, крупное число или слово, пилюля под ним и действия. Решает
// по модели главной (model/home.ts), здесь только выбор ключей текстов и значков.
import type { MeResponse } from '../../../lib/types.gen'
import { homeActions, homeKind, termShare, untilOf, type HomeAction, type HomeKind } from '../../model/home'
import { featureOn } from '../../model/sections'
import type { WIcon } from './icons'

export interface Scene {
  kind: HomeKind
  /** Ключ подписи над числом. */
  label: string
  /** Дни срока или пробного; null: вместо числа слово headline. */
  days: number | null
  headline: string
  /** Пилюля под числом: ключ, дата для него и доля срока для заряда (null: без заряда). */
  chip: { key: string; date: string; pie: number | null } | null
}

/** Подпись и число сцены по состоянию подписки. */
export function sceneOf(me: MeResponse): Scene {
  const kind = homeKind(me)
  const s = me.sub
  if (s && kind !== 'expired' && kind !== 'none') {
    const label = kind === 'ending' ? 'app.wallet_ending' : s.state === 'grace' ? 'app.home_status_grace' : s.trial ? 'app.sub_trial' : 'app.wallet_active'
    return { kind, label, days: s.days_left, headline: '', chip: { key: 'app.home_until', date: untilOf(s), pie: termShare(s.days_left) } }
  }
  if (s) return { kind, label: 'app.wallet_expired', days: 0, headline: '', chip: { key: 'app.home_ended', date: s.expires_at, pie: null } }
  if (!me.trial_available) return { kind, label: 'app.home_status_none', days: null, headline: 'app.wallet_pick', chip: null }
  const paid = me.paid_trial
  if (paid && !paid.free_too) return { kind, label: 'app.trial_title', days: paid.days, headline: '', chip: null }
  return { kind, label: 'app.trial_title', days: null, headline: 'app.wallet_free', chip: { key: 'app.wallet_trial_free', date: '', pie: null } }
}

export interface Act {
  key: string
  icon: WIcon
  to: string
  /** Главное действие: белый круг. */
  main: boolean
}

/** Быстрые действия сцены, пока доступ есть: продлить, подключить, пополнить, подарить. Выключенный раздел
 * пропадает. renewTo: куда ведёт продление (свой тариф или все тарифы). */
export function liveActs(me: MeResponse, renewTo: string): Act[] {
  const out: Act[] = [
    { key: me.sub?.trial ? 'app.home_buy' : 'app.home_renew', icon: 'renew', to: renewTo, main: true },
    { key: 'app.home_connect', icon: 'plug', to: '/connect', main: false },
  ]
  if (featureOn(me.features, 'balance')) out.push({ key: 'app.home_topup', icon: 'plus', to: '/topup', main: false })
  if (featureOn(me.features, 'gifts')) out.push({ key: 'app.wallet_gift', icon: 'gift', to: '/gift', main: false })
  return out
}

/** Кнопки сцены без доступа: главное действие модели большой кнопкой и тихая ссылка под ней. Без второго
 * действия ссылка ведёт к тарифам, если главное не туда же. */
export function ctaOf(me: MeResponse): { main: HomeAction; second: HomeAction | null } {
  const [first, ...rest] = homeActions(me)
  const main = first ?? { kind: 'buy', main: true, to: '/buy', key: 'app.home_buy' }
  const second = rest[0] ?? (main.to === '/buy' ? null : { kind: 'buy', main: false, to: '/buy', key: 'app.home_plans' })
  return { main, second }
}
