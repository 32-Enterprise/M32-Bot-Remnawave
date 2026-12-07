// Главная по состоянию подписки: что показать и какое действие главное. Вид только рисует это.
import type { MeResponse, SubView } from '../../lib/types.gen'

/** active: подписка идёт; ending: скоро кончится (идут напоминания о продлении или мягкий доступ, решает сервер);
 * expired: кончилась; none: подписки нет. Загрузку вид показывает сам, пока главной нет. */
export type HomeKind = 'active' | 'ending' | 'expired' | 'none'

export function homeKind(me: MeResponse): HomeKind {
  const s = me.sub
  if (!s) return 'none'
  if (s.state === 'expired') return 'expired'
  return s.ending ? 'ending' : 'active'
}

/** Доступ есть: подписка идёт, в том числе пробная и мягкий доступ. */
export function isLive(sub: SubView | null): boolean {
  return !!sub && sub.state !== 'expired'
}

/** Полоса срока показывает ближайшие TERM_DAYS дней: деление на день, больше дней значит полная полоса. */
export const TERM_DAYS = 30

/** Доля полосы срока от 0 до 1. */
export function termShare(days: number): number {
  return Math.min(Math.max(days, 0), TERM_DAYS) / TERM_DAYS
}

/** До какого числа доступ: конец мягкого доступа или срок подписки. */
export function untilOf(sub: SubView): string {
  return sub.grace_until ?? sub.expires_at
}

/** connect: экран подключения; buy и renew: тарифы; trial: бесплатный пробный сразу; trial_paid: экран платного пробного. */
export type HomeActionKind = 'connect' | 'buy' | 'renew' | 'trial' | 'trial_paid'

export interface HomeAction {
  kind: HomeActionKind
  /** Главная кнопка экрана, остальные тише. */
  main: boolean
  /** Куда ведёт; у trial пусто: это действие на месте (startTrial). */
  to: string
  /** Текст кнопки. */
  key: string
  /** Цена платного пробного, копейки. */
  price?: number
}

/** Действия под героем главной по порядку. Подписка идёт: подключить. Кончилась: продлить (после пробной «Купить»).
 * Нет подписки: пробный бесплатный и платный, какие предлагает сервер, иначе «Купить». */
export function homeActions(me: MeResponse): HomeAction[] {
  const s = me.sub
  if (s && isLive(s)) return [{ kind: 'connect', main: true, to: '/connect', key: 'app.home_connect' }]
  if (s) return [s.trial ? { kind: 'buy', main: true, to: '/buy', key: 'app.home_buy' } : { kind: 'renew', main: true, to: '/buy', key: 'app.home_renew' }]
  if (!me.trial_available) return [{ kind: 'buy', main: true, to: '/buy', key: 'app.home_buy' }]
  const out: HomeAction[] = []
  const paid = me.paid_trial
  if (!paid || paid.free_too) out.push({ kind: 'trial', main: true, to: '', key: 'app.home_trial' })
  if (paid) out.push({ kind: 'trial_paid', main: !paid.free_too, to: '/trial', key: 'app.home_trial_paid', price: paid.price })
  return out
}

/** Что ещё на главной: доступ (трафик, устройства, ссылка) и полоса продления. Без подписки с пробным
 * только полоса тарифов «от». */
export function homeBlocks(me: MeResponse): { access: boolean; renew: boolean } {
  const live = isLive(me.sub)
  return { access: live, renew: live || (!me.sub && me.trial_available) }
}
