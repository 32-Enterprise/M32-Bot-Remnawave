import { afterEach, describe, expect, it } from 'vitest'
import Settings from './Settings.svelte'
import { golden } from '../lib/testing/golden'
import type { AdminMenu, AdminSetting, AdminTariffList } from '../lib/types.gen'
import { menuLive } from './menuState.svelte'
import { botSettings, setting } from './screenTesting'
import { button, fakeServer, settle, showScreen, type, unmountScreen } from './testServer'

afterEach(() => {
  unmountScreen()
  menuLive.data = null
})

const done = { pending: false, confirm_id: 0, expires_at: null }
const list = { 'GET /settings': { items: botSettings } }
const rowKeys = (root: HTMLElement) => [...root.querySelectorAll('.sr code')].map((c) => c.textContent)
const row = (root: HTMLElement, key: string) => root.querySelector(`[id="row-${key}"]`) as HTMLElement
const field = (root: HTMLElement, key: string) => root.querySelector(`[id="set-${key}"]`) as HTMLInputElement | null
const save = (root: HTMLElement) => root.querySelector('form.editor button.primary') as HTMLButtonElement

describe('экран «Настройки»', () => {
  it('группы задач без пустых, ключи своих экранов ссылками, флаг переключателем в строке, деньги в рублях', async () => {
    const calls = fakeServer({ ...list, 'POST /settings/set': done })
    const root = await showScreen(Settings)
    expect([...root.querySelectorAll('.grp h2')].map((h) => h.textContent)).toEqual([
      'Деньги',
      'Продажи и акции',
      'Бот и оформление',
      'Система',
    ])
    expect(rowKeys(root)).toEqual(['stars.rate', 'trial.days', 'support.contact', 'connect.apps', 'bot.polling'])
    expect(root.querySelector('a.lnk[href="#/look/brand"]')?.textContent).toContain('Бренд')
    expect(row(root, 'bot.polling').textContent).toContain('перезапуск')

    ;(row(root, 'bot.polling').querySelector('input[role="switch"]') as HTMLInputElement).click()
    await settle()
    expect(calls.find((c) => c.path === '/settings/set')?.body).toEqual({ key: 'bot.polling', value: 'true' })

    ;(row(root, 'stars.rate').querySelector('button.main') as HTMLButtonElement).click()
    await settle()
    expect(field(root, 'stars.rate')?.value).toBe('1,50')
    type(field(root, 'stars.rate')!, '2')
    save(root).click()
    await settle()
    expect(calls.filter((c) => c.path === '/settings/set').at(-1)?.body).toEqual({ key: 'stars.rate', value: '200' })
    expect(field(root, 'stars.rate')).toBeNull()
    expect(row(root, 'stars.rate').textContent).toContain('Сохранено')
  })

  it('поиск «поддержк» оставляет контакт поддержки с текущим значением', async () => {
    fakeServer(list)
    const root = await showScreen(Settings)
    type(root.querySelector('input[type="search"]') as HTMLInputElement, 'поддержк')
    expect(rowKeys(root)).toEqual(['support.contact'])
    expect(row(root, 'support.contact').textContent).toContain('@help')
    expect(root.querySelector('#set-danger')).toBeNull()
  })

  it('контакт поддержки правится в строке, Esc закрывает без записи', async () => {
    const calls = fakeServer({ ...list, 'POST /settings/set': done })
    const root = await showScreen(Settings)
    const open = () => (row(root, 'support.contact').querySelector('button.main') as HTMLButtonElement).click()
    open()
    await settle()
    field(root, 'support.contact')!.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }))
    await settle()
    expect(field(root, 'support.contact')).toBeNull()

    open()
    await settle()
    type(field(root, 'support.contact')!, '@vpn_help')
    save(root).click()
    await settle()
    expect(calls.filter((c) => c.path === '/settings/set').map((c) => c.body)).toEqual([{ key: 'support.contact', value: '@vpn_help' }])
  })

  const squads = {
    'GET /settings': { items: [setting('trial.squads', 'sq-1', { group: 'trial', screen: '', desc: 'Сквады пробного периода' })] },
    'POST /settings/set': done,
  }
  const openSquads = async (root: HTMLElement) => {
    ;(row(root, 'trial.squads').querySelector('button.main') as HTMLButtonElement).click()
    await settle()
  }

  it('сквады пробного выбираются галочками из списка панели', async () => {
    const calls = fakeServer({ ...squads, 'GET /tariffs': golden<AdminTariffList>('admin_tariffs') })
    const root = await showScreen(Settings)
    await openSquads(root)
    const boxes = [...root.querySelectorAll<HTMLInputElement>('form.editor input[role="switch"]')]
    expect(boxes.map((b) => b.checked)).toEqual([true, false])
    expect(save(root).disabled).toBe(true)
    boxes[1]!.click()
    await settle()
    save(root).click()
    await settle()
    expect(calls.find((c) => c.path === '/settings/set')?.body).toEqual({ key: 'trial.squads', value: 'sq-1,sq-2' })
  })

  it('панель не отдала сквады: UUID вписываются в поле', async () => {
    const down = { ...golden<AdminTariffList>('admin_tariffs'), squads: [], squads_ok: false }
    const calls = fakeServer({ ...squads, 'GET /tariffs': down })
    const root = await showScreen(Settings)
    await openSquads(root)
    expect(root.querySelector('form.editor')?.textContent).toContain('Панель не отдала список сквадов')
    type(field(root, 'trial.squads')!, 'sq-9')
    save(root).click()
    await settle()
    expect(calls.find((c) => c.path === '/settings/set')?.body).toEqual({ key: 'trial.squads', value: 'sq-9' })
  })

  it('режим приглашений выбирается из списка, поля другого режима скрыты', async () => {
    const ref = (key: string, value: string, over: Partial<AdminSetting> = {}) =>
      setting(key, value, { group: 'referral', screen: '', kind: 'int', confirm: true, ...over })
    const items = [
      ref('ref.reward', 'money', {
        kind: 'string',
        desc: 'Чем награждать за друга. Работает только выбранное',
        choices: [
          { value: 'money', label: 'Деньги на баланс' },
          { value: 'days', label: 'Дни подписки' },
        ],
      }),
      ref('ref.first_percent', '10', { when: 'ref.reward=money' }),
      ref('ref.days', '7', { when: 'ref.reward=days' }),
    ]
    const calls = fakeServer({ 'GET /settings': { items }, 'POST /settings/set': { ...done, pending: true, confirm_id: 3 } })
    const root = await showScreen(Settings)
    expect(rowKeys(root)).toEqual(['ref.reward', 'ref.first_percent'])
    expect(row(root, 'ref.reward').textContent).toContain('Деньги на баланс')

    ;(row(root, 'ref.reward').querySelector('button.main') as HTMLButtonElement).click()
    await settle()
    const pick = root.querySelector('select[id="set-ref.reward"]') as HTMLSelectElement
    expect([...pick.options].map((o) => o.textContent)).toEqual(['Деньги на баланс', 'Дни подписки'])
    type(pick, 'days')
    save(root).click()
    await settle()
    expect(calls.filter((c) => c.path === '/settings/set').map((c) => c.body)).toEqual([{ key: 'ref.reward', value: 'days' }])
  })

  it('адрес ключа открывает его строку', async () => {
    fakeServer(list)
    const root = await showScreen(Settings, { arg: 'trial.days' })
    await settle()
    expect(field(root, 'trial.days')?.value).toBe('3')
  })

  it('опасные действия в «Системе»: токен через проверку и «Да», ссылку входа показывает после смены', async () => {
    const calls = fakeServer({
      ...list,
      'POST /bot/token': { pending: true, confirm_id: 9, expires_at: '2030-01-01T12:02:00Z' },
      'POST /gate/rotate': { url: 'https://vpn.example/admin/g/secret', on: true },
    })
    const root = await showScreen(Settings)
    const danger = root.querySelector('#set-system #set-danger') as HTMLElement
    expect(danger.textContent).toContain('Опасные действия')
    expect(danger.textContent).toContain('пришлите боту /admin')
    expect(root.querySelector('input[aria-label="Новая ссылка входа"]')).toBeNull()

    button(danger, 'Сменить токен').click()
    await settle()
    type(danger.querySelector('input[aria-label="Новый токен"]') as HTMLInputElement, '123:new')
    button(danger, 'Проверить и сменить').click()
    await settle()
    expect(calls.find((c) => c.path === '/bot/token')?.body).toEqual({ token: '123:new' })
    expect(calls.some((c) => c.path === '/settings/set')).toBe(false)
    expect(danger.textContent).toContain('Подтвердите смену в боте')

    button(danger, 'Сменить ссылку').click()
    await settle()
    expect((danger.querySelector('input[aria-label="Новая ссылка входа"]') as HTMLInputElement).value).toBe('https://vpn.example/admin/g/secret')
  })

  it('у ссылки «Бренд» состояние Mini App из меню', async () => {
    menuLive.data = { ...golden<AdminMenu>('admin_menu'), miniapp: true }
    fakeServer(list)
    const root = await showScreen(Settings)
    expect(root.querySelector('a.lnk[href="#/look/brand"] .val')?.textContent).toBe('включён')
  })
})
