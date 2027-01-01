import { afterEach, describe, expect, it } from 'vitest'
import { golden } from '../lib/testing/golden'
import type { AdminBroadcast, AdminGatewayList, AdminTariffList, AdminTeam, AdminTextList } from '../lib/types.gen'
import Broadcasts from './Broadcasts.svelte'
import Gateways from './Gateways.svelte'
import { textSection } from './labels'
import Tariffs from './Tariffs.svelte'
import Team from './Team.svelte'
import Texts from './Texts.svelte'
import { button, fakeServer, settle, showScreen, type, unmountScreen } from './testServer'
import { confirms, confirmState } from './ui/confirms.svelte'
import { appliesNote } from './ui/saved'

afterEach(() => {
  confirms.stop()
  unmountScreen()
})

// Ответ действия, которое ждёт «Да»: номер заявки и срок от сервера.
const pending = { pending: true, confirm_id: 41, expires_at: '2026-01-01T12:02:00Z' }
const status = (root: HTMLElement) => root.querySelector('[role=status]')?.textContent ?? ''

describe('ожидание «Да» общей плашкой, без своих сроков', () => {
  it('Тарифы: цены ждут «Да», заявка на плашке', async () => {
    const list = golden<AdminTariffList>('admin_tariffs')
    const t = list.tariffs[0]!
    fakeServer({ 'GET /tariffs': list, [`POST /tariffs/${t.id}`]: { ...t, ...pending }, 'GET /confirms': { items: [] } })
    const root = await showScreen(Tariffs)
    button(root, 'Править').click()
    await settle()
    button(root, 'Сохранить').click()
    await settle()
    expect(status(root)).toBe('Цены изменятся после «Да» в боте')
    expect(confirmState.wait).toEqual([{ id: 41, expiresAt: '2026-01-01T12:02:00Z' }])
    expect(root.textContent).not.toMatch(/минут/)
  })

  it('Тарифы: неверная цена срока подсвечена сразу, как в общем поле суммы', async () => {
    const list = golden<AdminTariffList>('admin_tariffs')
    fakeServer({ 'GET /tariffs': list })
    const root = await showScreen(Tariffs)
    button(root, 'Править').click()
    await settle()
    const price = root.querySelector<HTMLInputElement>('input[aria-label="Цена, ₽"]')!
    type(price, '12,3,4')
    expect(price.getAttribute('aria-invalid')).toBe('true')
    type(price, '199,90')
    expect(price.getAttribute('aria-invalid')).toBe('false')
  })

  it('Рассылки: запуск ждёт «Да»', async () => {
    const draft = golden<AdminBroadcast>('admin_broadcast_draft')
    fakeServer({
      'GET /broadcasts': { items: [draft], next: 0 },
      'GET /broadcasts/segment': { count: 3 },
      [`POST /broadcasts/${draft.id}/start`]: pending,
    })
    const root = await showScreen(Broadcasts)
    button(root, 'Запустить').click()
    await settle()
    expect(status(root)).toBe('Рассылка пойдёт после «Да» в боте')
    expect(confirmState.wait).toHaveLength(1)
  })

  it('Команда: добавление помощника ждёт «Да», права переключателями', async () => {
    const calls = fakeServer({
      'GET /team': golden<AdminTeam>('admin_team'),
      'GET /sessions': { items: [] },
      'GET /keys': { items: [] },
      'POST /team/add': pending,
    })
    const root = await showScreen(Team)
    button(root, 'Добавить помощника').click()
    await settle()
    type(root.querySelector('#htg') as HTMLInputElement, '555')
    type(root.querySelector('#hpw') as HTMLInputElement, 'длинный-пароль')
    const sw = [...root.querySelectorAll<HTMLInputElement>('.perms input[role=switch]')]
    expect(sw.length).toBeGreaterThan(0)
    sw[0]!.click()
    await settle()
    button(root, 'Добавить').click()
    await settle()
    expect(calls.find((c) => c.path === '/team/add')?.body).toMatchObject({ tg_id: 555, perms: ['users'] })
    expect(status(root)).toBe('Помощник появится после «Да» в боте')
  })

  it('Тексты: подпись раздела вместо голого ключа, «Да» на плашке', async () => {
    const list = golden<AdminTextList>('admin_texts')
    fakeServer({ 'GET /texts': list, 'POST /texts/set': pending })
    const root = await showScreen(Texts)
    // Список строками: раздел и ключ видны в строке, текст открывает правку панелью справа.
    const first = root.querySelector('.texts tbody tr')!
    expect(first.querySelector('.sec')?.textContent).toBe('Пробный период')
    expect(first.querySelector('code')?.textContent).toBe('trial.done')
    expect(root.querySelector('textarea')).toBeNull()
    ;(first.querySelector('button.nm') as HTMLButtonElement).click()
    await settle()
    expect(root.querySelector('.text h2')?.textContent).toBe('Пробный период')
    expect(root.querySelector('.text code')?.textContent).toBe('trial.done')
    expect(root.querySelectorAll('[role=dialog] textarea')).toHaveLength(2)
    button(root, 'Сохранить').click()
    await settle()
    expect(status(root)).toBe('До «Да» в боте действует прежний текст')
    expect(confirmState.wait).toHaveLength(1)
  })
})

