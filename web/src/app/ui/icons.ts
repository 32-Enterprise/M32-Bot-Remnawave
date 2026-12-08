// Значки кабинета: рисунки общего набора (glyphs.ts) под именами вкладок и разделов. Цвет из currentColor.
import { G } from './glyphs'

export const ICONS = {
  home: G.home,
  tag: G.tag,
  device: G.device,
  more: G.more,
  sub: G.shield,
  ref: G.users,
  gift: G.gift,
  promo: G.ticket,
  link: G.link,
  history: G.history,
  support: G.chat,
  copy: G.copy,
  check: G.check,
  chevron: G.chev,
  back: G.back,
  wallet: G.wallet,
  power: G.power,
} as const

export type IconName = keyof typeof ICONS
