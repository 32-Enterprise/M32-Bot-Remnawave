import type { AdminPromo } from '../lib/types.gen'
import { dt, rub } from './format'

// Форма промокода со всеми полями ядра. Правила (код, пределы активаций, деньги только с лимитом, тариф только
// у кода на дни) проверяет сервер, здесь только разбор полей ввода.
export interface PromoForm {
  id: number // 0 у нового
  version: string // версия кода при открытии формы: сервер по ней отказывает, если код успели изменить
  code: string
  kind: 'days' | 'money'
  days: string
  kop: number | null // сумма денежного кода в копейках
  tariffId: number // тариф для кода на дни, если у абонента нет подписки; 0 без тарифа
  maxUses: string // пусто или 0 значит без лимита
  newOnly: boolean
  until: string // ГГГГ-ММ-ДД, пусто значит бессрочно
  active: boolean
}

export interface PromoBody {
  version: string
  code: string
  kind: string
  value: number
  tariff_id: number
  max_uses: number
  new_only: boolean
  until: string // последний день ГГГГ-ММ-ДД, конец дня сервер считает по своему поясу; пусто без срока
  active: boolean
}

export function emptyPromo(): PromoForm {
  return { id: 0, version: '', code: '', kind: 'days', days: '7', kop: null, tariffId: 0, maxUses: '1', newOnly: false, until: '', active: true }
}


export function promoToForm(p: AdminPromo): PromoForm {
  const money = p.kind === 'money'
  return {
    id: p.id,
    version: p.version,
    code: p.code,
    kind: money ? 'money' : 'days',
    days: money ? '' : String(p.value),
    kop: money ? p.value : null,
    tariffId: p.tariff_id,
    maxUses: String(p.max_uses),
    newOnly: p.new_only,
    until: p.until,
    active: p.active,
  }
}

const whole = (s: string) => (/^\d{1,9}$/.test(s.trim()) ? Number(s.trim()) : null)

// formToPromo собирает тело запроса или говорит, какое поле не разобрано. Срок «до» включает весь этот день
// по поясу сервера: фронт отдаёт только дату.
export function formToPromo(f: PromoForm): { body: PromoBody | null; error: string } {
  const value = f.kind === 'days' ? whole(f.days) : f.kop
  if (value === null) return { body: null, error: f.kind === 'days' ? 'Дни: целое число' : 'Сумма в рублях, например 100 или 50,5' }
  const uses = f.maxUses.trim() === '' ? 0 : whole(f.maxUses)
  if (uses === null) return { body: null, error: 'Активаций: целое число, 0 без лимита' }
  if (f.until && !/^\d{4}-\d{2}-\d{2}$/.test(f.until)) return { body: null, error: 'Срок: дата' }
  return {
    body: {
      version: f.version,
      code: f.code.trim(),
      kind: f.kind,
      value,
      tariff_id: f.kind === 'days' ? f.tariffId : 0,
      max_uses: uses,
      new_only: f.newOnly,
      until: f.until,
      active: f.active,
    },
    error: '',
  }
}

// promoRow это строка таблицы промокодов. tariffs это названия тарифов по номеру.
export function promoRow(p: AdminPromo, tariffs: Record<number, string>) {
  return {
    id: p.id,
    code: p.code,
    gives: p.kind === 'days' ? `${p.value} дн.` : rub(p.value),
    tariff: p.tariff_id ? (tariffs[p.tariff_id] ?? `тариф ${p.tariff_id}`) : '—',
    uses: p.max_uses > 0 ? `${p.uses} из ${p.max_uses}` : `${p.uses}, без лимита`,
    who: p.new_only ? 'только новым' : 'всем',
    until: p.expires_at ? dt(p.expires_at) : 'без срока',
    active: p.active,
    link: p.link,
    promo: p,
  }
}

export type PromoRow = ReturnType<typeof promoRow>