describe('Тексты: несохранённые правки', () => {
  const area = (root: HTMLElement, n: number) => root.querySelectorAll<HTMLTextAreaElement>('[role=dialog] textarea')[n]!
  const openFirst = async (root: HTMLElement) => {
    ;(root.querySelector('.texts tbody button.nm') as HTMLButtonElement).click()
    await settle()
  }

  it('сохранение русского, поиск и «Да» не стирают английский; сохранённый текст правкой больше не считается', async () => {
    const list = golden<AdminTextList>('admin_texts')
    let now = list
    const calls = fakeServer({ 'GET /texts': () => now, 'POST /texts/set': pending })
    let root = await showScreen(Texts)
    await openFirst(root)
    type(area(root, 0), 'новый русский')
    type(area(root, 1), 'new english')
    button(root, 'Сохранить').click()
    await settle()
    expect(area(root, 1).value).toBe('new english')
    // Правка ждёт «Да»: в поле остаётся она, а не прежний текст, и повторное нажатие шлёт её же.
    expect(area(root, 0).value).toBe('новый русский')
    root.querySelector('form[role=search]')!.dispatchEvent(new Event('submit', { cancelable: true }))
    await settle()
    expect(area(root, 1).value).toBe('new english')

    // «Да»: каркас монтирует экран заново, сервер отдаёт уже новый русский.
    now = { items: list.items.map((x, i) => (i ? x : { ...x, ru: 'новый русский', changed_ru: true })) }
    root = await showScreen(Texts)
    await openFirst(root)
    expect(area(root, 1).value).toBe('new english')
    ;[...root.querySelectorAll<HTMLButtonElement>('[role=dialog] button')].filter((b) => b.textContent === 'Сохранить')[1]!.click()
    await settle()
    expect(calls.filter((c) => c.path === '/texts/set').map((c) => c.body)).toEqual([
      { key: 'trial.done', lang: 'ru', value: 'новый русский' },
      { key: 'trial.done', lang: 'en', value: 'new english' },
    ])

    // Тексты на сервере сменились снова: поле без своей правки показывает их.
    now = { items: list.items.map((x, i) => (i ? x : { ...x, ru: 'третий', en: 'new english' })) }
    root = await showScreen(Texts)
    await openFirst(root)
    expect(area(root, 0).value).toBe('третий')
    now = list
    root = await showScreen(Texts)
    await openFirst(root)
    expect([area(root, 0).value, area(root, 1).value]).toEqual([list.items[0]!.ru, list.items[0]!.en])
  })

  it('«Вернуть по умолчанию» убирает правку этого языка, другой не трогает', async () => {
    const base = golden<AdminTextList>('admin_texts').items[0]!
    let ru = 'старая правка'
    fakeServer({ 'GET /texts': () => ({ items: [{ ...base, ru, changed_ru: ru !== base.default_ru }] }), 'POST /texts/reset': () => ((ru = base.default_ru), {}) })
    const root = await showScreen(Texts)
    await openFirst(root)
    type(area(root, 0), 'черновик')
    type(area(root, 1), 'draft')
    button(root, 'Вернуть по умолчанию').click()
    await settle()
    expect(area(root, 0).value).toBe(base.default_ru)
    expect(area(root, 1).value).toBe('draft')
    type(area(root, 1), base.en) // правка снята, следующий тест начинает с чистого
  })
})

describe('Тексты: фильтры и страницы', () => {
  it('раздел, только изменённые и страницы по 50; после сохранения в панели фильтр тот же', async () => {
    const base = golden<AdminTextList>('admin_texts').items[0]!
    const items = [
      ...Array.from({ length: 60 }, (_, i) => ({ ...base, key: `err.e${i}`, changed_ru: false, changed_en: false })),
      ...Array.from({ length: 5 }, (_, i) => ({ ...base, key: `btn.b${i}`, changed_ru: i < 2, changed_en: false })),
    ]
    fakeServer({ 'GET /texts': { items }, 'POST /texts/set': { pending: false, confirm_id: 0, expires_at: null } })
    const root = await showScreen(Texts)
    const rows = () => root.querySelectorAll('.texts tbody tr')
    expect(rows()).toHaveLength(50)
    expect(root.querySelector('.dt-foot')?.textContent).toContain('1-50 из 65')
    ;(root.querySelector('button[aria-label="Вперёд"]') as HTMLButtonElement).click()
    await settle()
    expect(rows()).toHaveLength(15)

    const sec = root.querySelector('select[aria-label="Раздел"]') as HTMLSelectElement
    expect([...sec.options].map((o) => o.value)).toEqual(['', 'Ошибка', 'Кнопка бота'])
    sec.value = 'Кнопка бота'
    sec.dispatchEvent(new Event('change', { bubbles: true }))
    await settle()
    expect(rows()).toHaveLength(5)
    ;(root.querySelector('.texts-bar input[type=checkbox]') as HTMLInputElement).click()
    await settle()
    expect(rows()).toHaveLength(2)

    ;(rows()[0]!.querySelector('button.nm') as HTMLButtonElement).click()
    await settle()
    button(root, 'Сохранить').click()
    await settle()
    expect(sec.value).toBe('Кнопка бота')
    expect((root.querySelector('.texts-bar input[type=checkbox]') as HTMLInputElement).checked).toBe(true)
    expect(rows()).toHaveLength(2)
  })
})

