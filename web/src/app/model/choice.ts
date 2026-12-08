// Выбор тарифа и срока на экранах покупки, пробного и подарка: одна функция для всех видов. Цену срока за месяц
// и выгоду к самому короткому сроку считает ядро (поля per_month и saving у срока), вид их только показывает.
import type { PeriodView, SubView, TariffView } from '../../lib/types.gen'

export interface Choice {
  tariff: TariffView
  period: PeriodView
}

/** Самый короткий срок тарифа. */
export function shortestPeriod(periods: PeriodView[]): PeriodView | undefined {
  return periods.reduce<PeriodView | undefined>((a, p) => (a && a.days <= p.days ? a : p), undefined)
}

/** Выбор по умолчанию. Тариф из адреса, иначе свой тариф подписки (не пробной), иначе первый в списке. Срок из
 * адреса, если он есть у тарифа, иначе самый короткий: при смене тарифа срок сохраняется, где можно. Тариф без
 * сроков не выбирается; тарифов со сроками нет: null. Подарок и пробный передают sub = null: своего тарифа там нет. */
export function buyChoice(tariffs: TariffView[], sub: SubView | null, tariffId: number, days: number): Choice | null {
  const list = tariffs.filter((x) => x.periods.length > 0)
  const own = sub && !sub.trial ? list.find((x) => x.id === sub.tariff_id) : undefined
  const tariff = list.find((x) => x.id === tariffId) ?? own ?? list[0]
  const period = tariff && (tariff.periods.find((p) => p.days === days) ?? shortestPeriod(tariff.periods))
  return tariff && period ? { tariff, period } : null
}

/** Наибольшая выгода среди сроков тарифа, целые проценты от ядра: подпись «скидка до N%». */
export function bestSaving(tariff: TariffView): number {
  return Math.max(0, ...tariff.periods.map((p) => p.saving))
}
