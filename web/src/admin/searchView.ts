import type { AdminMe, AdminSearch, AdminSetting } from '../lib/types.gen'
import { dt, rub } from './format'
import { payStatus, subStatusTitle } from './labels'
import { can, items, place, sectionOf, type Item } from './menu'
import { fold, placeOf, serviceKey } from './settingsView'
import type { IconName } from './ui/icons'
import { initialOf } from './usersView'

// Поиск по всей админке: абонентов, платежи, промокоды и кампании ищет сервер (/api/admin/search, по правам),
// настройки и действия ищутся здесь же на странице по реестру настроек и списку действий.

export type Kind = 'users' | 'payments' | 'promos' | 'campaigns' | 'settings' | 'actions'

export const KINDS: { kind: Kind; title: string }[] = [
  { kind: 'users', title: 'Абоненты' },
  { kind: 'payments', title: 'Платежи' },
  { kind: 'promos', title: 'Промокоды' },
  { kind: 'campaigns', title: 'Кампании' },
  { kind: 'settings', title: 'Настройки' },
  { kind: 'actions', title: 'Действия' },
]

/** Больше стольких в группе не показывается: столько же отдаёт сервер. */
export const PER_GROUP = 8

export interface Hit {
  kind: Kind
  key: string
  title: string
  hint: string
  side: string // справа: путь в админке, состояние или дата
  href: string // что открывает Enter
  icon?: IconName
  av?: { letter: string; hue: number }
  tone?: 'warn' | 'danger'
  mono?: boolean // код или ключ моноширинным
  details: [string, string][] // подробности справа от списка
}

export interface Group {
  kind: Kind
  title: string
  hits: Hit[]
}

/** Путь экрана в админке для подписи: «Деньги / Кассы», у «Настроек» и одиночных разделов одно слово. */
export function pathOf(it: Item): string {
  const s = sectionOf(it)
  return s && s.title !== it.title ? `${s.title} / ${it.title}` : it.title
}

const itemOf = (id: string) => items.find((i) => i.id === id)!

const until = (iso: string | null) => (iso ? dt(iso) : '')

function userHits(r: AdminSearch): Hit[] {
  return (r.users ?? []).map((u) => {
    const name = u.username ? '@' + u.username : u.email || `ID ${u.tg_id || u.id}`
    const status = u.banned ? 'забанен' : (subStatusTitle[u.status] ?? u.status)
    const side = u.banned || !u.expires_at || u.status === 'none' ? status : `${status}, до ${until(u.expires_at)}`
    return {
      kind: 'users',
      key: `u${u.id}`,
      title: name,
      hint: u.tg_id ? `ID ${u.tg_id}` : u.email,
      side,
      href: place('users', String(u.id)),
      av: initialOf(name, u.id),
      tone: u.banned ? 'danger' : undefined,
      details: [
        ['Подписка', status],
        ['До', until(u.expires_at) || '-'],
        ['Баланс', rub(u.balance)],
        ['С нами с', until(u.created_at)],
      ],
    }
  })
}

function paymentHits(r: AdminSearch): Hit[] {
  return (r.payments ?? []).map((p) => {
    const who = p.username ? '@' + p.username : `абонент ${p.user_id}`
    const gw = p.gateway_title || p.gateway
    return {
      kind: 'payments',
      key: `p${p.id}`,
      title: rub(p.amount),
      hint: `${who}, ${gw}, номер ${p.id}`,
      side: dt(p.created_at),
      href: place('payments', String(p.id)),
      icon: p.status === 'failed' ? 'alert' : 'rub',
      tone: p.status === 'failed' ? 'danger' : p.status === 'pending' || p.status === 'review' ? 'warn' : undefined,
      details: [
        ['Статус', payStatus[p.status] ?? p.status],
        ['Касса', gw],
        ['Абонент', who],
        ['Создан', dt(p.created_at)],
        ['Оплачен', p.paid_at ? dt(p.paid_at) : '-'],
      ],
    }
  })
}

