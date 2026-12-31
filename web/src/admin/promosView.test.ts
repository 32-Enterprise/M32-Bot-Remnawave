import { afterEach, describe, expect, it, vi } from 'vitest'
import { flushSync } from 'svelte'
import type { AdminMe, AdminPromo, AdminPromoList } from '../lib/types.gen'
import { golden } from '../lib/testing/golden'
import { render } from '../lib/testing/mountTexts'
import Promos from './Promos.svelte'
import { emptyPromo, formToPromo, promoRow, promoToForm } from './promosView'
import { session } from './session.svelte'

const base = golden<AdminPromoList>('admin_promos').items[0]!

describe('форма промокода', () => {
  it('все поля ядра уходят на сервер, срок датой: конец дня считает сервер по своему поясу', () => {
    const f = { ...emptyPromo(), code: 'SPRING26', days: '14', tariffId: 3, maxUses: '50', newOnly: true, until: '2026-12-31' }
    const { body, error } = formToPromo(f)
    expect(error).toBe('')
    expect(body).toMatchObject({ code: 'SPRING26', kind: 'days', value: 14, tariff_id: 3, max_uses: 50, new_only: true, active: true })
    expect(body?.until).toBe('2026-12-31')
    expect(body).not.toHaveProperty('expires_at')
    expect(formToPromo({ ...f, until: '' }).body?.until).toBe('')
    expect(formToPromo({ ...f, until: '31.12.2026' }).error).toBe('Срок: дата')
  })

  it('у кода на деньги сумма в копейках и без тарифа', () => {
    const { body } = formToPromo({ ...emptyPromo(), code: 'MONEY100', kind: 'money', kop: 10050, tariffId: 3, maxUses: '10' })
    expect(body).toMatchObject({ kind: 'money', value: 10050, tariff_id: 0, max_uses: 10 })
  })

  it('неразобранный ввод не уходит на сервер', () => {
    expect(formToPromo({ ...emptyPromo(), days: '1.5' }).error).toContain('Дни')
    expect(formToPromo({ ...emptyPromo(), kind: 'money', kop: null }).error).toContain('рублях')
    expect(formToPromo({ ...emptyPromo(), maxUses: 'много' }).error).toContain('Активаций')
    for (const maxUses of ['', '0']) expect(formToPromo({ ...emptyPromo(), maxUses })).toMatchObject({ body: null, error: 'Активаций: целое число от 1' })
  })

  it('правка: форма из промокода и обратно без потерь', () => {
    // День срока берётся из ответа сервера (until по его поясу), а не из expires_at по поясу браузера.
    const p: AdminPromo = { ...base, tariff_id: 2, new_only: true, expires_at: '2027-01-15T20:59:59Z', until: '2027-01-15', active: false }
    const f = promoToForm(p)
    expect(f).toMatchObject({ id: 9, code: 'SPRING26', days: '7', tariffId: 2, maxUses: '100', newOnly: true, until: '2027-01-15', active: false })
    const { body } = formToPromo(f)
    expect(body).toMatchObject({ value: 7, tariff_id: 2, max_uses: 100, new_only: true, active: false, until: '2027-01-15' })
    // Версия кода из списка уходит с правкой: сервер откажет, если код успели изменить.
    expect(base.version).not.toBe('')
    expect(body?.version).toBe(base.version)
    expect(formToPromo(emptyPromo()).body?.version).toBe('')
  })

  it('строка таблицы: тариф по названию, кому, активации', () => {
    const r = promoRow({ ...base, tariff_id: 2, new_only: true }, { 2: 'Месяц' })
    expect(r).toMatchObject({ code: 'SPRING26', gives: '7 дн.', tariff: 'Месяц', who: 'только новым', uses: '0 из 100', until: 'без срока' })
    expect(promoRow({ ...base, tariff_id: 5 }, {}).tariff).toBe('тариф 5')
    expect(promoRow({ ...base, kind: 'money', value: 15000, max_uses: 0 }, {})).toMatchObject({ gives: '150,00 ₽', tariff: '—', uses: '0, без лимита' })
  })
})

describe('экран «Промокоды»', () => {
  let stop: (() => void) | undefined
  afterEach(() => {
    stop?.()
    vi.unstubAllGlobals()
  })

  it('правка шлёт все поля по адресу промокода', async () => {
    const calls: { path: string; body: unknown }[] = []
    vi.stubGlobal(
      'fetch',
      vi.fn(async (url: string, init?: RequestInit) => {
        const path = url.replace('/api/admin', '')
        calls.push({ path, body: init?.body ? JSON.parse(String(init.body)) : undefined })
        let out: unknown = { items: [base], next: 0 }
        if (path === '/tariffs') out = { tariffs: [{ id: 2, name: 'Месяц' }], squads: [], squads_ok: true }
        if (path.startsWith('/promos/')) out = base
        return new Response(JSON.stringify(out), { status: 200 })
      }),
    )
    session.me = golden<AdminMe>('admin_me_owner')
    const r = render(Promos as never, {})
    stop = r.unmount
    const tick = async () => {
      await new Promise((res) => setTimeout(res, 20))
      flushSync()
    }
    await tick()
    const btn = (t: string) => [...r.root.querySelectorAll('button')].find((b) => b.textContent?.trim() === t) as HTMLButtonElement
    btn('Править').click()
    flushSync()
    const tariff = r.root.querySelector('#pc-tariff') as HTMLSelectElement
    expect([...tariff.options].map((o) => o.textContent)).toEqual(['Без тарифа', 'Месяц'])
    tariff.value = '2'
    tariff.dispatchEvent(new Event('change', { bubbles: true }))
    flushSync()
    ;(r.root.querySelector('input[role="switch"]') as HTMLInputElement).click()
    flushSync()
    btn('Сохранить').click()
    await tick()
    const saved = calls.find((c) => c.path === '/promos/9')
    expect(saved?.body).toMatchObject({ version: base.version, code: 'SPRING26', kind: 'days', value: 7, tariff_id: 2, max_uses: 100, new_only: true,
      until: '', active: true })
    expect(r.root.textContent).toContain('Промокод сохранён')
  })
})
