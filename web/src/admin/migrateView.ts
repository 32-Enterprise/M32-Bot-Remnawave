import type { AdminBotImportReport } from '../lib/types.gen'
import { rub } from './format'

// Боты, из которых умеет переезжать Worker, и откуда у них бэкап.
export const bots = [
  { id: 'bedolaga', title: 'Bedolaga', hint: 'архив backup_*.tar.gz из бэкапа бота' },
  { id: 'remnashop', title: 'remnashop', hint: 'дамп db_backup_*.sql из бэкапа в админке' },
]

// Предел файла: сервер проверяет то же самое (core.MaxBotBackup), здесь отказ приходит до отправки.
export const maxBackupBytes = 512 * 1024 * 1024

// backupProblem говорит, чем файл не подходит, или пусто, если подходит.
export function backupProblem(file: { size: number }): string {
  if (file.size === 0) return 'Файл пустой'
  if (file.size > maxBackupBytes) return 'Файл больше 512 МБ: перенесите его командой worker import bot на сервере'
  return ''
}

// migrateView это отчёт пробного прогона переезда: что будет перенесено, что пропущено и почему.
export function migrateView(r: AdminBotImportReport) {
  return {
    lines: [
      `Абонентов: новых ${r.created}, дополнено пустых ${r.filled}, уже были с деньгами или подпиской ${r.kept}`,
      `Балансов: ${r.balances} на ${rub(r.balance_sum)}`,
      `Подписок: ${r.subs}`,
      `Связей «кто привёл»: ${r.referrals}`,
      `Промокодов: ${r.promos}, из них выключено ${r.promos_off}, использований ${r.promo_uses}`,
      `Банов: ${r.bans}`,
    ],
    reasons: r.reasons.map((x) => `${x.reason}: ${x.count}`),
    examples: r.skipped.map((s) => `${s.promo ? 'промокод' : 'абонент'} ${s.ref}: ${s.reason}`),
    warningsTitle: r.warning_count ? `Предупреждения разбора: ${r.warning_count}` : '',
    warnings: r.warnings.map((w) => `${w.table} ${w.ref}: ${w.reason}`),
    // Применять есть что, только если что-то будет перенесено.
    canApply: r.created + r.filled + r.kept + r.promos > 0,
  }
}
