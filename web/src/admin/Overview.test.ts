import { afterEach, describe, expect, it } from 'vitest'
import { golden } from '../lib/testing/golden'
import type { AdminAttention, AdminMe, AdminMenu, AdminOverview, AdminPayment, AdminPaymentList } from '../lib/types.gen'
import App from './App.svelte'
import Overview from './Overview.svelte'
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
    expect(text(root.querySelector('.lbl'))).toBe('Выручка за 7 дней')
  })

  it('выручка крупно с ростом к прошлому периоду и графиком с пунктиром прошлого', async () => {
    server()
    const root = await showScreen(Overview)
    expect(text(root.querySelector('.big'))).toBe('250,50₽')
    expect(text(root.querySelector('.rev-n .delta.up'))).toBe('+151%')
    expect(text(root.querySelector('.rev-p'))).toBe('было 100 ₽ с 19 декабря 2025 по 25 декабря 2025, 2 оплаты против 1')
    expect(root.querySelector('.chart path.cur')).not.toBeNull()
    expect(root.querySelector('.chart path.prev')).not.toBeNull()
    expect([...root.querySelectorAll('.chart .x span')].at(-1)?.textContent).toBe('сегодня')
    expect([...root.querySelectorAll('.legend span')].map((x) => x.textContent)).toEqual(['26 дек 2025 - 1 янв 2026', 'прошлые 30 дней'])
  })

  it('без оплат в обоих периодах вместо графика пояснение', async () => {
    server({ 'GET /overview': { ...overview, days: [0, 0], prev_days: [0, 0], revenue_pct: null } })
    const root = await showScreen(Overview)
    expect(root.querySelector('.chart')).toBeNull()
    expect(root.querySelector('.quiet')?.textContent).toContain('Оплат за этот и прошлый период не было')
    expect(root.querySelector('.rev-n .delta')).toBeNull()
  })

  it('«Нужно внимание»: у каждого пункта пояснение и кнопка экрана решения, первая главная', async () => {
    server()
    const root = await showScreen(Overview)
    const attn = root.querySelector('.attn')!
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

  it('сигналов нет: одна строка «Всё в порядке»', async () => {
    server({ 'GET /attention': golden<AdminAttention>('admin_attention_ok') })
    const root = await showScreen(Overview)
    expect(text(root.querySelector('.attn'))).toBe('Всё в порядке')
    expect(root.querySelector('.attn .att')).toBeNull()
  })

  it('полоса цифр и кассы за период', async () => {
    server()
    const root = await showScreen(Overview)
    expect([...root.querySelectorAll('.kpi .l')].map((l) => l.textContent)).toEqual(['Активные подписки', 'Новые абоненты', 'Пробные в оплату', 'Средний чек'])
    expect(text(root.querySelectorAll('.kpi')[1])).toBe('Новые абоненты 3 +200% было 1')
    expect(text(root.querySelector('.barr'))).toBe('Перевод по реквизитам 250,50 ₽ 100%')
    // Полоса доли только под названием: край полосы не режет сумму и долю, у самой большой кассы она во всё название.
    const fill = root.querySelector<HTMLElement>('.barr .t > .fill')
    expect(fill?.style.width).toBe('100%')
    expect(root.querySelector('.barr .amt .fill, .barr .sh .fill, .barr > .fill')).toBeNull()
  })

  it('последние платежи: только оплаченные, шесть строк, ссылка на все платежи', async () => {
    const calls = server()
    const root = await showScreen(Overview)
    expect(calls.some((c) => c.path === '/payments?status=paid')).toBe(true)
    expect(root.querySelectorAll('.last tbody tr')).toHaveLength(6)
    expect(root.querySelectorAll('.last li')).toHaveLength(6)
    expect(root.querySelector('.last a.more')?.getAttribute('href')).toBe('#/money/payments')
    expect(root.querySelector('.last td a')?.getAttribute('href')).toBe('#/users/10')
    for (const td of root.querySelectorAll('.last td')) expect(td.hasAttribute('data-label')).toBe(true)
  })

  it('ошибка ядра видна, остальное работает', async () => {
    server({ 'GET /overview': [500, { code: 'E500', text: 'сломалось' }] })
    const root = await showScreen(Overview)
    expect(root.querySelector('.note.danger')?.textContent).toContain('сломалось')
    expect(root.querySelector('.attn')).not.toBeNull()
  })
})

describe('быстрые действия в шапке', () => {
  async function open(me: AdminMe, menu: string) {
    location.hash = '#/overview'
    resetMenu()
    server({ 'GET /me': me, 'GET /menu': golden<AdminMenu>(menu), 'GET /confirms': { items: [] } })
    const root = await showScreen(App)
    await settle()
    return [...root.querySelectorAll('.page-head .quick a')].map((a) => [a.textContent, a.getAttribute('href')])
  }

  it('владелец видит все четыре, каждое ведёт на свой экран', async () => {
    expect(await open(golden<AdminMe>('admin_me_owner'), 'admin_menu')).toEqual([
      ['Выдать дни', '#/users'],
      ['Начислить на баланс', '#/users'],
      ['Промокод', '#/sales/promos'],
      ['Рассылка', '#/sales/broadcasts'],
    ])
  })

  it('помощник без прав на выдачу, промокоды и рассылки их не видит', async () => {
    const helper = { ...golden<AdminMe>('admin_me_helper'), perms: ['users', 'stats'] }
    expect(await open(helper, 'admin_menu_helper')).toEqual([])
  })
})
