import { afterEach, describe, expect, it, vi } from 'vitest'
import { golden } from '../../lib/testing/golden'
import { fakeApp, flushSync, render } from '../../lib/testing/mountTexts'
import type { ConnectResponse, MeResponse, TariffsResponse, TextsResponse } from '../../lib/types.gen'
import AuraHome from './aura/Home.svelte'
import AuraSub from './aura/screens/Sub.svelte'
import CardHome from './card/Home.svelte'
import CardSub from './card/Sub.svelte'
import WalletHome from './wallet/Home.svelte'
import WalletSub from './wallet/Sub.svelte'

// Язык абонента: сервер отдал английский, и ни один вид не показывает русских строк мимо текстов по ключу.
const en = golden<TextsResponse>('texts_en_app')
const ru = golden<TextsResponse>('texts_ru_app')
const cyrillic = /[Ѐ-ӿ]/
// Названия тарифов и касс задаёт владелец: их язык не проверяется.
const own = (text: string, me: MeResponse) => [golden<TariffsResponse>('tariffs').tariffs[0]!.name, ...me.gateways.map((g) => g.title)].reduce((s, x) => s.replaceAll(x, ''), text)
const VIEWS = {
  card: { home: CardHome, sub: CardSub },
  wallet: { home: WalletHome, sub: WalletSub },
  aura: { home: AuraHome, sub: AuraSub },
} as const

let stop: (() => void) | undefined
afterEach(() => stop?.())

async function show(style: keyof typeof VIEWS, screen: 'home' | 'sub', texts: TextsResponse, me: MeResponse) {
  const ep = {
    tariffs: vi.fn(async () => golden<TariffsResponse>('tariffs')),
    devices: vi.fn(async () => ({ devices: [] })),
    history: vi.fn(async () => ({ items: [] })),
    connect: vi.fn(async () => golden<ConnectResponse>('connect')),
  }
  const f = fakeApp(me, ep as never, { style, session: { logout: async () => {} } as never })
  await f.loader.reload()
  const r = render(VIEWS[style][screen] as typeof CardHome, {}, texts.texts, f.extra)
  stop = r.unmount
  await new Promise((res) => setTimeout(res, 0))
  flushSync()
  return r.root.textContent ?? ''
}

describe('язык абонента', () => {
  it('тексты кабинета есть на обоих языках', () => {
    expect([en.lang, ru.lang]).toEqual(['en', 'ru'])
    expect(en.texts['app.home_connect']).toBe('Connect')
    expect(ru.texts['app.home_connect']).toBe('Подключить')
    expect(Object.keys(en.texts).sort()).toEqual(Object.keys(ru.texts).sort())
  })

  describe.each(Object.keys(VIEWS) as (keyof typeof VIEWS)[])('вид %s', (style) => {
    it('главная англоязычного абонента без подписки: ни одной русской строки', async () => {
      const me = golden<MeResponse>('me_en')
      expect(me.lang).toBe('en')
      const text = await show(style, 'home', en, me)
      expect(text).toContain('Try for free')
      expect(cyrillic.test(own(text, me)), text).toBe(false)
    })

    it('главная и подписка с подпиской по-английски', async () => {
      const me = { ...golden<MeResponse>('me_with_sub'), lang: 'en' }
      for (const screen of ['home', 'sub'] as const) {
        const text = own(await show(style, screen, en, me), me)
        expect(cyrillic.test(text), `${screen}: ${text}`).toBe(false)
        stop?.()
        stop = undefined
      }
    })

    it('на русском главная остаётся русской', async () => {
      const text = await show(style, 'home', ru, golden<MeResponse>('me_with_sub'))
      expect(text).toContain('Подключить')
    })
  })
})
