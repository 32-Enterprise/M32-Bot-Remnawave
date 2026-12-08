import { plural } from '../lib/texts'
import type { AdminUserRow } from '../lib/types.gen'
import { rub } from './format'
import { shortDay } from './overviewView'
import type { Tone } from './ui/Pill.svelte'

// Список абонентов для экрана: виды вкладками, строка с состоянием и сроком. Что значит «подписка», решает ядро
// (status), здесь подписи и сколько дней до срока по календарю браузера.

/** Сохранённые виды списка: фильтр /api/admin/users и подпись вкладки. */
export const views: { id: string; title: string }[] = [
  { id: '', title: 'Все' },
  { id: 'active', title: 'Активные' },
  { id: 'trial', title: 'Пробные' },
  { id: 'expired', title: 'Истекли' },
  { id: 'none', title: 'Без подписки' },
  { id: 'banned', title: 'Забанены' },
]

/** Срок подходит к концу: столько дней и меньше подписка отмечается «Истекает». */
export const SOON_DAYS = 3

const DAY = 86_400_000
const two = (n: number) => String(n).padStart(2, '0')
const dayOf = (d: Date) => `${d.getFullYear()}-${two(d.getMonth() + 1)}-${two(d.getDate())}`
const midnight = (d: Date) => new Date(d.getFullYear(), d.getMonth(), d.getDate()).getTime()

/** Сколько календарных дней до срока: 0 сегодня, 1 завтра, меньше нуля срок прошёл. */
export function daysTo(iso: string, now: Date): number {
  return Math.round((midnight(new Date(iso)) - midnight(now)) / DAY)
}

const days = (n: number) => `${n} ${plural(n, ['день', 'дня', 'дней'])}`

/** Сколько осталось коротко для списка: «завтра», «12 дн», «9 дн назад». */
export function relShort(n: number): string {
  if (n === 0) return 'сегодня'
  if (n === 1) return 'завтра'
  if (n === -1) return 'вчера'
  return n > 0 ? `${n} дн` : `${-n} дн назад`
}

/** Сколько осталось словами для карточки: «ещё 403 дня», «кончилась 3 дня назад». */
export function relLong(n: number): string {
  if (n === 0) return 'кончается сегодня'
  if (n === 1) return 'кончается завтра'
  return n > 0 ? `ещё ${days(n)}` : `кончилась ${days(-n)} назад`
}

/** «14 янв» в этом году, «14 янв 2028» в другом. */
export function shortDate(iso: string, now: Date): string {
  const d = new Date(iso)
  return shortDay(dayOf(d), d.getFullYear() !== now.getFullYear())
}

/** Буква для кружка рядом с именем и номер его цвета: у одного абонента всегда один цвет. */
export function initialOf(name: string, id: number): { letter: string; hue: number } {
  const letter = name.replace(/^[@\s]+/, '').charAt(0) || '?'
  return { letter, hue: Math.abs(id) % 4 }
}

/** Имя абонента: ник, Telegram ID или почта. */
export function nameOf(u: { id: number; username: string; tg_id: number; email: string }): string {
  return u.username ? '@' + u.username : u.tg_id ? 'id' + u.tg_id : u.email || 'абонент ' + u.id
}

/** Состояние подписки словом и цветом: бан опасным, скорый конец предупреждением, пробная ссылкой. */
export function statusOf(status: string, banned: boolean, left: number | null): { text: string; tone: Tone } {
  if (banned) return { text: 'Бан', tone: 'danger' }
  if (status === 'active') return left !== null && left >= 0 && left <= SOON_DAYS ? { text: 'Истекает', tone: 'warn' } : { text: 'Активна', tone: 'ok' }
  if (status === 'trial') return { text: 'Пробная', tone: 'info' }
  if (status === 'expired') return { text: 'Истекла', tone: 'muted' }
  return { text: 'Нет подписки', tone: 'muted' }
}

// rowView это строка списка в виде, готовом для экрана.
export function rowView(r: AdminUserRow, now = new Date()) {
  const name = nameOf(r)
  const left = r.expires_at ? daysTo(r.expires_at, now) : null
  const st = statusOf(r.status, r.banned, left)
  return {
    id: r.id,
    name,
    initial: initialOf(name, r.id),
    // Под именем то, по чему абонента ищут ещё: Telegram ID у ника, почта у входа по почте.
    hint: r.username && r.tg_id ? String(r.tg_id) : r.username || r.tg_id ? r.email : '',
    status: st.text,
    tone: st.tone,
    banned: r.banned,
    till: r.expires_at ? shortDate(r.expires_at, now) : '',
    rel: left === null ? '' : relShort(left),
    soon: st.tone === 'warn',
    balance: rub(r.balance),
    zero: r.balance === 0,
  }
}

export type UserRow = ReturnType<typeof rowView>
