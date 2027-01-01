import { plural } from '../lib/texts'
import type { AdminSignal } from '../lib/types.gen'
import { confirmKinds } from './labels'
import { place } from './menu'
import { rubles } from './overviewView'
import type { IconName } from './ui/icons'

// Пункт «Нужно внимание» для экрана. Что важно и на каком экране это решается, говорит ядро (kind, screen,
// target), здесь подписи, тон плашки и адрес экрана решения на новом месте.

/** Тон плашки: danger ломает продажи или доступ (касса без ключей, зависшие задачи, поддержка в тупик, почта без
 * SMTP, письма не уходят), warn ждёт владельца или мешает (платежи без ответа, нет группы, техработы, пробный без
 * сквадов), accent обычное дело (заявки на вывод и «Да», первая настройка). */
export type Tone = 'danger' | 'warn' | 'accent'

const RANK: Record<Tone, number> = { danger: 0, warn: 1, accent: 2 }

export interface Signal {
  key: string
  icon: IconName
  tone: Tone
  title: string
  text: string
  action: string
  href: string
  users: { id: number; href: string }[]
}

/** Сколько ждёт: «12 мин», «2 ч 14 мин», «3 дн». */
export function age(since: string | null, now: Date): string {
  if (!since) return ''
  const min = Math.max(0, Math.floor((now.getTime() - new Date(since).getTime()) / 60_000))
  if (min < 60) return `${min} мин`
  const h = Math.floor(min / 60)
  if (h < 24) return min % 60 ? `${h} ч ${min % 60} мин` : `${h} ч`
  return `${Math.floor(h / 24)} дн`
}

const n = (count: number, forms: string[]) => `${count} ${plural(count, forms)}`

// Зависшие задачи по тому, кто не отвечает: вид в target задаёт ядро (panel, mail, telegram, stars, other).
const STUCK: Record<string, { forms: string[]; text: string }> = {
  panel: {
    forms: ['задача панели зависла', 'задачи панели зависли', 'задач панели зависли'],
    text: 'Панель не отвечает дольше часа. Абоненты:',
  },
  mail: {
    forms: ['письмо абоненту не уходит', 'письма абонентам не уходят', 'писем абонентам не уходят'],
    text: 'Почтовый сервер не принимает письма дольше часа, проверьте настройки почты. Абоненты:',
  },
  telegram: {
    forms: ['уведомление в Telegram не уходит', 'уведомления в Telegram не уходят', 'уведомлений в Telegram не уходят'],
    text: 'Telegram не принимает сообщения бота абонентам дольше часа. Абоненты:',
  },
  stars: {
    forms: ['отмена автоплатежа звёздами не проходит', 'отмены автоплатежей звёздами не проходят', 'отмен автоплатежей звёздами не проходят'],
    text: 'Telegram не принимает отмену автоплатежа дольше часа. Абоненты:',
  },
}
const STUCK_OTHER = { forms: ['задача зависла', 'задачи зависли', 'задач зависли'], text: 'Задачи очереди не проходят дольше часа.' }

