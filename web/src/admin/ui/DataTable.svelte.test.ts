import { createRawSnippet } from 'svelte'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { flushSync, render } from '../../lib/testing/mountTexts'
import DataTable, { type Col } from './DataTable.svelte'
import dtSource from './DataTable.svelte?raw'
import barSource from './TableBar.svelte?raw'
import { pageOf, sorted } from './dataTable'

// Таблица списка: поиск, сортировка, страницы, скелет, пустое состояние, строка целиком ведёт в карточку,
// до 900 точек строки карточками.

interface Row {
  id: number
  name: string
  sum: number
}

const rows: Row[] = Array.from({ length: 45 }, (_, i) => ({ id: i + 1, name: `абонент ${i + 1}`, sum: (i * 7) % 50 }))
const cols: Col<Row>[] = [
  { id: 'name', label: 'Абонент', main: true, text: (r) => r.name, sort: (a, b) => a.name.localeCompare(b.name) },
  { id: 'sum', label: 'Сумма', num: true, text: (r) => String(r.sum), sort: (a, b) => a.sum - b.sum },
]

let cleanup: (() => void) | undefined
afterEach(() => cleanup?.())

function show(props: Record<string, unknown>) {
  const r = render(DataTable as never, { cols, rows, key: (r: Row) => r.id, label: 'Абоненты', ...props } as never)
  cleanup = r.unmount
  return r.root
}

const cells = (root: HTMLElement, i: number) => [...root.querySelectorAll('tbody tr')].map((tr) => tr.querySelectorAll('td')[i]?.textContent?.trim())
const foot = (root: HTMLElement) => root.querySelector('.dt-foot')?.textContent?.replace(/\s+/g, ' ').trim()

describe('счёт таблицы', () => {
  it('страница прижимается к концу, пустой список одна страница', () => {
    expect(pageOf(45, 20, 0)).toEqual({ from: 0, to: 20, pages: 3, page: 0 })
    expect(pageOf(45, 20, 9)).toEqual({ from: 40, to: 45, pages: 3, page: 2 })
    expect(pageOf(0, 20, 0)).toEqual({ from: 0, to: 0, pages: 1, page: 0 })
  })

  it('сортировка не меняет исходный массив, без колонки порядок прежний', () => {
    const src = [rows[2]!, rows[0]!, rows[1]!]
    expect(sorted(src, cols, { col: 'sum', desc: true }).map((r) => r.sum)).toEqual([14, 7, 0])
    expect(src[0]).toBe(rows[2])
    expect(sorted(src, cols, null)).toBe(src)
  })
})

