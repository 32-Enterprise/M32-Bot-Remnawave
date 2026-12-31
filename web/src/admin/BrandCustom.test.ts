import nodeConsole from 'node:console'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { DesignPreviewOptions } from '../app/design/preview'
import { golden } from '../lib/testing/golden'
import type { AdminDesignArchive, AdminDesignArchives, AdminMe, AdminTextList } from '../lib/types.gen'
import { ApiError } from './api'
import { archiveRows, bytes, frameBox, hostingTarget, logEntry, uploadProblem, zipProblem } from './customView'
import Brand from './Brand.svelte'
import { appState, styleProblem } from './miniappView'
import { setting } from './screenTesting'
import { session } from './session.svelte'
import { button, fakeServer, settle, showScreen, type, unmountScreen, type Call } from './testServer'

// Карточка «Свой» на «Бренде»: источник, загрузка архива, список, «Сделать активным», превью через мост
// и журнал. Хост превью заменён записью: сам хост на примере проверяет app/design/preview.test.ts.
const previews = vi.hoisted(() => [] as { o: DesignPreviewOptions; sets: unknown[]; stopped: boolean }[])
vi.mock('../app/design/preview', () => ({
  previewDesign: (o: DesignPreviewOptions) => {
    const rec = { o, sets: [] as unknown[], stopped: false }
    previews.push(rec)
    return { set: (p: unknown) => rec.sets.push(p), stop: () => (rec.stopped = true) }
  },
}))

const listed = golden<AdminDesignArchives>('admin_designs')
const active = listed.items[0]!
const older: AdminDesignArchive = { ...active, sha: 'b'.repeat(64), active: false, by_tg: 777, size: 48_000, files: 4, url: `/design/${'b'.repeat(64)}/index.html` }
const fresh: AdminDesignArchive = { ...active, sha: 'c'.repeat(64), active: false, size: 17_000, files: 4, url: `/design/${'c'.repeat(64)}/index.html` }

const items = (style = 'card', source = 'archive', url = '', sha = active.sha) => [
  setting('bot.mode', 'app', { screen: 'miniapp' }),
  setting('app.miniapp', 'true', { kind: 'bool', screen: 'miniapp' }),
  setting('app.name', 'Север VPN', { screen: 'miniapp' }),
  setting('app.style', style, { screen: 'miniapp' }),
  setting('app.design_source', source, { screen: 'miniapp' }),
  setting('app.design_url', url, { screen: 'miniapp' }),
  setting('app.design_sha', sha, { screen: 'miniapp' }),
]

function server(extra: Record<string, unknown> = {}, settings = items()) {
  return fakeServer({
    'GET /settings': { items: settings },
    'GET /app-icon': { custom: false, updated_at: null },
    'GET /texts': golden<AdminTextList>('admin_texts'),
    'GET /tariffs': { tariffs: [] },
    'GET /miniapp/designs': { ...listed, items: [active, older] },
    ...extra,
  })
}

beforeEach(() => {
  // happy-dom не грузит страницы фреймов и пишет об этом в консоль Node: страница дизайна здесь не нужна.
  const real = nodeConsole.error.bind(nodeConsole)
  vi.spyOn(nodeConsole, 'error').mockImplementation((...a: unknown[]) => {
    if (!String(a[0]).includes('Iframe page loading is disabled')) real(...a)
  })
  session.me = golden<AdminMe>('admin_me_owner')
  previews.length = 0
})
afterEach(() => {
  unmountScreen()
  vi.restoreAllMocks()
  session.me = null
})

const posts = (calls: Call[], path: string) => calls.filter((c) => c.method === 'POST' && c.path === path)
const radio = (root: HTMLElement, title: string) =>
  [...root.querySelectorAll<HTMLLabelElement>('.opt')].find((l) => l.querySelector('b')?.textContent === title)!.querySelector('input')!
const frame = (root: HTMLElement) => root.querySelector<HTMLIFrameElement>('.stage iframe')
const rowsText = (root: HTMLElement) => [...root.querySelectorAll('.cd tbody tr')].map((tr) => tr.textContent?.replace(/\s+/g, ' ').trim())
const journal = (root: HTMLElement) => [...root.querySelectorAll('.blog li')].map((li) => li.textContent)

