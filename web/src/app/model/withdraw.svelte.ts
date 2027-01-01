// Вывод денег за друзей: шторка с суммой и реквизитами, проверка заявки и отправка с ключом повтора, отмена
// открытой заявки. Что можно вывести, порог и сами заявки приходят в «Друзьях» (RefResponse.withdraw), решает
// всё сервер: здесь только разбор ввода до запроса и шаги шторки.
import { get } from 'svelte/store'
import { actionKey, withKey } from '../../lib/actionKey'
import { money } from '../../lib/texts'
import type { RefResponse, RefWithdraw, WithdrawView } from '../../lib/types.gen'
import type { ModelDeps } from './deps'
import { failText, langOf } from './fail'

/** Предел реквизитов в знаках, как на сервере (core.MaxDetails). */
export const MAX_DETAILS = 200
/** Предел суммы, которую поле вообще разбирает, в рублях: защита от опечатки. Настоящий предел это available. */
export const MAX_RUB = 10_000_000

/** Сумма из поля в копейках: рубли, можно с 1-2 знаками копеек через запятую или точку, пробелы по краям.
 * Иначе 0. Правило то же, что у бота. */
export function parseAmount(s: string): number {
  const m = /^(\d{1,8})(?:[.,](\d{1,2}))?$/.exec(s.trim())
  if (!m) return 0
  const rub = Number(m[1])
  const kop = m[2] ? Number(m[2].padEnd(2, '0')) : 0
  const total = rub * 100 + kop
  return total > 0 && rub <= MAX_RUB ? total : 0
}

/** Сумма в копейках для поля: «1500» или «1500,5». */
export function amountText(kop: number): string {
  const rub = Math.floor(kop / 100)
  const rest = kop % 100
  return rest ? `${rub},${String(rest).padStart(2, '0').replace(/0$/, '')}` : String(rub)
}

// Невидимые знаки: управляющие (кроме перевода строки) и форматные, например смена направления письма.
const HIDDEN = /[\p{Cc}\p{Cf}]/u

/** Реквизиты так, как их примет сервер: без пробелов по краям, 1..MAX_DETAILS знаков, без невидимых знаков.
 * Не годятся: пустая строка. */
export function cleanDetails(s: string): string {
  const v = s.replaceAll('\r\n', '\n').trim()
  const n = [...v].length
  return n >= 1 && n <= MAX_DETAILS && !HIDDEN.test(v.replaceAll('\n', '')) ? v : ''
}

/** Реквизиты маской из последних 4 знаков, как их показывает сервер (core.maskDetails): «•••• 1234». */
export function maskDetails(s: string): string {
  const r = [...s.trim()]
  return r.length <= 4 ? '••••' : '•••• ' + r.slice(-4).join('')
}

/** Решённые заявки для короткой истории, новые первыми. */
export function decided(w: RefWithdraw, limit = 3): WithdrawView[] {
  return w.history.filter((x) => x.status !== 'open').slice(0, limit)
}

/** Можно ли оставить заявку прямо сейчас: вывод включён, открытой нет и есть что выводить. */
export function canWithdraw(w: RefWithdraw | null): boolean {
  return !!w && w.on && !w.open && w.available >= w.min
}

export type WithdrawStep = '' | 'form' | 'confirm'

export class WithdrawFlow {
  step = $state<WithdrawStep>('')
  amount = $state('')
  details = $state('')
  busy = $state(false)
  failure = $state('')
  #key = actionKey()
  // Сумма и реквизиты, с которыми ушёл текущий ключ: повтор после обрыва идёт с ним, исправленная заявка с новым.
  #keyFor = ''
  #d: Pick<ModelDeps, 'ep' | 'me' | 't'>
  #done: (r: RefResponse) => unknown

  /** done получает ответ заявки и отмены: в нём «Друзья» уже свежие, экран показывает их без перечитывания.
   * Тихое перечитывание после обрыва связи оставило бы на экране старых «Друзей». */
  constructor(d: Pick<ModelDeps, 'ep' | 'me' | 't'>, done: (r: RefResponse) => unknown = () => {}) {
    this.#d = d
    this.#done = done
  }

  /** Открыть шторку: сумма сразу вся доступная, реквизиты пустые. Новая шторка это новое действие и новый ключ. */
  open(w: RefWithdraw): void {
    this.amount = amountText(w.available)
    this.details = ''
    this.failure = ''
    this.step = 'form'
    this.#key.reset()
    this.#keyFor = ''
  }

  close(): void {
    this.step = ''
    this.failure = ''
  }

  /** Ключ текста ошибки формы или пусто: сумма от порога до доступного, реквизиты по правилу сервера. */
  problem(w: RefWithdraw): string {
    const kop = parseAmount(this.amount)
    if (!kop || kop < w.min || kop > w.available) return 'app.withdraw_bad_amount'
    if (!cleanDetails(this.details)) return 'app.withdraw_bad_details'
    return ''
  }

  /** Из формы к проверке заявки; ошибка формы остаётся на форме. */
  next(w: RefWithdraw): void {
    const key = this.problem(w)
    const t = get(this.#d.t)
    const lang = langOf(get(this.#d.me))
    this.failure = key ? t(key, { min: money(t, w.min, lang), available: money(t, w.available, lang) }) : ''
    if (!key) this.step = 'confirm'
  }

  /** Отправить заявку из формы. Обрыв связи оставляет ключ: повтор той же заявки не создаст вторую. */
  async send(): Promise<void> {
    await this.request(parseAmount(this.amount), cleanDetails(this.details))
    if (!this.failure) this.step = ''
  }

  /** Заявка на amount копеек на реквизиты details. Ошибка сервера в failure текстом с кодом. Другая сумма или
   * реквизиты после обрыва это другая заявка: с прежним ключом сервер молча отдал бы первую. */
  async request(amount: number, details: string): Promise<void> {
    if (this.busy) return
    const what = `${amount}\n${details}`
    if (what !== this.#keyFor) this.#key.reset()
    this.#keyFor = what
    await this.#run(() => withKey(this.#key, (key) => this.#d.ep.withdraw(amount, details, key)))
  }

  /** Отменить открытую заявку: сумма возвращается на баланс. */
  async cancel(id: number): Promise<void> {
    await this.#run(() => this.#d.ep.withdrawCancel(id))
  }

  async #run(call: () => Promise<RefResponse>): Promise<void> {
    if (this.busy) return
    this.busy = true
    this.failure = ''
    try {
      const r = await call()
      await Promise.all([this.#done(r), this.#d.me.refresh()])
    } catch (e) {
      this.failure = failText(e, get(this.#d.t))
    } finally {
      this.busy = false
    }
  }
}
