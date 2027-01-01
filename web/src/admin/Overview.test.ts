import { afterEach, describe, expect, it, vi } from 'vitest'
import { golden } from '../lib/testing/golden'
import type { AdminAttention, AdminMe, AdminMenu, AdminOverview, AdminPayment, AdminPaymentList } from '../lib/types.gen'
import App from './App.svelte'
import Overview from './Overview.svelte'
import overviewSource from './Overview.svelte?raw'
import moreSource from './ui/MoreMenu.svelte?raw'
import headSource from './ui/PageHeader.svelte?raw'
import { menuLive, resetMenu } from './menuState.svelte'
import { shell } from './ui/shell.svelte'
import { session } from './session.svelte'
import { button, fakeServer, settle, showScreen, unmountScreen } from './testServer'

const overview = golden<AdminOverview>('admin_overview')
const attention = golden<AdminAttention>('admin_attention')
const paid = (id: number, amount: number): AdminPayment => ({ ...golden<AdminPaymentList>('admin_payments_list').items[0]!, id, amount, status: 'paid' })
const payments: AdminPaymentList = {
  items: Array.from({ length: 8 }, (_, i) => paid(20 - i, 24900)),
  next: 0,
  next_at: '',
  gateways: [],
  total: { count: 8, amount: 8 * 24900 },
  today: '2026-01-01',
}

const ofPeriod = (_: unknown, path: string) => ({ ...overview, period: new URLSearchParams(path.split('?')[1]).get('period') })

function server(extra: Record<string, unknown> = {}) {
  return fakeServer({ 'GET /overview': ofPeriod, 'GET /attention': attention, 'GET /payments': payments, ...extra })
}

const text = (el: Element | null | undefined) => el?.textContent?.replace(/\s+/g, ' ').trim()

// В jsdom у элементов нет ширины, а подписи концов и лучшего дня график ставит только на широком экране.
const wide = () => vi.spyOn(HTMLElement.prototype, 'clientWidth', 'get').mockReturnValue(1000)

afterEach(() => {
  vi.restoreAllMocks()
  unmountScreen()
  session.me = null
  location.hash = ''
})