/** Ждёт, пока превью подключит хост: кусок хоста и тексты кабинета грузятся отдельно. */
async function previewReady(count = 1) {
  await vi.waitFor(() => expect(previews.length).toBe(count), { timeout: 3000, interval: 10 })
  await settle()
  return previews[count - 1]!
}

async function pickCustom(root: HTMLElement) {
  radio(root, 'Свой').click()
  await settle()
  await settle()
}

function chooseFile(root: HTMLElement, file: File) {
  const input = root.querySelector<HTMLInputElement>('.cd input[type=file]')!
  Object.defineProperty(input, 'files', { value: [file], configurable: true })
  input.dispatchEvent(new Event('change', { bubbles: true }))
}

describe('«Свой»: помощники', () => {
  it('источник из настроек, отказы словами, строки архивов', () => {
    expect(appState(items('custom', 'url', 'https://d.example.org/')).style).toBe('custom')
    expect(appState(items('custom', 'url', 'https://d.example.org/')).design).toEqual({ source: 'url', url: 'https://d.example.org/', sha: active.sha })
    expect(styleProblem(new ApiError(409, { code: 'E7050', text: 'x' })).text).toBe('У вида «Свой» нет источника')
    expect(styleProblem(new ApiError(400, { code: 'E7051', text: 'x' })).hint).toContain('другом домене')
    const rows = archiveRows([active, older], 1, 'archive')
    expect(rows.map((r) => [r.short, r.who, r.size, r.active])).toEqual([
      [active.sha.slice(0, 7), 'вы', '326 Б, 2 файла', true],
      ['bbbbbbb', '777', '47 КБ, 4 файла', false],
    ])
    expect(archiveRows([active], 1, 'url')[0]!.active).toBe(false) // источник хостинг: архив не у абонентов
    expect(bytes(5 << 20)).toBe('5 МБ')
    expect(bytes(1_300_000)).toBe('1,2 МБ')
    expect(frameBox(375)).toEqual({ width: 375, height: 698, scale: 302 / 375 })
    expect(hostingTarget('http://d.example.org/')).toBeNull()
    expect(hostingTarget('https://d.example.org/x/')).toEqual({ source: 'url', url: 'https://d.example.org/x/', origin: 'https://d.example.org' })
  })

  it('отказ проверки: архив по имени, текст и пояснение сервера, код и что сделать', () => {
    const p = uploadProblem(new ApiError(400, { code: 'E7064', text: 'Файлы ссылаются на корневые пути', detail: 'index.html ссылается на корневой путь /assets/' }), 'site.zip')
    expect(p).toMatchObject({ title: 'Архив «site.zip» не загружен', code: 'E7064', detail: 'index.html ссылается на корневой путь /assets/' })
    expect(p.hint).toContain("base: './'")
    expect(zipProblem({ name: 'site.rar', size: 10 }, listed.limits)?.text).toBe('Нужен архив .zip')
    expect(zipProblem({ name: 'big.zip', size: 7 << 20 }, listed.limits)).toMatchObject({ code: 'E7060', text: 'Архив 7 МБ, а можно до 5 МБ' })
    expect(zipProblem({ name: 'ok.ZIP', size: 100 }, listed.limits)).toBeNull()
  })

  it('журнал словами: hello, ready, запрос, отказ с методом, ошибка JS, откат', () => {
    const at = new Date(2026, 11, 8, 14, 5, 9)
    expect(logEntry(1, at, 'hello', '1.0.0')).toEqual({ id: 1, at: '14:05:09', tag: 'hello', text: 'Дизайн подключился, SDK 1.0.0', tone: 'ok' })
    expect(logEntry(2, at, 'error', 'E7001', { m: 'openInvoice', text: 'Метода нет' })).toMatchObject({ tag: 'E7001', text: 'openInvoice: Метода нет', tone: 'danger' })
    expect(logEntry(3, at, 'error', 'E7007', { m: 'buy', text: 'В превью нет' }).tone).toBe('muted')
    expect(logEntry(4, at, 'fail', 'ready').text).toContain('не позвал ready')
  })
})

