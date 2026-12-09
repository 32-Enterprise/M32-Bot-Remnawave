import type { AdminMember, AdminReadKey, AdminSession } from '../lib/types.gen'
import { dt } from './format'

export const permTitles: Record<string, string> = {
  users: 'Абоненты: поиск и карточка',
  grant: 'Деньги и дни, ручные платежи',
  ban: 'Бан и разбан',
  promo: 'Промокоды',
  tariffs: 'Тарифы',
  broadcast: 'Рассылки',
  stats: 'Сводка и платежи',
  support: 'Сообщения абоненту',
}

export function memberView(m: AdminMember) {
  return {
    tg: m.tg_id,
    role: m.owner ? 'владелец' : m.disabled ? 'отключён' : 'помощник',
    perms: m.owner ? 'все права' : m.perms.map((p) => permTitles[p] ?? p).join(', ') || 'нет прав',
    canRemove: !m.owner && !m.disabled,
  }
}

export function sessionView(s: AdminSession) {
  return { id: s.id, admin: s.admin_tg, ip: s.ip, agent: s.agent.slice(0, 60), seen: dt(s.seen_at), current: s.current }
}

// Ключ чтения своего сервиса в списке: самого ключа здесь нет, он показывается один раз при создании.
export function keyView(k: AdminReadKey) {
  return {
    id: k.id,
    name: k.name,
    ip: k.ip,
    created: dt(k.created_at),
    seen: k.seen_at ? dt(k.seen_at) : 'не было',
    state: k.disabled ? 'отключён' : 'работает',
    canOff: !k.disabled,
  }
}
