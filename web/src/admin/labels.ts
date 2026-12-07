import type { AdminAudit } from '../lib/types.gen'
import { dt, rub } from './format'

// Подписи вместо кодов: статусы платежей, причины движения денег, действия журнала, виды заявок «Да»
// и подробности записей. Список действий приходит с сервера (поле actions в /api/admin/audit), тест сверяет,
// что у каждого есть подпись.

export const payStatus: Record<string, string> = {
  pending: 'ожидает',
  paid: 'оплачен',
  expired: 'истёк',
  refunded: 'возвращён',
  failed: 'ошибка',
}

export const ledgerReason: Record<string, string> = {
  topup: 'пополнение',
  buy: 'покупка',
  promo: 'промокод',
  referral: 'за приглашение',
  admin: 'правка админом',
  refund: 'возврат',
  import: 'перенос из старого бота',
}

// Виды заявок «Да»: по ним журнал пишет request:, approve: и reject:.
export const confirmKinds: Record<string, string> = {
  add_admin: 'новый помощник',
  bot_token: 'токен бота',
  broadcast_start: 'запуск рассылки',
  import: 'импорт из панели',
  import_bot: 'перенос из бота',
  login: 'вход в админку',
  maintenance_text: 'текст техработ',
  remove_admin: 'удаление помощника',
  secret: 'секрет',
  setting: 'настройка',
  tariff_save: 'цены тарифа',
  text_set: 'текст бота',
}

export const actionTitles: Record<string, string> = {
  'admin.allow_all': 'сброшен список адресов админки',
  'admin.gate.create': 'созданы ворота админки',
  'admin.gate.off': 'ворота админки выключены',
  'admin.gate.rotate': 'ссылка на админку сменена',
  'app.icon_reset': 'иконка приложения сброшена',
  'app.icon_set': 'иконка приложения изменена',
  'app.mode': 'режим Mini App переключён',
  'balance.adjust': 'правка баланса',
  'broadcast.cancel': 'рассылка отменена',
  'broadcast.create': 'рассылка создана',
  'broadcast.start': 'рассылка запущена',
  'campaign.save': 'кампания сохранена',
  'chat.bind': 'группа уведомлений привязана',
  'chat.check': 'проверка темы уведомлений',
  'chat.code': 'код привязки группы',
  'chat.topics': 'темы уведомлений пересозданы',
  'chat.unbind': 'группа уведомлений отвязана',
  'design.photo_reset': 'фото экрана убрано',
  'design.photo_set': 'фото экрана изменено',
  'devices.reset': 'сброшены устройства',
  'devices.reset.request': 'абонент попросил сбросить устройства',
  'import.bot': 'перенос из бота',
  'import.panel': 'импорт из панели',
  'link.revoke': 'перевыпущена ссылка',
  'link.revoke.request': 'абонент попросил новую ссылку',
  login: 'вход в админку',
  'maintenance.off': 'техработы выключены',
  'maintenance.on': 'техработы включены',
  'maintenance.text': 'текст техработ изменён',
  'owner.password': 'пароль владельца изменён',
  'payment.confirm': 'подтверждён платёж',
  'payment.refund': 'возврат платежа',
  'promo.save': 'промокод сохранён',
  'recurring.disable': 'отключение автоплатежа',
  'secret.set': 'секрет изменён',
  'session.close': 'закрыта сессия',
  'setting.set': 'настройка изменена',
  'sub.grant_days': 'выданы дни',
  'tariff.save': 'тариф сохранён',
  'text.reset': 'текст сброшен',
  'text.set': 'текст изменён',
  'user.ban': 'бан',
  'user.message': 'сообщение абоненту',
  'user.unban': 'разбан',
}

const prefixes: [string, string][] = [
  ['request:', 'запрос на «Да»'],
  ['approve:', 'подтверждено «Да»'],
  ['reject:', 'отклонено «Нет»'],
]

// actionTitle называет действие журнала по-человечески. Отказ denied:<проверка> подписывается по проверке
// или адресу API, неизвестное остаётся как есть.
export function actionTitle(action: string): string {
  const known = actionTitles[action]
  if (known) return known
  for (const [prefix, word] of prefixes) {
    if (action.startsWith(prefix)) return `${word}: ${confirmKinds[action.slice(prefix.length)] ?? action.slice(prefix.length)}`
  }
  if (action.startsWith('denied:')) return `отказ по праву: ${actionTitle(action.slice(7))}`
  return action
}

// hasTitle говорит, есть ли у действия своя подпись, а не код.
export function hasTitle(action: string): boolean {
  if (actionTitles[action]) return true
  const p = prefixes.find(([prefix]) => action.startsWith(prefix))
  return !!p && !!confirmKinds[action.slice(p[0].length)]
}