describe('«Свой»: архив', () => {
  it('выбор «Свой»: источник, список с активным, превью активного архива в песочнице на примере', async () => {
    server()
    const root = await showScreen(Brand)
    expect(root.querySelector('.cd')).toBeNull()
    await pickCustom(root)
    expect(root.querySelector('.cd small')?.textContent).toBe(`Сейчас: архив ${active.sha.slice(0, 7)}`)
    const rows = rowsText(root)
    expect(rows[0]).toContain('вы')
    expect(rows[0]).toContain('активный')
    expect(rows[0]).toContain('в превью')
    expect(rows[1]).toContain('777')
    expect(rows[1]).toContain('Сделать активным')
    const p = await previewReady()
    expect(p.o).toMatchObject({ origin: 'null', state: 'active', appName: 'Север VPN', viewport: { width: 375, height: 698 } })
    expect(p.o.palette).toEqual(session.me!.palette)
    expect(p.o.texts['trial.done']).toBeTruthy() // тексты кабинета из админки
    expect(frame(root)?.getAttribute('src')).toBe(active.url)
    expect(frame(root)?.getAttribute('sandbox')).toBe('allow-scripts allow-forms')
  })

  it('загрузка: тело zip как есть, архив встаёт в превью, список перечитан', async () => {
    let list = [active, older]
    const calls = server({
      'POST /miniapp/designs': () => ((list = [fresh, ...list]), fresh),
      'GET /miniapp/designs': () => ({ ...listed, items: list }),
    })
    const root = await showScreen(Brand)
    await pickCustom(root)
    await previewReady()
    const file = new File(['PK'], 'design.zip', { type: 'application/zip' })
    chooseFile(root, file)
    await settle()
    await settle()
    const up = posts(calls, '/miniapp/designs')
    expect(up).toHaveLength(1)
    expect(up[0]!.body).toBe(file)
    expect(up[0]!.type).toBe('application/zip')
    expect(root.querySelector('.cd .msg.ok')?.textContent).toContain('Архив ccccccc загружен: 4 файла')
    expect(rowsText(root)).toHaveLength(3)
    expect(rowsText(root)[0]).toContain('в превью')
    const p = await previewReady(2)
    expect(previews[0]!.stopped).toBe(true)
    expect(p.o.origin).toBe('null')
    expect(frame(root)?.getAttribute('src')).toBe(fresh.url)
  })

  it('ошибка проверки: код, текст и пояснение сервера с именем файла, что сделать; список прежний', async () => {
    const calls = server({ 'POST /miniapp/designs': [400, { code: 'E7062', text: 'В архиве файл с недопустимым путём, именем или типом', detail: 'тип файла не подходит: run.sh' }] })
    const root = await showScreen(Brand)
    await pickCustom(root)
    chooseFile(root, new File(['PK'], 'site.zip'))
    await settle()
    const alert = root.querySelector('.cd .problem')?.textContent ?? ''
    expect(alert).toContain('Архив «site.zip» не загружен')
    expect(alert).toContain('E7062')
    expect(alert).toContain('В архиве файл с недопустимым путём, именем или типом: тип файла не подходит: run.sh')
    expect(alert).toContain('Уберите этот файл или переименуйте его')
    expect(rowsText(root)).toHaveLength(2)
    // Не zip и больше предела: до сервера не доходит.
    chooseFile(root, new File(['x'], 'site.rar'))
    await settle()
    expect(root.querySelector('.cd .problem')?.textContent).toContain('Нужен архив .zip')
    chooseFile(root, new File([new Uint8Array(listed.limits.zip + 1)], 'big.zip'))
    await settle()
    expect(root.querySelector('.cd .problem')?.textContent).toContain('а можно до 5 МБ')
    expect(posts(calls, '/miniapp/designs')).toHaveLength(1)
  })

  it('«Превью» и «Сделать активным»: другой архив в телефоне, потом активный с отметкой', async () => {
    const calls = server({ 'POST /miniapp/designs/activate': { ...listed, items: [{ ...active, active: false }, { ...older, active: true }] } })
    const root = await showScreen(Brand)
    await pickCustom(root)
    await previewReady()
    button(root.querySelector<HTMLElement>('.cd tbody tr:nth-child(2)')!, 'Превью').click()
    await settle()
    await previewReady(2)
    expect(frame(root)?.getAttribute('src')).toBe(older.url)
    button(root.querySelector<HTMLElement>('.cd tbody tr:nth-child(2)')!, 'Сделать активным').click()
    await settle()
    expect(posts(calls, '/miniapp/designs/activate').map((c) => c.body)).toEqual([{ sha: older.sha }])
    expect(rowsText(root)[1]).toContain('активный')
    expect(rowsText(root)[0]).toContain('Сделать активным')
    expect(root.querySelector('.cd small')?.textContent).toBe('Сейчас: архив bbbbbbb')
    expect(root.querySelector('.cd .msg.ok')?.textContent).toContain('Архив bbbbbbb активный')
  })
})

