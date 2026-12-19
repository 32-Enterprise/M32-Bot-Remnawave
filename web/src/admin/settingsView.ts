import type { AdminGateLink, AdminSetting } from '../lib/types.gen'
import { settingView, type SettingView } from './configView'
import { rub } from './format'
import { items as menuItems, place } from './menu'
import type { IconName } from './ui/icons'

// «Настройки» одним списком: пять групп по задачам владельца, в группе ссылки на экраны со своими настройками
// и подгруппы строк. Ключ со своим экраном (settings.Screen*) свёрнут в ссылку на экран, а несколько таких
// ключей, которые владелец ищет здесь (разделы кабинета, выдача пробного, подарки, напоминания), стоят строкой
// со значением, ведущей на свой экран. Токен бота живёт в «Опасных действиях» группы «Система».

export type TaskId = 'money' | 'sales' | 'people' | 'look' | 'system'
export type Filter = '' | 'changed' | 'confirm' | 'restart'

interface LinkDef {
  id: string // экран в menu.ts
  title: string
  desc: string
  icon: IconName
}

interface TaskDef {
  id: TaskId
  title: string
  icon: IconName
  desc: string
  links: LinkDef[]
  subs: [string, string][] // подгруппа строк и её подпись
}

const link = (id: string, title: string, desc: string, icon: IconName): LinkDef => ({ id, title, desc, icon })

export const TASKS: TaskDef[] = [
  {
    id: 'money',
    title: 'Деньги',
    icon: 'rub',
    desc: 'Кассы, оплата, автоплатёж и продление с баланса',
    links: [link('gateways', 'Кассы', 'Способы оплаты, ключи, порядок и пределы сумм', 'rub')],
    subs: [
      ['pay', 'Оплата'],
      ['recurring', 'Автоплатёж и продление'],
    ],
  },
  {
    id: 'sales',
    title: 'Продажи и акции',
    icon: 'tag',
    desc: 'Пробный период, приглашения, подарки и докупки',
    links: [
      link('tariffs', 'Тарифы', 'Сроки, цены, лимиты и сквады панели', 'layers'),
      link('promos', 'Промокоды', 'Коды на дни и деньги, сроки и пределы', 'ticket'),
      link('campaigns', 'Кампании', 'Ссылки для рекламы и партнёров', 'link'),
    ],
    subs: [
      ['trial', 'Пробный период'],
      ['referral', 'Приглашения друзей'],
      ['gifts', 'Подарки и докупки'],
    ],
  },
  {
    id: 'people',
    title: 'Абоненты',
    icon: 'users',
    desc: 'Мягкий доступ, напоминания и документы',
    links: [],
    subs: [
      ['grace', 'Мягкий доступ после окончания'],
      ['remind', 'Напоминания и документы'],
    ],
  },
  {
    id: 'look',
    title: 'Бот и оформление',
    icon: 'chat',
    desc: 'Что видит абонент: Mini App, меню, цвет, тексты и разделы',
    links: [
      link('miniapp', 'Mini App', 'Режим бота, название, иконка, полный экран', 'phone'),
      link('design', 'Меню и кнопки бота', 'Раскладка, свои пункты, значки, экраны', 'layout'),
      link('palette', 'Цвет бренда', 'Для Mini App, кабинета и админки', 'drop'),
      link('texts', 'Тексты', 'Что пишут бот, кабинет и письма', 'doc'),
    ],
    subs: [
      ['features', 'Разделы кабинета'],
      ['support', 'Поддержка и подключение'],
    ],
  },
  {
    id: 'system',
    title: 'Система',
    icon: 'server',
    desc: 'Уведомления, команда, журнал, почта, панель и доступ',
    links: [
      link('notifications', 'Уведомления', 'Группа с темами: платежи, пробные, ошибки, сводка', 'bell'),
      link('team', 'Команда', 'Помощники, права и открытые сессии', 'users'),
      link('audit', 'Журнал действий', 'Кто из админов что сделал', 'list'),
      link('maintenance', 'Техработы', 'Абоненты видят текст, оплаты работают', 'wrench'),
      link('migrate', 'Перенос из другого бота', 'Пробный прогон и перенос после «Да»', 'move'),
    ],
    subs: [
      ['mail', 'Почта'],
      ['panel', 'Панель, доступ и бэкапы'],
      ['other', 'Другое'],
    ],
  },
]

