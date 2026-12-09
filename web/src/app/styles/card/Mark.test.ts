import { afterEach, describe, expect, it } from 'vitest'
import { flushSync, mount, unmount } from 'svelte'
import Mark from './Mark.svelte'

function setIcon(href: string | null) {
  document.head.querySelectorAll('link[rel="icon"]').forEach((l) => l.remove())
  if (href === null) return
  const link = document.createElement('link')
  link.rel = 'icon'
  link.setAttribute('href', href)
  document.head.append(link)
}

function show() {
  const target = document.createElement('div')
  const app = mount(Mark, { target, props: { brand: 'север' } })
  flushSync()
  return { target, stop: () => unmount(app) }
}

afterEach(() => setIcon(null))

describe('знак бренда на карте', () => {
  it('своя иконка владельца картинкой с версией', () => {
    setIcon('/app/icon.png?v=t5x2k0-1234')
    const { target, stop } = show()
    expect(target.querySelector('.mark.pic img')?.getAttribute('src')).toBe('/app/icon.png?v=t5x2k0-1234')
    expect(target.textContent?.trim()).toBe('')
    stop()
  })

  it('иконка по умолчанию и адрес без версии: первая буква названия', () => {
    for (const href of ['/app/icon.png?v=default-2f6feb-ffffff', '/app/icon.png', null]) {
      setIcon(href)
      const { target, stop } = show()
      expect(target.querySelector('img'), String(href)).toBeNull()
      expect(target.querySelector('.mark.pic')).toBeNull()
      expect(target.querySelector('.mark')?.textContent?.trim()).toBe('С')
      stop()
    }
  })

  it('своя иконка не загрузилась: буква вместо пустого места', () => {
    setIcon('/app/icon.png?v=t5x2k0-1234')
    const { target, stop } = show()
    target.querySelector('img')?.dispatchEvent(new Event('error'))
    flushSync()
    expect(target.querySelector('img')).toBeNull()
    expect(target.querySelector('.mark')?.textContent?.trim()).toBe('С')
    stop()
  })
})
