import { afterEach, describe, expect, it, vi } from 'vitest'
import { golden } from '../../../lib/testing/golden'
import { fakeApp, flushSync, render } from '../../../lib/testing/mountTexts'
import type { ConnectResponse, MeResponse } from '../../../lib/types.gen'
import Connect from './Connect.svelte'

const dict = {
  'app.platform_ios': 'iPhone',
  'app.platform_android': 'Android',
  'app.platform_desktop': 'Компьютер',
  'app.wallet_connect_add': 'Добавить в {app}',
  'app.wallet_step_install': 'Установите {app}',
  'app.wallet_connect_caption': 'Подписка {name} появится в {app}',
}

let stop: (() => void) | undefined
afterEach(() => {
  stop?.()
  window.location.hash = ''
  vi.restoreAllMocks()
})

const tick = () => new Promise((res) => setTimeout(res, 0))

async function show(m: MeResponse, conn: ConnectResponse = golden<ConnectResponse>('connect')) {
  const ep = { connect: vi.fn(async () => conn) }
  const f = fakeApp(m, ep as never, { style: 'wallet' })
  await f.loader.reload()
  const r = render(Connect, {}, dict, f.extra)
  stop = r.unmount
  await tick()
  flushSync()
  return { ...r, ep }
}

const text = (el: Element | null | undefined) => el?.textContent?.replace(/\s+/g, ' ').trim() ?? ''
const button = (root: HTMLElement, label: string) => [...root.querySelectorAll('button')].find((b) => text(b).includes(label))

describe('подключение «Кошелька»', () => {
  it('три шага с главным приложением, кнопка внизу открывает его ссылку добавления', async () => {
    const open = vi.spyOn(window, 'open').mockImplementation(() => null)
    const { root } = await show(golden<MeResponse>('me_with_sub'))
    expect(text(root)).toContain('Установите Happ')
    expect(text(root.querySelector('.caption'))).toContain('появится в Happ')
    button(root, 'Добавить в Happ')?.click()
    expect(open).toHaveBeenCalledWith('https://w.test/dl/happ/TOKEN', '_blank', 'noopener,noreferrer')
    expect(root.querySelector('[role="switch"]')).toBeNull()
  })

  it('платформа меняется плиткой, другое приложение становится главным', async () => {
    const { root } = await show(golden<MeResponse>('me_with_sub'))
    button(root, 'Компьютер')?.click()
    flushSync()
    expect(button(root, 'Компьютер')?.getAttribute('aria-checked')).toBe('true')
    button(root, 'v2RayTun')?.click()
    flushSync()
    expect(button(root, 'Добавить в v2RayTun')).toBeDefined()
    expect(text(root)).toContain('Установите v2RayTun')
    expect(text(root)).toContain('app.connect_no_store')
  })

  it('ссылка владельца под приложениями открывается', async () => {
    const open = vi.spyOn(window, 'open').mockImplementation(() => null)
    const other = { text: 'Другие протоколы', url: 'https://cabinet.example' }
    const { root } = await show(golden<MeResponse>('me_with_sub'), { ...golden<ConnectResponse>('connect'), other })
    button(root, 'Другие протоколы')?.click()
    expect(open).toHaveBeenCalledWith('https://cabinet.example', '_blank', 'noopener,noreferrer')
  })

  it('QR-код и копирование ссылки подписки', async () => {
    const writeText = vi.fn(async () => {})
    Object.defineProperty(window.navigator, 'clipboard', { value: { writeText }, configurable: true })
    const { root } = await show(golden<MeResponse>('me_with_sub'))
    expect(root.querySelector('svg.qr')).not.toBeNull()
    button(root, 'app.home_copy')?.click()
    await tick()
    expect(writeText).toHaveBeenCalledWith('https://sub.test/ref-1/0')
  })

  it('без подписки ссылку не просит и ведёт к покупке', async () => {
    const { root, ep } = await show(golden<MeResponse>('me_no_sub'))
    expect(ep.connect).not.toHaveBeenCalled()
    expect(text(root)).toContain('app.connect_nosub')
    button(root, 'app.home_buy')?.click()
    expect(window.location.hash).toBe('#/buy')
  })

  it('подписку ещё оформляют: «Проверить ещё раз» перечитывает ссылку', async () => {
    const { root, ep } = await show(golden<MeResponse>('me_with_sub'), { sub_url: '', apps: [] })
    expect(text(root)).toContain('app.connect_pending')
    button(root, 'app.connect_check')?.click()
    await tick()
    expect(ep.connect).toHaveBeenCalledTimes(2)
  })
})
