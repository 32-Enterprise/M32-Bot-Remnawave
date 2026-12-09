import { afterEach, describe, expect, it, vi } from 'vitest'
import { golden } from '../../../lib/testing/golden'
import { fakeApp, flushSync, render } from '../../../lib/testing/mountTexts'
import type { ConnectResponse, DevicesResponse, MeResponse } from '../../../lib/types.gen'
import Connect from './Connect.svelte'
import Devices from './Devices.svelte'

const dict = {
  'app.platform_ios': 'iPhone',
  'app.platform_android': 'Android',
  'app.platform_desktop': 'Компьютер',
  'app.card_install': 'Установите {app}',
  'app.card_turn_on': 'Включите VPN в {app}',
  'app.card_other_app': 'Другое приложение',
  'app.connect_add': 'Добавить подписку в {app}',
  'app.connect_store': 'Скачать',
  'app.card_link_tile': 'Ссылка',
  'app.card_qr_tile': 'QR-код',
  'app.connect_copied': 'Скопировано',
  'app.connect_nosub': 'Сначала нужна подписка',
  'app.home_buy': 'Купить подписку',
  'app.home_devices_of': '{n} из {max}',
  'app.card_devices_free': 'Можно подключить ещё {n}.',
  'app.card_remove_q': 'Удалить {name}?',
  'app.card_remove': 'Удалить устройство',
  'app.card_remove_label': 'Удалить {name}',
  'app.devices_reset': 'Сбросить все устройства',
  'app.devices_cancel': 'Отмена',
  'app.card_devices_empty': 'Ещё не подключили устройство?',
  'app.card_connect_device': 'Подключить устройство',
}

let stop: (() => void) | undefined
afterEach(() => {
  stop?.()
  window.location.hash = ''
})

const ios = 'Mozilla/5.0 (iPhone; CPU iPhone OS 17_0 like Mac OS X)'

async function connect(me = golden<MeResponse>('me_with_sub'), userAgent = ios, con = golden<ConnectResponse>('connect')) {
  const open = vi.fn()
  const writeText = vi.fn(async () => {})
  const win = { navigator: { userAgent, clipboard: { writeText } }, open } as unknown as Window
  const load = vi.fn(async () => con)
  const f = fakeApp(me, { connect: load } as never, { win })
  await f.loader.reload()
  const r = render(Connect, {}, dict, f.extra)
  stop = r.unmount
  await vi.waitFor(() => expect(r.root.querySelector('.c-bar .btn, .note')).not.toBeNull())
  return { ...r, open, writeText, load }
}

async function devices(list: DevicesResponse, ep: Record<string, unknown> = {}, me = golden<MeResponse>('me_with_sub')) {
  const all = { devices: vi.fn(async () => list), deleteDevice: vi.fn(async () => ({})), resetDevices: vi.fn(async () => ({})), ...ep }
  const f = fakeApp(me, all as never)
  await f.loader.reload()
  const r = render(Devices, {}, dict, f.extra)
  stop = r.unmount
  await vi.waitFor(() => expect(r.root.querySelector('.dev, .empty')).not.toBeNull())
  return { ...r, ep: all }
}

const button = (root: ParentNode, text: string) => {
  const b = [...root.querySelectorAll<HTMLButtonElement>('button')].find((x) => x.textContent?.replace(/\s+/g, ' ').trim().startsWith(text))
  expect(b, `нет кнопки «${text}»`).toBeDefined()
  return b!
}
const press = (root: ParentNode, text: string) => {
  button(root, text).click()
  flushSync()
}

