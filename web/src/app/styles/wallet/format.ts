// Подписи «Кошелька»: дата словами, сумма с отдельным знаком валюты, значок операции.
import { amount, type Translate } from '../../../lib/texts'
import type { WIcon } from './icons'

/** Число и месяц словами: «30 декабря». */
export function dayMonth(iso: string, lang: string): string {
  return new Intl.DateTimeFormat(lang, { day: 'numeric', month: 'long' }).format(new Date(iso))
}

/** Сумма по тексту app.money, разобранная на число и то, что стоит до и после него: знак валюты мельче. */
export function moneyParts(t: Translate, kop: number, lang: string): { before: string; num: string; after: string } {
  const mark = '\u0001'
  const whole = t('app.money', { amount: mark })
  const at = whole.indexOf(mark)
  const num = amount(kop, lang)
  if (at < 0) return { before: '', num, after: '' }
  return { before: whole.slice(0, at), num, after: whole.slice(at + mark.length) }
}

const OPS: Record<string, WIcon> = {
  topup: 'plus',
  buy: 'renew',
  promo: 'ticket',
  referral: 'users',
  refund: 'wallet',
  withdraw: 'coin',
  admin: 'wallet',
  import: 'history',
}

/** Значок строки истории по причине движения. */
export function opIcon(reason: string): WIcon {
  return OPS[reason] ?? 'wallet'
}

/** Текст по ключу, где одно подставленное значение выделяется разметкой: части до него, оно само и после. */
export function marked(t: Translate, key: string, params: Record<string, string | number>, mark: string): { before: string; mid: string; after: string } {
  const at = '\u0001'
  const whole = t(key, { ...params, [mark]: at })
  const i = whole.indexOf(at)
  if (i < 0) return { before: whole, mid: '', after: '' }
  return { before: whole.slice(0, i), mid: String(params[mark] ?? ''), after: whole.slice(i + at.length) }
}