// Экран-владелец ключа (settings.Screen*) и пункт меню, куда ведёт его строка. settings и пусто: правят здесь.
const OWNERS: Record<string, string> = {
  gateways: 'gateways',
  notify: 'notifications',
  design: 'design',
  brand: 'palette',
  miniapp: 'miniapp',
  maintenance: 'maintenance',
}

// Подгруппа по ключу, по началу ключа и по группе реестра. Незнакомая группа уходит в «Другое».
const BY_KEY: Record<string, string> = {
  'autorenew.days_before': 'recurring',
  'promo.days_max_uses': 'trial',
  'trial.enabled': 'trial',
  'gifts.enabled': 'gifts',
  'remind.days': 'remind',
  'support.contact': 'support',
  'connect.apps': 'support',
  'connect.other': 'support',
  'more.links': 'support',
  'lang.default': 'support',
  'bot.polling': 'panel',
}
const BY_PREFIX: [string, string][] = [
  ['addons.', 'gifts'],
  ['feature.', 'features'],
]
const BY_GROUP: Record<string, string> = {
  pay: 'pay',
  recurring: 'recurring',
  trial: 'trial',
  referral: 'referral',
  gifts: 'gifts',
  grace: 'grace',
  legal: 'remind',
  features: 'features',
  mail: 'mail',
  panel: 'panel',
  http: 'panel',
  backup: 'panel',
}

/** Ключ токена бота: меняется только в «Опасных действиях», строкой не показывается. */
export const TOKEN_KEY = 'bot.token'

/** Служебный ключ: его меняет само ядро (internal) или кнопки экрана «Первая настройка» (setup). В «Настройках»
 * и в поиске его нет. */
export const serviceKey = (s: AdminSetting) => s.group === 'internal' || s.screen === 'setup'

function subOf(s: AdminSetting): string {
  const pre = BY_PREFIX.find(([p]) => s.key.startsWith(p))
  return BY_KEY[s.key] ?? pre?.[1] ?? BY_GROUP[s.group] ?? 'other'
}

// Ключ чужого экрана, который стоит строкой в своей подгруппе, а не только внутри ссылки на экран.
const inline = (s: AdminSetting) => s.key in BY_KEY || BY_PREFIX.some(([p]) => s.key.startsWith(p))

const taskOfSub = new Map(TASKS.flatMap((t) => t.subs.map(([id]) => [id, t] as const)))

/** Место ключа в «Настройках»: группа задач и подгруппа, «Бот и оформление» и «Поддержка и подключение». */
export function placeOf(s: AdminSetting): { task: string; sub: string } {
  const sub = subOf(s)
  const t = taskOfSub.get(sub)!
  return { task: t.title, sub: t.subs.find(([id]) => id === sub)![1] }
}

// Поиск без регистра, ё как е, латиница как похожие русские буквы: «юкасса» находит «ЮKassa», «смтп» SMTP.
const LAT = 'abcdefghijklmnopqrstuvwxyz'
const CYR = 'абкдефгхижклмнопкрстуввхыз'

export function fold(s: string): string {
  let out = ''
  for (const ch of s.toLowerCase().replaceAll('ё', 'е')) {
    const i = LAT.indexOf(ch)
    out += i < 0 ? ch : CYR[i]
  }
  return out
}

/** Значение строки для показа: деньги в рублях, выбор подписью варианта, секрет без значения, пустое словом. */
export function shownValue(s: AdminSetting): { text: string; empty: boolean } {
  if (s.secret) return { text: s.value ? 'задан' : 'не задан', empty: !s.value }
  const choice = s.choices?.find((c) => c.value === s.value)
  if (choice) return { text: choice.label, empty: false }
  if (s.kind === 'bool') return { text: s.value === 'true' ? 'вкл' : 'выкл', empty: false }
  if (s.value === '') return { text: 'пусто', empty: true }
  if (s.kind === 'money') return { text: rub(Number(s.value)).replace(',00 ₽', ' ₽'), empty: false }
  return { text: s.value, empty: false }
}

export interface Row {
  s: SettingView
  value: { text: string; empty: boolean }
  go: { href: string; title: string } | null // ключ своего экрана: строка ведёт туда
}

