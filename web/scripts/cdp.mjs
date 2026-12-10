// Chrome без окна для снимков витрины: запуск, CDP через один WebSocket браузера и мост Telegram.WebApp для Mini App.
// Без зависимостей. Берут shots.mjs и readme-shots.mjs.
import { spawn } from 'node:child_process'
import { existsSync, mkdtempSync, readFileSync, rmSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join } from 'node:path'

export const sleep = (ms) => new Promise((r) => setTimeout(r, ms))

// Тёмная и светлая тема Telegram: цвета, которые страница могла бы прочитать из themeParams.
export const themeParams = {
  light: { bg_color: '#ffffff', text_color: '#000000', hint_color: '#999999', link_color: '#2481cc', button_color: '#2481cc',
    button_text_color: '#ffffff', secondary_bg_color: '#efeff4' },
  dark: { bg_color: '#212121', text_color: '#ffffff', hint_color: '#aaaaaa', link_color: '#8774e1', button_color: '#8774e1',
    button_text_color: '#ffffff', secondary_bg_color: '#181818' },
}

// Мост Telegram.WebApp до загрузки страницы, как его ждёт src/lib/telegram.ts. Отметка в sessionStorage говорит
// странице, что она внутри Telegram; сам скрипт Telegram отдаёт пустым перехват запросов (Fetch).
export function telegramStub(initData, scheme) {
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
export class CDP {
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

// launch запускает Chrome без окна со своим временным профилем. close закрывает его и стирает профиль.
export async function launch(chromePath) {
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
