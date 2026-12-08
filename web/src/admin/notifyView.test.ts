import { describe, expect, it } from 'vitest'
import type { AdminNotify, AdminSetting } from '../lib/types.gen'
import { golden } from '../lib/testing/golden'
import { bindHint, extraSettings, notifyView } from './notifyView'

describe('уведомления на эталоне API', () => {
  it('группа привязана, семь тем, у безопасности нет выключателя', () => {
    const v = notifyView(golden<AdminNotify>('admin_notifications'))
    expect(v.bound).toBe(true)
    expect(v.state).toBe('Группа привязана')
    expect(v.topics).toHaveLength(7)
    const sec = v.topics.find((t) => t.id === 'security')!
    expect(sec.canToggle).toBe(false)
    expect(sec.enabled).toBe(true)
    expect(v.topics.filter((t) => t.canToggle)).toHaveLength(6)
  })

  it('группа с темами и правами бота: не хватает закрепа', () => {
    const v = notifyView(golden<AdminNotify>('admin_notify_group'))
    expect(v.group).toMatchObject({ title: 'Админы', status: 'админ', reachable: true, forum: true })
    expect(v.group?.rights.map((r) => r.ok)).toEqual([true, true, false])
    expect(v.group?.problem).toBe('Боту не хватает прав: закреп сообщений. Дайте их в настройках админов группы')
    expect(v.topics.find((t) => t.id === 'payments')).toMatchObject({ thread: '№ 11', created: true })
    expect(v.topics.find((t) => t.id === 'new')).toMatchObject({ thread: 'не создана', created: false })
  })

  it('Telegram не ответил о группе, группа без тем', () => {
    const n = golden<AdminNotify>('admin_notify_group')
    expect(notifyView({ ...n, group: { ...n.group!, reachable: false } }).group?.problem).toContain('Telegram не ответил')
    expect(notifyView({ ...n, group: { ...n.group!, forum: false } }).group?.problem).toContain('выключены темы')
  })

  it('без группы: шаги мастера, группы нет', () => {
    const n = golden<AdminNotify>('admin_notify_group')
    const v = notifyView({ ...n, bound: false, group: null })
    expect(v.group).toBeNull()
    expect(v.state).toBe('Группа не привязана')
  })

  it('запасная подсказка с кодом', () => {
    expect(bindHint('abc123')).toBe('Добавьте бота в группу с темами и отправьте там: /bind abc123')
  })

  it('сводка и напоминания здесь же, выключатели тем отдельно', () => {
    const s = (key: string, screen: string, kind = 'string'): AdminSetting => ({ key, screen, kind, group: 'notify', desc: '', default: '',
      value: '', changed: false, secret: false, confirm: false, restart: false })
    const got = extraSettings([s('notify.payments', 'notify', 'bool'), s('summary.hour', 'notify', 'int'), s('remind.days', 'notify'),
      s('notify.connect_minutes', 'notify', 'int'), s('trial.days', '', 'int')])
    expect(got.map((x) => x.key)).toEqual(['summary.hour', 'remind.days', 'notify.connect_minutes'])
  })
})