describe('таблица списка', () => {
  it('подписи колонок, цифры вправо, страницы по 20 с листанием', () => {
    const root = show({})
    expect([...root.querySelectorAll('th')].map((th) => th.textContent?.trim())).toEqual(['Абонент', 'Сумма'])
    expect(root.querySelector('th:nth-child(2)')?.classList.contains('num')).toBe(true)
    expect(root.querySelector('td:nth-child(2)')?.classList.contains('num')).toBe(true)
    expect(root.querySelectorAll('tbody tr')).toHaveLength(20)
    expect(foot(root)).toBe('1-20 из 45 1 / 3')
    root.querySelector<HTMLButtonElement>('[aria-label="Вперёд"]')!.click()
    flushSync()
    expect(cells(root, 0)[0]).toBe('абонент 21')
    expect(root.querySelector<HTMLButtonElement>('[aria-label="Назад"]')!.disabled).toBe(false)
  })

  it('щелчок по подписи сортирует, второй щелчок в обратную сторону, aria-sort', () => {
    const root = show({ pageSize: 50 })
    const th = () => root.querySelectorAll('th')[1]!
    th().querySelector('button')!.click()
    flushSync()
    expect(th().getAttribute('aria-sort')).toBe('ascending')
    expect(Number(cells(root, 1)[0])).toBe(0)
    th().querySelector('button')!.click()
    flushSync()
    expect(th().getAttribute('aria-sort')).toBe('descending')
    expect(Number(cells(root, 1)[0])).toBe(49)
  })

  it('поиск по своим строкам через match, с первой страницы', () => {
    const root = show({ search: 'Имя абонента', match: (r: Row, q: string) => r.name.endsWith(` ${q}`), q: '7' })
    expect(root.querySelector('input[type=search]')?.getAttribute('aria-label')).toBe('Имя абонента')
    expect(cells(root, 0)).toEqual(['абонент 7'])
    expect(foot(root)).toBe('1-1 из 1')
  })

  it('поиск на сервере: Enter зовёт onsearch, «Ещё» дописывает следующую страницу', () => {
    const onsearch = vi.fn()
    const more = vi.fn()
    const root = show({ search: 'Поиск', onsearch, more, shown: 'Показано 45', rows: rows.slice(0, 45) })
    expect(root.querySelectorAll('tbody tr')).toHaveLength(45)
    root.querySelector('form')!.dispatchEvent(new Event('submit', { cancelable: true }))
    expect(onsearch).toHaveBeenCalledTimes(1)
    expect(foot(root)).toBe('Показано 45 Ещё')
    root.querySelector<HTMLButtonElement>('.dt-foot button')!.click()
    expect(more).toHaveBeenCalledTimes(1)
  })

  it('пока строк нет, скелет; пустой список одной строкой с кнопкой', () => {
    const root = show({ rows: null })
    expect(root.querySelectorAll('tr.skel')).toHaveLength(6)
    expect(root.querySelector('table')?.getAttribute('aria-busy')).toBe('true')
    cleanup?.()
    const action = createRawSnippet(() => ({ render: () => '<button class="btn primary">Создать</button>' }))
    const empty = show({ rows: [], empty: 'Промокодов пока нет', emptyAction: action })
    expect(empty.querySelector('tr.none p')?.textContent).toBe('Промокодов пока нет')
    expect(empty.querySelector('tr.none button')?.textContent).toBe('Создать')
    expect(empty.querySelector('tr.none td')?.getAttribute('colspan')).toBe('2')
    expect(empty.querySelector('.dt-foot')).toBeNull()
  })

  it('строка целиком ведёт в карточку по названию, открытая отмечена', () => {
    const root = show({ href: (r: Row) => `#/users/${r.id}`, selected: 2 })
    const link = root.querySelector<HTMLAnchorElement>('tbody tr:nth-child(2) a.row-link')!
    expect(link.getAttribute('href')).toBe('#/users/2')
    expect(link.getAttribute('aria-current')).toBe('true')
    expect(root.querySelector('tbody tr:nth-child(2)')?.classList.contains('sel')).toBe(true)
    expect(root.querySelectorAll('a.row-link')).toHaveLength(20)
  })

  it('до 900 точек строки карточками: без шапки, название сверху и число справа, остальное строками ниже', () => {
    const css = dtSource.slice(dtSource.indexOf('@media (max-width: 900px)'))
    expect(css).toMatch(/\.dt thead\s*{\s*display:\s*none/)
    expect(css).toMatch(/\.dt tr\s*{\s*display:\s*grid;\s*grid-template-columns:\s*minmax\(0, 1fr\) auto/)
    expect(css).toMatch(/\.dt td\.main\s*{\s*grid-row:\s*1/)
    expect(css).toMatch(/\.dt td\.num\s*{\s*grid-column:\s*2;\s*grid-row:\s*1/)
    expect(dtSource).not.toMatch(/min-width:\s*\d{3,}px/)
  })

  it('поле поиска вмещает подсказку «@ник, Telegram ID, почта или код»: 360 на компьютере, во всю ширину на телефоне', () => {
    expect(barSource).toMatch(/\.dt-search\s*{[^}]*flex:\s*0 1 360px/)
    const phone = barSource.slice(barSource.indexOf('@media (max-width: 900px)'))
    expect(phone).toMatch(/\.dt-search\s*{\s*flex:\s*1 1 100%/)
  })
})
