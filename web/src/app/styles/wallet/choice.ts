// Выбор тарифа и срока на экране «Кошелька»: выбранный, иначе свой тариф абонента, иначе первый; срок
// выбранный, иначе самый короткий у тарифа.
import type { PeriodView, TariffView } from '../../../lib/types.gen'
import { shortestPeriod } from '../../model/period'

export function choiceOf(list: TariffView[], tariffId: number, days: number, own?: number): { tr?: TariffView; p: PeriodView | null } {
  const tr = list.find((x) => x.id === tariffId) ?? list.find((x) => x.id === own) ?? list[0]
  const p = tr?.periods.find((x) => x.days === days) ?? (tr ? shortestPeriod(tr.periods) : null)
  return { tr, p }
}