describe('«Свой»: превью и журнал', () => {
  it('«Сделать активным» у архива, который уже в превью: хост и журнал прежние, переключатели доходят до дизайна', async () => {
    server({ 'POST /miniapp/designs/activate': { ...listed, items: [{ ...active, active: false }, { ...older, active: true }] } })
    const root = await showScreen(Brand)
    await pickCustom(root)
    await previewReady()
    const row = () => root.querySelector<HTMLElement>('.cd tbody tr:nth-child(2)')!
    button(row(), 'Превью').click()
    await settle()
    const p = await previewReady(2)
    p.o.onLog('hello', '1.0.0')
    p.o.onLog('ready', '')
    await settle()
    button(row(), 'Сделать активным').click()
    await settle()
    await settle()
    expect(rowsText(root)[1]).toContain('активный')
    expect(previews).toHaveLength(2)
    expect(p.stopped).toBe(false)
    expect(journal(root)).toHaveLength(2)
    button(root.querySelector<HTMLElement>('.tools')!, '430').click()
    await settle()
    expect(p.sets.at(-1)).toMatchObject({ viewport: { width: 430 } })
  })

  it('состояние, тема и ширина уходят в превью, журнал показывает hello, ready, отказ и ошибку JS', async () => {
    server()
    document.documentElement.dataset.theme = 'light'
    const root = await showScreen(Brand)
    await pickCustom(root)
    const p = await previewReady()
    expect(p.o.scheme).toBe('light') // тема админки
    type(root.querySelector<HTMLSelectElement>('.tools select')!, 'none')
    await settle()
    root.querySelector<HTMLButtonElement>('.tools [aria-label="Тёмная тема"]')!.click()
    await settle()
    button(root.querySelector<HTMLElement>('.tools')!, '430').click()
    await settle()
    expect(p.sets.at(-1)).toEqual({ state: 'none', scheme: 'dark', viewport: { width: 430, height: 800 } })
    expect(frame(root)?.style.width).toBe('430px')

    expect(root.querySelector('.blog')?.textContent).toContain('Здесь появятся hello, ready')
    p.o.onLog('hello', '1.0.0')
    p.o.onLog('request', 'tariffs')
    p.o.onLog('ready', '')
    p.o.onLog('error', 'E7007', { m: 'buy', text: 'В превью действия не выполняются' })
    p.o.onLog('js', 'x is not defined')
    await settle()
    const lines = journal(root)
    expect(lines).toHaveLength(5)
    expect(lines[0]).toContain('helloДизайн подключился, SDK 1.0.0')
    expect(lines[2]).toContain('readyДизайн готов')
    expect(lines[3]).toContain('E7007buy: В превью действия не выполняются')
    expect(lines[4]).toContain('JSx is not defined')
    expect(frame(root)?.classList.contains('shown')).toBe(true)
    delete document.documentElement.dataset.theme
  })

  it('дизайн не ответил: на телефоне «Карта», в журнале откат; «Перезапустить» грузит заново с чистым журналом', async () => {
    server()
    const root = await showScreen(Brand)
    await pickCustom(root)
    const p = await previewReady()
    p.o.onFallback('timeout')
    await settle()
    expect(frame(root)).toBeNull()
    expect(root.querySelector('.stage .kab-host')).not.toBeNull()
    expect(root.querySelector('.stage .cap')?.textContent).toContain('не прислал hello за 15 секунд')
    expect(journal(root).at(-1)).toContain('откат')
    button(root.querySelector<HTMLElement>('.blog')!, 'Перезапустить').click()
    await settle()
    await previewReady(2)
    expect(journal(root)).toEqual([])
    expect(frame(root)).not.toBeNull()
  })
})

