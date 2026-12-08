import { describe, expect, it, vi } from 'vitest'
import { ApiError } from '../../lib/api'
import { golden } from '../../lib/testing/golden'
import { format } from '../../lib/texts'
import type { DeviceView, DevicesResponse, ErrorBody, MeResponse } from '../../lib/types.gen'
import { createLoader } from '../../lib/view'
import { deviceDetails, deviceLimit, DevicesFlow, deviceSeen, deviceTitle } from './devices.svelte'
import { testDeps } from './testDeps'

const t = (key: string, vars?: Record<string, string | number>) => format(key + (vars ? ' {n}' : ''), vars)
const dev = (over: Partial<DeviceView>): DeviceView => ({ ...golden<DevicesResponse>('devices').devices[0]!, ...over })

describe('устройства: подписи', () => {
  it('заголовок: имя, модель, платформа', () => {
    expect(deviceTitle(dev({ name: 'Мой', model: 'iPhone' }))).toBe('Мой')
    expect(deviceTitle(dev({ name: '', model: 'iPhone' }))).toBe('iPhone')
    expect(deviceTitle(dev({ name: '', model: '', platform: 'iOS' }))).toBe('iOS')
    expect(deviceTitle(dev({ name: '', model: '', platform: '' }))).toBe('?')
  })

  it('когда подключалось и подпись без повтора платформы', () => {
    expect(deviceSeen(dev({ seen_days: null }), t)).toBe('')
    expect(deviceSeen(dev({ seen_days: 0 }), t)).toBe('app.devices_seen_today')
    expect(deviceSeen(dev({ seen_days: 1 }), t)).toBe('app.devices_seen_yesterday')
    expect(deviceSeen(dev({ seen_days: 5 }), t)).toBe('app.devices_seen_days 5')
    expect(deviceDetails(dev({ name: 'Мой', platform: 'iOS', app: 'Happ', seen_days: 0 }), t)).toBe('iOS · Happ · app.devices_seen_today')
    expect(deviceDetails(dev({ name: '', model: '', platform: 'iOS', app: '', seen_days: null }), t)).toBe('')
  })

  it('предел устройств из подписки', () => {
    const me = golden<MeResponse>('me_with_sub')
    expect(deviceLimit({ status: 'ready', data: me })).toBe(me.sub?.devices)
    expect(deviceLimit({ status: 'ready', data: golden<MeResponse>('me_no_sub') })).toBe(0)
    expect(deviceLimit({ status: 'loading' })).toBe(0)
  })
})

describe('устройства: действия', () => {
  function flow(ep: Record<string, unknown>) {
    const devices = vi.fn(async () => golden<DevicesResponse>('devices'))
    const { d } = testDeps({ devices, ...ep } as never)
    const list = createLoader(() => d.ep.devices())
    return { f: new DevicesFlow(d, list), devices }
  }

  it('удаление после второго нажатия, список перечитан', async () => {
    const deleteDevice = vi.fn(async () => ({}))
    const { f, devices } = flow({ deleteDevice })
    f.ask('hw-a1')
    expect(f.asking).toBe('hw-a1')
    await f.remove('hw-a1')
    expect(deleteDevice).toHaveBeenCalledWith('hw-a1')
    expect(f.asking).toBe('')
    expect(devices).toHaveBeenCalledTimes(2)
  })

  it('имя: правка закрывает вопрос, сохранение уходит с набранным текстом', async () => {
    const renameDevice = vi.fn(async () => golden<DevicesResponse>('devices'))
    const { f } = flow({ renameDevice })
    f.ask('all')
    f.rename(dev({ hwid: 'hw-a2', name: 'Старое' }))
    expect([f.asking, f.editing, f.draft]).toEqual(['', 'hw-a2', 'Старое'])
    f.draft = 'Ноутбук'
    await f.saveName('hw-a2')
    expect(renameDevice).toHaveBeenCalledWith('hw-a2', 'Ноутбук')
    expect(f.editing).toBe('')
    f.rename(dev({ hwid: 'hw-a1' }))
    f.cancelRename()
    expect(f.editing).toBe('')
  })

  it('ошибка удаления: текст с кодом, вопрос остаётся, список не перечитан', async () => {
    const deleteDevice = vi.fn(async () => Promise.reject(new ApiError(503, { code: 'E3008', text: 'Сервис недоступен' } as ErrorBody)))
    const { f, devices } = flow({ deleteDevice })
    f.ask('hw-a1')
    await f.remove('hw-a1')
    expect(deleteDevice).toHaveBeenCalledWith('hw-a1')
    expect(f.failure).toBe('Сервис недоступен (E3008)')
    expect(f.asking).toBe('hw-a1')
    expect(devices).toHaveBeenCalledOnce()
  })

  it('сброс всех; отказ сервера текстом, вопрос остаётся', async () => {
    const { f } = flow({ resetDevices: vi.fn(async () => Promise.reject(new ApiError(500, { code: 'E1000', text: 'Сбой' } as ErrorBody))) })
    f.ask('all')
    await f.resetAll()
    expect(f.failure).toBe('Сбой (E1000)')
    expect(f.asking).toBe('all')
    expect(f.busy).toBe(false)
  })
})
