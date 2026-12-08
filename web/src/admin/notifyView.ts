import type { AdminNotify, AdminSetting } from '../lib/types.gen'
import { dt } from './format'

// Статус бота в группе (getChatMember): кем он там состоит.
const memberStatus: Record<string, string> = {
  creator: 'владелец группы',
  administrator: 'админ',
  member: 'участник без прав админа',
  restricted: 'ограничен',
  left: 'не в группе',
  kicked: 'удалён из группы',
}

// Права админа, которые нужны темам: создавать темы, чистить и закреплять сообщения.
const rightTitles = [
  ['manage_topics', 'управление темами'],
  ['delete_messages', 'удаление сообщений'],
  ['pin_messages', 'закреп сообщений'],
] as const

// notifyView это раздел уведомлений: шаг мастера, группа с правами бота и темы с выключателями.
// Тема «Безопасность» всегда включена и выключателя не имеет.
export function notifyView(n: AdminNotify) {
  const g = n.group
  const rights = g ? rightTitles.map(([id, title]) => ({ id, title, ok: g.rights[id] })) : []
  const missing = rights.filter((r) => !r.ok).map((r) => r.title)
  return {
    bound: n.bound,
    state: n.bound ? 'Группа привязана' : 'Группа не привязана',
    group: g
      ? {
          title: g.title || String(g.id),
          id: g.id,
          reachable: g.reachable,
          forum: g.forum,
          since: dt(g.bound_at),
          status: memberStatus[g.rights.status] ?? (g.rights.status || 'неизвестно'),
          rights,
          // Чего не хватает боту: Telegram не ответил, нет тем или нет прав админа.
          problem: !g.reachable
            ? 'Telegram не ответил о группе: бота убрали из группы или сбой связи'
            : !g.forum
              ? 'В группе выключены темы: включите их в настройках группы и нажмите «Пересоздать темы»'
              : missing.length
                ? `Боту не хватает прав: ${missing.join(', ')}. Дайте их в настройках админов группы`
                : '',
        }
      : null,
    topics: n.topics.map((t) => ({
      id: t.id,
      title: t.title,
      enabled: t.enabled,
      canToggle: !t.locked,
      thread: t.thread > 0 ? `№ ${t.thread}` : 'не создана',
      created: t.thread > 0,
    })),
  }
}

// bindHint это запасной путь без ссылки: бот привязывает группу по команде /bind.
export function bindHint(code: string): string {
  return `Добавьте бота в группу с темами и отправьте там: /bind ${code}`
}

/** Настройки сводки и напоминаний для экрана: экран notify, кроме выключателей тем (bool notify.*), они в списке тем. */
export function extraSettings(items: AdminSetting[]): AdminSetting[] {
  return items.filter((s) => s.screen === 'notify' && !(s.key.startsWith('notify.') && s.kind === 'bool'))
}

/** Сколько раз опрашивать сервер, пока ждём группу: раз в 3 секунды, 10 минут. */
export const WAIT_MS = 3000
export const WAIT_TRIES = 200
