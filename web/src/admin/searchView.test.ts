import { describe, expect, it } from 'vitest'
import { golden } from '../lib/testing/golden'
import type { AdminMe, AdminSearch } from '../lib/types.gen'
import { actionHits, marks, scopesOf, searchGroups, serverGroups, settingHits, step } from './searchView'
import { setting } from './screenTesting'

const owner = golden<AdminMe>('admin_me_owner')
const helper = golden<AdminMe>('admin_me_helper')

const settings = [
  setting('support.contact', '@help', { desc: 'Контакт поддержки в боте', group: 'bot' }),
  setting('trial.days', '3', { desc: 'Сколько дней длится пробный период', group: 'trial', screen: '' }),
  setting('yookassa.enabled', 'true', { desc: 'ЮKassa: включена', group: 'pay', screen: 'gateways' }),
  setting('admin.gate_secret', 'x', { desc: 'Секрет ворот', group: 'internal', screen: '' }),
  setting('setup.done', 'false', { desc: 'Первая настройка скрыта', group: 'system', screen: 'setup' }),
]

describe('группы поиска', () => {
  it('ник: первым абонент, Enter ведёт в его карточку', () => {
    const g = serverGroups(golden<AdminSearch>('admin_search_nick'))
    expect(g.map((x) => x.title)).toEqual(['Абоненты'])
    expect(g[0]!.hits[0]).toMatchObject({ title: '@ivan', href: '#/users/14' })
  })

  it('номер платежа в группе «Платежи» с путём на новое место', () => {
    const g = serverGroups(golden<AdminSearch>('admin_search_payment'))
    expect(g.map((x) => x.title)).toEqual(['Платежи'])
    expect(g[0]!.hits[0]!.href).toBe('#/money/payments/23')
    expect(g[0]!.hits[0]!.hint).toContain('номер 23')
  })

  it('слово: абоненты, промокоды и кампании с путём в админке', () => {
    const g = serverGroups(golden<AdminSearch>('admin_search_text'))
    expect(g.map((x) => x.title)).toEqual(['Абоненты', 'Промокоды', 'Кампании'])
    expect(g[1]!.hits[0]).toMatchObject({ title: 'IVAN2026', side: 'Продажи и акции / Промокоды' })
    expect(g[2]!.hits[0]!.side).toBe('Продажи и акции / Кампании')
  })

  it('не больше 8 в группе', () => {
    const many = golden<AdminSearch>('admin_search_nick').users!
    const r: AdminSearch = { users: Array.from({ length: 12 }, (_, i) => ({ ...many[0]!, id: i + 1 })) }
    expect(serverGroups(r)[0]!.hits).toHaveLength(8)
  })
})

describe('настройки на странице', () => {
  it('поиск «поддержк» находит контакт поддержки со значением', () => {
    const h = settingHits(settings, 'поддержк')
    expect(h.map((x) => x.hint)).toEqual(['support.contact'])
    expect(h[0]!.details).toContainEqual(['Значение', '@help'])
  })

  it('ключ своего экрана ведёт на экран, остальные в «Настройки», служебных нет', () => {
    expect(settingHits(settings, 'юkassa')[0]).toMatchObject({ href: '#/money/gateways', side: 'Деньги / Кассы' })
    expect(settingHits(settings, 'пробный')[0]).toMatchObject({ href: '#/settings/trial.days' })
    expect(settingHits(settings, 'секрет')).toEqual([])
    expect(settingHits(settings, 'первая настройка')).toEqual([])
  })

  it('ключи Mini App и цвета бренда ведут на «Бренд»', () => {
    const brand = [
      setting('app.name', 'Север', { desc: 'Название Mini App', group: 'app', screen: 'miniapp' }),
      setting('brand.palette', 'forest', { desc: 'Палитра кабинета', group: 'brand', screen: 'brand' }),
    ]
    for (const q of ['название', 'палитра']) expect(settingHits(brand, q)[0], q).toMatchObject({ href: '#/look/brand', side: 'Бот и оформление / Бренд' })
  })

  it('@ и # ищут только на сервере', () => {
    expect(settingHits(settings, '@help')).toEqual([])
    expect(actionHits(owner, '#48213')).toEqual([])
  })
})

describe('действия по правам', () => {
  it('пустой запрос: все действия владельца', () => {
    expect(actionHits(owner, '').map((h) => h.title)).toEqual(['Выдать дни', 'Начислить на баланс', 'Написать абоненту', 'Рассылка', 'Новый промокод', 'Техработы'])
  })

  it('помощник с правами users и support: только написать абоненту', () => {
    expect(actionHits(helper, '').map((h) => h.title)).toEqual(['Написать абоненту'])
    expect(actionHits(helper, 'техработ')).toEqual([])
  })

  it('с найденным абонентом действия открывают его карточку', () => {
    const groups = searchGroups(owner, 'ivan', golden<AdminSearch>('admin_search_nick'), [])
    const acts = groups.find((g) => g.kind === 'actions')!
    expect(acts.title).toBe('Действия с @ivan')
    expect(acts.hits.find((h) => h.title === 'Выдать дни')?.href).toBe('#/users/14')
  })

  it('без абонента действие ведёт в список абонентов, раздел меню находится по названию', () => {
    expect(actionHits(owner, 'выдать')[0]).toMatchObject({ title: 'Выдать дни', href: '#/users' })
    expect(actionHits(owner, 'касс').map((h) => [h.title, h.href])).toEqual([['Кассы', '#/money/gateways']])
  })
})

describe('выбор строки', () => {
  it('стрелки по кругу, разделы с числом найденного', () => {
    expect([step(0, -1, 3), step(2, 1, 3), step(1, 1, 3), step(0, 1, 0)]).toEqual([2, 0, 2, 0])
    const groups = searchGroups(owner, 'ivan', golden<AdminSearch>('admin_search_text'), [])
    expect(scopesOf(groups).map((s) => `${s.title} ${s.count}`)).toEqual(['Всё 7', 'Абоненты 2', 'Промокоды 1', 'Кампании 1', 'Действия 3'])
  })

  it('совпадение отмечено без @ и регистра', () => {
    expect(marks('@ivan_petrov', '@IVAN')).toEqual([
      { t: '@', m: false },
      { t: 'ivan', m: true },
      { t: '_petrov', m: false },
    ])
  })
})