function promoHits(r: AdminSearch): Hit[] {
  return (r.promos ?? []).map((p) => {
    const gives = p.kind === 'days' ? `${p.value} дн.` : rub(p.value)
    const uses = p.max_uses > 0 ? `${p.uses} из ${p.max_uses}` : `${p.uses}, без лимита`
    return {
      kind: 'promos',
      key: `pr${p.id}`,
      title: p.code,
      hint: `${gives}, активаций ${uses}${p.active ? '' : ', выключен'}`,
      side: pathOf(itemOf('promos')),
      href: place('promos', String(p.id)),
      icon: 'ticket',
      mono: true,
      details: [
        ['Даёт', gives],
        ['Активации', uses],
        ['До', until(p.expires_at) || 'без срока'],
        ['Кому', p.new_only ? 'только новым' : 'всем'],
      ],
    }
  })
}

function campaignHits(r: AdminSearch): Hit[] {
  return (r.campaigns ?? []).map((c) => ({
    kind: 'campaigns',
    key: `c${c.id}`,
    title: c.name,
    hint: c.code + (c.active ? '' : ', выключена'),
    side: pathOf(itemOf('campaigns')),
    href: place('campaigns', String(c.id)),
    icon: 'link',
    details: [
      ['Метка', c.code],
      ['Доля партнёра', `${c.partner_percent} %`],
      ['Создана', dt(c.created_at)],
    ],
  }))
}

/** Результаты сервера группами в порядке видов. Вида без права сервер не отдаёт, его группы нет. */
export function serverGroups(r: AdminSearch): Group[] {
  const all: [Kind, Hit[]][] = [
    ['users', userHits(r)],
    ['payments', paymentHits(r)],
    ['promos', promoHits(r)],
    ['campaigns', campaignHits(r)],
  ]
  return all.map(([kind, hits]) => ({ kind, title: titleOf(kind), hits: hits.slice(0, PER_GROUP) })).filter((g) => g.hits.length > 0)
}

function titleOf(kind: Kind): string {
  return KINDS.find((k) => k.kind === kind)!.title
}

/** Текст запроса для поиска на странице: без @ и # (они только для сервера), строчными. */
export function plainQuery(q: string): string {
  return q.trim().toLowerCase()
}

// Экран, где настраивается ключ со своим экраном (settings.Screen*): имя экрана в screens.ts.
const SETTING_SCREENS: Record<string, string> = {
  miniapp: 'brand',
  design: 'design',
  brand: 'brand',
  gateways: 'gateways',
  notify: 'notifications',
  maintenance: 'maintenance',
}

/** Настройки под запрос: по ключу и описанию, кроме служебных. Ключ со своим экраном ведёт на экран. */
export function settingHits(list: AdminSetting[], query: string): Hit[] {
  const q = plainQuery(query)
  if (!q || q.startsWith('@') || q.startsWith('#')) return []
  const f = fold(q)
  const out: Hit[] = []
  for (const s of list) {
    if (serviceKey(s)) continue
    if (!fold(s.key).includes(f) && !fold(s.desc).includes(f)) continue
    const screen = SETTING_SCREENS[s.screen]
    const it = itemOf(screen ?? 'settings')
    out.push({
      kind: 'settings',
      key: `s${s.key}`,
      title: s.desc || s.key,
      hint: s.key,
      side: screen ? pathOf(it) : `${it.title} / ${placeOf(s).task}`,
      href: screen ? place(screen) : place('settings', s.key),
      icon: 'sliders',
      details: [
        ['Ключ', s.key],
        ['Значение', s.secret ? (s.value ? 'задано' : 'не задано') : s.value || '-'],
      ],
    })
    if (out.length === PER_GROUP) break
  }
  return out
}

interface Action {
  key: string
  title: string
  words: string // по чему ещё находится
  perm: string
  icon: IconName
  user?: boolean // делается в карточке абонента
  screen?: string // иначе на экране
}

