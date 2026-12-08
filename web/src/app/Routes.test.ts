import { afterEach, describe, expect, it } from 'vitest'
import { fakeApp, render } from '../lib/testing/mountTexts'
import { golden } from '../lib/testing/golden'
import type { MeResponse } from '../lib/types.gen'
import Routes from './Routes.svelte'
import { loadStyle } from './styles'

const dict = { 'app.legal_accept': 'Согласен', 'app.home_buy': 'Купить', 'app.home_balance': 'Баланс', 'app.money': '{amount} ₽' }

let stop: (() => void) | undefined
afterEach(() => stop?.())

async function show(me: MeResponse) {
  const f = fakeApp(me)
  await f.loader.reload()
  const r = render(Routes, { view: await loadStyle('card') }, dict, f.extra)
  stop = r.unmount
  return r
}

const buttons = (root: HTMLElement) => [...root.querySelectorAll('button')].map((b) => b.textContent?.trim() ?? '')

describe('Routes и согласие', () => {
  it('без согласия вместо экранов только согласие', async () => {
    const { root } = await show(golden<MeResponse>('me_legal_needed'))
    expect(buttons(root)).toContain('Согласен')
    expect(root.querySelector('.home')).toBeNull()
    expect(root.querySelector('.tabbar')).toBeNull()
  })

  it('согласие дано: обычные экраны', async () => {
    const me = golden<MeResponse>('me_legal_needed')
    const { root } = await show({ ...me, legal: { ...me.legal!, accepted: true } })
    expect(buttons(root)).not.toContain('Согласен')
    expect(root.querySelector('.home')).not.toBeNull()
    expect(root.querySelector('.tabbar')).not.toBeNull()
  })

  it('ссылки не заданы: согласия нет', async () => {
    const { root } = await show(golden<MeResponse>('me_no_sub'))
    expect(buttons(root)).not.toContain('Согласен')
  })
})
