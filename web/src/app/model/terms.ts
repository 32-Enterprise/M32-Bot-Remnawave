// Сроки тарифа для выбора: цена за месяц и выгода длинного срока к самому короткому. Месяц здесь 30 дней.
import type { PeriodView, TariffView } from '../../lib/types.gen'

/** Цена срока за 30 дней для подписи, копейки, округлённые до целого рубля. */
export function perMonth(p: PeriodView): number {
  return Math.round(month(p) / 100) * 100
}

const month = (p: PeriodView) => (p.price * 30) / p.days

/** Самый короткий срок тарифа: от него считается выгода. */
export function basePeriod(periods: PeriodView[]): PeriodView | undefined {
  return periods.reduce<PeriodView | undefined>((a, p) => (a && a.days <= p.days ? a : p), undefined)
}

/** Выгода срока в целых процентах к цене месяца самого короткого срока; 0, если выгоды нет. */
export function saving(p: PeriodView, periods: PeriodView[]): number {
  const base = basePeriod(periods)
  if (!base || base.days === p.days) return 0
  const pct = Math.round((1 - month(p) / month(base)) * 100)
  return Math.max(pct, 0)
}

/** Наибольшая выгода среди сроков тарифа, проценты. */
export function bestSaving(periods: PeriodView[]): number {
  return Math.max(0, ...periods.map((p) => saving(p, periods)))
}

/** Выбор тарифа и срока: заданный (из адреса или нажатием), иначе тариф подписки, иначе средний из трёх и больше
 * (первый, если их меньше). Срок, которого у тарифа нет, заменяется самым коротким. Тарифов нет: null. */
export function pickOf(list: TariffView[], tariff: number, days: number, current: number): { tariff: TariffView; days: number } | null {
  const tr = list.find((x) => x.id === tariff) ?? list.find((x) => x.id === current) ?? list[list.length >= 3 ? 1 : 0]
  if (!tr) return null
  const d = tr.periods.some((p) => p.days === days) ? days : (basePeriod(tr.periods)?.days ?? 0)
  return { tariff: tr, days: d }
}
