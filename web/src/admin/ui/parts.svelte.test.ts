import { createRawSnippet } from 'svelte'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { flushSync, render } from '../../lib/testing/mountTexts'
import Badge from './Badge.svelte'
import Button from './Button.svelte'
import Card from './Card.svelte'
import Checkbox from './Checkbox.svelte'
import Dialog from './Dialog.svelte'
import Empty from './Empty.svelte'
import Input from './Input.svelte'
import PageHeader from './PageHeader.svelte'
import Select from './Select.svelte'
import Sheet from './Sheet.svelte'
import Skeleton from './Skeleton.svelte'
import Stat from './Stat.svelte'
import Switch from './Switch.svelte'
import Tabs from './Tabs.svelte'

// Базовые части админки: без логики экранов, проверяется разметка, роли и поведение клавиш.

let cleanup: (() => void) | undefined
afterEach(() => cleanup?.())

function show<P extends Record<string, unknown>>(comp: unknown, props: P) {
  const r = render(comp as never, props as never)
  cleanup = r.unmount
  return r.root
}

const html = (s: string) => createRawSnippet(() => ({ render: () => s }))
const key = (el: Element, k: string) => el.dispatchEvent(new KeyboardEvent('keydown', { key: k, bubbles: true }))

describe('кнопка', () => {
  it('главная цветом бренда, обычная без класса, тихая и опасная своим классом, 36 крупнее', () => {
    const root = show(Button, { variant: 'primary', size: 36, children: html('<span>Создать</span>') })
    const b = root.querySelector('button')!
    expect(b.className).toBe('btn primary lg')
    expect(b.type).toBe('button')
    cleanup?.()
    const plain = show(Button, { children: html('<span>Отмена</span>') }).querySelector('button')!
    expect(plain.className).toBe('btn')
  })

  it('с href ссылка того же вида, без подписи кнопка-значок с aria-label', () => {
    const root = show(Button, { href: '#/users', variant: 'quiet', icon: 'search', label: 'Найти' })
    const a = root.querySelector('a')!
    expect(a.getAttribute('href')).toBe('#/users')
    expect(a.className).toBe('btn quiet icon')
    expect(a.getAttribute('aria-label')).toBe('Найти')
    expect(a.querySelector('svg.i')).not.toBeNull()
  })

  it('нажатие зовёт onclick, выключенная не зовёт', () => {
    const onclick = vi.fn()
    const root = show(Button, { onclick, disabled: true, children: html('<span>Сохранить</span>') })
    root.querySelector('button')!.click()
    expect(onclick).not.toHaveBeenCalled()
  })
})

describe('поля', () => {
  it('поле с подписью, пояснением и ошибкой', () => {
    const root = show(Input, { id: 'code', label: 'Код', hint: 'Латиница и цифры', error: 'Такой код уже есть', value: 'x' })
    const input = root.querySelector('input')!
    expect(root.querySelector('label')!.htmlFor).toBe('code')
    expect(input.getAttribute('aria-invalid')).toBe('true')
    expect(root.querySelector(`#${input.getAttribute('aria-describedby')}`)?.textContent).toBe('Такой код уже есть')
  })

  it('без подписи поле читается по placeholder', () => {
    const input = show(Input, { id: 'q', placeholder: 'Поиск' }).querySelector('input')!
    expect(input.getAttribute('aria-label')).toBe('Поиск')
    expect(input.hasAttribute('aria-invalid')).toBe(false)
  })

  it('выбор отдаёт значение', () => {
    const onchange = vi.fn()
    const root = show(Select, { id: 'st', label: 'Статус', value: 'all', onchange, options: [{ value: 'all', label: 'Все' }, { value: 'paid', label: 'Оплачен' }] })
    const sel = root.querySelector('select')!
    sel.value = 'paid'
    sel.dispatchEvent(new Event('change', { bubbles: true }))
    flushSync()
    expect(onchange).toHaveBeenCalledWith('paid')
  })

  it('переключатель с ролью switch и подписью для экрана, флажок с подписью', () => {
    const onchange = vi.fn()
    const sw = show(Switch, { label: 'Пробный период', onchange }).querySelector('input')!
    expect(sw.getAttribute('role')).toBe('switch')
    expect(sw.getAttribute('aria-label')).toBe('Пробный период')
    sw.click()
    flushSync()
    expect(onchange).toHaveBeenCalledWith(true)
    cleanup?.()
    const box = show(Checkbox, { label: 'Только оплаченные', checked: true })
    expect(box.querySelector('label')?.textContent?.trim()).toBe('Только оплаченные')
    expect(box.querySelector<HTMLInputElement>('input')!.checked).toBe(true)
  })
})

describe('метка статуса', () => {
  it('слово и тон классом, без тона серая', () => {
    const root = show(Badge, { tone: 'warn', children: html('<span>ждёт</span>') })
    expect(root.querySelector('.pill')?.className).toBe('pill warn')
    expect(root.textContent).toBe('ждёт')
    cleanup?.()
    expect(show(Badge, { children: html('<span>истёк</span>') }).querySelector('.pill')?.className).toBe('pill muted')
  })
})

