import { afterEach, describe, expect, it } from 'vitest'
import { golden } from '../lib/testing/golden'
import type { AdminBotImportReport } from '../lib/types.gen'
import Migrate from './Migrate.svelte'
import { button, fakeServer, settle, showScreen, unmountScreen } from './testServer'

afterEach(() => unmountScreen())

// pick выбирает файл бэкапа, как владелец в окне выбора файла.
function pick(root: HTMLElement, f: File) {
  const input = root.querySelector('input[aria-label="Файл бэкапа"]') as HTMLInputElement
  Object.defineProperty(input, 'files', { value: [f], configurable: true })
  input.dispatchEvent(new Event('change', { bubbles: true }))
}

describe('переезд из другого бота', () => {
  it('после ошибки «Перенести после «Да»» отправляет файл снова', async () => {
    let applies = 0
    const calls = fakeServer({
      'POST /migrate/preview': golden<AdminBotImportReport>('admin_migrate_preview'),
      'POST /migrate/apply': () =>
        ++applies === 1
          ? [409, { code: 'E1059', text: 'Перенос уже идёт. Дождитесь итога в Telegram' }]
          : { pending: true, confirm_id: 1, expires_at: '2030-01-01T12:02:00Z' },
    })
    const root = await showScreen(Migrate)
    pick(root, new File(['backup'], 'backup_1.tar.gz'))
    await settle()
    button(root, 'Пробный прогон').click()
    await settle()
    button(root, 'Перенести после «Да»').click()
    await settle()
    expect(root.textContent).toContain('Перенос уже идёт')

    button(root, 'Перенести после «Да»').click()
    await settle()
    expect(calls.filter((c) => c.path === '/migrate/apply?source=bedolaga')).toHaveLength(2)
    expect(root.textContent).toContain('Подтвердите в боте')
    expect(root.textContent).not.toContain('Перенос уже идёт')
  })
})
