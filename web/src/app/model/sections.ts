// Разделы кабинета для строк главной и «Ещё»: куда ведут, подпись, значок и раздел, без которого строки нет.
// Выключенный владельцем раздел пропадает из всех видов одинаково.
import type { MeResponse } from '../../lib/types.gen'
import type { IconName } from '../ui/icons'

export interface Section {
  to: string
  key: string
  icon: IconName
  /** Раздел из features; пусто: строка есть всегда. */
  feature: string
}

/** Включён ли раздел: пустой раздел есть всегда. */
export function featureOn(features: string[], feature: string): boolean {
  return feature === '' || features.includes(feature)
}

const row = (to: string, key: string, icon: IconName, feature: string): Section => ({ to, key, icon, feature })

/** Строки под листом главной. Остальное в «Ещё». */
export const HOME_ROWS: Section[] = [row('/history', 'app.tile_history', 'history', 'balance'), row('/ref', 'app.tile_ref', 'ref', 'referrals')]

/** «Ещё»: деньги и подписка. */
export const MORE_MONEY: Section[] = [
  row('/sub', 'app.tile_sub', 'sub', ''),
  row('/history', 'app.tile_history', 'history', 'balance'),
  row('/promo', 'app.tile_promo', 'promo', 'promo'),
  row('/gift', 'app.tile_gift', 'gift', 'gifts'),
]

/** «Ещё»: аккаунт. */
export const MORE_ACCOUNT: Section[] = [row('/ref', 'app.tile_ref', 'ref', 'referrals'), row('/link', 'app.tile_link', 'link', '')]

/** Строки, которые видит абонент. */
export function visibleSections(list: Section[], features: string[]): Section[] {
  return list.filter((s) => featureOn(features, s.feature))
}

/** Строка поддержки: есть чат бота и раздел включён. */
/** Куда ведёт «Поддержка»: на контакт поддержки, если он задан вместо группы, иначе в чат бота. */
export function supportLink(me: MeResponse): string {
  return me.support_url || me.bot_link
}

export function supportOn(me: MeResponse): boolean {
  return !!me.bot_link && featureOn(me.features, 'support')
}