export function signalView(s: AdminSignal, now: Date): Signal {
  const base = { key: `${s.kind}:${s.target}`, tone: 'warn' as Tone, users: [], href: place(s.screen) }
  switch (s.kind) {
    case 'pending_payments':
      return {
        ...base,
        icon: 'clock',
        title: `${n(s.count, ['платёж ждёт', 'платежа ждут', 'платежей ждут'])} ответа кассы`,
        text: `На ${rubles(s.amount)} ₽. Самый старый ждёт ${age(s.since, now)}.`,
        action: 'Проверить',
        href: place(s.screen, 'pending'),
      }
    case 'withdrawals':
      return {
        ...base,
        icon: 'out',
        tone: 'accent',
        title: `${n(s.count, ['заявка на вывод ждёт', 'заявки на вывод ждут', 'заявок на вывод ждут'])} решения`,
        text: `На ${rubles(s.amount)} ₽. Самая старая ждёт ${age(s.since, now)}.`,
        action: 'Открыть',
      }
    case 'gateway_no_keys':
      return {
        ...base,
        icon: 'key',
        tone: 'danger',
        title: `Касса ${s.title || s.target} без ключей`,
        text: 'Включена, но абоненты её не видят, пока нет ключей магазина.',
        action: 'Добавить ключи',
        href: place(s.screen, s.target),
      }
    case 'requests':
      return {
        ...base,
        icon: 'shield',
        tone: 'accent',
        title: `${n(s.count, ['заявка ждёт', 'заявки ждут', 'заявок ждут'])} «Да»`,
        text: `Первая: ${confirmKinds[s.target] ?? s.target}, ждёт ${age(s.since, now)}. Ответ в боте у владельца.`,
        action: 'Открыть',
      }
    case 'stuck_tasks': {
      const kind = STUCK[s.target] ?? STUCK_OTHER
      return {
        ...base,
        icon: 'refresh',
        tone: 'danger',
        title: n(s.count, kind.forms),
        text: kind.text,
        action: 'Открыть абонента',
        href: s.users[0] ? place(s.screen, String(s.users[0])) : place(s.screen),
        users: s.users.map((id) => ({ id, href: place(s.screen, String(id)) })),
      }
    }
    case 'no_chat':
      return {
        ...base,
        icon: 'bell',
        title: 'Группа уведомлений не привязана',
        text: 'Уведомления о платежах и заявках никуда не приходят.',
        action: 'Привязать',
      }
    case 'no_support':
      return {
        ...base,
        icon: 'alert',
        tone: 'danger',
        title: 'Поддержка ведёт в тупик',
        text: 'Раздел включён, но вопросы не уходят в группу (её нет или тема «Поддержка» выключена), а контакта нет: вопрос абонента никуда не уйдёт.',
        action: 'Указать контакт',
        href: place(s.screen, s.target),
      }
    case 'mail_no_smtp':
      return {
        ...base,
        icon: 'send',
        tone: 'danger',
        title: 'Почта включена, но не настроена',
        text: `Не заполнен ${s.target === 'mail.from' ? 'адрес отправителя' : 'адрес SMTP-сервера'}: вход по почте скрыт, коды и письма абонентам не уходят.`,
        action: 'Заполнить',
        href: place(s.screen, s.target),
      }
    case 'mail_failing':
      return {
        ...base,
        icon: 'send',
        tone: 'danger',
        title: 'Письма не уходят',
        text: `Почта отказала ${n(s.count, ['раз', 'раза', 'раз'])} подряд, первый отказ ${age(s.since, now)} назад: коды входа по почте не доходят. Текст ошибки в теме «Ошибки» и в журнале, пункт пропадёт, когда уйдёт первое письмо.`,
        action: 'Проверить почту',
        href: place(s.screen, s.target),
      }
    case 'trial_no_squads':
      return {
        ...base,
        icon: 'server',
        title: 'Пробный не выдаётся',
        text: 'Не выбраны сквады пробного: кнопки пробного у абонентов нет, пока сквады не выбраны.',
        action: 'Выбрать сквады',
        href: place(s.screen, s.target),
      }
    case 'maintenance':
      return {
        ...base,
        icon: 'wrench',
        title: 'Включены техработы',
        text: 'Абоненты видят сообщение о техработах вместо бота.',
        action: 'Открыть',
      }
    case 'setup':
      return {
        ...base,
        icon: 'list',
        tone: 'accent',
        title: `Первая настройка: ${plural(s.count, ['остался', 'осталось', 'осталось'])} ${n(s.count, ['шаг', 'шага', 'шагов'])}`,
        text: 'Название, тарифы, касса, поддержка и проверка бота. Сделанное отмечается само.',
        action: 'Продолжить',
      }
    default:
      return { ...base, icon: 'alert', title: s.kind, text: '', action: 'Открыть' }
  }
}

/** Срочное сверху: опасность, потом внимание, потом обычные дела; внутри тона порядок ядра (сортировка устойчивая). */
export function sortSignals(list: Signal[]): Signal[] {
  return [...list].sort((a, b) => RANK[a.tone] - RANK[b.tone])
}
