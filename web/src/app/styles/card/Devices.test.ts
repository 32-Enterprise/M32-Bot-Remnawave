import { afterEach, describe, expect, it, vi } from 'vitest'
import { golden } from '../../../lib/testing/golden'
import { fakeApp, flushSync, render } from '../../../lib/testing/mountTexts'
import type { DevicesResponse, MeResponse } from '../../../lib/types.gen'
import Devices from './Devices.svelte'

const dict = {
  'app.card_rename_label': 'Переименовать {name}',
  'app.card_remove_label': 'Удалить {name}',
}

let stop: (() => void) | undefined
afterEach(() => {
  stop?.()
  document.querySelectorAll('[role="dialog"]').forEach((d) => d.closest('.layer')?.remove())
})

async function show() {
  const ep = { devices: vi.fn(async () => golden<DevicesResponse>('devices')) }
  const f = fakeApp(golden<MeResponse>('me_with_sub'), ep as never, { style: 'card' })
  await f.loader.reload()
  const r = render(Devices, {}, dict, f.extra)
  stop = r.unmount
  await new Promise((res) => setTimeout(res, 0))
  flushSync()
  return r
}

describe('устройства «Карта»', () => {
  it('кнопки строки называют своё устройство: экранный диктор различает строки', async () => {
    const { root } = await show()
    const names = [...root.querySelectorAll('.dev .name')].map((b) => b.getAttribute('aria-label'))
    const removes = [...root.querySelectorAll('.dev .rm')].map((b) => b.getAttribute('aria-label'))
    expect(names).toEqual(['Переименовать iPhone', 'Переименовать Pixel'])
    expect(removes).toEqual(['Удалить iPhone', 'Удалить Pixel'])
  })
})
