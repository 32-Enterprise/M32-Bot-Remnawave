import { afterEach, describe, expect, it } from 'vitest'
import { golden } from '../lib/testing/golden'
import type { AdminPaymentList, AdminStats } from '../lib/types.gen'
import Overview from './Overview.svelte'
import { button, fakeServer, settle, showScreen, unmountScreen } from './testServer'

afterEach(unmountScreen)

// Сервер живёт в другом поясе, чем браузер: его «сегодня» 2026-01-01, а у браузера может быть уже 2 января.
const stats = (from: string, to: string): AdminStats => ({ ...golden<AdminStats>('admin_stats'), from, to })

describe('экран «Сводка»', () => {
  it('первый запрос без дат, быстрые периоды от сегодняшнего дня сервера', async () => {
    const calls = fakeServer({
      'GET /stats': (_: unknown, path: string) => {
        const q = new URLSearchParams(path.split('?')[1] ?? '')
        return stats(q.get('from') ?? '2026-01-01', q.get('to') ?? '2026-01-01')
      },
    })
    const root = await showScreen(Overview)
    await settle()
    const asked = () => calls.filter((c) => c.path.startsWith('/stats')).map((c) => c.path)
    // Второй запрос каждого раза: прошлый период той же длины для стрелок.
    expect(asked()[0]).toBe('/stats')
    expect(asked()[1]).toBe('/stats?from=2025-12-31&to=2025-12-31')
    expect(root.querySelector('h1')?.textContent).toBe('Сводка')
    expect((root.querySelector('#of') as HTMLInputElement).value).toBe('2026-01-01')
    expect(button(root, 'Сегодня').getAttribute('aria-pressed')).toBe('true')

    button(root, '7 дней').click()
    await settle()
    await settle()
    expect(asked()[2]).toBe('/stats?from=2025-12-26&to=2026-01-01')
    expect(button(root, '7 дней').getAttribute('aria-pressed')).toBe('true')
    expect((root.querySelector('#of') as HTMLInputElement).value).toBe('2025-12-26')

    button(root, '30 дней').click()
    await settle()
    await settle()
    expect(asked().at(-2)).toBe('/stats?from=2025-12-03&to=2026-01-01')
  })

  it('выручка крупно, полоса цифр, столбик дня, касса с названием, последние платежи', async () => {
    fakeServer({ 'GET /stats': stats('2026-01-01', '2026-01-01'), 'GET /payments': golden<AdminPaymentList>('admin_payments_list') })
    const root = await showScreen(Overview)
    expect(root.querySelector('.hero h2')?.textContent).toBe('Выручка')
    expect(root.querySelector('.hero-sum')?.textContent?.replace(/\s/g, ' ')).toBe('1 000,00 ₽')
    const labels = [...root.querySelectorAll('.stats dt')].map((x) => x.textContent)
    expect(labels).toEqual(['Новые абоненты', 'Пробные', 'Первые оплаты', 'Активные подписки'])
    // Один день: один столбик нормальной ширины, не во всю ширину графика.
    const bars = [...root.querySelectorAll('.chart rect.bar')]
    expect(bars).toHaveLength(1)
    expect(Number(bars[0]!.getAttribute('width'))).toBeLessThanOrEqual(40)
    expect(root.textContent).toContain('Перевод по реквизитам')
    const recent = root.querySelectorAll('.recent li')
    expect(recent.length).toBeGreaterThan(0)
    expect(recent.length).toBeLessThanOrEqual(6)
    expect(root.querySelector('.recent a[href="#/payments"]')).not.toBeNull()
    for (const td of root.querySelectorAll('td')) expect(td.hasAttribute('data-label')).toBe(true)
  })

  it('стрелки к прошлому периоду: прошлый период ответил', async () => {
    fakeServer({
      'GET /stats': (_: unknown, path: string) =>
        path.includes('to=2025-12-31') ? { ...stats('2025-12-31', '2025-12-31'), new_users: 9 } : stats('2026-01-01', '2026-01-01'),
    })
    const root = await showScreen(Overview)
    await settle()
    const deltas = [...root.querySelectorAll('.stat-delta')].map((d) => d.textContent)
    expect(deltas).toContain('78 %, было 9')
  })

  it('зависшие задачи панели со ссылками на абонентов', async () => {
    fakeServer({ 'GET /stats': { ...stats('2026-01-01', '2026-01-01'), stuck_tasks: 2, stuck_users: [7, 9] } })
    const root = await showScreen(Overview)
    const links = [...root.querySelectorAll('.note a')].map((a) => a.getAttribute('href'))
    expect(links).toEqual(['#/users/7', '#/users/9'])
  })
})
