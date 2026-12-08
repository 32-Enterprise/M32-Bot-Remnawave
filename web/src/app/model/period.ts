// Сроки тарифа для выбора срока: цена за месяц и выгода против самого короткого срока. Общее для всех видов.
import type { PeriodView } from '../../lib/types.gen'

/** Самый короткий срок тарифа: от него считается выгода. */
export function shortestPeriod(periods: PeriodView[]): PeriodView | null {
  return periods.reduce<PeriodView | null>((a, p) => (a && a.days <= p.days ? a : p), null)
}

/** Цена срока за 30 дней, копейки, до целого рубля. */
export function perMonth(p: PeriodView): number {
  return Math.round((p.price * 30) / p.days / 100) * 100
}

/** Выгода срока против самого короткого, целые проценты; 0: выгоды нет или это он сам. */
export function saving(p: PeriodView, periods: PeriodView[]): number {
  const base = shortestPeriod(periods)
  if (!base || base.days >= p.days || base.price <= 0) return 0
  return Math.max(Math.round((1 - p.price / p.days / (base.price / base.days)) * 100), 0)
}
