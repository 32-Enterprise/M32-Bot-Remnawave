import { afterEach, describe, expect, it } from 'vitest'
import { golden } from '../lib/testing/golden'
import type { AdminAttention, AdminMe, AdminMenu, AdminOverview, AdminPayment, AdminPaymentList } from '../lib/types.gen'
import App from './App.svelte'
import Overview from './Overview.svelte'
import overviewSource from './Overview.svelte?raw'
import moreSource from './ui/MoreMenu.svelte?raw'
import headSource from './ui/PageHeader.svelte?raw'
import { resetMenu } from './menuState.svelte'
import { session } from './session.svelte'
import { button, fakeServer, settle, showScreen, unmountScreen } from './testServer'

const overview = golden<AdminOverview>('admin_overview')
const attention = golden<AdminAttention>('admin_attention')
const paid = (id: number, amount: number): AdminPayment => ({ ...golden<AdminPaymentList>('admin_payments_list').items[0]!, id, amount, status: 'paid' })
const payments: AdminPaymentList = { items: Array.from({ length: 8 }, (_, i) => paid(20 - i, 24900)), next: 0, gateways: [] }

const ofPeriod = (_: unknown, path: string) => ({ ...overview, period: new URLSearchParams(path.split('?')[1]).get('period') })

function server(extra: Record<string, unknown> = {}) {
  return fakeServer({ 'GET /overview': ofPeriod, 'GET /attention': attention, 'GET /payments': payments, ...extra })
}

const text = (el: Element | null | undefined) => el?.textContent?.replace(/\s+/g, ' ').trim()

afterEach(() => {
  unmountScreen()
  session.me = null
  location.hash = ''
})

const stat = (root: HTMLElement, i: number) => text(root.querySelectorAll('.stat-row .stat-card')[i])

