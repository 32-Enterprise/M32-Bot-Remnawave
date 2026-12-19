import { describe, expect, it } from 'vitest'
import type { AdminBroadcast } from '../lib/types.gen'
import { golden } from '../lib/testing/golden'
import { bcView } from './broadcastView'

describe('рассылки на эталонах API', () => {
  it('черновик можно проверить на себе, запустить и отменить', () => {
    const v = bcView(golden<AdminBroadcast>('admin_broadcast_draft'))
    expect(v.status).toBe('Черновик')
    expect([v.canTest, v.canStart, v.canCancel, v.running]).toEqual([true, true, true, false])
    expect(v.progress).toBe(0)
    expect(v.counts).toBe('Ещё не запускалась')
  })

  it('идущая показывает прогресс и отменяется', () => {
    const v = bcView(golden<AdminBroadcast>('admin_broadcast_running'))
    expect(v.status).toBe('Идёт')
    expect(v.progress).toBe(83) // 25 из 30
    expect(v.counts).toBe('Доставлено 25 из 30')
    expect([v.canTest, v.canStart, v.canCancel, v.running]).toEqual([false, false, true, true])
  })

  it('законченную не тронуть, длинный текст обрезается', () => {
    const b = { ...golden<AdminBroadcast>('admin_broadcast_running'), status: 'done', text: 'я'.repeat(200) }
    const v = bcView(b)
    expect([v.canTest, v.canStart, v.canCancel]).toEqual([false, false, false])
    expect(v.text.length).toBe(81)
    expect(v.tone).toBe('ok')
  })

  it('неудачи и блокировки в строке счёта, только если были', () => {
    const b = { ...golden<AdminBroadcast>('admin_broadcast_running'), status: 'done', sent: 20, failed: 3, blocked: 7, total: 30 }
    expect(bcView(b).counts).toBe('Доставлено 20 из 30, не удалось 3, заблокировали бота 7')
  })

  it('в таблице текст без тегов Telegram', () => {
    const b = { ...golden<AdminBroadcast>('admin_broadcast_draft'), text: '<b>Пробный скоро кончится</b>\nПродлите &amp; сэкономьте' }
    expect(bcView(b).text).toBe('Пробный скоро кончится Продлите & сэкономьте')
  })
})
