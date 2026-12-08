import { createRawSnippet } from 'svelte'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { flushSync, render } from '../../lib/testing/mountTexts'
import ConfirmBar from './ConfirmBar.svelte'
import DangerZone from './DangerZone.svelte'
import Money from './Money.svelte'
import ScreenHead from './ScreenHead.svelte'
import Stats from './Stats.svelte'
import Table from './Table.svelte'
import Toggle from './Toggle.svelte'
import Toolbar from './Toolbar.svelte'
import { rubField } from './money'
import { shell } from './shell.svelte'

let cleanup: (() => void) | undefined
afterEach(() => cleanup?.())

function show<P extends Record<string, unknown>>(comp: unknown, props: P) {
  const r = render(comp as never, props as never)
  cleanup = r.unmount
  return r.root
}

const html = (s: string) => createRawSnippet(() => ({ render: () => s }))

function type(input: HTMLInputElement, value: string) {
  input.value = value
  input.dispatchEvent(new Event('input', { bubbles: true }))
  flushSync()
}

describe('шапка экрана', () => {
  it('название и пояснение уходят в заголовок страницы каркаса, действие в его правую часть, после экрана пусто', () => {
    const root = show(ScreenHead, { title: 'Тарифы', note: 'Что продаёт бот', action: html('<button class="primary">Новый тариф</button>') })
    flushSync()
    expect(shell.head).toEqual({ title: 'Тарифы', note: 'Что продаёт бот' })
    expect(shell.actions).not.toBeNull()
    expect(root.textContent?.trim()).toBe('')
    cleanup?.()
    cleanup = undefined
    flushSync()
    expect(shell.head).toBeNull()
    expect(shell.actions).toBeNull()
  })
})

describe('плашка «Да»', () => {
  it('ждёт: срок; ответили: сообщение; пусто: ничего', () => {
    const state = $state({ wait: [{ id: 7, expiresAt: '2026-01-01T12:02:00Z' }], note: '' })
    const root = show(ConfirmBar, { state })
    expect(root.querySelector('[role=status]')?.textContent).toMatch(/^Ждёт «Да» в боте до \d\d:\d\d$/)
    state.wait = []
    state.note = 'В боте ответили «Нет», ничего не изменилось'
    flushSync()
    expect(root.textContent?.trim()).toBe('В боте ответили «Нет», ничего не изменилось')
    state.note = ''
    flushSync()
    expect(root.textContent?.trim()).toBe('')
    // Пустая плашка остаётся для чтения с экрана, но места в шапке не занимает.
    expect(root.querySelector('[role=status]')?.classList.contains('idle')).toBe(true)
  })
})

describe('таблица', () => {
  const rows = [
    { id: 1, name: 'Месяц', price: '199,00 ₽' },
    { id: 2, name: 'Год', price: '1 990,00 ₽' },
  ]

  it('подпись колонки в data-label каждой ячейки, цифры справа', () => {
    const root = show(Table, { rows, key: (r: (typeof rows)[number]) => r.id, cols: [
      { label: 'Тариф', text: (r: (typeof rows)[number]) => r.name },
      { label: 'Цена', num: true, text: (r: (typeof rows)[number]) => r.price },
    ] })
    expect(root.querySelector('table')?.className).toBe('tbl')
    const cells = [...root.querySelectorAll('tbody td')].map((td) => [td.getAttribute('data-label'), td.textContent, td.classList.contains('num')])
    expect(cells).toEqual([
      ['Тариф', 'Месяц', false],
      ['Цена', '199,00 ₽', true],
      ['Тариф', 'Год', false],
      ['Цена', '1 990,00 ₽', true],
    ])
  })

  it('пустой список: одна строка с текстом', () => {
    const root = show(Table, { rows: [], key: () => 0, cols: [{ label: 'Тариф', text: () => '' }, { label: 'Цена', text: () => '' }], empty: 'Тарифов нет' })
    const td = root.querySelector('tbody td')!
    expect(td.textContent).toBe('Тарифов нет')
    expect(td.getAttribute('colspan')).toBe('2')
    expect(td.querySelector('.empty-action')).toBeNull()
  })

  it('пустой экран с кнопкой первого действия', () => {
    const root = show(Table, {
      rows: [],
      key: () => 0,
      cols: [{ label: 'Тариф', text: () => '' }],
      empty: 'Тарифов пока нет: бот не сможет продать подписку',
      emptyAction: html('<button class="primary">Новый тариф</button>'),
    })
    const td = root.querySelector('tbody td.empty')!
    expect(td.querySelector('.empty-text')?.textContent).toBe('Тарифов пока нет: бот не сможет продать подписку')
    expect(td.querySelector('.empty-action button')?.textContent).toBe('Новый тариф')
  })

  it('дата в одну строку, текст забирает остаток ширины', () => {
    const root = show(Table, {
      rows: [{ id: 1 }],
      key: (r: { id: number }) => r.id,
      cols: [
        { label: 'Когда', nowrap: true, text: () => '07.12.2026, 14:08' },
        { label: 'Подробности', wrap: true, text: () => 'длинный текст' },
      ],
    })
    const [when, more] = [...root.querySelectorAll('tbody td')]
    expect(when?.classList.contains('nowrap')).toBe(true)
    expect(more?.classList.contains('wrap')).toBe(true)
  })
})