describe('экран «Сводка»', () => {
  it('сначала 30 дней, период меняется кнопкой и спрашивает ядро заново', async () => {
    const calls = server()
    const root = await showScreen(Overview)
    const asked = () => calls.filter((c) => c.path.startsWith('/overview')).map((c) => c.path)
    expect(asked()).toEqual(['/overview?period=30d'])
    expect(button(root, '30 дней').getAttribute('aria-pressed')).toBe('true')

    button(root, '7 дней').click()
    await settle()
    expect(asked().at(-1)).toBe('/overview?period=7d')
    expect(button(root, '7 дней').getAttribute('aria-pressed')).toBe('true')
    expect(button(root, '30 дней').getAttribute('aria-pressed')).toBe('false')
    expect(root.querySelector('section.stat-row')?.getAttribute('aria-label')).toBe('Цифры за 7 дней')
  })

  it('четыре цифры: выручка, активные подписки, новые абоненты, пробные в оплату, с изменением словами', async () => {
    server()
    const root = await showScreen(Overview)
    expect([...root.querySelectorAll('.stat-row .lbl')].map((l) => l.textContent)).toEqual(['Выручка', 'Активные подписки', 'Новые абоненты', 'Пробные в оплату'])
    expect(stat(root, 0)).toBe('Выручка 250,50₽ +151% было 100 ₽')
    expect(root.querySelector('.stat-row .stat-card .chg.up')?.textContent).toBe('+151%')
    expect(stat(root, 2)).toBe('Новые абоненты 3 +200% было 1')
  })

  it('выручка по дням столбиками, прошлый период серой ступенькой, подпись оплат, легенда', async () => {
    server()
    const root = await showScreen(Overview)
    const card = root.querySelector('.mid .card')!
    expect(text(card.querySelector('h2'))).toBe('Выручка по дням')
    expect(text(card.querySelector('.card-h p'))).toBe('2 оплаты против 1')
    // Оплаты были в один день из семи: один столбик, дни без оплат пустые.
    expect(card.querySelectorAll('.chart path.bar')).toHaveLength(1)
    expect(card.querySelector('.chart path.prev')?.getAttribute('d')).toMatch(/^M0,[\d.]+H/)
    expect(card.querySelector('.chart path.cur')).toBeNull()
    expect([...card.querySelectorAll('.chart .x span')].at(-1)?.textContent).toBe('сегодня')
    expect([...card.querySelectorAll('.legend span')].map((x) => x.textContent)).toEqual(['26 дек 2025 - 1 янв 2026', 'прошлые 30 дней'])
  })

  it('наведение на день: дата, сумма и прошлый период', async () => {
    server()
    const root = await showScreen(Overview)
    root.querySelector('.chart .plot')!.dispatchEvent(new PointerEvent('pointermove', { clientX: 1, bubbles: true }))
    await settle()
    expect(text(root.querySelector('.chart .tip'))).toBe('Пт, 26 декабря 0 ₽ в прошлом периоде 0 ₽')
  })

  it('за год столбик на неделю: последняя кончается сегодня', async () => {
    const days = Array.from({ length: 365 }, (_, i) => (i % 3 ? 0 : 10000))
    server({ 'GET /overview': { ...overview, period: 'year', from: '2025-01-02', days, prev_days: days } })
    const root = await showScreen(Overview)
    const card = root.querySelector('.mid .card')!
    expect(text(card.querySelector('h2'))).toBe('Выручка по неделям')
    expect(card.querySelectorAll('.chart path.bar')).toHaveLength(53)
  })

  it('без оплат в обоих периодах вместо графика пояснение, у выручки нет изменения', async () => {
    server({ 'GET /overview': { ...overview, days: [0, 0], prev_days: [0, 0], revenue_pct: null } })
    const root = await showScreen(Overview)
    expect(root.querySelector('.chart')).toBeNull()
    expect(root.querySelector('.quiet')?.textContent).toContain('Оплат за этот и прошлый период не было')
    expect(root.querySelector('.stat-row .stat-card')?.querySelector('.chg')).toBeNull()
  })

  it('пользователи бота: всего, новые за период, подключились и нет из новых, заблокировали из всех', async () => {
    const joins = overview.joins.map((j, i) => (i === 6 ? { new: 3, connected: 2 } : j))
    server({ 'GET /overview': { ...overview, period: '7d', joins, now: { ...overview.now, connected: 2, blocked: 1 } } })
    const root = await showScreen(Overview)
    const card = root.querySelector('.ucard .card')!
    expect(text(card.querySelector('h2'))).toBe('Пользователи бота')
    expect(text(card.querySelector('.utotal'))).toBe('4')
    expect(text(card.querySelector('.added'))).toBe('+3 за 7 дней')
    expect([...card.querySelectorAll('.ubreak .grp')].map(text)).toEqual(['Из новых', 'Из всех'])
    expect([...card.querySelectorAll('.ubreak .uline')].map(text)).toEqual(['Подключились 2 67%', 'Не подключились 1 33%', 'Заблокировали бота 1 25%'])
    // Один день с новыми: снизу двое подключившихся, сверху один не подключившийся, прошлый период ступенькой.
    expect(card.querySelectorAll('.jchart path.bar')).toHaveLength(1)
    expect(card.querySelectorAll('.jchart path.idle')).toHaveLength(1)
    expect(card.querySelector('.jchart path.prev')?.getAttribute('d')).toMatch(/^M0,[\d.]+H/)
    expect([...card.querySelectorAll('.jchart .x span')].at(-1)?.textContent).toBe('сегодня')
    expect(text(card.querySelector('.legend'))).toBe('прошлые 7 дней')
  })

  it('наведение на день новых: сколько пришли, подключились, не подключились и прошлый период', async () => {
    const joins = overview.joins.map((j, i) => (i === 6 ? { new: 3, connected: 2 } : j))
    server({ 'GET /overview': { ...overview, period: '7d', joins } })
    const root = await showScreen(Overview)
    const plot = root.querySelector('.jchart .plot') as HTMLElement
    Object.defineProperty(plot, 'clientWidth', { value: 740, configurable: true })
    plot.getBoundingClientRect = () => ({ left: 0 }) as DOMRect
    plot.dispatchEvent(new PointerEvent('pointermove', { clientX: 1, bubbles: true }))
    await settle()
    expect(text(root.querySelector('.jchart .tip'))).toBe('Пт, 26 декабря Пришли 0 человек подключились 0 не подключились 0 в прошлом периоде 0 человек')
  })

  it('новые за сегодня по часам: подписи часов и подсказка часа', async () => {
    const joins = Array.from({ length: 24 }, (_, i) => (i === 13 ? { new: 5, connected: 1 } : { new: 0, connected: 0 }))
    server({ 'GET /overview': { ...overview, period: 'today', from: '2026-01-01', to: '2026-01-01', hourly: true, joins, prev_joins: joins } })
    const root = await showScreen(Overview)
    expect([...root.querySelectorAll('.jchart .x span')].map((x) => x.textContent)).toEqual(['0:00', '6:00', '12:00', '18:00', '23:00'])
    expect(root.querySelectorAll('.jchart path.bar')).toHaveLength(1)
  })

  it('откуда пришли: кампании по названию, приглашения, без метки последним, доли от пришедших', async () => {
    const sources = [
      { kind: 'campaign', campaign_id: 2, name: 'TikTok', new: 6, connected: 2, paid: 1 },
      { kind: 'referral', campaign_id: 0, name: '', new: 1, connected: 1, paid: 0 },
      { kind: 'none', campaign_id: 0, name: '', new: 3, connected: 0, paid: 0 },
    ]
    server({ 'GET /overview': { ...overview, sources } })
    const root = await showScreen(Overview)
    const table = root.querySelector('.ucard .srcs table')!
    expect(text(table.querySelector('caption'))).toBe('Откуда пришли без метки: не по ссылке кампании и не по приглашению')
    expect([...table.querySelectorAll('thead th')].map(text)).toEqual(['Источник', 'Пришли', 'Подключились', 'Оплатили'])
    expect([...table.querySelectorAll('tbody tr')].map((tr) => [...tr.children].map(text).join(' '))).toEqual([
      'TikTok 6 60% 2 33% 1 17%',
      'По приглашению 1 10% 1 100% 0 0%',
      'Без метки 3 30% 0 0% 0 0%',
    ])
    expect([...table.querySelectorAll<HTMLElement>('.meter i')].map((i) => i.style.width)).toEqual(['60%', '10%', '30%'])
    expect(table.querySelector('tbody tr:last-child')?.classList.contains('none')).toBe(true)
  })

  it('без новых за период таблицы источников нет', async () => {
    server({ 'GET /overview': { ...overview, sources: [] } })
    const root = await showScreen(Overview)
    expect(root.querySelector('.srcs')).toBeNull()
  })

  it('без новых в обоих периодах вместо графика пользователей пояснение', async () => {
    const none = overview.joins.map(() => ({ new: 0, connected: 0 }))
    server({ 'GET /overview': { ...overview, joins: none, prev_joins: none } })
    const root = await showScreen(Overview)
    expect(root.querySelector('.jchart')).toBeNull()
    expect(text(root.querySelector('.ucard .quiet'))).toBe('Новых за этот и прошлый период не было.')
  })

  it('«Нужно внимание»: у каждого пункта пояснение и кнопка экрана решения, первая главная', async () => {
    server()
    const root = await showScreen(Overview)
    const attn = root.querySelector('.attn')!
    expect(text(attn.querySelector('h2'))).toBe('Нужно внимание')
    expect(text(attn.querySelector('.n'))).toBe('3')
    expect([...attn.querySelectorAll('.att b')].map((b) => b.textContent)).toEqual([
      '2 платежа ждут ответа кассы',
      'Группа уведомлений не привязана',
      'Включены техработы',
    ])
    const go = [...attn.querySelectorAll<HTMLAnchorElement>('.go a')]
    expect(go.map((a) => [a.textContent, a.getAttribute('href')])).toEqual([
      ['Проверить', '#/money/payments/pending'],
      ['Привязать', '#/system/notifications'],
      ['Открыть', '#/system/maintenance'],
    ])
    expect(go.map((a) => a.classList.contains('primary'))).toEqual([true, false, false])
  })

  it('сигналов нет: одна строка «Всё в порядке», без счётчика', async () => {
    server({ 'GET /attention': golden<AdminAttention>('admin_attention_ok') })
    const root = await showScreen(Overview)
    expect(text(root.querySelector('.attn .line'))).toBe('Всё в порядке')
    expect(root.querySelector('.attn .att, .attn .n')).toBeNull()
  })

  it('последние платежи: только оплаченные, шесть строк, строка ведёт в карточку, ссылка на все платежи', async () => {
    const calls = server()
    const root = await showScreen(Overview)
    expect(calls.some((c) => c.path === '/payments?status=paid')).toBe(true)
    expect(root.querySelectorAll('.last tbody tr')).toHaveLength(6)
    expect(root.querySelector('.last a.more')?.getAttribute('href')).toBe('#/money/payments')
    expect(root.querySelector('.last a.row-link')?.getAttribute('href')).toBe('#/users/10')
    expect([...root.querySelectorAll('.last th')].map((th) => th.textContent)).toEqual(['Абонент', 'Касса', 'Время', 'Сумма'])
    for (const td of root.querySelectorAll('.last td')) expect(td.hasAttribute('data-label')).toBe(true)
  })

  it('ошибка ядра видна, остальное работает', async () => {
    server({ 'GET /overview': [500, { code: 'E500', text: 'сломалось' }] })
    const root = await showScreen(Overview)
    expect(root.querySelector('.note.danger')?.textContent).toContain('сломалось')
    expect(root.querySelector('.attn')).not.toBeNull()
  })
})

