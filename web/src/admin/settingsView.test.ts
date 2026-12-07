import { describe, expect, it } from 'vitest'
import type { AdminSetting, AdminSettingList } from '../lib/types.gen'
import { golden } from '../lib/testing/golden'
import { settingInput, settingLabel, settingNote, settingView } from './configView'
import { groupTitle, settingsScreen } from './settingsView'

const row = (over: Partial<AdminSetting>): AdminSetting => ({
  key: 'x',
  kind: 'string',
  group: 'bot',
  desc: '',
  default: '',
  value: '',
  changed: false,
  secret: false,
  confirm: false,
  restart: false,
  screen: '',
  ...over,
})

const items: AdminSetting[] = [
  golden<AdminSettingList>('admin_settings').items[0]!,
  golden<AdminSettingList>('admin_settings_screen').items[0]!,
  golden<AdminSettingList>('admin_settings_restart').items[0]!,
  row({ key: 'yookassa.secret_key', group: 'pay', screen: 'gateways', secret: true, desc: 'Секретный ключ кассы ЮKassa' }),
  row({ key: 'stars.rate', group: 'pay', kind: 'money', value: '150', desc: 'Сколько копеек стоит одна звезда Telegram' }),
  row({ key: 'brand.palette', group: 'brand', screen: 'brand', desc: 'Палитра кабинета' }),
  row({ key: 'neu.key', group: 'neu', desc: 'Новая группа без подписи' }),
]

describe('экран «Настройки»', () => {
  it('ключей своих экранов нет, вместо них ссылки на экраны', () => {
    const v = settingsScreen(items)
    const keys = v.groups.flatMap((g) => g.rows.map((r) => r.key))
    expect(keys).not.toContain('app.miniapp')
    expect(keys).not.toContain('yookassa.secret_key')
    expect(keys).not.toContain('brand.palette')
    expect(v.elsewhere.map((e) => [e.title, e.href, e.count])).toEqual([
      ['Mini App', '#/miniapp', 1],
      ['Палитра', '#/palette', 1],
      ['Кассы', '#/gateways', 1],
    ])
  })

  it('группы с подписями по порядку, незнакомая группа своим именем в конце', () => {
    const v = settingsScreen(items)
    expect(v.groups.map((g) => g.title)).toEqual(['Бот', 'Пробный период и промокоды', 'Оплата', 'neu'])
    expect(groupTitle('mail')).toBe('Почта')
  })

  it('поиск по ключу и описанию, найденный ключ чужого экрана ведёт туда', () => {
    expect(settingsScreen(items, 'ЗВЕЗДА').groups.flatMap((g) => g.rows.map((r) => r.key))).toEqual(['stars.rate'])
    expect(settingsScreen(items, 'trial.days').groups[0]!.rows[0]!.key).toBe('trial.days')
    const v = settingsScreen(items, 'юkassa')
    expect(v.groups).toEqual([])
    expect(v.elsewhere).toEqual([{ screen: 'gateways', title: 'Кассы', href: '#/gateways', count: 1, keys: ['yookassa.secret_key'] }])
  })

  it('подпись строки из первого предложения описания, остальное пояснением', () => {
    expect(settingLabel('Опрос getUpdates вместо вебхука: для запуска без https. Применяется после перезапуска')).toEqual({
      label: 'Опрос getUpdates вместо вебхука: для запуска без https',
      hint: 'Применяется после перезапуска',
    })
    expect(settingLabel('сколько дней длится пробный период')).toEqual({ label: 'Сколько дней длится пробный период', hint: '' })
    expect(settingLabel('Версия 1.2 оферты. Дальше')).toEqual({ label: 'Версия 1.2 оферты', hint: 'Дальше' })
  })

  it('деньги в рублях: копейки из описания убраны, значение копейками из суммы в рублях', () => {
    const v = settingView(items[4]!)
    expect(v.isMoney).toBe(true)
    expect(v.label).toBe('Сколько стоит одна звезда Telegram')
    expect(settingLabel('Цена одного устройства за 30 дней в копейках, 0: докупки нет', true).label).toBe(
      'Цена одного устройства за 30 дней, 0: докупки нет',
    )
    expect(settingInput(v, '1,5')).toBe('150')
    // Поле суммы (Money) отдаёт уже копейки числом.
    expect(settingInput(v, 19900)).toBe('19900')
    expect(settingInput(v, 'много')).toBeNull()
    expect(settingInput(v, null)).toBeNull()
  })

  it('флаг переключателем: true или false', () => {
    const v = settingView(items[2]!)
    expect(v.isBool).toBe(true)
    expect(settingInput(v, true)).toBe('true')
    expect(settingInput(v, false)).toBe('false')
  })

  it('после правки: перезапуск, 5 секунд или «Да», срока в тексте нет', () => {
    const v = settingView(items[2]!)
    expect(v.restart).toBe(true)
    const done = { pending: false, confirm_id: 0, expires_at: null }
    expect(settingNote(done, v.restart)).toBe('Сохранено, применится после перезапуска службы')
    expect(settingNote(done)).toBe('Сохранено, применится в течение 5 секунд')
    const wait = settingNote({ pending: true, confirm_id: 5, expires_at: '2026-01-01T12:02:00Z' }, true)
    expect(wait).toContain('«Да»')
    expect(wait).not.toMatch(/минут/)
  })
})