describe('полоса цифр со стрелкой к прошлому периоду', () => {
  it('стрелка и подпись цветом по смыслу', () => {
    const root = show(Stats, {
      items: [
        { label: 'Выручка', value: '100 ₽', delta: { dir: 'up', tone: 'ok', text: '20 %, было 80 ₽' } },
        { label: 'Пробные', value: '3', delta: { dir: 'down', tone: 'danger', text: 'было 5' } },
        { label: 'Активные', value: '9' },
      ],
    })
    const d = [...root.querySelectorAll('.stat-delta')]
    expect(d.map((x) => x.textContent)).toEqual(['20 %, было 80 ₽', 'было 5'])
    expect(d[0]?.classList.contains('ok')).toBe(true)
    expect(d[1]?.classList.contains('danger')).toBe(true)
    expect(d[0]?.querySelector('svg.arrow path')).not.toBeNull()
  })
})

describe('строка поиска', () => {
  it('Enter зовёт поиск, фильтры рядом', () => {
    const onsearch = vi.fn()
    const root = show(Toolbar, { onsearch, placeholder: 'Поиск по имени', children: html('<select aria-label="Статус"></select>') })
    const input = root.querySelector<HTMLInputElement>('input[type=search]')!
    expect(input.getAttribute('aria-label')).toBe('Поиск по имени')
    expect(root.querySelector('.filters select')).not.toBeNull()
    root.querySelector('form')!.dispatchEvent(new Event('submit', { cancelable: true }))
    expect(onsearch).toHaveBeenCalledTimes(1)
  })
})

describe('переключатель', () => {
  it('флаг переключателем, onchange получает новое значение', () => {
    const onchange = vi.fn()
    const root = show(Toggle, { label: 'Пробный период', hint: 'Три дня бесплатно', checked: false, onchange })
    const input = root.querySelector<HTMLInputElement>('input')!
    expect(input.getAttribute('role')).toBe('switch')
    expect(root.textContent).toContain('Три дня бесплатно')
    input.click()
    flushSync()
    expect(onchange).toHaveBeenCalledWith(true)
  })
})

describe('деньги в рублях', () => {
  it('поле в рублях, наружу копейки', () => {
    const props = $state({ kop: 19900 as number | null, label: 'Цена', id: 'price' })
    const root = show(Money, props)
    const input = root.querySelector<HTMLInputElement>('input')!
    expect(input.value).toBe('199')
    type(input, '249,5')
    expect(props.kop).toBe(24950)
    expect(input.getAttribute('aria-invalid')).toBe('false')
  })

  it('неразобранный ввод: null и подсказка', () => {
    const props = $state({ kop: 100 as number | null, label: 'Цена', id: 'price' })
    const root = show(Money, props)
    const input = root.querySelector<HTMLInputElement>('input')!
    type(input, '12abc')
    expect(props.kop).toBeNull()
    expect(input.getAttribute('aria-invalid')).toBe('true')
    expect(root.querySelector('small')?.textContent).toContain('199,50')
  })

  it('сумму поменяли снаружи: поле показывает новую', () => {
    const props = $state({ kop: 100 as number | null, label: 'Цена', id: 'price' })
    const root = show(Money, props)
    props.kop = 5005
    flushSync()
    expect(root.querySelector('input')!.value).toBe('50,05')
  })

  it.each([
    [null, ''],
    [0, '0'],
    [19900, '199'],
    [19950, '199,50'],
    [5, '0,05'],
    [-2025, '-20,25'],
  ])('rubField(%s) = %s', (kop, want) => {
    expect(rubField(kop)).toBe(want)
  })
})

describe('полоса цифр и опасная зона', () => {
  it('цифры с подписями и тоном', () => {
    const root = show(Stats, { items: [{ label: 'Выручка', value: '12 000 ₽', note: 'за 7 дней' }, { label: 'Возвраты', value: '1', tone: 'danger' }] })
    expect([...root.querySelectorAll('.stat dt')].map((d) => d.textContent)).toEqual(['Выручка', 'Возвраты'])
    expect(root.querySelector('.stat:last-child dd')?.classList.contains('danger')).toBe(true)
  })

  it('опасная зона отдельным блоком', () => {
    const root = show(DangerZone, { title: 'Отвязать группу', note: 'Уведомления перестанут приходить', children: html('<button class="danger">Отвязать</button>') })
    expect(root.querySelector('.danger-zone h2')?.textContent).toBe('Отвязать группу')
    expect(root.querySelector('.danger-actions button')?.textContent).toBe('Отвязать')
  })
})