// Одно место для каждой цифры и фразы: сигналы «Нужно внимание» только на Сводке, в меню только счётчик.
describe('одно место', () => {
  const sources = import.meta.glob(['./*.svelte', './ui/*.svelte'], { query: '?raw', eager: true, import: 'default' }) as Record<string, string>
  const count = (hay: string, needle: string) => hay.split(needle).length - 1

  it('фраза «Нужно внимание» и сигналы ядра только в Attention, их рисует только Сводка', () => {
    for (const [name, src] of Object.entries(sources)) {
      const markup = src.replace(/<script[\s\S]*?<\/script>|<style>[\s\S]*?<\/style>|<!--[\s\S]*?-->/g, '')
      if (name !== './Attention.svelte') expect(markup, name).not.toContain('Нужно внимание')
      if (name !== './Attention.svelte') expect(src, name).not.toMatch(/signalView/)
      if (!['./Overview.svelte', './Attention.svelte'].includes(name)) expect(src, name).not.toMatch(/<Attention\b/)
    }
  })

  it('на Сводке сигнал ждущих платежей одной строкой, в меню у «Платежей» только число, выручка одной цифрой', async () => {
    location.hash = '#/overview'
    resetMenu()
    server({ 'GET /me': golden<AdminMe>('admin_me_owner'), 'GET /menu': golden<AdminMenu>('admin_menu'), 'GET /confirms': { items: [] } })
    const root = await showScreen(App)
    await settle()
    const all = root.textContent ?? ''
    expect(count(all, 'Нужно внимание')).toBe(1)
    expect(count(all, 'ждут ответа кассы')).toBe(1)
    expect(count(all, '250,50')).toBe(1)
    expect(text(root.querySelector('.side a[href="#/money/payments"]'))).toBe('Платежи3')
    expect(text(root.querySelector('.page-head'))).not.toMatch(/ждут|внимание/)
  })
})

