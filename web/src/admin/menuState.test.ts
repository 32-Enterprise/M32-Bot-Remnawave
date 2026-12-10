import { afterEach, describe, expect, it } from 'vitest'
import { golden } from '../lib/testing/golden'
import type { AdminMenu } from '../lib/types.gen'
import { MENU_EVERY, menuLive, metaOf, refreshMenu, resetMenu } from './menuState.svelte'
import { fakeServer, unmountScreen } from './testServer'

afterEach(() => {
  resetMenu()
  unmountScreen()
})

const state = golden<AdminMenu>('admin_menu')
const helper = golden<AdminMenu>('admin_menu_helper')

describe('живое состояние пунктов', () => {
  it('три платежа ждут: у «Деньги» число 3, у «Платежи» «3 ждут», цветом проблемы', () => {
    expect(state.pending_payments).toBe(3)
    expect(metaOf('pending', state, true)).toEqual({ text: '3', warn: true })
    expect(metaOf('pending', state)).toEqual({ text: '3 ждут', warn: true })
    expect(metaOf('pending', { ...state, pending_payments: 0 })).toBeNull()
  })

  it('заявки на вывод: число у пункта «Выводы» цветом проблемы, без заявок пусто', () => {
    expect(metaOf('withdrawals', { ...state, open_withdrawals: 2 }, true)).toEqual({ text: '2', warn: true })
    expect(metaOf('withdrawals', { ...state, open_withdrawals: 2 })).toEqual({ text: '2 ждут', warn: true })
    expect(metaOf('withdrawals', { ...state, open_withdrawals: 0 })).toBeNull()
    expect(metaOf('withdrawals', helper)).toBeNull()
  })

  it('кассы: только сколько включено', () => {
    expect(metaOf('gateways', { ...state, gateways: { on: 4, all: 31 } })).toEqual({ text: '4 вкл', warn: false })
  })

  it('абоненты, рассылка, Mini App и техработы', () => {
    expect(metaOf('active', { ...state, active_subs: 1284 })?.text.replace(/\s/g, ' ')).toBe('1 284')
    expect(metaOf('broadcast', { ...state, broadcast_running: true })).toEqual({ text: 'идёт', warn: false })
    expect(metaOf('broadcast', state)).toBeNull()
    expect(metaOf('miniapp', state)).toEqual({ text: 'выкл', warn: false })
    expect(metaOf('maintenance', { ...state, maintenance: true })).toEqual({ text: 'вкл', warn: true })
  })

  it('пункт без права у помощника приходит null и не подписан', () => {
    for (const k of ['pending', 'gateways', 'broadcast', 'miniapp', 'maintenance'] as const) expect(metaOf(k, helper), k).toBeNull()
    expect(metaOf('active', helper)).toEqual({ text: '1', warn: false })
    expect(metaOf('active', null)).toBeNull()
  })

  it('обновляется при переходе, но не чаще раза в 15 секунд', async () => {
    const calls = fakeServer({ 'GET /menu': state })
    await refreshMenu(1000)
    expect(menuLive.data?.pending_payments).toBe(3)
    await refreshMenu(1000 + MENU_EVERY - 1)
    expect(calls).toHaveLength(1)
    await refreshMenu(1000 + MENU_EVERY)
    expect(calls).toHaveLength(2)
  })

  it('сервер не ответил: числа прежние, следующий переход спросит снова', async () => {
    fakeServer({ 'GET /menu': state })
    await refreshMenu(1000)
    const calls = fakeServer({ 'GET /menu': [500, { code: 'E0', text: 'нет' }] })
    await refreshMenu(1000 + MENU_EVERY)
    expect(menuLive.data?.pending_payments).toBe(3)
    await refreshMenu(1000 + MENU_EVERY + 1)
    expect(calls).toHaveLength(2)
  })
})
