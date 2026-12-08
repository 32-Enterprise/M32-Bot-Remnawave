import { afterEach, describe, expect, it, vi } from 'vitest'
import { ApiError } from '../../../../lib/api'
import { golden } from '../../../../lib/testing/golden'
import { fakeApp, flushSync, render } from '../../../../lib/testing/mountTexts'
import type { DevicesResponse, ErrorBody, MeResponse } from '../../../../lib/types.gen'
import Devices from './Devices.svelte'

const dict = {
  'app.aura_of': 'из {max}',
  'app.aura_delete_q': 'Удалить {name}?',
  'app.aura_delete_device': 'Удалить устройство',
  'app.aura_add_device': 'Подключить устройство',
  'app.devices_reset': 'Сбросить все устройства',
  'app.devices_cancel': 'Отмена',
  'app.devices_save': 'Сохранить',
}

let stop: (() => void) | undefined
afterEach(() => {
  stop?.()
  window.location.hash = ''
})

function eps(list = golden<DevicesResponse>('devices'), over: Record<string, unknown> = {}) {
  return {
    devices: vi.fn(async () => list),
    deleteDevice: vi.fn(async () => ({})),
    resetDevices: vi.fn(async () => ({})),
    renameDevice: vi.fn(async () => ({})),
    ...over,
  }
}

async function show(ep = eps()) {
  const f = fakeApp(golden<MeResponse>('me_with_sub'), ep as never, { style: 'aura' })
  await f.loader.reload()
  const r = render(Devices, {}, dict, f.extra)
  stop = r.unmount
  await vi.waitFor(() => expect(r.root.querySelector('.dev, .empty')).not.toBeNull())
  flushSync()
  return { ...r, ep }
}

const sheet = () => document.querySelector<HTMLElement>('[role=dialog]')
function press(root: ParentNode, label: string) {
  const b = [...root.querySelectorAll('button')].find((x) => x.textContent?.trim() === label)
  if (!b) throw new Error(`нет кнопки ${label}`)
  b.click()
  flushSync()
}

describe('устройства «Свет»', () => {
  it('места тарифа, строки устройств без шевронов и корзин, строка подключения, пока есть место', async () => {
    const { root } = await show()
    expect(root.querySelectorAll('.dev')).toHaveLength(2)
    expect(root.querySelector('.del, .au-chev')).toBeNull()
    expect(root.textContent).not.toContain('·')
    expect(root.textContent).toContain('Подключить устройство')
    press(root, 'Подключить устройство')
    expect(window.location.hash).toBe('#/connect')
  })

  it('строка открывает шторку устройства в body, удаление с подтверждением и обновление списка', async () => {
    const { root, ep } = await show()
    ;(root.querySelector('.dev') as HTMLButtonElement).click()
    flushSync()
    expect(sheet()?.parentElement?.parentElement).toBe(document.body)
    press(sheet()!, 'Удалить устройство')
    const box = sheet()
    expect(box?.textContent).toContain('Удалить iPhone?')
    press(box!, 'Удалить устройство')
    await vi.waitFor(() => expect(sheet()).toBeNull())
    expect(ep.deleteDevice).toHaveBeenCalledWith('hw-a1')
    expect(ep.devices).toHaveBeenCalledTimes(2)
  })

  it('шторка закрывается отменой и Esc, отказ остаётся в шторке с кодом', async () => {
    const e = { ...golden<ErrorBody>('error_not_found'), code: 'E4040', text: 'Нет устройства' }
    const { root } = await show(eps(undefined, { resetDevices: vi.fn(async () => Promise.reject(new ApiError(404, e))) }))
    ;(root.querySelector('.dev') as HTMLButtonElement).click()
    flushSync()
    press(sheet()!, 'Удалить устройство')
    press(sheet()!, 'Отмена')
    expect(sheet()).toBeNull()
    press(root, 'Сбросить все устройства')
    window.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape' }))
    flushSync()
    expect(sheet()).toBeNull()
    press(root, 'Сбросить все устройства')
    press(sheet()!, 'Сбросить все устройства')
    await vi.waitFor(() => expect(sheet()?.querySelector('[role=alert]')?.textContent).toContain('E4040'))
  })

  it('нажатие на строку даёт новое имя', async () => {
    const { root, ep } = await show()
    ;(root.querySelector('.dev') as HTMLButtonElement).click()
    flushSync()
    const input = sheet()?.querySelector('input') as HTMLInputElement
    input.value = 'Телефон'
    input.dispatchEvent(new Event('input'))
    flushSync()
    press(sheet()!, 'Сохранить')
    await vi.waitFor(() => expect(ep.renameDevice).toHaveBeenCalledWith('hw-a1', 'Телефон'))
  })

  it('пустой список: что делать и кнопка подключения', async () => {
    const { root } = await show(eps({ devices: [] }))
    expect(root.querySelector('.dev')).toBeNull()
    expect(root.querySelector('.empty')).not.toBeNull()
    press(root, 'Подключить устройство')
    expect(window.location.hash).toBe('#/connect')
  })
})