describe('Кассы', () => {
  // Вторая касса эталона без ключей: на экране обе группы.
  const twoGroups = () => {
    const list = golden<AdminGatewayList>('admin_gateways')
    return { ...list, items: list.items.map((g, i) => (i === 1 ? { ...g, enabled: false, configured: false } : g)) }
  }

  it('включённая касса первой группой с выключателем, срок применения по признаку restart', async () => {
    const list = twoGroups()
    const calls = fakeServer({ 'GET /gateways': list, 'POST /settings/set': { pending: false, confirm_id: 0, expires_at: null } })
    const root = await showScreen(Gateways)
    expect(root.querySelector('.gw b')?.textContent).toBe('Перевод по реквизитам')
    // Состояние говорит группа, метки у исправной кассы нет.
    expect([...root.querySelectorAll('.group h2')].map((h) => h.textContent)).toEqual(['Включены2', 'Ключи не заполнены1'])
    expect(root.querySelector('.gw .pill')).toBeNull()
    // Настройки кассы закрыты, пока их не раскрыли.
    expect(root.querySelector('#set-manual\\.max')).toBeNull()
    const sw = root.querySelector<HTMLInputElement>('.gw input[role=switch]')!
    sw.click()
    await settle()
    expect(calls.find((c) => c.method === 'POST')?.body).toEqual({ key: 'manual.enabled', value: 'false' })
    expect(status(root)).toBe(appliesNote(false))
  })

  it('адрес кассы раскрывает её настройки, предел в рублях ждёт «Да» на общей плашке', async () => {
    const list = golden<AdminGatewayList>('admin_gateways')
    const calls = fakeServer({ 'GET /gateways': list, 'POST /settings/set': pending, 'GET /confirms': { items: [] } })
    const root = await showScreen(Gateways, { arg: 'manual' })
    await settle()
    expect(root.querySelector('#gw-manual button[aria-expanded]')?.getAttribute('aria-expanded')).toBe('true')
    expect(root.querySelector('#set-stars\\.max')).toBeNull()
    const max = root.querySelector<HTMLInputElement>('#set-manual\\.max')!
    expect(max).not.toBeNull()
    type(max, '500')
    max.closest('form')!.requestSubmit()
    await settle()
    expect(calls.find((c) => c.method === 'POST')?.body).toEqual({ key: 'manual.max', value: '50000' })
    expect(confirmState.wait).toEqual([{ id: 41, expiresAt: '2026-01-01T12:02:00Z' }])
    expect([...root.querySelectorAll('.gw select')]).toHaveLength(0)
  })

  it('метка только у включённой кассы без ключей, последняя оплата только у включённых и плативших', async () => {
    const list = twoGroups()
    const items = list.items.map((g, i) => (i === 0 ? { ...g, enabled: true, configured: false } : g))
    fakeServer({ 'GET /gateways': { ...list, items } })
    const root = await showScreen(Gateways)
    expect([...root.querySelectorAll('.gw .pill')].map((p) => p.textContent)).toEqual(['Включена, но ключей нет'])
    const off = [...root.querySelectorAll('.group')].at(-1)!
    expect(off.querySelector('small')).toBeNull()
    expect(root.textContent).not.toMatch(/Сначала заполните ключи|ждут ответа/)
  })

  it('«Настроить» раскрывает и сворачивает настройки кассы', async () => {
    fakeServer({ 'GET /gateways': golden<AdminGatewayList>('admin_gateways') })
    const root = await showScreen(Gateways)
    const open = root.querySelector<HTMLButtonElement>('#gw-stars button[aria-expanded]')!
    open.click()
    await settle()
    expect(root.querySelector('#set-stars\\.rate')).not.toBeNull()
    open.click()
    await settle()
    expect(root.querySelector('#set-stars\\.rate')).toBeNull()
  })
})

describe('подписи', () => {
  it('раздел текста по ключу, незнакомое начало: Бот', () => {
    expect(textSection('btn.buy')).toBe('Кнопка бота')
    expect(textSection('app.title')).toBe('Кабинет и Mini App')
    expect(textSection('что-то')).toBe('Бот')
  })

  it('срок применения настройки', () => {
    expect(appliesNote(true)).toBe('Сохранено, применится после перезапуска службы')
    expect(appliesNote(false)).toBe('Сохранено, применится в течение 5 секунд')
  })
})
