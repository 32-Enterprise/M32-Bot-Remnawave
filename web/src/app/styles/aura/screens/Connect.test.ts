import { afterEach, describe, expect, it, vi } from 'vitest'
import { golden } from '../../../../lib/testing/golden'
import { fakeApp, flushSync, render } from '../../../../lib/testing/mountTexts'
import type { ConnectResponse, MeResponse } from '../../../../lib/types.gen'
import Connect from './Connect.svelte'

const dict = {
  'app.aura_get_app': 'Поставьте {app}',
  'app.connect_add': 'Добавить подписку в {app}',
  'app.connect_store': 'Скачать',
  'app.aura_other_app': 'Другое приложение',
  'app.home_buy': 'Купить',
  'app.connect_check': 'Проверить',
  'app.platform_android': 'Android',
}

let stop: (() => void) | undefined
afterEach(() => {
  stop?.()
  window.location.hash = ''
  vi.restoreAllMocks()
})

async function show(me = golden<MeResponse>('me_with_sub'), data = golden<ConnectResponse>('connect')) {
  const ep = { connect: vi.fn(async () => data) }
  const f = fakeApp(me, ep as never, { style: 'aura' })
  await f.loader.reload()
  const r = render(Connect, {}, dict, f.extra)
  stop = r.unmount
  await Promise.resolve()
  await Promise.resolve()
  flushSync()
  return { ...r, ep }
}

const apps = golden<ConnectResponse>('connect').apps
const first = apps[0]!
const second = apps[1]!
const sheet = () => document.querySelector<HTMLElement>('[role=dialog]')
function press(root: ParentNode, label: string) {
  const b = [...root.querySelectorAll('button')].find((x) => x.textContent?.trim() === label)
  if (!b) throw new Error(`нет кнопки ${label}`)
  b.click()
  flushSync()
}

describe('подключение «Свет»', () => {
  it('три шага, магазин по устройству, кнопка открывает приложение со ссылкой', async () => {
    const open = vi.spyOn(window, 'open').mockReturnValue(null)
    const { root } = await show()
    expect(root.querySelectorAll('.step')).toHaveLength(3)
    expect(root.textContent).toContain(`Поставьте ${first.name}`)
    press(root, 'Android')
    expect(root.querySelector('.plat.on')?.getAttribute('aria-checked')).toBe('true')
    press(root, 'Скачать')
    expect(open).toHaveBeenLastCalledWith(first.stores.android, '_blank', expect.any(String))
    press(root, `Добавить подписку в ${first.name}`)
    expect(open).toHaveBeenLastCalledWith(first.open_url, '_blank', expect.any(String))
  })

  it('другое приложение выбирается в шторке, QR-код тоже шторкой', async () => {
    const { root } = await show()
    ;(root.querySelector('.other') as HTMLButtonElement).click()
    flushSync()
    const pick = [...sheet()!.querySelectorAll<HTMLButtonElement>('[role=radio]')].find((b) => b.textContent?.includes(second.name))
    pick?.click()
    flushSync()
    expect(sheet()).toBeNull()
    expect(root.textContent).toContain(`Поставьте ${second.name}`)
    ;(root.querySelector('.qr') as HTMLButtonElement).click()
    flushSync()
    expect(sheet()?.querySelector('svg, img, canvas')).not.toBeNull()
  })

  it('своя ссылка владельца строкой под запасными путями', async () => {
    const open = vi.spyOn(window, 'open').mockReturnValue(null)
    const { root } = await show(undefined, { ...golden<ConnectResponse>('connect'), other: { text: 'Инструкция', url: 'https://help.example/vpn' } })
    press(root, 'Инструкция')
    expect(open).toHaveBeenLastCalledWith('https://help.example/vpn', '_blank', expect.any(String))
  })

  it('без подписки: подсказка и «Купить»', async () => {
    const { root } = await show(golden<MeResponse>('me_no_sub'))
    expect(root.querySelector('.step')).toBeNull()
    press(root, 'Купить')
    expect(window.location.hash).toBe('#/buy')
  })

  it('ссылка ещё не готова: проверить снова', async () => {
    const { root, ep } = await show(undefined, { sub_url: '', apps: [] })
    press(root, 'Проверить')
    expect(ep.connect).toHaveBeenCalledTimes(2)
  })
})
