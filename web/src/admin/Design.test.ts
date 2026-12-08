import { afterEach, describe, expect, it, vi } from 'vitest'
import { flushSync } from 'svelte'
import { golden } from '../lib/testing/golden'
import { render } from '../lib/testing/mountTexts'
import type { AdminDesign, AdminSettingProblem } from '../lib/types.gen'
import Design from './Design.svelte'
import TestFrame from './TestFrame.svelte'

// Сервер на фейке: раздел из эталона, превью отвечает кнопкой с цветом из черновика и проблемами, которые задал
// тест (правила считает сервер, фронт их не знает), запросы записываются.
function fakeServer(opts: { problems?: AdminSettingProblem[]; design?: Partial<AdminDesign> } = {}) {
  const calls: { path: string; body: unknown }[] = []
  const design = { ...golden<AdminDesign>('admin_design'), ...opts.design }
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
        problems: opts.problems ?? [],
      }
    }
    if (path === '/settings/set_many') out = { pending: false, confirm_id: 0, expires_at: null }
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

const buttons = (root: Element) => [...root.querySelectorAll('button')] as HTMLButtonElement[]
const byText = (root: Element, text: string) => buttons(root).find((b) => b.textContent?.trim().startsWith(text))

async function open(tab: string, opts: Parameters<typeof fakeServer>[0] = {}) {
  const calls = fakeServer(opts)
  const r = render(TestFrame as never, { comp: Design } as never)
  stop = r.unmount
  await settle()
  ;(buttons(r.root).find((b) => b.getAttribute('role') === 'tab' && b.textContent?.startsWith(tab)) as HTMLButtonElement).click()
  flushSync()
  return { r, calls }
}

describe('раздел «Оформление»', () => {
  it('превью меняется по несохранённому цвету, «Прислать мне» шлёт черновик', async () => {
    const { r, calls } = await open('Кнопки')
    expect(r.root.textContent).toContain('Главное меню')
    const sel = r.root.querySelector('select[aria-label="Цвет: btn.buy"]') as HTMLSelectElement
    sel.value = 'primary'
    sel.dispatchEvent(new Event('change', { bubbles: true }))
    flushSync()
    await settle()
    // Кнопка превью своим классом: общий .btn админки красил её текст accent-text палитры и рамку --rule.
    expect(r.root.querySelector('.tg .key.primary')?.textContent).toContain('Купить')
    expect(r.root.querySelector('.tg .btn')).toBeNull()
    byText(r.root, 'Прислать мне')!.click()
    await settle()
    const sent = calls.find((c) => c.path === '/design/send')
    expect((sent?.body as { draft: { buttons: string } }).draft.buttons).toContain('"style":"primary"')
  })

  it('лишний пункт в ряд не встаёт, предел из ответа сервера', async () => {
    const { r } = await open('Меню', { design: { menu: '[["sub","con"],["buy","bal"]]' } })
    // Пределы эталона: 3 в ряду. «Купить» вверх даёт ряд из трёх, «Баланс» вверх был бы четвёртым.
    ;(r.root.querySelectorAll('button[title="В ряд выше"]')[2] as HTMLButtonElement).click()
    flushSync()
    ;(r.root.querySelectorAll('button[title="В ряд выше"]')[3] as HTMLButtonElement).click()
    flushSync()
    expect(r.root.textContent).toContain('В ряду до 3 кнопок')
  })

  it('проблема черновика с сервера видна на своей вкладке и не даёт сохранить', async () => {
    const problems = [{ key: 'bot.menu', code: 'E1001', text: 'В меню нужны «Купить» и «Моя подписка»' }]
    const { r } = await open('Меню', { problems, design: { menu: '[["sub","buy"]]' } })
    ;(r.root.querySelector('button[title="Убрать из меню"]') as HTMLButtonElement).click()
    flushSync()
    await settle()
    expect(r.root.querySelector('.note.danger')?.textContent).toContain('Моя подписка')
    expect(byText(r.root, 'Сохранить меню')!.disabled).toBe(true)
    const tab = buttons(r.root).find((b) => b.getAttribute('role') === 'tab' && b.textContent?.startsWith('Меню'))
    expect(tab?.querySelector('.count')?.textContent).toBe('1')
  })

  it('«Меню» сохраняет раскладку и свои пункты одной правкой', async () => {
    const { r, calls } = await open('Меню', { design: { menu: '[["sub","buy"]]', custom: '' } })
    byText(r.root, '+ Ссылка')!.click() // новый свой пункт
    flushSync()
    byText(r.root, '+ Ссылка')!.click() // он же в «Не в меню» стоит первым: в меню новым рядом
    flushSync()
    await settle()
    byText(r.root, 'Сохранить меню')!.click()
    await settle()
    const set = calls.filter((c) => c.path === '/settings/set_many')
    expect(set).toHaveLength(1)
    const items = (set[0]?.body as { items: { key: string; value: string }[] }).items
    expect(items.map((x) => x.key)).toEqual(['bot.menu', 'bot.custom'])
    expect(items[0]?.value).toBe('[["sub","buy"],["c:1"]]')
    expect(calls.some((c) => c.path === '/settings/set')).toBe(false)
  })

  it('«Меню по умолчанию» после подтверждения сбрасывает меню и свои пункты', async () => {
    const custom = '[{"id":1,"text":"Канал","url":"https://t.me/x"}]'
    const { r, calls } = await open('Меню', { design: { menu: '[["sub","buy"],["c:1"]]', custom } })
    byText(r.root, 'Вернуть меню по умолчанию')!.click()
    flushSync()
    expect(calls.some((c) => c.path === '/settings/set_many')).toBe(false)
    byText(r.root, 'Да, вернуть')!.click()
    await settle()
    const set = calls.find((c) => c.path === '/settings/set_many')
    expect((set?.body as { items: unknown }).items).toEqual([
      { key: 'bot.menu', value: '' },
      { key: 'bot.custom', value: '' },
    ])
  })

  it('«Разделы» пишут все переключатели одной правкой', async () => {
    const { r, calls } = await open('Разделы')
    const sw = [...r.root.querySelectorAll('input[role="switch"]')] as HTMLInputElement[]
    sw[0]!.click()
    sw[1]!.click()
    flushSync()
    byText(r.root, 'Сохранить разделы')!.click()
    await settle()
    const set = calls.filter((c) => c.path === '/settings/set_many')
    expect(set).toHaveLength(1)
    expect((set[0]?.body as { items: unknown }).items).toEqual([
      { key: 'feature.app', value: 'false' },
      { key: 'feature.balance', value: 'false' },
    ])
  })
})
