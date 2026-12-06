import { afterEach, describe, expect, it, vi } from 'vitest'
import { flushSync } from 'svelte'
import { golden } from '../lib/testing/golden'
import { render } from '../lib/testing/mountTexts'
import type { AdminDesign } from '../lib/types.gen'
import Design from './Design.svelte'

// Сервер на фейке: раздел из эталона, превью отвечает кнопкой с цветом из черновика, запросы записываются.
function fakeServer() {
  const calls: { path: string; body: unknown }[] = []
  const design = golden<AdminDesign>('admin_design')
  const f = vi.fn(async (url: string, init?: RequestInit) => {
    const path = url.replace('/api/admin', '')
    const body = init?.body ? JSON.parse(String(init.body)) : undefined
    calls.push({ path, body })
    let out: unknown = {}
    if (path === '/design') out = design
    if (path === '/design/preview') {
      const looks = body.draft.buttons ? JSON.parse(body.draft.buttons) : {}
      out = {
        blocks: [{ type: 'heading', size: 2, text: 'Главное меню' }],
        rows: [[{ text: 'Купить', style: looks['btn.buy']?.style ?? '', icon: '', action: 'buy', url: '' }]],
        photo: '',
      }
    }
    return new Response(JSON.stringify(out), { status: 200 })
  })
  vi.stubGlobal('fetch', f)
  return calls
}

const wait = (ms = 0) => new Promise((r) => setTimeout(r, ms))
// settle ждёт ответы фейка и паузу превью (300 мс).
const settle = async () => {
  await wait(350)
  flushSync()
}

let stop: (() => void) | undefined
afterEach(() => {
  stop?.()
  vi.unstubAllGlobals()
})

describe('раздел «Оформление»', () => {
  it('превью меняется по несохранённому цвету, «Прислать мне» шлёт черновик', async () => {
    const calls = fakeServer()
    const r = render(Design as never, {})
    stop = r.unmount
    await settle()
    expect(r.root.textContent).toContain('Главное меню')
    const tab = [...r.root.querySelectorAll('nav.tabs button')].find((b) => b.textContent === 'Кнопки') as HTMLButtonElement
    tab.click()
    flushSync()
    const sel = r.root.querySelector('select[aria-label="Цвет: btn.buy"]') as HTMLSelectElement
    sel.value = 'primary'
    sel.dispatchEvent(new Event('change', { bubbles: true }))
    flushSync()
    await settle()
    expect(r.root.querySelector('.btn.primary')?.textContent).toContain('Купить')
    const send = [...r.root.querySelectorAll('button')].find((b) => b.textContent === 'Прислать мне') as HTMLButtonElement
    send.click()
    await settle()
    const sent = calls.find((c) => c.path === '/design/send')
    expect((sent?.body as { draft: { buttons: string } }).draft.buttons).toContain('"style":"primary"')
  })

  it('четвёртый пункт в ряд не встаёт, подсказка видна', async () => {
    fakeServer()
    const r = render(Design as never, {})
    stop = r.unmount
    await settle()
    ;([...r.root.querySelectorAll('nav.tabs button')].find((b) => b.textContent === 'Меню') as HTMLButtonElement).click()
    flushSync()
    // Ряд «Моя подписка, Подключить» плюс «Купить» и «Баланс» из ряда ниже: четвёртая не встанет.
    const ups = [...r.root.querySelectorAll('button[title="В ряд выше"]')] as HTMLButtonElement[]
    ups[3]?.click() // «Купить» вверх: ряд из трёх
    flushSync()
    ;([...r.root.querySelectorAll('button[title="В ряд выше"]')] as HTMLButtonElement[])[3]?.click() // «Баланс» вверх: четвёртая
    flushSync()
    expect(r.root.textContent).toContain('В ряду до 3 кнопок')
  })
})
