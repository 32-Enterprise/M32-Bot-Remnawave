// Предупреждение главной: одно, самое срочное, со своей кнопкой. Решает модель, вид только рисует плашку.
import type { MeResponse } from '../../lib/types.gen'

/** expired: подписка кончилась; grace: идёт мягкий доступ; ending: скоро кончится; no_devices: подписка идёт,
 * а устройств ни одного. */
export type NoticeKind = 'expired' | 'grace' | 'ending' | 'no_devices'

/** Цвет плашки: danger кончилась, warn внимание, accent совет цветом бренда. */
export type NoticeTone = 'danger' | 'warn' | 'accent'

/** Текст по ключу с подстановками. */
export interface NoticeText {
  key: string
  vars?: Record<string, number>
}

export interface HomeNotice {
  kind: NoticeKind
  tone: NoticeTone
  title: NoticeText
  text: NoticeText
  /** Кнопка плашки: куда ведёт и её текст. */
  action: { to: string; key: string }
}

/** Предупреждение для главной или null, когда повода нет. devices это сколько устройств у абонента; null, пока
 * список не загрузился или раздел выключен: тогда об устройствах молчим. Порядок срочности: кончилась, мягкий
 * доступ, скоро кончится, ни одного устройства. */
export function homeNotice(me: MeResponse, devices: number | null): HomeNotice | null {
  const s = me.sub
  if (!s) return null
  const renew = { to: '/buy', key: s.trial ? 'app.home_buy' : 'app.home_renew' }
  if (s.state === 'expired') {
    return { kind: 'expired', tone: 'danger', title: { key: 'app.notice_ended' }, text: { key: 'app.notice_ended_hint' }, action: renew }
  }
  if (s.state === 'grace') {
    return { kind: 'grace', tone: 'warn', title: { key: 'app.home_status_grace' }, text: { key: 'app.notice_grace_hint' }, action: renew }
  }
  if (s.ending) {
    const title = s.days_left > 0 ? { key: 'app.notice_ending', vars: { n: s.days_left } } : { key: 'app.notice_ending_today' }
    const text = devices ? { key: 'app.notice_ending_devices', vars: { n: devices } } : { key: 'app.notice_ending_hint' }
    return { kind: 'ending', tone: 'warn', title, text, action: renew }
  }
  if (devices === 0) {
    return {
      kind: 'no_devices',
      tone: 'accent',
      title: { key: 'app.notice_no_devices' },
      text: { key: 'app.notice_no_devices_hint' },
      action: { to: '/connect', key: 'app.home_connect' },
    }
  }
  return null
}
