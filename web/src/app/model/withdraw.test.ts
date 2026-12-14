import { get } from 'svelte/store'
import { describe, expect, it, vi } from 'vitest'
import { ApiError, NetworkError } from '../../lib/api'
import { golden } from '../../lib/testing/golden'
import type { ErrorBody, MeResponse, RefResponse, RefWithdraw } from '../../lib/types.gen'
import { createLoader } from '../../lib/view'
import { testDeps } from './testDeps'
import { amountText, canWithdraw, cleanDetails, decided, maskDetails, MAX_DETAILS, parseAmount, WithdrawFlow } from './withdraw.svelte'

const me = golden<MeResponse>('me_with_sub')
const ref = golden<RefResponse>('ref_withdraw')
const w: RefWithdraw = { on: true, min: 50000, available: 150000, later: 0, later_at: null, paid: 0, open: null, history: [] }

describe('вывод за друзей', () => {
  it('сумма: рубли, копейки через запятую или точку, без знаков и пробелов внутри', () => {
    for (const [s, kop] of [['500', 50000], [' 500 ', 50000], ['500,5', 50050], ['500.05', 50005], ['0,01', 1], ['10000000', 1e9]] as const) {
      expect(parseAmount(s), s).toBe(kop)
    }
    for (const s of ['', '0', '0,00', 'abc', '5 00', '+5', '-5', '5,', ',5', '5,555', '1e3', '10000001', '５００', '5..0', '500\n']) {
      expect(parseAmount(s), s).toBe(s === '500\n' ? 50000 : 0)
    }
  })

  it('сумма в поле читается обратно той же: случайные суммы', () => {
    let seed = 7
    for (let i = 0; i < 2000; i++) {
      seed = (seed * 1103515245 + 12345) % 2 ** 31
      const kop = (seed % 1_000_000_000) + 1
      expect(parseAmount(amountText(kop)), String(kop)).toBe(kop)
    }
  })

  it('реквизиты по правилу сервера: края без пробелов, до 200 знаков, без невидимых знаков', () => {
    expect(cleanDetails('  Карта 0000 0000 0000 1234\r\nБанк  ')).toBe('Карта 0000 0000 0000 1234\nБанк')
    expect(cleanDetails('я'.repeat(MAX_DETAILS))).toHaveLength(MAX_DETAILS)
    for (const s of ['', '   ', 'я'.repeat(MAX_DETAILS + 1), 'карта‮1234', 'a\u0000b', 'a​b']) expect(cleanDetails(s), s).toBe('')
  })

  it('маска реквизитов как у сервера: последние 4 знака, короткие целиком скрыты', () => {
    expect(maskDetails(' Карта 0000 0000 0000 1234 ')).toBe('•••• 1234')
    expect(maskDetails('Банк +7 900 000-00-01')).toBe('•••• 0-01')
    expect(maskDetails('1234')).toBe('••••')
    expect(maskDetails('😀😀😀😀😀')).toBe('•••• 😀😀😀😀')
  })

  it('кнопка «Вывести» только при включённом выводе, без открытой заявки и от порога; история без открытой', () => {
    expect(canWithdraw(w)).toBe(true)
    expect(canWithdraw(null)).toBe(false)
    expect(canWithdraw({ ...w, on: false })).toBe(false)
    expect(canWithdraw({ ...w, available: 49999 })).toBe(false)
    expect(canWithdraw(ref.withdraw)).toBe(false)
    expect(decided(ref.withdraw!)).toEqual([])
  })

  it('форма: вся сумма сразу, ошибка суммы и реквизитов, потом проверка заявки и отправка с ключом', async () => {
    const withdraw = vi.fn(async () => ref)
    const done = vi.fn()
    const { d, loader } = testDeps({ withdraw }, me)
    const f = new WithdrawFlow(d, done)
    f.open(w)
    expect([f.step, f.amount]).toEqual(['form', '1500'])
    f.amount = '100'
    f.next(w)
    expect([f.step, f.failure]).toEqual(['form', 'app.withdraw_bad_amount'])
    f.amount = '1000,5'
    f.details = ' ‮ '
    f.next(w)
    expect(f.failure).toBe('app.withdraw_bad_details')
    f.details = ' Карта 0000 0000 0000 1234 '
    f.next(w)
    expect([f.step, f.failure]).toEqual(['confirm', ''])
    await f.send()
    expect(withdraw).toHaveBeenCalledWith(100050, 'Карта 0000 0000 0000 1234', expect.stringMatching(/^[\w-]{22}$/))
    expect(f.step).toBe('')
    expect(done).toHaveBeenCalledWith(ref)
    expect(loader.refresh).toHaveBeenCalled()
  })

  it('после заявки и отмены «Друзья» из ответа POST: экран не ждёт перечитывания, которое может оборваться', async () => {
    const after: RefResponse = { ...ref, withdraw: { ...w, open: null } }
    const done = vi.fn()
    const f = new WithdrawFlow(testDeps({ withdraw: vi.fn(async () => ref), withdrawCancel: vi.fn(async () => after) }, me).d, done)
    await f.request(100000, 'x')
    await f.cancel(1)
    expect(done.mock.calls).toEqual([[ref], [after]])
    // Ответ действия в загрузчике: перечитывание, начатое раньше, его уже не перезапишет.
    let stale: (r: RefResponse) => void = () => {}
    const loader = createLoader(() => new Promise<RefResponse>((ok) => (stale = ok)))
    loader.set(after)
    stale(ref)
    await new Promise((r) => setTimeout(r, 0))
    expect(get(loader)).toEqual({ status: 'ready', data: after })
  })

  it('обрыв связи оставляет ключ: повтор шлёт тот же; отказ сервера текстом с кодом', async () => {
    const withdraw = vi.fn<(a: number, d: string, k: string) => Promise<RefResponse>>().mockRejectedValueOnce(new NetworkError()).mockResolvedValue(ref)
    const f = new WithdrawFlow(testDeps({ withdraw }, me).d)
    await f.request(100000, 'x')
    expect(f.failure).toBe('app.offline')
    await f.request(100000, 'x')
    expect(withdraw.mock.calls[1]![2]).toBe(withdraw.mock.calls[0]![2])
    const refused = new ApiError(409, { code: 'E5093', text: 'Заявка уже есть' } as ErrorBody)
    const bad = new WithdrawFlow(testDeps({ withdrawCancel: vi.fn(async () => Promise.reject(refused)) }, me).d)
    await bad.cancel(1)
    expect(bad.failure).toBe('Заявка уже есть (E5093)')
  })

  it('ключ одного действия: после обрыва исправленная сумма, реквизиты или новая шторка идут с новым ключом', async () => {
    const withdraw = vi.fn<(a: number, d: string, k: string) => Promise<RefResponse>>().mockRejectedValue(new NetworkError())
    const f = new WithdrawFlow(testDeps({ withdraw }, me).d)
    const keys = () => withdraw.mock.calls.map((c) => c[2])
    f.open(w)
    await f.request(100000, 'x')
    await f.request(100000, 'x')
    await f.request(90000, 'x')
    await f.request(90000, 'y')
    await f.request(90000, 'y')
    f.open(w)
    await f.request(90000, 'y')
    const [first, again, amount, details, same, reopened] = keys()
    expect(again).toBe(first)
    expect(same).toBe(details)
    expect(new Set([first, amount, details, reopened]).size).toBe(4)
  })
})
