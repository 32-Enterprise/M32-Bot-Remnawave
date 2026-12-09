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

/** Куда ведёт «Поддержка»: на контакт поддержки, если он задан вместо группы, иначе в чат бота. */
export function supportLink(me: MeResponse): string {
  return me.support_url || me.bot_link
}

/** Строка и кнопка поддержки: раздел включён и есть куда вести. */
export function supportOn(me: MeResponse): boolean {
  return !!supportLink(me) && featureOn(me.features, 'support')
}

/** Где ответит поддержка: 'bot' в чате бота, 'tg' в другом чате Telegram, '' на сайте. Подписи «в Telegram»
 * и «в чате бота» стоят только у ссылок, которые правда ведут туда. */
export function supportPlace(me: MeResponse): 'bot' | 'tg' | '' {
  const link = supportLink(me)
  if (link !== '' && link === me.bot_link) return 'bot'
  return link.startsWith('https://t.me/') ? 'tg' : ''
}
