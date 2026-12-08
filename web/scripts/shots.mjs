// Снимки экранов витрины (make demo) для работы над дизайном: каждый экран админки на ширине 1440 и 390 в тёмной
// и светлой теме, каждый экран кабинета как Mini App в светлой и тёмной теме. Chrome без окна, управление через CDP, без зависимостей.
//
//   node scripts/shots.mjs [admin|app] [фильтр ...]
//
// admin или app снимает только эту часть. Фильтр это часть имени экрана: `node scripts/shots.mjs admin users pay`.
// Состояние (куки админки, initData) пишет витрина в web/.demo/state.json, путь меняет DEMO_STATE.
// Снимки в web/.demo/shots/<часть>-<экран>-<ширина>-<тема>.png (у кабинета без ширины), ошибки консоли и упавшие
// запросы в errors.txt.
import { spawn } from 'node:child_process'
import { mkdirSync, mkdtempSync, readFileSync, rmSync, writeFileSync, existsSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import { fileURLToPath } from 'node:url'
import { afterStyles, pickCustom, pickStyle, searchRun } from './shot-runs.mjs'

const web = fileURLToPath(new URL('..', import.meta.url))
const statePath = process.env.DEMO_STATE || join(web, '.demo', 'state.json')
const outDir = join(web, '.demo', 'shots')
const chromePath = process.env.CHROME || '/Applications/Google Chrome.app/Contents/MacOS/Google Chrome'

const args = process.argv.slice(2)
const only = args.find((a) => a === 'admin' || a === 'app')
const filters = args.filter((a) => a !== only)
const wanted = (name) => filters.length === 0 || filters.some((f) => name.includes(f))

const state = JSON.parse(readFileSync(statePath, 'utf8'))

// Экраны админки из таблицы экранов (screens.ts), карточка абонента, строка настройки в правке, сводка за год
// (нажатием кнопки периода) и поиск. Старые имена экранов каркас сам переводит на новые адреса. Mini App с каждым
// видом в телефоне до сохранения (у «Свой» превью дизайна через мост) и экраны после Mini App в той же вкладке
// (стили кабинета не протекли).
function adminScreens() {
  const src = readFileSync(join(web, 'src/admin/screens.ts'), 'utf8')
  const body = src.slice(src.indexOf('export const screens'))
  const ids = [...body.matchAll(/^\s+(\w+): /gm)].map((m) => ({ id: m[1], name: m[1] }))
  return [
    ...ids,
    { id: 'overview', name: 'overview-year', click: 'Год' },
    { id: `users/${state.card_user}`, name: 'users-card' },
    { id: 'settings/pay.presets', name: 'settings-edit' },
    { id: 'overview', name: 'search', run: searchRun('a') },
    { id: 'miniapp', name: 'miniapp-card', run: pickStyle('Карта', 'card') },
    { id: 'miniapp', name: 'miniapp-wallet', run: pickStyle('Кошелёк', 'wallet') },
    { id: 'miniapp', name: 'miniapp-aura', run: pickStyle('Свет', 'aura') },
    { id: 'miniapp', name: 'miniapp-custom', run: pickCustom },
    ...['overview', 'users', 'settings'].map((id) => ({ id: 'miniapp', name: `${id}-after-miniapp`, run: afterStyles(id) })),
  ]
}

// Экраны кабинета из маршрутов без параметров: главная и /link в Routes.svelte, выбор тарифа и экраны видов
// в реестре видов (BUY_ROUTES и SCREEN_ROUTES в app/styles/index.ts).
function appScreens() {
  const routes = readFileSync(join(web, 'src/app/Routes.svelte'), 'utf8')
  const styles = readFileSync(join(web, 'src/app/styles/index.ts'), 'utf8')
  const list = (name) => styles.match(new RegExp(`${name} = \\[([^\\]]*)\\]`))?.[1] ?? ''
  const paths = [
    ...[...routes.matchAll(/\['(\/[^']*)',/g)].map((m) => m[1]),
    ...[...`${list('BUY_ROUTES')} ${list('SCREEN_ROUTES')}`.matchAll(/'(\/[^']*)'/g)].map((m) => m[1]),
  ]
  return paths.filter((p) => !p.includes(':'))
}

const screenName = (path) => path.replace(/^\/+/, '').replace(/\//g, '-') || 'home'

// Тёмная и светлая тема Telegram: цвета, которые страница могла бы прочитать из themeParams.
const themeParams = {
  light: { bg_color: '#ffffff', text_color: '#000000', hint_color: '#999999', link_color: '#2481cc', button_color: '#2481cc',
    button_text_color: '#ffffff', secondary_bg_color: '#efeff4' },
  dark: { bg_color: '#212121', text_color: '#ffffff', hint_color: '#aaaaaa', link_color: '#8774e1', button_color: '#8774e1',
    button_text_color: '#ffffff', secondary_bg_color: '#181818' },
}

// Мост Telegram.WebApp до загрузки страницы, как его ждёт src/lib/telegram.ts. Отметка в sessionStorage говорит
// странице, что она внутри Telegram; сам скрипт Telegram отдаёт пустым перехват запросов (Fetch).
function telegramStub(initData, scheme) {
  return `(() => {
    if (!location.pathname.startsWith('/app')) return
    try { sessionStorage.setItem('__telegram__initParams', '{}') } catch {}
    const noop = () => {}
    const button = () => ({ isVisible: false, text: '', show: noop, hide: noop, onClick: noop, offClick: noop, setText: noop,
      setParams: noop, enable: noop, disable: noop, showProgress: noop, hideProgress: noop })
    window.Telegram = { WebApp: {
      initData: ${JSON.stringify(initData)}, initDataUnsafe: {}, colorScheme: ${JSON.stringify(scheme)},
      themeParams: ${JSON.stringify(themeParams[scheme])}, platform: 'ios', version: '8.0', isExpanded: true,
      viewportHeight: innerHeight, viewportStableHeight: innerHeight,
      ready: noop, expand: noop, close: noop, onEvent: noop, offEvent: noop,
      openInvoice: (url, cb) => cb && cb('cancelled'), openLink: noop, openTelegramLink: noop,
      BackButton: button(), MainButton: button(), SecondaryButton: button(),
      HapticFeedback: { impactOccurred: noop, notificationOccurred: noop, selectionChanged: noop },
    } }
  })()`
}

// CDP через один WebSocket браузера, вкладки сессиями (flatten).
class CDP {
  constructor(ws) {
    this.ws = ws
    this.id = 0
    this.calls = new Map()
    this.handlers = []
    ws.addEventListener('message', (e) => {
      const msg = JSON.parse(e.data)
      if (msg.id && this.calls.has(msg.id)) {
        const { resolve, reject } = this.calls.get(msg.id)
        this.calls.delete(msg.id)
        if (msg.error) reject(new Error(`${msg.error.message} ${msg.error.data ?? ''}`))
        else resolve(msg.result)
      } else if (msg.method) {
        for (const h of this.handlers) h(msg)
      }
    })
  }
  send(method, params = {}, sessionId) {
    const id = ++this.id
    this.ws.send(JSON.stringify({ id, method, params, sessionId }))
    return new Promise((resolve, reject) => this.calls.set(id, { resolve, reject }))
  }
  on(fn) {
    this.handlers.push(fn)
    return () => (this.handlers = this.handlers.filter((h) => h !== fn))
  }
}

const sleep = (ms) => new Promise((r) => setTimeout(r, ms))

async function launch() {
  const profile = mkdtempSync(join(tmpdir(), 'worker-shots-'))
  const chrome = spawn(chromePath, ['--headless=new', '--remote-debugging-port=0', `--user-data-dir=${profile}`,
    '--no-first-run', '--no-default-browser-check', '--disable-extensions', '--disable-background-networking',
    '--disable-component-update', '--disable-sync', '--hide-scrollbars', '--mute-audio', '--password-store=basic',
    '--use-mock-keychain', 'about:blank'], { stdio: 'ignore' })
  const portFile = join(profile, 'DevToolsActivePort')
  for (let i = 0; i < 100 && !existsSync(portFile); i++) await sleep(100)
  const [port] = readFileSync(portFile, 'utf8').split('\n')
  const { webSocketDebuggerUrl } = await (await fetch(`http://127.0.0.1:${port}/json/version`)).json()
  const ws = new WebSocket(webSocketDebuggerUrl)
  await new Promise((resolve, reject) => {
    ws.addEventListener('open', resolve, { once: true })
    ws.addEventListener('error', reject, { once: true })
  })
  const close = async () => {
    ws.close()
    const exited = new Promise((r) => chrome.once('exit', r))
    chrome.kill('SIGTERM')
    await Promise.race([exited, sleep(5000)])
    if (chrome.exitCode === null && chrome.signalCode === null) chrome.kill('SIGKILL')
    rmSync(profile, { recursive: true, force: true })
  }
  return { cdp: new CDP(ws), close }
}

const errors = []

// tab открывает вкладку в своём контексте браузера (свои куки и sessionStorage) и следит за ошибками и сетью.
async function tab(cdp, { width, mobile, scheme, initData, adminTheme }) {
  const { browserContextId } = await cdp.send('Target.createBrowserContext', { disposeOnDetach: true })
  const { targetId } = await cdp.send('Target.createTarget', { url: 'about:blank', browserContextId })
  const { sessionId } = await cdp.send('Target.attachToTarget', { targetId, flatten: true })
  const s = (method, params) => cdp.send(method, params, sessionId)
  const inflight = new Set()
  let label = ''
  let loaded = false
  const off = cdp.on((msg) => {
    if (msg.sessionId !== sessionId) return
    const p = msg.params
    switch (msg.method) {
      case 'Page.loadEventFired':
        loaded = true
        break
      case 'Network.requestWillBeSent':
        inflight.add(p.requestId)
        break
      case 'Network.loadingFinished':
        inflight.delete(p.requestId)
        break
      case 'Network.loadingFailed':
        inflight.delete(p.requestId)
        if (!p.canceled) errors.push(`${label}: запрос не прошёл: ${p.errorText} ${p.type ?? ''}`)
        break
      case 'Network.responseReceived':
        if (p.response.status >= 400) errors.push(`${label}: ${p.response.status} ${p.response.url}`)
        break
      case 'Runtime.exceptionThrown':
        errors.push(`${label}: исключение: ${p.exceptionDetails.exception?.description ?? p.exceptionDetails.text}`)
        break
      case 'Runtime.consoleAPICalled':
        if (p.type === 'error' || p.type === 'warning')
          errors.push(`${label}: console.${p.type}: ${p.args.map((a) => a.value ?? a.description ?? '').join(' ')}`)
        break
      case 'Log.entryAdded':
        if (p.entry.level === 'error' || p.entry.level === 'warning')
          errors.push(`${label}: ${p.entry.source} ${p.entry.level}: ${p.entry.text} ${p.entry.url ?? ''}`)
        break
      case 'Fetch.requestPaused':
        // Скрипт Telegram: мост уже впрыснут, сеть наружу не нужна.
        void s('Fetch.fulfillRequest', { requestId: p.requestId, responseCode: 200,
          responseHeaders: [{ name: 'Content-Type', value: 'application/javascript' }], body: btoa('// demo') })
        break
    }
  })
  await Promise.all([s('Page.enable'), s('Network.enable'), s('Runtime.enable'), s('Log.enable')])
  const viewHeight = mobile ? 844 : 900
  const metrics = { width, height: viewHeight, deviceScaleFactor: mobile ? 2 : 1, mobile }
  await s('Emulation.setDeviceMetricsOverride', metrics)
  if (scheme) {
    await s('Emulation.setEmulatedMedia', { features: [{ name: 'prefers-color-scheme', value: scheme }] })
    await s('Fetch.enable', { patterns: [{ urlPattern: 'https://telegram.org/*' }] })
    await s('Page.addScriptToEvaluateOnNewDocument', { source: telegramStub(initData, scheme) })
  }
  if (adminTheme) {
    const set = `if (location.pathname.startsWith('/admin')) try { localStorage.setItem('admin.theme', '${adminTheme}') } catch (e) {}`
    await s('Page.addScriptToEvaluateOnNewDocument', { source: set })
  }
  const base = new URL(state.base)
  await s('Network.setCookies', {
    cookies: state.cookies.map((c) => ({ ...c, domain: base.hostname, secure: false, httpOnly: true, sameSite: 'Strict' })),
  })

  const idle = async () => {
    let quiet = 0
    for (let i = 0; i < 100 && quiet < 5; i++) {
      await sleep(100)
      quiet = inflight.size === 0 ? quiet + 1 : 0
    }
    await sleep(300) // переходы и шрифты
  }

  return {
    // shot открывает адрес с чистой загрузкой страницы, ждёт сеть и пишет PNG. click: перед снимком нажать кнопку
    // с этим текстом; run: выполнить выражение (обещание 'нет' значит, что нужного на странице не нашлось).
    async shot(url, file, click, run) {
      label = file
      await s('Page.navigate', { url: 'about:blank' })
      loaded = false
      inflight.clear()
      await s('Page.navigate', { url })
      for (let i = 0; i < 150 && !loaded; i++) await sleep(100)
      await idle()
      if (click) {
        const find = `[...document.querySelectorAll('button')].find((b) => b.textContent.trim() === ${JSON.stringify(click)})`
        const expr = `((b) => (b ? (b.click(), 'ok') : 'нет'))(${find})`
        const { result } = await s('Runtime.evaluate', { expression: expr })
        if (result.value === 'нет') errors.push(`${file}: нет кнопки «${click}»`)
        await idle()
      }
      if (run) {
        const { result } = await s('Runtime.evaluate', { expression: run, awaitPromise: true })
        if (result.value === 'нет') errors.push(`${file}: сценарий не нашёл, что нажать`)
        await idle()
      }
      // Окно растягивается на всю страницу: колонки высотой в окно (меню админки) тянутся до низа, как при прокрутке.
      const { cssContentSize } = await s('Page.getLayoutMetrics')
      const height = Math.min(Math.max(Math.ceil(cssContentSize.height), viewHeight), 8000)
      await s('Emulation.setDeviceMetricsOverride', { ...metrics, height })
      await sleep(200)
      const { data } = await s('Page.captureScreenshot', { format: 'png' })
      await s('Emulation.setDeviceMetricsOverride', metrics)
      writeFileSync(join(outDir, file), Buffer.from(data, 'base64'))
      console.log(file)
    },
    async close() {
      off()
      await cdp.send('Target.disposeBrowserContext', { browserContextId })
    },
  }
}

async function main() {
  mkdirSync(outDir, { recursive: true })
  const { cdp, close } = await launch()
  try {
    if (only !== 'app') {
      const screens = adminScreens().filter((x) => wanted(`admin-${x.name}`))
      for (const [width, mobile] of [[1440, false], [390, true]]) {
        for (const adminTheme of ['dark', 'light']) {
          if (screens.length === 0) break
          const t = await tab(cdp, { width, mobile, adminTheme })
          for (const x of screens) await t.shot(`${state.base}/admin/#/${x.id}`, `admin-${x.name}-${width}-${adminTheme}.png`, x.click, x.run)
          await t.close()
        }
      }
    }
    if (only !== 'admin') {
      // Абонент с подпиской проходит все экраны, абонент без подписки те, где это видно, абоненты со сроком на исходе
      // и с кончившимся сроком главную (их состояние отличается от обычного не только цветом).
      const all = appScreens()
      const sets = [['app', state.init_data.active, all], ['app-none', state.init_data.none, ['/', '/buy', '/trial', '/sub']],
        ['app-ending', state.init_data.ending, ['/']], ['app-expired', state.init_data.expired, ['/']]]
      for (const [part, initData, list] of sets) {
        if (!initData) continue
        const screens = list.filter((p) => wanted(`${part}-${screenName(p)}`))
        for (const scheme of ['light', 'dark']) {
          if (screens.length === 0) break
          const t = await tab(cdp, { width: 390, mobile: true, scheme, initData })
          for (const p of screens) await t.shot(`${state.base}/app/#${p}`, `${part}-${screenName(p)}-${scheme}.png`)
          await t.close()
        }
      }
    }
  } finally {
    await close()
  }
  writeFileSync(join(outDir, 'errors.txt'), errors.length ? errors.join('\n') + '\n' : '')
  console.log(errors.length ? `ошибок и упавших запросов: ${errors.length}, см. ${join(outDir, 'errors.txt')}` : 'ошибок нет')
}

await main()
