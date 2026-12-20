// Что рисует вид «Свет» по данным абонента: тон циферблата и пилюли состояния, дата словами, сумма крупно,
// точки тарифа. Только подача: что можно сделать, решает app/model.
import { amount, type Translate } from '../../../lib/texts'
import type { HistoryItem, MeResponse } from '../../../lib/types.gen'
import { homeKind, termShare } from '../../model/home'
import { supportOn } from '../../model/sections'

/** Тон состояния: ok подписка идёт, warn скоро кончится или мягкий доступ, danger кончилась, idle подписки нет. */
export type Tone = 'ok' | 'warn' | 'danger' | 'idle'

export interface Status {
  key: string
  tone: Tone
}

/** Пилюля под циферблатом: подпись и тон. Скоро кончится отличается и подписью, не только цветом. */
export function statusOf(me: MeResponse): Status {
  const s = me.sub
  if (!s) return { key: 'app.aura_status_none', tone: 'idle' }
  if (s.state === 'expired') return { key: 'app.home_status_expired', tone: 'danger' }
  if (s.state === 'grace') return { key: 'app.home_status_grace', tone: 'warn' }
  if (homeKind(me) === 'ending') return { key: 'app.aura_status_ending', tone: 'warn' }
  return { key: s.trial || s.state === 'trial' ? 'app.home_status_trial' : 'app.home_status_active', tone: 'ok' }
}

/** Доля дуги циферблата: ближайшие 30 дней срока; без живой подписки дуги нет. */
export function dialShare(me: MeResponse): number {
  const s = me.sub
  return s && s.state !== 'expired' ? termShare(s.days_left) : 0
}

/** День и месяц словами по языку абонента: «30 декабря». */
export function dayMonth(iso: string, lang: string): string {
  return new Intl.DateTimeFormat(lang, { day: 'numeric', month: 'long' }).format(new Date(iso))
}

/** Время словами по языку абонента: «14:05». */
export function clock(iso: string, lang: string): string {
  return new Intl.DateTimeFormat(lang, { hour: '2-digit', minute: '2-digit' }).format(new Date(iso))
}

/** Движения выписки по дням в том же порядке: подпись дня и его строки. */
export function byDay(items: HistoryItem[], lang: string): { key: string; label: string; items: HistoryItem[] }[] {
  const out: { key: string; label: string; items: HistoryItem[] }[] = []
  for (const it of items) {
    const d = new Date(it.created_at)
    const key = `${d.getFullYear()}-${d.getMonth()}-${d.getDate()}`
    const last = out.at(-1)
    if (last?.key === key) last.items.push(it)
    else out.push({ key, label: dayMonth(it.created_at, lang), items: [it] })
  }
  return out
}

/** Сумма для крупной цифры: число отдельно от знака валюты из текста app.money. */
export function moneyParts(t: Translate, kop: number, lang: string): { value: string; unit: string } {
  return { value: amount(kop, lang), unit: t('app.money', { amount: '' }).trim() }
}

/** Число для крупной цифры отдельно от слова из текста с {n|…}: «3» и «устройства». Владелец поставил число
 * не в начало: текст целиком, без крупной цифры. */
export function countParts(t: Translate, key: string, n: number): { value: string; unit: string } {
  const s = t(key, { n })
  const v = String(n)
  return s.startsWith(`${v} `) ? { value: v, unit: s.slice(v.length + 1) } : { value: '', unit: s }
}

/** Первая буква имени для круга аватара. */
export function initial(name: string): string {
  return (name.replace(/^@/, '').trim()[0] ?? '?').toUpperCase()
}

/** Точки значка тарифа по числу устройств: [x, y, r] в квадрате 24. Без лимита и от 10 устройств две строки по пять. */
export function planDots(devices: number): [number, number, number][] {
  const row = (n: number, y: number, r: number, step: number): [number, number, number][] =>
    Array.from({ length: n }, (_, i) => [12 + (i - (n - 1) / 2) * step, y, r])
  const n = devices <= 0 || devices > 10 ? 10 : devices
  if (n === 5) return [[6.5, 6.5, 2.3], [17.5, 6.5, 2.3], [12, 12, 2.3], [6.5, 17.5, 2.3], [17.5, 17.5, 2.3]]
  if (n <= 3) return row(n, 12, n === 1 ? 3 : n === 2 ? 2.6 : 2.3, n === 2 ? 8 : 6)
  const top = Math.ceil(n / 2)
  const r = n <= 6 ? 2.2 : 1.8
  const step = n <= 6 ? 7 : 4.2
  return [...row(top, 8.5, r, step), ...row(n - top, 15.5, r, step)]
}

/** Действие кругом под циферблатом: что делает, подпись, значок и куда ведёт. lead: главное, залито цветом бренда. */
export interface Orb {
  kind: 'connect' | 'renew' | 'buy' | 'topup' | 'gift' | 'support'
  key: string
  to: string
  lead: boolean
}

/** Круги действий главной с подпиской, не больше четырёх. Первый и залитый: главное действие модели (подключить,
 * а у кончившейся продлить или купить). Дальше продление, пополнение и подарок, у кончившейся поддержка;
 * выключенных разделов нет. */
export function orbsOf(me: MeResponse, main: { kind: string; to: string; key: string } | undefined): Orb[] {
  const s = me.sub
  if (!s || !main) return []
  const on = (f: string) => me.features.includes(f)
  const live = s.state !== 'expired'
  const out: Orb[] = []
  const add = (o: Orb, ok = true) => ok && !out.some((x) => x.kind === o.kind) && out.push(o)
  const kind = main.kind === 'connect' ? 'connect' : main.kind === 'renew' ? 'renew' : 'buy'
  add({ kind, key: main.key, to: main.to, lead: true })
  add({ kind: s.trial ? 'buy' : 'renew', key: s.trial ? 'app.home_buy' : 'app.home_renew', to: '/buy', lead: false }, live)
  add({ kind: 'connect', key: 'app.home_connect', to: '/connect', lead: false }, live)
  add({ kind: 'topup', key: 'app.home_topup', to: '/topup', lead: false }, on('balance'))
  add({ kind: 'gift', key: 'app.aura_gift', to: '/gift', lead: false }, on('gifts'))
  add({ kind: 'support', key: 'app.tile_support', to: '', lead: false }, !live && supportOn(me))
  return out.slice(0, 4)
}

/** Третья плитка главной: автоплатёж с картой, автопродление с баланса, продление с ценой или покупка для пробной.
 * Запланировано ли продление и чем спишут, говорит сервер: в мягком доступе с баланса уже не продлить. */
export type RenewTile = 'autopay' | 'autorenew' | 'renew' | 'buy'

export function renewTile(me: MeResponse): RenewTile {
  const s = me.sub
  if (!s || s.trial || s.imported) return 'buy'
  if (s.renew_at) return s.renew_autopay ? 'autopay' : 'autorenew'
  return 'renew'
}

/** Срок словами: целые годы по 365 дней годами, целые месяцы по 30 дней месяцами («3 месяца»), остальное днями. */
export function termText(t: Translate, days: number): string {
  if (days > 0 && days % 365 === 0) return t('app.aura_years', { n: days / 365 })
  return days > 0 && days % 30 === 0 ? t('app.aura_months', { n: days / 30 }) : t('app.buy_days', { days })
}
