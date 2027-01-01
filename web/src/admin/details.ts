import { dt, rub } from './format'
import { segments } from './segments'

// Подробности записи журнала по-человечески: подписи ключей, деньги рублями, JSON раскрыт, разметка убрана.
// Экраны берут detailsText и plain через labels.ts.

// Подписи подробностей записи журнала. Суммы в копейках показываются рублями.
const detailTitles: Record<string, string> = {
  action: 'действие',
  active: 'включён',
  admin: 'админ',
  agent: 'браузер',
  amount: 'сумма',
  balances: 'балансов',
  blocked: 'заблокировали бота',
  button_text: 'кнопка',
  button_url: 'ссылка кнопки',
  by: 'кто',
  bytes: 'размер, байт',
  chat: 'группа',
  code: 'код',
  codes: 'коды',
  comment: 'комментарий',
  count: 'количество',
  created: 'создано',
  data: 'данные',
  days: 'дней',
  email: 'почта',
  error: 'ошибка',
  failed: 'не удалось',
  fields: 'поля',
  file: 'файл',
  files: 'файлов',
  filled: 'дополнено',
  from: 'откуда',
  gateway: 'касса',
  id: 'номер',
  ip: 'адрес',
  items: 'настройки',
  key: 'настройка',
  kind: 'вид',
  lang: 'язык',
  len: 'длина',
  max: 'предел',
  max_uses: 'активаций',
  message: 'сообщение ушло',
  mime: 'тип',
  minutes: 'минут',
  name: 'название',
  new: 'стало',
  new_ip: 'новый адрес',
  new_only: 'только новым',
  old: 'было',
  on: 'включено',
  panel: 'панель отвечает',
  payment_id: 'платёж',
  percent: 'процент',
  perms: 'права',
  preview: 'текст',
  prices: 'цены',
  promos: 'промокодов',
  reason: 'причина',
  reset: 'сброс',
  result: 'итог',
  screen: 'экран',
  segment: 'кому',
  sent: 'отправлено',
  server_ip: 'адрес сервиса',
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
// Служебные отпечатки (текст рассылки, вход в админку) владельцу ничего не говорят: в подробностях их нет.
const hidden = new Set(['hash', 'nonce_hash'])
// Вид промокода словами; у промокода на деньги значение в копейках и показывается рублями.
const kindTitles: Record<string, string> = { money: 'деньги', days: 'дни' }
const segmentTitles: Record<string, string> = Object.fromEntries(segments.map((s) => [s.id, s.title]))

function detailValue(key: string, v: string, all: Record<string, unknown>): string {
  const kop = money.has(key) || (key === 'value' && all.kind === 'money')
  if (kop && /^-?\d+$/.test(v)) return rub(Number(v))
  if (times.has(key) && /^\d{4}-\d{2}-\d{2}T/.test(v)) return dt(v)
  if (key === 'kind' && kindTitles[v]) return kindTitles[v]
  if (key === 'segment' && segmentTitles[v]) return segmentTitles[v]
  return flags[v] ?? (shorten(plain(v)) || '—')
}

/** Текст без разметки Telegram и переносов: «<b>Скидка</b>\nДо пятницы» это «Скидка До пятницы». */
export function plain(v: string): string {
  return v
    .replace(/<[^>]*>/g, '')
    .replace(/&lt;/g, '<')
    .replace(/&gt;/g, '>')
    .replace(/&quot;/g, '"')
    .replace(/&amp;/g, '&')
    .replace(/\s+/g, ' ')
    .trim()
}

// Длинное значение (текст рассылки, хеш) обрезается: подробность читается одной строкой.
const shorten = (v: string, max = 60) => (v.length > max ? v.slice(0, max - 1).trimEnd() + '…' : v)

// Значение-объект JSON (запрос на «Да», оформление кнопок) раскрывается в пары «подпись значение».
function jsonObject(v: string): Record<string, unknown> | null {
  if (!v.startsWith('{')) return null
  try {
    const o: unknown = JSON.parse(v)
    return o && typeof o === 'object' && !Array.isArray(o) ? (o as Record<string, unknown>) : null
  } catch {
    return null
  }
}

function pairs(details: Record<string, unknown>): string[] {
  return Object.keys(details)
    .filter((k) => !hidden.has(k))
    .sort()
    .flatMap((k) => {
      const raw = details[k]
      const v = typeof raw === 'string' ? raw : JSON.stringify(raw)
      const inner = jsonObject(v)
      // Обёртка запроса на «Да» (details) раскрывается без своей подписи.
      if (inner && k === 'details') return pairs(inner)
      if (inner) return [`${detailTitles[k] ?? k} ${pairs(inner).join(', ')}`]
      return [`${detailTitles[k] ?? k} ${detailValue(k, v, details)}`]
    })
}

// detailsText собирает подробности записи по-человечески: «дней 30, сумма 100,00 ₽». Ключи по алфавиту,
// JSON внутри значения раскрывается, разметка Telegram убирается.
export function detailsText(details: Record<string, string>): string {
  return pairs(details).join(', ')
}