describe('подключение вида «Карта»', () => {
  it('платформа по браузеру, три шага с приложением и кнопка внизу открывает приложение', async () => {
    const { root, open } = await connect()
    expect(root.querySelector('[role=radio][aria-checked=true]')?.textContent).toContain('iPhone')
    const steps = root.querySelector('.list')?.textContent ?? ''
    expect(steps).toContain('Установите Happ')
    expect(steps).toContain('Включите VPN в Happ')
    press(root, 'Добавить подписку в Happ')
    expect(open).toHaveBeenCalledWith('https://w.test/dl/happ/TOKEN', '_blank', 'noopener,noreferrer')
  })

  it('на компьютере сначала открыт iPhone, на Android открыт Android', async () => {
    const mac = 'Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36'
    const desk = await connect(undefined, mac)
    expect(desk.root.querySelector('[role=radio][aria-checked=true]')?.textContent).toContain('iPhone')
    expect(desk.root.querySelector<HTMLElement>('.chips')?.scrollLeft).toBe(0)
    stop?.()
    const droid = await connect(undefined, 'Mozilla/5.0 (Linux; Android 14; Pixel 8)')
    expect(droid.root.querySelector('[role=radio][aria-checked=true]')?.textContent).toContain('Android')
  })

  it('другое приложение выбирается шторкой и меняет шаги и кнопку, кнопка открывает его', async () => {
    const { root, open } = await connect()
    press(root, 'Другое приложение')
    const sheet = document.querySelector('.sheet')!
    expect(sheet.querySelectorAll('[role=radio]')).toHaveLength(2)
    press(sheet, 'v2RayTun')
    expect(document.querySelector('.sheet')).toBeNull()
    expect(button(root, 'Добавить подписку в v2RayTun')).toBeDefined()
    press(root, 'Добавить подписку в v2RayTun')
    expect(open).toHaveBeenLastCalledWith('https://w.test/dl/v2raytun/TOKEN', '_blank', 'noopener,noreferrer')
  })

  it('ссылка владельца под приложениями открывается, и при одном приложении тоже', async () => {
    const other = { text: 'Другие протоколы', url: 'https://cabinet.example' }
    const { root, open } = await connect(undefined, ios, { ...golden<ConnectResponse>('connect'), other })
    press(root, 'Другие протоколы')
    expect(open).toHaveBeenLastCalledWith('https://cabinet.example', '_blank', 'noopener,noreferrer')
    stop?.()
    const one = golden<ConnectResponse>('connect')
    const single = await connect(undefined, ios, { ...one, apps: one.apps.slice(0, 1), other })
    const titles = [...single.root.querySelectorAll('.other .c-row .t')].map((x) => x.textContent?.trim())
    expect(titles).toEqual(['Другие протоколы'])
  })

  it('ссылка копируется плиткой, QR открывается шторкой', async () => {
    const { root, writeText } = await connect()
    press(root, 'Ссылка')
    await vi.waitFor(() => expect(writeText).toHaveBeenCalledWith('https://sub.test/ref-1/0'))
    press(root, 'QR-код')
    expect(document.querySelector('.sheet svg, .sheet canvas, .sheet img')).not.toBeNull()
  })

  it('без подписки: подсказка и «Купить подписку»', async () => {
    const { root, load } = await connect(golden<MeResponse>('me_no_sub'))
    expect(root.textContent).toContain('Сначала нужна подписка')
    expect(load).not.toHaveBeenCalled()
    press(root, 'Купить подписку')
    expect(window.location.hash).toBe('#/buy')
  })
})

describe('устройства вида «Карта»', () => {
  it('«N из M», полоса мест и удаление через шторку', async () => {
    const { root, ep } = await devices(golden<DevicesResponse>('devices'))
    expect(root.querySelector('.count')?.textContent).toBe('2 из 3')
    expect(root.querySelectorAll('.seats i')).toHaveLength(3)
    expect(root.querySelectorAll('.seats i.on')).toHaveLength(2)
    expect(root.textContent).toContain('Можно подключить ещё 1.')
    root.querySelector<HTMLButtonElement>('.rm')!.click()
    flushSync()
    const sheet = document.querySelector('.sheet')!
    expect(sheet.querySelector('h2')?.textContent).toBe('Удалить iPhone?')
    press(sheet, 'Удалить устройство')
    await vi.waitFor(() => expect(ep.deleteDevice).toHaveBeenCalledWith('hw-a1'))
  })

  it('сброс всех спрашивает шторкой, «Отмена» закрывает её', async () => {
    const { root, ep } = await devices(golden<DevicesResponse>('devices'))
    press(root, 'Сбросить все устройства')
    press(document.querySelector('.sheet')!, 'Отмена')
    expect(document.querySelector('.sheet')).toBeNull()
    expect(ep.resetDevices).not.toHaveBeenCalled()
    press(root, 'Сбросить все устройства')
    press(document.querySelector('.sheet')!, 'Сбросить все устройства')
    await vi.waitFor(() => expect(ep.resetDevices).toHaveBeenCalled())
  })

  it('пустой список: картинка и путь к подключению', async () => {
    const { root } = await devices({ devices: [] })
    expect(root.querySelector('.empty h2')?.textContent).toBe('Ещё не подключили устройство?')
    expect(root.querySelector('.reset')).toBeNull()
    press(root, 'Подключить устройство')
    expect(window.location.hash).toBe('#/connect')
  })

  it('без подписки список не спрашивается, сразу путь к подключению', async () => {
    const { root, ep } = await devices({ devices: [] }, {}, golden<MeResponse>('me_no_sub'))
    expect(root.querySelector('.empty')).not.toBeNull()
    expect(ep.devices).not.toHaveBeenCalled()
  })
})
