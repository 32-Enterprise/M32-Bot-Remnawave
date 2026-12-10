import { describe, expect, it } from 'vitest'
import { ICONS } from './icons'
import { navIcon } from './navIcons'

const tags = (markup: string) => [...markup.matchAll(/<(\w+)([^>]*)\/>/g)].map((m) => ({ name: m[1], attrs: m[2] ?? '' }))
const cls = (attrs: string) => /class="([^"]*)"/.exec(attrs)?.[1] ?? ''

describe('значки админки', () => {
  it('каждый значок собран из путей без своих стилей, цветов и толщины', () => {
    for (const [name, markup] of Object.entries(ICONS)) {
      expect(markup.replace(/<\w+[^>]*\/>/g, ''), name).toBe('')
      for (const { name: tag, attrs } of tags(markup)) {
        expect(['path', 'rect', 'circle'], name).toContain(tag)
        expect(attrs, name).not.toMatch(/style=|stroke|fill=|on\w+=/)
        expect(cls(attrs), name).toMatch(/^(|s|b|s b)$/)
      }
    }
  })

  it('у пунктов меню плотные значки, у неизвестного экрана список', () => {
    const ids = ['overview', 'payments', 'withdrawals', 'gateways', 'users', 'tariffs', 'promos', 'campaigns', 'broadcasts', 'miniapp', 'design', 'palette', 'texts', 'notifications', 'team', 'audit', 'maintenance', 'settings']
    for (const id of ids) expect(tags(ICONS[navIcon(id)]).some(({ attrs }) => !cls(attrs).includes('s')), id).toBe(true)
    expect(navIcon('нет-такого')).toBe('list')
  })
})