const figure = (root: HTMLElement, i: number) => text(root.querySelectorAll('.sales dl > div')[i])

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
    expect(root.querySelector('.sales')?.getAttribute('aria-label')).toBe('Продажи за 7 дней')
  })

  it('выручка крупно со сравнением словами, рядом четыре цифры с изменением и прошлым значением', async () => {
    server()
    const root = await showScreen(Overview)
    expect(text(root.querySelector('.sales .main'))).toBe('Выручка за 30 дней 250,50₽ На 150,50 ₽ больше, чем за прошлые 30 дней')
    expect([...root.querySelectorAll('.sales dt')].slice(0, 4).map((l) => l.textContent)).toEqual(['Активные подписки', 'Новые абоненты', 'Пробные в оплату', 'Средний чек'])
    expect(figure(root, 1)).toBe('Новые абоненты 3 в 3 раза больше, было 1')
    expect(figure(root, 2)).toBe('Пробные в оплату - раньше не было')
  })

  it('график: итог этого и прошлого периода линиями, дни столбиками, концы и лучший день подписаны', async () => {
    wide()
    server()
    const root = await showScreen(Overview)
    const chart = root.querySelector('.sales .chart')!
    // Оплаты были в один день из семи: один столбик, дни без оплат пустые.
    expect(chart.querySelectorAll('rect.bar')).toHaveLength(1)
    expect(chart.querySelector('path.cur')?.getAttribute('d')?.match(/L/g)).toHaveLength(7)
    expect(chart.querySelector('path.prev')?.getAttribute('d')?.match(/L/g)).toHaveLength(7)
    expect([...chart.querySelectorAll('.x span')].at(-1)?.textContent).toBe('сегодня')
    expect([...chart.querySelectorAll('.end')].map(text)).toEqual(['251 ₽эти 30 дней', '100 ₽прошлые 30 дней'])
    expect(text(chart.querySelector('.peak'))).toBe('лучший день 1 янв, 250,50 ₽')
    expect(chart.querySelector('.plot')?.getAttribute('aria-label')).toBe('Выручка за 30 дней: 250,50 ₽. На 150,50 ₽ больше, чем за прошлые 30 дней')
  })

  it('наведение на день: дата, сумма дня, итог с начала и прошлый период к этому дню', async () => {
    server()
    const root = await showScreen(Overview)
    root.querySelector('.chart .plot')!.dispatchEvent(new PointerEvent('pointermove', { clientX: 1, bubbles: true }))
    await settle()
    expect(text(root.querySelector('.chart .tip'))).toBe('Пт, 26 декабря 0 ₽ с начала 0 ₽ прошлые 30 дней 0 ₽')
  })

  it('за год точка на неделю: последняя кончается сегодня', async () => {
    const days = Array.from({ length: 365 }, (_, i) => (i % 3 ? 0 : 10000))
    wide()
    server({ 'GET /overview': { ...overview, period: 'year', from: '2025-01-02', days, prev_days: days } })
    const root = await showScreen(Overview)
    expect(root.querySelectorAll('.chart rect.bar')).toHaveLength(53)
    expect(text(root.querySelector('.peak'))).toMatch(/^лучшая неделя /)
  })

  it('сегодня по часам: у сегодня линия до текущего часа', async () => {
    const hours = [0, 0, 5000]
    const prev_hours = Array.from({ length: 24 }, () => 1000)
    wide()
    server({ 'GET /overview': { ...overview, period: 'today', days: [5000], prev_days: [24000], hours, prev_hours } })
    const root = await showScreen(Overview)
    expect(root.querySelector('path.cur')?.getAttribute('d')?.match(/L/g)).toHaveLength(3)
    expect(root.querySelector('path.prev')?.getAttribute('d')?.match(/L/g)).toHaveLength(24)
    expect(text(root.querySelector('.peak'))).toBe('лучший час 02:00 - 03:00, 50 ₽')
  })

  it('прошлый период без оплат: ни второй линии, ни её подписи, лид говорит словами', async () => {
    wide()
    server({ 'GET /overview': { ...overview, prev_days: overview.prev_days.map(() => 0), prev: { ...overview.prev, revenue: 0, payments: 0 } } })
    const root = await showScreen(Overview)
    expect(root.querySelector('path.prev')).toBeNull()
    expect([...root.querySelectorAll('.chart .end')].map(text)).toEqual(['251 ₽эти 7 дней'])
    expect(text(root.querySelector('.sales .main p'))).toBe('За прошлые 7 дней оплат не было')
  })

  it('без оплат в обоих периодах вместо графика пояснение', async () => {
    server({ 'GET /overview': { ...overview, days: [0, 0], prev_days: [0, 0], revenue_pct: null } })
    const root = await showScreen(Overview)
    expect(root.querySelector('.chart')).toBeNull()
    expect(root.querySelector('.quiet')?.textContent).toContain('График появится с первой оплатой')
  })

  it('«Нужно внимание» строками: цвет повода, суть, пояснение и ссылка на решение, срочное сверху', async () => {
    server()
    const root = await showScreen(Overview)
    const attn = root.querySelector('.attn')!
    expect(text(attn.querySelector('h2'))).toBe('Нужно внимание')
    expect(text(attn.querySelector('.c'))).toBe('4')
    // Срочное сверху: поддержка в тупик (опасность) раньше ждущих платежей, дальше порядок ядра.
    const lines = [...attn.querySelectorAll('li')]
    expect(lines.map((p) => p.className.replace(/svelte-\S+/g, '').trim())).toEqual(['danger', 'warn', 'warn', 'warn'])
    expect(lines.map((p) => p.querySelector('b')?.textContent)).toEqual([
      'Поддержка ведёт в тупик',
      '2 платежа ждут ответа кассы',
      'Группа уведомлений не привязана',
      'Включены техработы',
    ])
    const go = lines.map((p) => p.querySelector<HTMLAnchorElement>('a.go')!)
    expect(go.map((a) => [a.textContent, a.getAttribute('href')])).toEqual([
      ['Указать контакт', '#/settings/support.contact'],
      ['Проверить', '#/money/payments/pending'],
      ['Привязать', '#/system/notifications'],
      ['Открыть', '#/system/maintenance'],
    ])
  })

  it('заявка на вывод обычной строкой после срочного', async () => {
    const withdraw = { kind: 'withdrawals', screen: 'withdrawals', target: '', title: '', count: 1, amount: 80000, since: null, users: [] }
    server({ 'GET /attention': { items: [withdraw, ...attention.items] } })
    const root = await showScreen(Overview)
    expect([...root.querySelectorAll('.attn li')].at(-1)?.className).toContain('accent')
  })

  it('под заголовком активные подписки и дела по числу строк, до ответа строки нет', async () => {
    menuLive.data = { ...golden<AdminMenu>('admin_menu'), active_subs: 18 }
    server()
    await showScreen(Overview)
    expect(shell.head?.note).toBe('18 активных подписок, 4 дела требуют внимания')
    unmountScreen()
    server({ 'GET /attention': golden<AdminAttention>('admin_attention_ok') })
    await showScreen(Overview)
    expect(shell.head?.note).toBe('18 активных подписок, срочных дел нет')
    unmountScreen()
    menuLive.data = null
    server()
    await showScreen(Overview)
    expect(shell.head?.note ?? '').toBe('')
  })

  it('сигналов нет: одна строка «Всё в порядке», без счётчика', async () => {
    server({ 'GET /attention': golden<AdminAttention>('admin_attention_ok') })
    const root = await showScreen(Overview)
    expect(text(root.querySelector('.attn .line'))).toBe('Всё в порядке')
    expect(root.querySelector('.attn li, .attn .c')).toBeNull()
  })

  it('последние платежи: только оплаченные, восемь строк, строка ведёт в карточку, ссылка на все платежи', async () => {
    const calls = server()
    const root = await showScreen(Overview)
    expect(calls.some((c) => c.path === '/payments?status=paid')).toBe(true)
    expect(root.querySelectorAll('.last tbody tr')).toHaveLength(8)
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
    expect(count(root.querySelector('.figs')?.textContent ?? '', '250,50')).toBe(1)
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
