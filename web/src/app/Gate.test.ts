import { afterEach, describe, expect, it, vi } from 'vitest'
import { ApiError } from '../lib/api'
import { golden } from '../lib/testing/golden'
import { render } from '../lib/testing/mountTexts'
import { createTexts } from '../lib/texts'
import type { ErrorBody, TextsResponse } from '../lib/types.gen'
import { APP } from './context'
import type { Endpoints } from './endpoints'
import Gate from './Gate.svelte'
import { createSession } from './session'

// Экран до кабинета, когда кабинет не открылся. Отказ, который повтором не исправить (Mini App выключен владельцем),
// показывается текстом сервера без «Повторить», в браузере и в Mini App одинаково; сбой сервера даёт общий текст
// и «Повторить».
const OFF = 'Этот раздел сейчас недоступен'

function fail(status: number, code: string, text: string): ApiError {
  return new ApiError(status, { ...golden<ErrorBody>('error_not_found'), code, text })
}

let stop: (() => void) | undefined
afterEach(() => stop?.())

async function gate(over: Partial<Endpoints>, initData: string | null = null) {
  const ep = { texts: vi.fn(async () => golden<TextsResponse>('texts_en')), ...over } as unknown as Endpoints
  const session = createSession({ initData, storage: null, texts: createTexts() })
  session.attach(ep)
  await session.boot()
  const r = render(Gate, {} as never, {}, [[APP, { session, ep }]])
  stop = r.unmount
  const buttons = [...r.root.querySelectorAll('button')].map((b) => b.textContent?.trim())
  return { text: r.root.textContent ?? '', buttons }
}

describe('Gate: кабинет не открылся', () => {
  it('Mini App выключен, а сессия в браузере жива: текст сервера без «Повторить»', async () => {
    const g = await gate({ me: vi.fn(async () => Promise.reject(fail(403, 'E1007', OFF))) })
    expect(g.text).toContain(OFF)
    expect(g.text).not.toContain('err.internal')
    expect(g.buttons).not.toContain('app.retry')
  })

  it('Mini App выключен, открыт из Telegram: тот же текст сервера без «Повторить»', async () => {
    const initData = `query_id=x&user=${encodeURIComponent(JSON.stringify({ id: 1, first_name: 'A' }))}&auth_date=1&hash=y`
    const g = await gate({ sessionTg: vi.fn(async () => Promise.reject(fail(403, 'E1007', OFF))) }, initData)
    expect(g.text).toContain(OFF)
    expect(g.text).not.toContain('err.internal')
    expect(g.buttons).not.toContain('app.retry')
  })

  it('сбой сервера: общий текст и «Повторить»', async () => {
    const g = await gate({ me: vi.fn(async () => Promise.reject(fail(500, 'E9001', 'Внутренняя ошибка'))) })
    expect(g.text).toContain('err.internal')
    expect(g.buttons).toContain('app.retry')
  })
})