describe('карточка, цифра, заголовок страницы', () => {
  it('карточка: заголовок, пояснение, действия, тело', () => {
    const root = show(Card, { title: 'Нужно внимание', description: 'Что ждёт владельца', actions: html('<a href="#/x">Все</a>'), children: html('<p>тело</p>') })
    expect(root.querySelector('h2')?.textContent).toBe('Нужно внимание')
    expect(root.querySelector('.card-h p')?.textContent).toBe('Что ждёт владельца')
    expect(root.querySelector('.card-a a')).not.toBeNull()
    expect(root.querySelector('.card-b p')?.textContent).toBe('тело')
  })

  it('цифра с единицей, изменением словами и пояснением', () => {
    const root = show(Stat, { label: 'Выручка', value: '17 005', unit: '₽', delta: { dir: 'up', text: '+12% к прошлым 30 дням' }, note: 'было 1 096 ₽' })
    expect(root.querySelector('.lbl')?.textContent).toBe('Выручка')
    expect(root.querySelector('.val')?.textContent).toBe('17 005₽')
    expect(root.querySelector('.chg.up')?.textContent).toBe('+12% к прошлым 30 дням')
    expect(root.querySelector('.was')?.textContent).toBe('было 1 096 ₽')
  })

  it('заголовок страницы: крошки, название, пояснение, действия', () => {
    const root = show(PageHeader, { title: 'Платежи', crumbs: [{ title: 'Деньги' }], description: 'За 30 дней', actions: html('<button>Выгрузить</button>') })
    // Группа подписью над заголовком, без висящего разделителя; разделитель только между частями пути.
    expect(root.querySelector('.crumbs')?.textContent).toBe('Деньги')
    expect(root.querySelector('.crumbs .sep')).toBeNull()
    expect(root.querySelector('h1')?.textContent).toBe('Платежи')
    expect(root.querySelector('.desc')?.textContent).toBe('За 30 дней')
    expect(root.querySelector('.ph-a button')).not.toBeNull()
    const two = show(PageHeader, { title: 'Карточка', crumbs: [{ title: 'Абоненты', href: '#/users' }, { title: '@ivan' }] })
    expect(two.querySelector('.crumbs')?.textContent).toBe('Абоненты/@ivan')
  })
})

describe('вкладки', () => {
  it('выбранная отмечена, стрелки переходят по кругу, число справа', () => {
    const onchange = vi.fn()
    const items = [
      { id: 'all', title: 'Все' },
      { id: 'active', title: 'Активные', count: '17' },
      { id: 'banned', title: 'Забанены' },
    ]
    const root = show(Tabs, { items, value: 'all', label: 'Виды', onchange })
    const tabs = () => [...root.querySelectorAll('[role=tab]')]
    expect(tabs().map((t) => t.getAttribute('aria-selected'))).toEqual(['true', 'false', 'false'])
    expect(tabs()[1]?.querySelector('.count')?.textContent).toBe('17')
    key(tabs()[0]!, 'ArrowLeft')
    flushSync()
    expect(onchange).toHaveBeenLastCalledWith('banned')
    expect(tabs()[2]?.getAttribute('aria-selected')).toBe('true')
    ;(tabs()[1] as HTMLButtonElement).click()
    flushSync()
    expect(onchange).toHaveBeenLastCalledWith('active')
  })
})

describe('панель и окно', () => {
  it('панель справа: роль окна, фокус внутри, Esc и затемнение закрывают, Esc в поле нет', () => {
    const onclose = vi.fn()
    const root = show(Sheet, { label: 'Карточка абонента', onclose, children: html('<div><input aria-label="Сумма" /></div>') })
    const panel = root.querySelector('[role=dialog]')!
    expect(panel.getAttribute('aria-label')).toBe('Карточка абонента')
    expect(document.activeElement).toBe(panel)
    key(panel.querySelector('input')!, 'Escape')
    expect(onclose).not.toHaveBeenCalled()
    key(panel, 'Escape')
    expect(onclose).toHaveBeenCalledTimes(1)
    root.querySelector<HTMLButtonElement>('.scrim')!.click()
    expect(onclose).toHaveBeenCalledTimes(2)
  })

  it('немодальная панель: без затемнения и aria-modal, страница под ней живая, Esc закрывает', () => {
    const onclose = vi.fn()
    const root = show(Sheet, { label: 'Карточка абонента', modal: false, onclose, children: html('<p>карточка</p>') })
    const panel = root.querySelector('[role=dialog]')!
    expect(root.querySelector('.scrim')).toBeNull()
    expect(panel.hasAttribute('aria-modal')).toBe(false)
    key(panel, 'Escape')
    expect(onclose).toHaveBeenCalledTimes(1)
  })

  it('окно подтверждения: заголовок, пояснение, кнопки, Esc закрывает', () => {
    const onclose = vi.fn()
    const root = show(Dialog, { title: 'Удалить промокод?', description: 'Его нельзя будет вернуть', onclose, actions: html('<button>Удалить</button>') })
    const box = root.querySelector('[role=alertdialog]')!
    expect(box.querySelector('h2')?.textContent).toBe('Удалить промокод?')
    expect(box.querySelector('.desc')?.textContent).toBe('Его нельзя будет вернуть')
    expect(box.querySelector('.acts button')).not.toBeNull()
    key(box, 'Escape')
    expect(onclose).toHaveBeenCalledTimes(1)
  })
})

describe('пусто и загрузка', () => {
  it('пустое состояние одной строкой с кнопкой', () => {
    const root = show(Empty, { text: 'Промокодов пока нет', action: html('<button class="primary">Создать</button>') })
    expect(root.querySelector('p')?.textContent).toBe('Промокодов пока нет')
    expect(root.querySelector('button')?.textContent).toBe('Создать')
    expect(root.querySelector('img, svg')).toBeNull()
  })

  it('скелет: заданное число полос, для экрана «Загрузка»', () => {
    const root = show(Skeleton, { rows: 4 })
    expect(root.querySelectorAll('.bar')).toHaveLength(4)
    expect(root.querySelector('[role=status]')?.getAttribute('aria-label')).toBe('Загрузка')
  })
})