// Подписи подробностей записи журнала. Суммы в копейках показываются рублями.
const detailTitles: Record<string, string> = {
  action: 'действие',
  active: 'включён',
  admin: 'админ',
  amount: 'сумма',
  by: 'кто',
  bytes: 'размер, байт',
  chat: 'группа',
  code: 'код',
  comment: 'комментарий',
  count: 'количество',
  days: 'дней',
  email: 'почта',
  error: 'ошибка',
  file: 'файл',
  from: 'откуда',
  gateway: 'касса',
  id: 'номер',
  ip: 'адрес',
  key: 'настройка',
  kind: 'вид',
  lang: 'язык',
  len: 'длина',
  max: 'предел',
  max_uses: 'активаций',
  mime: 'тип',
  minutes: 'минут',
  new: 'стало',
  new_ip: 'новый адрес',
  new_only: 'только новым',
  old: 'было',
  on: 'включено',
  payment_id: 'платёж',
  reset: 'сброс',
  result: 'итог',
  screen: 'экран',
  segment: 'кому',
  sent: 'отправлено',
  skipped: 'пропущено',
  source: 'источник',
  stars: 'звёзд',
  subs: 'подписок',
  tariff: 'тариф',
  text: 'текст',
  text_len: 'длина текста',
  tg_id: 'Telegram ID',
  thread: 'тема',
  total: 'всего',
  trial: 'пробный',
  until: 'до',
  user_id: 'абонент',
  username: 'имя',
  users: 'абонентов',
  value: 'значение',
}

const money = new Set(['amount'])
const times = new Set(['until'])
const flags: Record<string, string> = { true: 'да', false: 'нет' }

function detailValue(key: string, v: string): string {
  if (money.has(key) && /^-?\d+$/.test(v)) return rub(Number(v))
  if (times.has(key) && /^\d{4}-\d{2}-\d{2}T/.test(v)) return dt(v)
  return flags[v] ?? v
}

// detailsText собирает подробности записи по-человечески: «дней 30, сумма 100,00 ₽». Ключи по алфавиту.
export function detailsText(details: Record<string, string>): string {
  return Object.keys(details)
    .sort()
    .map((k) => `${detailTitles[k] ?? k} ${detailValue(k, details[k] ?? '')}`)
    .join(', ')
}

const targets: Record<string, string> = {
  user: 'абонент',
  tariff: 'тариф',
  promo: 'промокод',
  payment: 'платёж',
  broadcast: 'рассылка',
  campaign: 'кампания',
  admin: 'админ',
  session: 'сессия',
  text: 'текст',
  screen: 'экран',
}

// targetText подписывает, над чем действие: «user:7» это «абонент 7». Ключи настроек остаются как есть.
export function targetText(t: string): string {
  if (!t) return '—'
  const i = t.indexOf(':')
  const word = i > 0 ? targets[t.slice(0, i)] : undefined
  return word ? `${word} ${t.slice(i + 1)}` : t
}

export function auditView(a: AdminAudit) {
  return {
    id: a.id,
    when: dt(a.at),
    admin: a.admin_tg,
    action: actionTitle(a.action),
    target: targetText(a.target),
    details: detailsText(a.details),
    ip: a.ip || '—',
  }
}

// Подписи экранов «Абоненты», карточки абонента и «Тексты». Незнакомый код показывается как есть: новое значение
// с сервера не ломает экран.

/** Подпись по словарю или сам код. */
export function label(dict: Record<string, string>, code: string): string {
  return dict[code] ?? code
}

/** Состояние подписки в списке абонентов. */
export const subStatusTitle: Record<string, string> = {
  none: 'нет подписки',
  trial: 'пробный',
  active: 'есть подписка',
  expired: 'истекла',
}

/** Согласие на автоплатёж: состояние и почему приостановлено. */
export const consentStatusTitle: Record<string, string> = { active: 'подключено', paused: 'приостановлено', revoked: 'отключено' }
export const consentWhyTitle: Record<string, string> = { price: 'цена изменилась', tariff: 'сменили тариф', fails: 'два отказа' }

/** Язык абонента. */
export const langTitle: Record<string, string> = { ru: 'русский', en: 'английский' }

// Раздел текста по началу ключа: где абонент или админ увидит текст. Подпись строки на экране «Тексты».
const textSections: Record<string, string> = {
  app: 'Кабинет и Mini App',
  err: 'Ошибка',
  btn: 'Кнопка бота',
  admin: 'Сообщение админам',
  adm: 'Сообщение админам',
  notify: 'Уведомление абоненту',
  mail: 'Письмо',
  row: 'Строка таблицы в боте',
  status: 'Статус подписки',
  topic: 'Тема группы админов',
  reason: 'Причина движения денег',
  confirm: 'Подтверждение «Да»',
  cmd: 'Команда бота',
  sub: 'Экран подписки',
  buy: 'Покупка',
  topup: 'Пополнение',
  pay: 'Оплата',
  stars: 'Оплата звёздами',
  recurring: 'Автоплатёж',
  devices: 'Устройства',
  trial: 'Пробный период',
  gift: 'Подарки',
  ref: 'Приглашения',
  promo: 'Промокоды',
  support: 'Поддержка',
  chat: 'Группа админов',
}

/** Подпись текста: раздел по началу ключа, иначе «Бот». */
export function textSection(key: string): string {
  return textSections[key.split('.')[0] ?? ''] ?? 'Бот'
}
