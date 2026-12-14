// Значки вида «Кошелёк»: рисунки общего набора (app/ui/glyphs.ts) под именами вида, цвет из currentColor.
// Тарифы рисуются стопкой устройств, которая растёт с числом мест.
import { G } from '../../ui/glyphs'

export const W_ICONS = {
  home: G.home,
  phone: G.phone,
  iphone: G.iphone,
  android: G.android,
  laptop: G.laptop,
  monitor: G.monitor,
  tv: G.tv,
  check: G.check,
  copy: G.copy,
  plus: G.plus,
  minus: G.minus,
  renew: G.refresh,
  plug: G.plug,
  alert: G.alert,
  chev: G.chev,
  back: G.back,
  'chev-down': G.chevDown,
  card: G.card,
  wallet: G.wallet,
  gift: G.gift,
  user: G.user,
  users: G.users,
  ticket: G.ticket,
  clock: G.clock,
  chat: G.chat,
  doc: G.doc,
  trash: G.trash,
  link: G.link,
  devices: G.devices,
  history: G.history,
  share: G.share,
  ext: G.ext,
  shield: G.shield,
  key: G.key,
  star: G.star,
  coin: G.coin,
  x: G.x,
  logout: G.out,
  stack1: G.stack1,
  stack2: G.stack2,
  stack3: G.stack3,
} as const

export type WIcon = keyof typeof W_ICONS

/** Значок тарифа по его месту в списке: стопка растёт от первого тарифа к третьему и дальше. */
export function stackIcon(index: number): WIcon {
  return index <= 0 ? 'stack1' : index === 1 ? 'stack2' : 'stack3'
}
