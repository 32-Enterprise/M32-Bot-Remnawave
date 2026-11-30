import { describe, expect, it } from 'vitest'
import type { AdminBotImportReport } from '../lib/types.gen'
import { golden } from '../lib/testing/golden'
import { backupProblem, bots, maxBackupBytes, migrateView } from './migrateView'
import { ApiError, uploader } from './api'

describe('переезд из бота на эталоне API', () => {
  it('отчёт пробного прогона', () => {
    const v = migrateView(golden<AdminBotImportReport>('admin_migrate_preview'))
    expect(v.lines).toEqual([
      'Абонентов: новых 2, дополнено пустых 0, уже были с деньгами или подпиской 0',
      'Балансов: 1 на 150,50 ₽',
      'Подписок: 1',
      'Связей «кто привёл»: 1',
      'Промокодов: 1, из них выключено 0, использований 0',
      'Банов: 1',
    ])
    expect(v.reasons).toEqual([
      'промокод не поддерживается: тип промокода discount не поддерживается: скидок по коду нет: 1',
      'удалён в боте: 1',
    ])
    expect(v.examples).toEqual([
      'абонент 2: удалён в боте',
      'промокод 21: промокод не поддерживается: тип промокода discount не поддерживается: скидок по коду нет',
    ])
    expect(v.warnings).toEqual(['promocodes 21: тип промокода discount не поддерживается: скидок по коду нет'])
    expect(v.warningsTitle).toBe('Предупреждения разбора: 1')
    expect(v.canApply).toBe(true)
  })

  it('нечего переносить: применить нельзя', () => {
    const empty: AdminBotImportReport = {
      source: 'remnashop', created: 0, filled: 0, kept: 0, balances: 0, balance_sum: 0, subs: 0, referrals: 0, promos: 0,
      promos_off: 0, promo_uses: 0, bans: 0, reasons: [{ reason: 'уже перенесён', count: 3 }], skipped: [], warnings: [],
      warning_count: 0,
    }
    const v = migrateView(empty)
    expect(v.canApply).toBe(false)
    expect(v.warningsTitle).toBe('')
  })

  it('только из выбранных ботов и не больше предела', () => {
    expect(bots.map((b) => b.id)).toEqual(['bedolaga', 'remnashop'])
    expect(backupProblem({ size: 0 })).toBe('Файл пустой')
    expect(backupProblem({ size: maxBackupBytes })).toBe('')
    expect(backupProblem({ size: maxBackupBytes + 1 })).toContain('worker import bot')
  })
})

describe('загрузка файла', () => {
  it('шлёт файл как есть с X-Worker и разбирает ответ', async () => {
    const calls: { url: string; init: RequestInit }[] = []
    const upload = uploader(async (url, init) => {
      calls.push({ url: String(url), init: init ?? {} })
      return new Response('{"pending":true,"confirm_id":5}', { status: 200 })
    })
    const file = new Blob(['данные'])
    expect(await upload('/migrate/apply?source=bedolaga', file)).toEqual({ pending: true, confirm_id: 5 })
    expect(calls[0]?.url).toBe('/api/admin/migrate/apply?source=bedolaga')
    expect(calls[0]?.init.body).toBe(file)
    expect(calls[0]?.init.headers).toEqual({ 'X-Worker': '1', 'Content-Type': 'application/octet-stream' })
  })

  it('ошибка сервера с пояснением', async () => {
    const upload = uploader(async () => new Response('{"code":"E1057","text":"Файл не читается","detail":"архив повреждён"}', { status: 400 }))
    const err = await upload('/migrate/preview?source=bedolaga', new Blob(['x'])).catch((e: unknown) => e)
    expect(err).toBeInstanceOf(ApiError)
    expect((err as ApiError).detail).toBe('архив повреждён')
  })
})
