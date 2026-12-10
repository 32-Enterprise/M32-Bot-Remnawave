// Вкладка Chrome для картинок README (readme-shots.mjs): свой контекст браузера, мост Telegram для Mini App,
// тема админки и куки владельца из state.json витрины, ожидание сети и заглушек загрузки, снимки с обрезкой.
// Ошибки страниц (ответы 400+ и исключения) копит в problems.
import { writeFileSync } from 'node:fs'
import { join } from 'node:path'
import { sleep, telegramStub } from './cdp.mjs'
import { cleanEdge, NOT_BUSY, TIDY } from './readme-page.mjs'

// tab открывает вкладку с окном metrics в теме theme (light или dark). Снимки пишет в dir.
export async function tab(cdp, { state, theme, metrics, dir, problems }) {
  const { browserContextId } = await cdp.send('Target.createBrowserContext', { disposeOnDetach: true })
  const { targetId } = await cdp.send('Target.createTarget', { url: 'about:blank', browserContextId })
  const { sessionId } = await cdp.send('Target.attachToTarget', { targetId, flatten: true })
  const s = (method, params) => cdp.send(method, params, sessionId)
  const inflight = new Set()
  let loaded = false
  let label = ''
  cdp.on((msg) => {
    if (msg.sessionId !== sessionId) return
    const p = msg.params
    if (msg.method === 'Page.loadEventFired') loaded = true
    else if (msg.method === 'Network.requestWillBeSent') inflight.add(p.requestId)
    else if (msg.method === 'Network.loadingFinished' || msg.method === 'Network.loadingFailed') inflight.delete(p.requestId)
    else if (msg.method === 'Network.responseReceived' && p.response.status >= 400) {
      problems.push(`${label}: ${p.response.status} ${p.response.url}`)
    } else if (msg.method === 'Runtime.exceptionThrown') {
      problems.push(`${label}: ${p.exceptionDetails.exception?.description ?? p.exceptionDetails.text}`)
    } else if (msg.method === 'Fetch.requestPaused') {
      // Скрипт Telegram: мост уже впрыснут, сеть наружу не нужна.
      void s('Fetch.fulfillRequest', { requestId: p.requestId, responseCode: 200, body: btoa('// readme'),
        responseHeaders: [{ name: 'Content-Type', value: 'application/javascript' }] })
    }
  })
  await Promise.all([s('Page.enable'), s('Network.enable'), s('Runtime.enable')])
  await s('Emulation.setDeviceMetricsOverride', metrics)
  // Без анимаций: карта и строки на снимке стоят на месте, а не въезжают.
  await s('Emulation.setEmulatedMedia', {
    features: [{ name: 'prefers-color-scheme', value: theme }, { name: 'prefers-reduced-motion', value: 'reduce' }] })
  await s('Fetch.enable', { patterns: [{ urlPattern: 'https://telegram.org/*' }] })
  await s('Page.addScriptToEvaluateOnNewDocument', { source: telegramStub(state.init_data.active, theme) })
  await s('Page.addScriptToEvaluateOnNewDocument', {
    source: `if (location.pathname.startsWith('/admin')) try { localStorage.setItem('admin.theme', '${theme}') } catch {}` })
  const host = new URL(state.base).hostname
  const cookies = state.cookies.map((c) => ({ ...c, domain: host, secure: false, httpOnly: true, sameSite: 'Strict' }))
  await s('Network.setCookies', { cookies })

  const evaluate = async (expression) => {
    const { result } = await s('Runtime.evaluate', { expression, awaitPromise: true, returnByValue: true })
    return result.value
  }
  const idle = async () => {
    for (let i = 0, quiet = 0; i < 150 && quiet < 5; i++) {
      await sleep(100)
      quiet = inflight.size === 0 ? quiet + 1 : 0
    }
  }
  const until = async (expression, what) => {
    for (let i = 0; i < 150; i++) {
      if (await evaluate(expression)) return
      await sleep(100)
    }
    throw new Error(`${label}: не дождался ${what}`)
  }
  return {
    theme,
    evaluate,
    // first снимает первый экран или элемент inside в нём, обрезанный снизу не выше bottom так, чтобы край не резал
    // текст и кнопки.
    async first(file, { inside, bottom = metrics.height } = {}) {
      const rect = `(() => {
        const r = document.querySelector(${JSON.stringify(inside)}).getBoundingClientRect()
        return { x: r.x, y: r.y, width: r.width }
      })()`
      const box = inside ? await evaluate(rect) : { x: 0, y: 0, width: metrics.width }
      const edge = await evaluate(cleanEdge(bottom, box.x, box.x + box.width))
      return this.png(file, { ...box, height: edge - box.y })
    },
    // open открывает адрес с чистой загрузкой, ждёт сеть и конец заглушек загрузки, run выполняет сценарий.
    async open(name, url, { ready = NOT_BUSY, run } = {}) {
      label = name
      await s('Page.navigate', { url: 'about:blank' })
      loaded = false
      await s('Page.navigate', { url })
      for (let i = 0; i < 150 && !loaded; i++) await sleep(100)
      await idle()
      if (problems.some((p) => p.includes('/api/app/session/tg'))) {
        throw new Error('Mini App не пустил абонента: не больше 10 входов за 10 минут, повторите позже')
      }
      await until(ready, 'страницы без заглушек загрузки')
      if (run && (await evaluate(run)) !== 'ok') throw new Error(`${name}: сценарий не нашёл, что нажать`)
      await idle()
      await evaluate(TIDY)
      await sleep(400)
    },
    // png снимает окно или его часть (clip в точках CSS) в файл в dir.
    async png(file, clip) {
      const { data } = await s('Page.captureScreenshot', { format: 'png', ...(clip ? { clip: { ...clip, scale: 1 } } : {}) })
      writeFileSync(join(dir, file), Buffer.from(data, 'base64'))
      return { src: file, ...(clip ? { w: clip.width, h: clip.height } : {}) }
    },
    // full снимает страницу целиком: окно растягивается на её высоту.
    async full() {
      const { cssContentSize } = await s('Page.getLayoutMetrics')
      await s('Emulation.setDeviceMetricsOverride', { ...metrics, height: Math.ceil(cssContentSize.height) })
      await sleep(200)
      const { data } = await s('Page.captureScreenshot', { format: 'png' })
      await s('Emulation.setDeviceMetricsOverride', metrics)
      return Buffer.from(data, 'base64')
    },
  }
}
