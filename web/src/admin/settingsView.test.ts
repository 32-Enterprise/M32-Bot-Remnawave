import { describe, expect, it } from 'vitest'
import type { AdminSetting, AdminSettingList } from '../lib/types.gen'
import { golden } from '../lib/testing/golden'
import { settingInput, settingLabel, settingNote, settingView } from './configView'
import { fold, gateNote, placeOf, settingsPage, shownValue, targetOf } from './settingsView'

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
  row({ key: 'support.contact', screen: 'settings', value: '@help', desc: 'Контакт поддержки: @имя или ссылка' }),
  row({ key: 'feature.promo', kind: 'bool', group: 'features', screen: 'design', value: 'true', desc: 'Раздел промокодов' }),
  row({ key: 'bot.token', screen: 'settings', secret: true, value: '••••AB12', desc: 'Новый токен бота' }),
  row({ key: 'admin.gate_secret', group: 'internal', desc: 'Секрет ворот' }),
  row({ key: 'mail.host', group: 'mail', confirm: true, changed: true, value: 'smtp.example.com', desc: 'Адрес SMTP-сервера' }),
  row({ key: 'setup.done', group: 'system', screen: 'setup', kind: 'bool', value: 'true', changed: true, desc: 'Первая настройка скрыта' }),
]

