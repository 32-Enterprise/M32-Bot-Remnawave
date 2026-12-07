import type { AdminPromo } from '../lib/types.gen'
import { dt, rub } from './format'

// Форма промокода со всеми полями ядра. Правила (код, пределы активаций, деньги только с лимитом, тариф только
// у кода на дни) проверяет сервер, здесь только разбор полей ввода.
export interface PromoForm {
  id: number // 0 у нового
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
  code: string
  kind: string
  value: number
  tariff_id: number
  max_uses: number
  new_only: boolean
  expires_at: string | null
  active: boolean
}

export function emptyPromo(): PromoForm {
  return { id: 0, code: '', kind: 'days', days: '7', kop: null, tariffId: 0, maxUses: '1', newOnly: false, until: '', active: true }
}

function day(iso: string | null): string {
  if (!iso) return ''
  const d = new Date(iso)
  const p = (n: number) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${p(d.getMonth() + 1)}-${p(d.getDate())}`
}

export function promoToForm(p: AdminPromo): PromoForm {
  const money = p.kind === 'money'
  return {
    id: p.id,
    code: p.code,
    kind: money ? 'money' : 'days',
    days: money ? '' : String(p.value),
    kop: money ? p.value : null,
    tariffId: p.tariff_id,
    maxUses: String(p.max_uses),
    newOnly: p.new_only,
    until: day(p.expires_at),
    active: p.active,
  }
}

const whole = (s: string) => (/^\d{1,9}$/.test(s.trim()) ? Number(s.trim()) : null)

// formToPromo собирает тело запроса или говорит, какое поле не разобрано. Срок «до» включает весь этот день.
export function formToPromo(f: PromoForm): { body: PromoBody | null; error: string } {
  const value = f.kind === 'days' ? whole(f.days) : f.kop
  if (value === null) return { body: null, error: f.kind === 'days' ? 'Дни: целое число' : 'Сумма в рублях, например 100 или 50,5' }
  const uses = f.maxUses.trim() === '' ? 0 : whole(f.maxUses)
  if (uses === null) return { body: null, error: 'Активаций: целое число, 0 без лимита' }
  let expires: string | null = null
  if (f.until) {
    const end = new Date(`${f.until}T23:59:59`)
    if (Number.isNaN(end.getTime())) return { body: null, error: 'Срок: дата' }
    expires = end.toISOString()
  }
  return {
    body: {
      code: f.code.trim(),
      kind: f.kind,
      value,
      tariff_id: f.kind === 'days' ? f.tariffId : 0,
      max_uses: uses,
      new_only: f.newOnly,
      expires_at: expires,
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
