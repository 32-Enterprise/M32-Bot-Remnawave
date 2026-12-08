// Тариф и срок на одном экране покупки: что выбрано, когда адрес ничего не говорит, и выгода длинного срока.
import type { PeriodView, SubView, TariffView } from '../../lib/types.gen'

export interface Choice {
  tariff: TariffView
  period: PeriodView
}

/** Самый короткий срок тарифа. */
export function shortestPeriod(periods: PeriodView[]): PeriodView | undefined {
  return periods.reduce<PeriodView | undefined>((a, p) => (a && a.days <= p.days ? a : p), undefined)
}

/** Выбор на экране покупки. Тариф из адреса, иначе свой тариф абонента (не пробный), иначе первый. Срок из адреса,
 * если он есть у тарифа, иначе самый короткий: при смене тарифа срок сохраняется, где можно. Тарифа со сроками
 * нет: null. */
export function buyChoice(tariffs: TariffView[], sub: SubView | null, tariffId: number, days: number): Choice | null {
  const own = sub && !sub.trial ? tariffs.find((x) => x.id === sub.tariff_id) : undefined
  const tariff = tariffs.find((x) => x.id === tariffId) ?? own ?? tariffs[0]
  const period = tariff && (tariff.periods.find((p) => p.days === days) ?? shortestPeriod(tariff.periods))
  return tariff && period ? { tariff, period } : null
}

export interface Deal {
  /** Цена за 30 дней этого срока, копейки, округлено до рубля. */
  perMonth: number
  /** Скидка к самому короткому сроку тарифа в целых процентах; 0 без скидки. */
  off: number
}

/** Сколько срок стоит за 30 дней и насколько он дешевле самого короткого срока того же тарифа. */
export function periodDeal(tariff: TariffView, p: PeriodView): Deal {
  const perMonth = Math.round((p.price * 30) / p.days / 100) * 100
  const base = shortestPeriod(tariff.periods)
  if (!base || base.days >= p.days || base.price <= 0) return { perMonth, off: 0 }
  const off = Math.round(100 - (p.price * base.days * 100) / (p.days * base.price))
  return { perMonth, off: Math.max(off, 0) }
}