describe('быстрые действия в заголовке страницы', () => {
  async function open(me: AdminMe, menu: string) {
    location.hash = '#/overview'
    resetMenu()
    server({ 'GET /me': me, 'GET /menu': golden<AdminMenu>(menu), 'GET /confirms': { items: [] } })
    const root = await showScreen(App)
    await settle()
    root.querySelector<HTMLButtonElement>('.page-head button[aria-haspopup="menu"]')?.click()
    await settle()
    return [...root.querySelectorAll('.page-head [role=menuitem]')].map((a) => [a.textContent, a.getAttribute('href')])
  }

  it('владелец видит все четыре, каждое ведёт на свой экран', async () => {
    expect(await open(golden<AdminMe>('admin_me_owner'), 'admin_menu')).toEqual([
      ['Выдать дни', '#/users'],
      ['Начислить на баланс', '#/users'],
      ['Промокод', '#/sales/promos'],
      ['Рассылка', '#/sales/broadcasts'],
    ])
  })

  it('кнопка «Действия» названа подписью, на телефоне значком; период растянут в той же строке', async () => {
    location.hash = '#/overview'
    resetMenu()
    server({ 'GET /me': golden<AdminMe>('admin_me_owner'), 'GET /menu': golden<AdminMenu>('admin_menu'), 'GET /confirms': { items: [] } })
    const root = await showScreen(App)
    await settle()
    const b = root.querySelector<HTMLButtonElement>('.page-head button[aria-haspopup="menu"]')!
    expect(b.getAttribute('aria-label')).toBe('Действия')
    expect(b.querySelector('.txt')?.textContent).toBe('Действия')
    expect(b.querySelector('svg.dots')).not.toBeNull()
    const phone = (src: string) => src.slice(src.indexOf('@media (max-width: 640px)'))
    expect(phone(moreSource)).toMatch(/\.txt,[^{]*svg\.chev\)\s*{\s*display:\s*none/)
    expect(phone(headSource)).toMatch(/\.ph-a\s*{\s*flex:\s*1 1 auto/)
    expect(phone(overviewSource)).toMatch(/\.acts\s*{\s*flex:\s*1 1 100%/)
    expect(phone(overviewSource)).toMatch(/\.period\s*{\s*flex:\s*1/)
  })

  it('помощник без прав на выдачу, промокоды и рассылки их не видит', async () => {
    const helper = { ...golden<AdminMe>('admin_me_helper'), perms: ['users', 'stats'] }
    expect(await open(helper, 'admin_menu_helper')).toEqual([])
  })
})