describe('экран «Настройки»', () => {
  const page = settingsPage(items)
  const keysOf = (p = page) => p.tasks.flatMap((t) => t.subs.flatMap((s) => s.rows.map((r) => r.s.key)))
  const task = (id: string, p = page) => p.tasks.find((t) => t.id === id)!

  it('пять групп задач, ключи по подгруппам, незнакомая группа в «Другое» у «Системы»', () => {
    expect(page.tasks.map((t) => t.title)).toEqual(['Деньги', 'Продажи и акции', 'Абоненты', 'Бот и оформление', 'Система'])
    expect(task('money').subs.map((s) => [s.title, s.rows.map((r) => r.s.key)])).toEqual([['Оплата', ['stars.rate']]])
    expect(task('look').subs.map((s) => s.title)).toEqual(['Разделы кабинета', 'Поддержка и подключение'])
    expect(task('system').subs.map((s) => [s.title, s.rows.map((r) => r.s.key)])).toEqual([
      ['Почта', ['mail.host']],
      ['Панель, доступ и бэкапы', ['bot.polling']],
      ['Другое', ['neu.key']],
    ])
    expect(placeOf(items[7]!)).toEqual({ task: 'Бот и оформление', sub: 'Поддержка и подключение' })
  })

  it('ключи своих экранов свёрнуты в ссылки на экран, служебных и токена среди строк нет', () => {
    expect(keysOf()).not.toContain('app.miniapp')
    expect(keysOf()).not.toContain('yookassa.secret_key')
    expect(keysOf()).not.toContain('brand.palette')
    expect(keysOf()).not.toContain('admin.gate_secret')
    expect(keysOf()).not.toContain('bot.token')
    // Первую настройку меняет только её экран: ни строкой, ни поиском, ни в числах отметок.
    expect(keysOf()).not.toContain('setup.done')
    expect(keysOf(settingsPage(items, 'первая настройка'))).toEqual([])
    expect(page.token?.value).toBe('••••AB12')
    expect(task('money').links.map((l) => [l.title, l.href])).toEqual([['Кассы', '#/money/gateways']])
    expect(task('look').links.map((l) => [l.title, l.href])).toEqual([
      ['Бренд', '#/look/brand'],
      ['Меню и кнопки бота', '#/look/design'],
      ['Тексты', '#/look/texts'],
    ])
  })

  it('раздел кабинета стоит строкой со значением и ведёт на свой экран', () => {
    const r = task('look').subs[0]!.rows[0]!
    expect([r.s.key, r.value.text, r.go]).toEqual(['feature.promo', 'вкл', { href: '#/look/design', title: 'Меню и кнопки' }])
  })

  it('поиск «поддержк» находит контакт поддержки с текущим значением', () => {
    const p = settingsPage(items, 'поддержк')
    expect(keysOf(p)).toEqual(['support.contact'])
    expect(task('look', p).subs[0]!.rows[0]!.value.text).toBe('@help')
    expect(p.tasks.flatMap((t) => t.links)).toEqual([])
    expect(p.danger).toBe(false)
  })

  it('поиск «юкасса» ведёт строкой на экран «Кассы» с найденными ключами', () => {
    const p = settingsPage(items, 'юкасса')
    expect(keysOf(p)).toEqual([])
    expect(task('money', p).links.map((l) => [l.title, l.href, l.keys])).toEqual([['Кассы', '#/money/gateways', ['yookassa.secret_key']]])
    expect(fold('ЮKassa SMTP Ёж')).toBe('юкасса смтп еж')
  })

  it('поиск по ключу и названию экрана, опасные действия по своим словам', () => {
    expect(keysOf(settingsPage(items, 'trial.days'))).toEqual(['trial.days'])
    expect(keysOf(settingsPage(items, 'ЗВЕЗДА'))).toEqual(['stars.rate'])
    expect(task('sales', settingsPage(items, 'тариф')).links.map((l) => l.title)).toEqual(['Тарифы'])
    expect(settingsPage(items, 'токен').danger).toBe(true)
  })

  it('отметки: числа по строкам, с отметкой видны только строки', () => {
    expect(page.counts).toMatchObject({ changed: 2, confirm: 1, restart: 1 }) // trial.days из эталона тоже изменён
    expect(page.counts.all).toBe(keysOf().length + 12) // строки и ссылки на 12 экранов: «Mini App» и «Цвет бренда» теперь «Бренд»
    const p = settingsPage(items, '', 'confirm')
    expect(keysOf(p)).toEqual(['mail.host'])
    expect(p.tasks.flatMap((t) => t.links)).toEqual([])
    expect(p.danger).toBe(false)
  })

  it('значение строки: деньги в рублях, секрет без значения, пустое словом', () => {
    expect(shownValue(items[4]!).text).toBe('1,50 ₽')
    expect(shownValue(row({ kind: 'money', value: '10000' })).text).toBe('100 ₽')
    expect(shownValue(row({ secret: true, value: '••••1' })).text).toBe('задан')
    expect(shownValue(row({ value: '' }))).toEqual({ text: 'пусто', empty: true })
  })

  it('режим приглашений: значение выбора подписью варианта, ключи другого режима не показываются', () => {
    const reward = golden<AdminSettingList>('admin_settings_choice').items[0]!
    const days = golden<AdminSettingList>('admin_settings_when').items[0]!
    const percent = row({ key: 'ref.first_percent', group: 'referral', kind: 'int', value: '10', when: 'ref.reward=money' })
    const refKeys = (list: AdminSetting[]) => task('sales', settingsPage(list)).subs.flatMap((s) => s.rows.map((r) => r.s.key))
    expect(shownValue(reward).text).toBe('Деньги на баланс')
    expect(settingView(reward).choices.map((c) => c.value)).toEqual(['money', 'days'])
    expect(refKeys([reward, percent, days])).toEqual(['ref.reward', 'ref.first_percent'])
    expect(refKeys([{ ...reward, value: 'days' }, percent, days])).toEqual(['ref.reward', 'ref.days'])
    expect(settingsPage([reward, percent, days]).counts.all).toBe(settingsPage([reward, percent]).counts.all)
  })

  it('условие из двух частей: удержание видно только в режиме денег с включённым выводом', () => {
    const reward = golden<AdminSettingList>('admin_settings_choice').items[0]!
    const on = row({ key: 'ref.withdraw', group: 'referral', kind: 'bool', value: 'true', when: 'ref.reward=money' })
    const hold = row({ key: 'ref.withdraw_hold_days', group: 'referral', kind: 'int', value: '14', when: 'ref.reward=money&ref.withdraw=true' })
    const refKeys = (list: AdminSetting[]) => task('sales', settingsPage(list)).subs.flatMap((s) => s.rows.map((r) => r.s.key))
    expect(refKeys([reward, on, hold])).toEqual(['ref.reward', 'ref.withdraw', 'ref.withdraw_hold_days'])
    expect(refKeys([reward, { ...on, value: 'false' }, hold])).toEqual(['ref.reward', 'ref.withdraw'])
    expect(refKeys([{ ...reward, value: 'days' }, on, hold])).toEqual(['ref.reward'])
  })

  it('адрес: группа, опасные действия или ключ', () => {
    expect(targetOf('look')).toEqual({ task: 'look' })
    expect(targetOf('danger')).toEqual({ danger: true })
    expect(targetOf('trial.days')).toEqual({ key: 'trial.days' })
    expect(targetOf('')).toBeNull()
  })

  it('после смены ссылки входа: новая ссылка или ворота выключены', () => {
    expect(gateNote({ url: 'https://x/admin/g/abc', on: true })).toContain('Сохраните её')
    expect(gateNote({ url: 'https://x/admin/', on: false })).toContain('выключены')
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
