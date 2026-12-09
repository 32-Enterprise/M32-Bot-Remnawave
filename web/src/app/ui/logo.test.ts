import { afterEach, describe, expect, it } from 'vitest'
import { flushSync, mount, unmount } from 'svelte'
import Logo from './Logo.svelte'
import { customIcon, iconSrc } from './logo'

function setIcon(href: string | null) {
  document.head.querySelectorAll('link[rel="icon"]').forEach((l) => l.remove())
  if (href === null) return
  const link = document.createElement('link')
  link.rel = 'icon'
  link.setAttribute('href', href)
  document.head.append(link)
}

afterEach(() => setIcon(null))

describe('логотип кабинета', () => {
  it('берёт адрес иконки с версией, как страница', () => {
    const cases: [string, string | null, string][] = [
      ['версия своей иконки', '/app/icon.png?v=t5x2k0-1234', '/app/icon.png?v=t5x2k0-1234'],
      ['версия иконки по умолчанию', '/app/icon.png?v=default-2f6feb-ffffff', '/app/icon.png?v=default-2f6feb-ffffff'],
      ['сборка без версии', '/app/icon.png', '/app/icon.png'],
      ['ссылки нет', null, '/app/icon.png'],
      ['чужой адрес', 'https://example.com/x.png', '/app/icon.png'],
      ['чужой путь', '/app/icon.png/../secret?v=1', '/app/icon.png'],
      ['лишнее в версии', '/app/icon.png?v=1"onerror=x', '/app/icon.png'],
    ]
    for (const [name, href, want] of cases) {
      setIcon(href)
      expect(iconSrc(document), name).toBe(want)
    }
  })

  it('своя иконка владельца отличается от иконки по умолчанию по версии', () => {
    const cases: [string | null, boolean][] = [
      ['/app/icon.png?v=t5x2k0-1234', true],
      ['/app/icon.png?v=default-2f6feb-ffffff', false],
      ['/app/icon.png', false],
      [null, false],
      ['https://example.com/x.png', false],
    ]
    for (const [href, want] of cases) {
      setIcon(href)
      expect(customIcon(document), String(href)).toBe(want)
    }
  })

  it('картинка в шапке идёт с версией', () => {
    setIcon('/app/icon.png?v=t5x2k0-1234')
    const target = document.createElement('div')
    const app = mount(Logo, { target, props: { size: 32 } })
    flushSync()
    expect(target.querySelector('img')?.getAttribute('src')).toBe('/app/icon.png?v=t5x2k0-1234')
    unmount(app)
  })
})