describe('«Свой»: хостинг и сохранение вида', () => {
  it('адрес хостинга сохраняется вместе с источником, превью ровно на его источник; домен бота словами', async () => {
    let n = 0
    const calls = server({
      'POST /settings/set_many': () => (++n === 1 ? [400, { code: 'E7051', text: 'нельзя' }] : { pending: false, confirm_id: 0, expires_at: null }),
    })
    const root = await showScreen(Brand)
    await pickCustom(root)
    button(root.querySelector<HTMLElement>('.cd-h')!, 'Свой хостинг').click()
    await settle()
    type(root.querySelector<HTMLInputElement>('#design-url')!, 'https://design.bot.example.com/')
    button(root.querySelector<HTMLElement>('.cd')!, 'Сохранить').click()
    await settle()
    expect(root.querySelector('.cd .msg.err')?.textContent).toContain('Этот адрес на домене бота')
    type(root.querySelector<HTMLInputElement>('#design-url')!, 'https://design.example.org/app/')
    button(root.querySelector<HTMLElement>('.cd')!, 'Сохранить').click()
    await settle()
    expect(posts(calls, '/settings/set_many').map((c) => c.body)).toEqual([
      { items: [{ key: 'app.design_url', value: 'https://design.bot.example.com/' }, { key: 'app.design_source', value: 'url' }] },
      { items: [{ key: 'app.design_url', value: 'https://design.example.org/app/' }, { key: 'app.design_source', value: 'url' }] },
    ])
    expect(root.querySelector('.cd small')?.textContent).toBe('Сейчас: свой хостинг design.example.org')
    const p = await previewReady(2) // первым был архив: вкладка «Архив» открыта по источнику
    expect(previews[0]!.stopped).toBe(true)
    expect(p.o.origin).toBe('https://design.example.org')
    expect(frame(root)?.getAttribute('src')).toBe('https://design.example.org/app/')
    expect(frame(root)?.getAttribute('sandbox')).toBe('allow-scripts allow-forms allow-same-origin')
  })

  it('«Свой» тем же «Сохранить»; без источника отказ E7050 словами, у абонентов прежний вид', async () => {
    let n = 0
    const calls = server({
      'POST /settings/set': () => (++n === 1 ? [409, { code: 'E7050', text: 'нужен источник' }] : { pending: false, confirm_id: 0, expires_at: null }),
    }, items('card', 'archive', '', ''))
    const root = await showScreen(Brand)
    await pickCustom(root)
    expect(root.querySelector('.cd small')?.textContent).toContain('Источника пока нет')
    button(root.querySelector<HTMLElement>('.savebar')!, 'Сохранить⌘↵').click()
    await settle()
    const err = root.querySelector('.look .msg.err')?.textContent ?? ''
    expect(err).toContain('У вида «Свой» нет источника')
    expect(err).toContain('Сделать активным')
    expect(root.querySelector('.opt .now')?.closest('.opt')?.querySelector('b')?.textContent).toBe('Карта')
    button(root.querySelector<HTMLElement>('.savebar')!, 'Сохранить⌘↵').click()
    await settle()
    expect(posts(calls, '/settings/set').map((c) => c.body)).toEqual([
      { key: 'app.style', value: 'custom' },
      { key: 'app.style', value: 'custom' },
    ])
    expect(root.querySelector('.opt .now')?.closest('.opt')?.querySelector('b')?.textContent).toBe('Свой')
  })
})
