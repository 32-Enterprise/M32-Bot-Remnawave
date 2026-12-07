import { afterEach, describe, expect, it } from 'vitest'
import { golden } from '../lib/testing/golden'
import type { AdminStats } from '../lib/types.gen'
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
    expect(calls[0]?.path).toBe('/stats')
    expect(root.querySelector('h1')?.textContent).toBe('Сводка')
    expect((root.querySelector('#of') as HTMLInputElement).value).toBe('2026-01-01')
    expect(button(root, 'Сегодня').getAttribute('aria-pressed')).toBe('true')

    button(root, '7 дней').click()
    await settle()
    expect(calls[1]?.path).toBe('/stats?from=2025-12-26&to=2026-01-01')
    expect(button(root, '7 дней').getAttribute('aria-pressed')).toBe('true')
    expect((root.querySelector('#of') as HTMLInputElement).value).toBe('2025-12-26')

    button(root, '30 дней').click()
    await settle()
    expect(calls[2]?.path).toBe('/stats?from=2025-12-03&to=2026-01-01')
  })

  it('полоса цифр, столбик дня, касса с названием', async () => {
    fakeServer({ 'GET /stats': stats('2026-01-01', '2026-01-01') })
    const root = await showScreen(Overview)
    const labels = [...root.querySelectorAll('.stats dt')].map((x) => x.textContent)
    expect(labels).toEqual(['Выручка', 'Новые абоненты', 'Пробные', 'Первые оплаты', 'Активные подписки'])
    expect(root.querySelectorAll('.chart .bar')).toHaveLength(1)
    expect(root.textContent).toContain('Перевод по реквизитам')
    for (const td of root.querySelectorAll('td')) expect(td.hasAttribute('data-label')).toBe(true)
  })

  it('зависшие задачи панели со ссылками на абонентов', async () => {
    fakeServer({ 'GET /stats': { ...stats('2026-01-01', '2026-01-01'), stuck_tasks: 2, stuck_users: [7, 9] } })
    const root = await showScreen(Overview)
    const links = [...root.querySelectorAll('.note a')].map((a) => a.getAttribute('href'))
    expect(links).toEqual(['#/users/7', '#/users/9'])
  })
})
