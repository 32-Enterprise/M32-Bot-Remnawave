import { afterEach, describe, expect, it, vi } from 'vitest'
import { golden } from '../../../lib/testing/golden'
import { fakeApp, flushSync, render } from '../../../lib/testing/mountTexts'
import type { DevicesResponse, MeResponse } from '../../../lib/types.gen'
import Devices from './Devices.svelte'

const dict = {
  'app.wallet_of': 'из {max}',
  'app.wallet_free_places': 'Свободно {n}',
  'app.wallet_delete_label': 'Удалить {name}',
  'app.wallet_device_delete_q': 'Удалить {name}?',
}

let stop: (() => void) | undefined
afterEach(() => {
  stop?.()
  document.querySelectorAll('[role="dialog"]').forEach((d) => d.closest('.layer')?.remove())
  window.location.hash = ''
})

const tick = () => new Promise((res) => setTimeout(res, 0))

async function show(m: MeResponse = golden<MeResponse>('me_with_sub'), list: DevicesResponse = golden<DevicesResponse>('devices')) {
  const ep = {
    devices: vi.fn(async () => list),
    deleteDevice: vi.fn(async () => ({})),
    resetDevices: vi.fn(async () => ({})),
    renameDevice: vi.fn(async () => list),
  }
  const f = fakeApp(m, ep as never, { style: 'wallet' })
  await f.loader.reload()
  const r = render(Devices, {}, dict, f.extra)
  stop = r.unmount
  await tick()
  flushSync()
  return { ...r, ep }
}

const text = (el: Element | null | undefined) => el?.textContent?.replace(/\s+/g, ' ').trim() ?? ''
const button = (root: Element, label: string) => [...root.querySelectorAll('button')].find((b) => text(b).includes(label))
const dialog = () => document.querySelector('[role="dialog"]') as HTMLElement | null

describe('устройства «Кошелька»', () => {
  it('занято из предела, свободные места и шкала по месту на деление', async () => {
    const { root } = await show()
    expect(text(root.querySelector('.cap'))).toContain('2 из 3')
    expect(text(root.querySelector('.cap'))).toContain('Свободно 1')
    expect(root.querySelectorAll('.w-meter i').length).toBe(3)
    expect(root.querySelectorAll('.w-meter i.on').length).toBe(2)
  })

  it('удаление одного через шторку: «Отмена» закрывает, «Удалить» удаляет и перечитывает список', async () => {
    const { root, ep } = await show()
    ;(root.querySelector('[aria-label="Удалить iPhone"]') as HTMLElement).click()
    flushSync()
    expect(text(dialog())).toContain('Удалить iPhone?')
    button(dialog()!, 'app.devices_cancel')?.click()
    flushSync()
    expect(dialog()).toBeNull()
    expect(ep.deleteDevice).not.toHaveBeenCalled()
    ;(root.querySelector('[aria-label="Удалить iPhone"]') as HTMLElement).click()
    flushSync()
    button(dialog()!, 'app.devices_delete')?.click()
    await tick()
    flushSync()
    expect(ep.deleteDevice).toHaveBeenCalledWith('hw-a1')
    expect(ep.devices).toHaveBeenCalledTimes(2)
    expect(dialog()).toBeNull()
  })

  it('сброс всех через шторку', async () => {
    const { root, ep } = await show()
    button(root, 'app.devices_reset')?.click()
    flushSync()
    expect(text(dialog())).toContain('app.wallet_reset_q')
    button(dialog()!, 'app.wallet_reset_all')?.click()
    await tick()
    expect(ep.resetDevices).toHaveBeenCalled()
  })

  it('нажатие на имя открывает шторку с новым именем', async () => {
    const { root, ep } = await show()
    button(root, 'Pixel')?.click()
    flushSync()
    const input = dialog()!.querySelector('input') as HTMLInputElement
    input.value = 'Телефон'
    input.dispatchEvent(new Event('input'))
    button(dialog()!, 'app.devices_save')?.click()
    await tick()
    expect(ep.renameDevice).toHaveBeenCalledWith('hw-a2', 'Телефон')
  })

  it('пустой список ведёт к подключению, сброса нет', async () => {
    const { root } = await show(undefined, { devices: [] })
    expect(text(root)).toContain('app.wallet_devices_none')
    expect(button(root, 'app.devices_reset')).toBeUndefined()
    button(root, 'app.wallet_device_add')?.click()
    expect(window.location.hash).toBe('#/connect')
  })

  it('строка «Подключить устройство» ведёт к подключению', async () => {
    const { root } = await show()
    button(root, 'app.wallet_device_add')?.click()
    expect(window.location.hash).toBe('#/connect')
  })

  it('без подписки список не просит', async () => {
    const { root, ep } = await show(golden<MeResponse>('me_no_sub'))
    expect(ep.devices).not.toHaveBeenCalled()
    button(root, 'app.home_buy')?.click()
    expect(window.location.hash).toBe('#/buy')
  })
})