const ACTIONS: Action[] = [
  { key: 'days', title: 'Выдать дни', words: 'подписка продлить бесплатно', perm: 'grant', icon: 'cal', user: true },
  { key: 'balance', title: 'Начислить на баланс', words: 'деньги пополнить списать', perm: 'grant', icon: 'coinp', user: true },
  { key: 'message', title: 'Написать абоненту', words: 'сообщение поддержка', perm: 'support', icon: 'chat', user: true },
  { key: 'broadcast', title: 'Рассылка', words: 'новая рассылка сообщение всем', perm: 'broadcast', icon: 'send', screen: 'broadcasts' },
  { key: 'promo', title: 'Новый промокод', words: 'промокод скидка код', perm: 'promo', icon: 'ticket', screen: 'promos' },
  { key: 'maintenance', title: 'Техработы', words: 'включить выключить обслуживание', perm: 'owner', icon: 'wrench', screen: 'maintenance' },
]

/** Действия и разделы под запрос по правам. Пустой запрос: все действия. Действие с абонентом открывает карточку
 * первого найденного абонента, без абонента ведёт в список абонентов. */
export function actionHits(me: AdminMe, query: string, user?: Hit): Hit[] {
  const q = plainQuery(query)
  if (q.startsWith('#')) return []
  const words = q.replace(/^@/, '')
  const out: Hit[] = []
  for (const a of ACTIONS) {
    if (!can(me, a.perm) || (a.user && !can(me, 'users'))) continue
    const match = !words || `${a.title} ${a.words}`.toLowerCase().includes(words)
    if (!match && !(a.user && user)) continue
    const forUser = a.user && user
    const target = forUser ? user.href : place(a.screen ?? 'users')
    out.push({
      kind: 'actions',
      key: `a${a.key}`,
      title: a.title,
      hint: forUser ? user.title : a.user ? 'выберите абонента' : pathOf(itemOf(a.screen!)),
      side: '',
      href: target,
      icon: a.icon,
      details: [],
    })
  }
  if (words && !q.startsWith('@')) {
    for (const it of items) {
      if (!can(me, it.perm) || !pathOf(it).toLowerCase().includes(words)) continue
      const icon = sectionOf(it)?.icon ?? 'sliders'
      out.push({ kind: 'actions', key: `i${it.id}`, title: it.title, hint: 'раздел', side: pathOf(it), href: '#/' + it.path, icon, details: [] })
    }
  }
  return out.slice(0, PER_GROUP)
}

/** Все группы поиска: найденное сервером, настройки и действия (с первым найденным абонентом). */
export function searchGroups(me: AdminMe, query: string, server: AdminSearch | null, settings: AdminSetting[]): Group[] {
  const groups = server ? serverGroups(server) : []
  const user = groups.find((g) => g.kind === 'users')?.hits[0]
  const local: Group[] = [
    { kind: 'settings', title: titleOf('settings'), hits: settingHits(settings, query) },
    { kind: 'actions', title: user ? `Действия с ${user.title}` : titleOf('actions'), hits: actionHits(me, query, user) },
  ]
  return [...groups, ...local.filter((g) => g.hits.length > 0)]
}

/** Разделы поиска для Tab: «Всё» и виды, где что-то нашлось, с числом. */
export function scopesOf(groups: Group[]): { kind: Kind | 'all'; title: string; count: number }[] {
  const total = groups.reduce((n, g) => n + g.hits.length, 0)
  return [{ kind: 'all', title: 'Всё', count: total }, ...groups.map((g) => ({ kind: g.kind, title: titleOf(g.kind), count: g.hits.length }))]
}

/** Номер выбранной строки после шага по стрелке: по кругу. */
export function step(i: number, delta: number, total: number): number {
  if (total === 0) return 0
  return (((i + delta) % total) + total) % total
}

/** Части текста с отмеченным запросом: [{ t, m }], m это совпадение. */
export function marks(text: string, query: string): { t: string; m: boolean }[] {
  const q = plainQuery(query).replace(/^[@#]/, '')
  if (!q) return [{ t: text, m: false }]
  const out: { t: string; m: boolean }[] = []
  const low = text.toLowerCase()
  let from = 0
  for (let at = low.indexOf(q); at !== -1; at = low.indexOf(q, at + q.length)) {
    if (at > from) out.push({ t: text.slice(from, at), m: false })
    out.push({ t: text.slice(at, at + q.length), m: true })
    from = at + q.length
  }
  if (from < text.length) out.push({ t: text.slice(from), m: false })
  return out
}
