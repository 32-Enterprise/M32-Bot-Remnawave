// Продление на главной: тариф абонента и цена его короткого срока. Без подписки и у пробной «Купить» и цена «от»
// самого дешёвого срока. Пока тарифов нет, предложение без цены.
import type { Translate } from '../../lib/texts'
import type { PeriodView, SubView, TariffView } from '../../lib/types.gen'

export interface RenewOffer {
  /** «Купить» вместо «Продлить»: подписки нет или она пробная. */
  buying: boolean
  /** Свой тариф абонента, если он есть среди тарифов. */
  own: TariffView | undefined
  /** Срок, чья цена показывается: короткий своего тарифа или самый дешёвый из всех. */
  period: PeriodView | null
  /** Цена «от»: свой тариф не найден. */
  from: boolean
  /** Куда ведёт. */
  to: string
}

const cheapest = (ps: PeriodView[]) => ps.reduce<PeriodView | null>((a, p) => (a && a.price <= p.price ? a : p), null)
const shortest = (ps: PeriodView[]) => ps.reduce<PeriodView | null>((a, p) => (a && a.days <= p.days ? a : p), null)

export function renewOffer(sub: SubView | null, tariffs: TariffView[]): RenewOffer {
  const buying = !sub || sub.trial
  const own = buying ? undefined : tariffs.find((x) => x.id === sub?.tariff_id)
  const period = own ? shortest(own.periods) : cheapest(tariffs.flatMap((x) => x.periods))
  return { buying, own, period, from: !own, to: own ? `/buy/${own.id}` : '/buy' }
}

/** Подпись под «Продлить»: тариф и срок, без подписки «Тарифы», у пробной подсказка «Купить», иначе имя тарифа. */
export function renewNote(o: RenewOffer, sub: SubView | null, t: Translate): string {
  if (o.own && o.period) return `${o.own.name} · ${t('app.buy_days', { days: o.period.days })}`
  if (!sub) return t('app.home_plans')
  return sub.trial ? t('app.home_buy_hint') : sub.tariff
}