export interface Link extends LinkDef {
  href: string
  keys: string[] // ключи экрана под поиском
}

export interface Sub {
  id: string
  title: string
  rows: Row[]
}

export interface Task {
  id: TaskId
  title: string
  icon: IconName
  desc: string
  links: Link[]
  subs: Sub[]
  count: number // строк и ссылок на виду
}

export interface SettingsPage {
  tasks: Task[]
  counts: Record<'all' | Exclude<Filter, ''>, number>
  token: AdminSetting | null
  danger: boolean // показывать ли «Опасные действия» под текущий поиск
}

const titleOf = (id: string) => menuItems.find((i) => i.id === id)?.title ?? id

// Настройка с условием «ключ=значение» действует только при таком значении выбора: в другом режиме её не видно.
// Несколько условий через «&» должны выполняться все.
function active(s: AdminSetting, values: Map<string, string>): boolean {
  if (!s.when) return true
  return s.when.split('&').every((cond) => {
    const [key, value] = cond.split('=')
    return values.get(key!) === value
  })
}

const flagged = (s: AdminSetting, f: Filter) => (f === 'changed' ? s.changed : f === 'confirm' ? s.confirm : f === 'restart' ? s.restart : true)

const DANGER_WORDS = fold('опасные действия токен бота bot.token ссылка входа в админку ворота')

/**
 * Экран «Настройки» под поиск (по подписи, описанию и ключу) и отметку (изменённые, через «Да», после перезапуска).
 * С отметкой видны только строки, ссылки на экраны нет. Служебные ключи и ключи другого режима не показываются.
 */
export function settingsPage(items: AdminSetting[], query = '', filter: Filter = ''): SettingsPage {
  const q = fold(query.trim())
  const hit = (...texts: string[]) => !q || texts.some((t) => fold(t).includes(q))
  const rows = new Map<string, Row[]>()
  const owned = new Map<string, AdminSetting[]>()
  const counts = { all: 0, changed: 0, confirm: 0, restart: 0 }
  let token: AdminSetting | null = null
  const values = new Map(items.map((s) => [s.key, s.value]))
  for (const s of items) {
    if (serviceKey(s) || !active(s, values)) continue
    if (s.key === TOKEN_KEY) {
      token = s
      continue
    }
    const owner = OWNERS[s.screen]
    if (owner && !inline(s)) {
      owned.set(owner, [...(owned.get(owner) ?? []), s])
      continue
    }
    counts.all++
    for (const f of ['changed', 'confirm', 'restart'] as const) if (flagged(s, f)) counts[f]++
    if (!flagged(s, filter) || !hit(s.key, s.desc)) continue
    const sub = subOf(s)
    const go = owner ? { href: place(owner), title: titleOf(owner) } : null
    rows.set(sub, [...(rows.get(sub) ?? []), { s: settingView(s), value: shownValue(s), go }])
  }
  const tasks = TASKS.map((t) => {
    counts.all += t.links.length
    const links = filter
      ? []
      : t.links.flatMap((l) => {
          const keys = (owned.get(l.id) ?? []).filter((s) => q && hit(s.key, s.desc)).map((s) => s.key)
          return hit(l.title, l.desc) || keys.length ? [{ ...l, href: place(l.id), keys }] : []
        })
    const subs = t.subs.flatMap(([id, title]) => (rows.get(id)?.length ? [{ id, title, rows: rows.get(id)! }] : []))
    return { ...t, links, subs, count: links.length + subs.reduce((a, s) => a + s.rows.length, 0) }
  })
  return { tasks, counts, token, danger: !filter && (!q || DANGER_WORDS.includes(q)) }
}

/** Что открыть по адресу #/settings/<arg>: группу задач, «Опасные действия» или строку ключа. */
export function targetOf(arg: string): { task: TaskId } | { danger: true } | { key: string } | null {
  if (!arg) return null
  if (arg === 'danger' || arg === TOKEN_KEY) return { danger: true }
  if (TASKS.some((t) => t.id === arg)) return { task: arg as TaskId }
  return { key: arg }
}

/** Что сказать после смены ссылки входа в админку. */
export function gateNote(g: AdminGateLink): string {
  return g.on
    ? 'Ссылка сменилась. Сохраните её: старая и вход по ней у остальных больше не работают'
    : 'Ворота выключены: админка открывается по обычному адресу'
}
