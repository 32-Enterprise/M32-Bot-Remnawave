import { afterEach, describe, expect, it, vi } from 'vitest'
import { golden } from '../lib/testing/golden'
import type { AdminNotify, AdminSetting } from '../lib/types.gen'
import Notify from './Notify.svelte'
import { WAIT_MS } from './notifyView'
import { button, fakeServer, settle, showScreen, unmountScreen } from './testServer'
import { confirms } from './ui/confirms.svelte'

afterEach(() => {
  vi.useRealTimers()
  confirms.stop()
  unmountScreen()
})

const group = golden<AdminNotify>('admin_notify_group')
const unbound: AdminNotify = { ...group, bound: false, group: null, topics: group.topics.map((t) => ({ ...t, thread: 0 })) }
const setting = (key: string, value: string): AdminSetting => ({ key, value, screen: 'notify', kind: 'int', group: 'notify', desc: 'Час сводки',
  default: '9', changed: false, secret: false, confirm: false, restart: false })
const settings = {
  items: [{ ...setting('notify.payments', 'true'), kind: 'bool' }, setting('summary.hour', '9'), setting('notify.connect_minutes', '15'),
    { ...setting('trial.days', '3'), screen: '' }],
}
const link = 'https://t.me/test_bot?startgroup=abc&admin=manage_topics+delete_messages+pin_messages'

describe('экран «Уведомления»: мастер группы', () => {
  it('нет группы: шаги, «Подключить группу» даёт ссылку startgroup, опрос видит группу', async () => {
    vi.useFakeTimers({ toFake: ['setInterval', 'clearInterval'] })
    let state = unbound
    const calls = fakeServer({
      'GET /notifications': () => state,
      'GET /settings': settings,
      'POST /notifications/code': { code: 'abc', link },
    })
    const root = await showScreen(Notify)
    expect(root.querySelectorAll('.steps li')).toHaveLength(3)
    button(root, 'Подключить группу').click()
    await settle()
    expect(root.querySelector<HTMLAnchorElement>('.steps a')?.href).toBe(link)
    expect(root.textContent).toContain('/bind abc')
    expect(root.textContent).toContain('Ждём группу')

    vi.advanceTimersByTime(WAIT_MS)
    await settle()
    expect(calls.filter((c) => c.path === '/notifications')).toHaveLength(2)
    expect(root.querySelector('.steps')).not.toBeNull()

    state = group // бот принял /start <код> в группе
    vi.advanceTimersByTime(WAIT_MS)
    await settle()
    expect(root.querySelector('.steps')).toBeNull()
    expect(root.querySelector('.split h2')?.textContent).toBe('Админы')
    expect(root.querySelector('[role=status]')?.textContent).toBe('Группа подключена')
    vi.advanceTimersByTime(WAIT_MS * 3)
    await settle()
    expect(calls.filter((c) => c.path === '/notifications')).toHaveLength(3) // опрос снят
  })
})

describe('экран «Уведомления»: состояние группы', () => {
  it('права бота, темы с номерами, сводка и напоминания здесь же', async () => {
    fakeServer({ 'GET /notifications': group, 'GET /settings': settings })
    const root = await showScreen(Notify)
    expect(root.textContent).toContain('Боту не хватает прав: закреп сообщений')
    expect(root.textContent).toContain('№ 11')
    expect(root.textContent).toContain('summary.hour')
    expect(root.textContent).toContain('notify.connect_minutes')
    expect(root.textContent).not.toContain('notify.payments')
    expect(root.textContent).not.toContain('trial.days')
    for (const td of root.querySelectorAll('td')) expect(td.hasAttribute('data-label')).toBe(true)
  })

  it('«Проверить»: тема не найдена, совет пересоздать, «Пересоздать темы»', async () => {
    const calls = fakeServer({
      'GET /notifications': group,
      'GET /settings': settings,
      'POST /notifications/check': (b: unknown) => ({ topic: (b as { topic: string }).topic, delivered: false }),
      'POST /notifications/topics': group,
    })
    const root = await showScreen(Notify)
    button(root, 'Проверить').click()
    await settle()
    expect(calls.find((c) => c.path === '/notifications/check')?.body).toEqual({ topic: 'payments' })
    expect(root.textContent).toContain('тема не найдена')
    expect(root.textContent).toContain('Тему удалили в Telegram')
    button(root, 'Пересоздать темы').click()
    await settle()
    expect(calls.some((c) => c.method === 'POST' && c.path === '/notifications/topics')).toBe(true)
    expect(root.textContent).not.toContain('тема не найдена')
  })

  it('выключатель темы пишет notify.*, у безопасности выключателя нет', async () => {
    const calls = fakeServer({
      'GET /notifications': group,
      'GET /settings': settings,
      'POST /settings/set': { pending: false, confirm_id: 0, expires_at: null },
    })
    const root = await showScreen(Notify)
    const switches = root.querySelectorAll<HTMLInputElement>('td input[role=switch]')
    expect(switches).toHaveLength(6)
    switches[1]!.click()
    await settle()
    expect(calls.find((c) => c.path === '/settings/set')?.body).toEqual({ key: 'notify.trials', value: 'false' })
    expect(root.textContent).toContain('всегда включена')
  })

  it('«Отвязать» в опасной зоне возвращает мастер', async () => {
    fakeServer({ 'GET /notifications': group, 'GET /settings': settings, 'POST /notifications/unbind': unbound })
    const root = await showScreen(Notify)
    button(root, 'Отвязать').click()
    await settle()
    expect(root.querySelector('.steps')).not.toBeNull()
    expect(root.querySelector('.danger-zone')).toBeNull()
  })
})
