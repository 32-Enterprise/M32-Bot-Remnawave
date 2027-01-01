// Картинки README из витрины (make demo с DEMO_YES=1): снимки админки и Mini App, раскладка без фона и сжатие
// в webp, каждая картинка в светлой и тёмной теме. Chrome без окна через CDP, без зависимостей.
//
//   node scripts/readme-shots.mjs [hero cabinet brand path bot subscriber setup]
//
// Без имён снимает все картинки. Настройки витрины (вид, палитра, название, иконка, режим приглашений, аватар бота)
// меняет через API админки, как владелец, и в конце возвращает прежние. Снимки и собранные PNG в web/.demo/readme/,
// картинки в docs/assets/readme/<имя>-light.webp и -dark.webp. Сжимает cwebp (CWEBP), Chrome из CHROME: узкий
// телефон снимает только chrome-headless-shell из кэша Playwright, его скрипт находит сам.
import { execFileSync } from 'node:child_process'
import { existsSync, mkdirSync, readdirSync, readFileSync, statSync, writeFileSync } from 'node:fs'
import { homedir } from 'node:os'
import { join } from 'node:path'
import { fileURLToPath, pathToFileURL } from 'node:url'
import { launch, sleep } from './cdp.mjs'
import { names, page, WIDTH } from './readme-layout.mjs'
import { click, hide, icons } from './readme-page.mjs'
import { tab } from './readme-tab.mjs'

const web = fileURLToPath(new URL('..', import.meta.url))
const statePath = process.env.DEMO_STATE || join(web, '.demo', 'state.json')
const rawDir = join(web, '.demo', 'readme')
const outDir = join(web, '..', 'docs', 'assets', 'readme')
const cwebp = process.env.CWEBP || 'cwebp'
const MAX_BYTES = 350 * 1024
const THEMES = ['light', 'dark']

const wanted = process.argv.slice(2)
for (const n of wanted) if (!names.includes(n)) throw new Error(`нет картинки «${n}», есть: ${names.join(' ')}`)
const state = JSON.parse(readFileSync(statePath, 'utf8'))

// Chrome: CHROME, иначе самый новый chrome-headless-shell Playwright, иначе обычный Chrome.
function chromePath() {
  if (process.env.CHROME) return process.env.CHROME
  const cache = join(homedir(), 'Library', 'Caches', 'ms-playwright')
  const dirs = existsSync(cache) ? readdirSync(cache) : []
  for (const d of dirs.filter((x) => x.startsWith('chromium_headless_shell-')).sort().reverse()) {
    const p = join(cache, d, 'chrome-headless-shell-mac-arm64', 'chrome-headless-shell')
    if (existsSync(p)) return p
  }
  return '/Applications/Google Chrome.app/Contents/MacOS/Google Chrome'
}

// API админки по кукам владельца из state.json.
const headers = { 'X-Worker': '1', Cookie: state.cookies.map((c) => `${c.name}=${c.value}`).join('; '), Origin: state.base }
async function api(path, body, type = 'application/json') {
  const data = type === 'application/json' ? JSON.stringify(body) : body
  const init = body === undefined ? { headers } : { method: 'POST', headers: { ...headers, 'Content-Type': type }, body: data }
  const r = await fetch(state.base + path, init)
  const j = await r.json().catch(() => ({}))
  if (!r.ok || j.code) throw new Error(`${path}: ${r.status} ${j.code ?? ''} ${j.text ?? ''}`)
  return j
}
const current = async () => Object.fromEntries((await api('/api/admin/settings')).items.map((x) => [x.key, x.value]))

// set меняет настройки, которые отличаются, и ждёт, пока они применятся: денежные ждут «Да» владельца, витрина
// с DEMO_YES=1 нажимает его сама за доли секунды.
async function set(values) {
  const now = await current()
  const diff = Object.entries(values).filter(([k, v]) => now[k] !== v)
  for (const [key, value] of diff) await api('/api/admin/settings/set', { key, value })
  for (let i = 0; i < 50 && diff.length; i++) {
    const after = await current()
    if (diff.every(([k, v]) => after[k] === v)) return
    await sleep(200)
  }
  if (diff.length) throw new Error(`не применилось: ${diff.map(([k]) => k).join(', ')}. Витрина нужна с DEMO_YES=1`)
}

// Бренды картинки brand: палитра, название и иконка. Первый это вид витрины на всех остальных картинках.
const brands = [
  { name: 'Север VPN', palette: 'forest', icon: 'needle' },
  { name: 'Ясень', palette: 'custom', accent: '#b4540a', icon: 'pine' },
  { name: 'Гранит', palette: 'custom', accent: '#46525c', icon: 'cube' },
]

// look ставит бренд: настройки и иконку, нарисованную на canvas во вкладке drawTab. Иконка грузится, только если
// сменилась.
let drawTab
let lastIcon = ''
async function look(brand = brands[0], extra = {}) {
  await set({ 'app.style': 'card', 'app.name': brand.name, 'brand.palette': brand.palette,
    ...(brand.accent ? { 'brand.accent': brand.accent } : {}), ...extra })
  if (lastIcon === brand.icon) return
  const palette = await api('/api/admin/palette')
  const color = brand.accent ?? palette.sets.find((x) => x.name === brand.palette).light.accent
  await api('/api/admin/app-icon', { png_base64: await drawTab.evaluate(icons[brand.icon](color)) })
  lastIcon = brand.icon
}

const problems = []

// Вкладки: телефон 390×844, админка окном ноутбука и раскладка шириной 830, все с плотностью 2. На ширине 1040
// меню слева ещё есть, а текст после сжатия до 830 остаётся крупным.
const PHONE = { width: 390, height: 844, deviceScaleFactor: 2, mobile: true }
const DESK = { width: 1040, height: 1000, deviceScaleFactor: 2, mobile: false }
const LAYOUT = { width: WIDTH, height: 900, deviceScaleFactor: 2, mobile: false }
const app = (path) => `${state.base}/app/#${path}`
const admin = (screen) => `${state.base}/admin/#/${screen}`

// phone открывает экран кабинета и снимает его верх.
async function phone(t, path, file, run) {
  await t.phone.open(file, app(path), { run })
  return t.phone.png(`${file}-${t.theme}.png`, { x: 0, y: 0, width: PHONE.width, height: 690 })
}
// desk открывает экран админки и снимает его верх высотой height. С bare снимок без меню слева.
async function desk(t, screen, file, { height, bare = false, width = DESK.width, run } = {}) {
  await t.desk.resize(width)
  await t.desk.open(file, admin(screen), { run })
  const x = bare ? await t.desk.evaluate(`document.querySelector('.sheet').getBoundingClientRect().x`) : 0
  return t.desk.png(`${file}-${t.theme}.png`, { x, y: 0, width: width - x, height })
}

const styles = ['card', 'wallet', 'aura']

// Картинки: каждая ставит нужный ей вид и снимает экраны в обеих темах через each, он копит снимки по темам.
const pictures = {
  async hero(each) {
    await look()
    await each((t) => desk(t, 'overview', 'hero', { height: 725 }))
  },
  async cabinet(each) {
    for (const style of styles) {
      await look(brands[0], { 'app.style': style })
      await each((t) => phone(t, '/', `cabinet-${style}`))
    }
  },
  // Одна и та же карта подписки у трёх сервисов, без экрана вокруг.
  async brand(each) {
    for (const [i, b] of brands.entries()) {
      await look(b)
      await each(async (t) => {
        await t.phone.open(`brand-${i}`, app('/'))
        return t.phone.element(`brand-${i}-${t.theme}.png`, '.front')
      })
    }
  },
  // Путь абонента: выбрать тариф, подключиться, позвать друга.
  async path(each) {
    await look()
    await each((t) => phone(t, '/buy', 'path-buy'))
    await each((t) => phone(t, '/connect', 'path-connect'))
    await each((t) => phone(t, '/ref', 'path-ref'))
  },
  async bot(each) {
    await look()
    await each((t) => desk(t, 'look/design', 'bot', { height: 690, bare: true, width: 1120, run: click('Меню') }))
  },
  async subscriber(each) {
    await look()
    await each((t) => desk(t, `users/${state.card_user}`, 'subscriber', { height: 566, bare: true }))
  },
  async setup(each) {
    await look()
    // Витрина уже настроена, и экран говорит, что на «Сводке» шагов больше нет: у новой установки этой строки нет.
    await each((t) => desk(t, 'setup', 'setup', { height: 590, bare: true, run: hide('main .note') }))
  },
}

// compose собирает картинку из снимков на странице раскладки, снимает её и сжимает в webp.
async function compose(layout, name, theme, shots) {
  const html = join(rawDir, `${name}-${theme}.html`)
  writeFileSync(html, page(name, theme, shots))
  const ready = `[...document.images].every((i) => i.complete && i.naturalWidth > 0)`
  await layout.open(`раскладка ${name}`, pathToFileURL(html).href, { ready })
  const png = join(rawDir, `${name}-${theme}.png`)
  writeFileSync(png, await layout.full())
  const webp = join(outDir, `${name}-${theme}.webp`)
  execFileSync(cwebp, ['-quiet', '-q', '88', '-metadata', 'none', png, '-o', webp])
  const kb = Math.round(statSync(webp).size / 1024)
  console.log(`${name}-${theme}.webp ${kb} КБ${kb * 1024 > MAX_BYTES ? ', тяжелее 350 КБ' : ''}`)
}

async function main() {
  mkdirSync(rawDir, { recursive: true })
  mkdirSync(outDir, { recursive: true })
  const before = await current()
  const icon = await api('/api/admin/app-icon')
  const oldIcon = icon.custom ? Buffer.from(await (await fetch(state.base + icon.url)).arrayBuffer()).toString('base64') : ''
  const { cdp, close } = await launch(chromePath())
  try {
    const tabs = []
    for (const theme of THEMES) {
      const opts = { state, theme, dir: rawDir, problems }
      tabs.push({ theme, phone: await tab(cdp, { ...opts, metrics: PHONE }), desk: await tab(cdp, { ...opts, metrics: DESK }) })
    }
    const layout = await tab(cdp, { state, theme: 'light', dir: rawDir, problems, metrics: LAYOUT })
    drawTab = layout
    for (const name of names.filter((n) => wanted.length === 0 || wanted.includes(n))) {
      const shots = Object.fromEntries(THEMES.map((theme) => [theme, []]))
      await pictures[name](async (fn) => {
        for (const t of tabs) shots[t.theme].push(await fn(t))
      })
      for (const theme of THEMES) await compose(layout, name, theme, shots[theme])
    }
  } finally {
    await close()
    const keys = ['app.style', 'app.name', 'brand.palette', 'brand.accent']
    await set(Object.fromEntries(keys.map((k) => [k, before[k]])))
    if (oldIcon) await api('/api/admin/app-icon', { png_base64: oldIcon })
    else await api('/api/admin/app-icon/reset', {})
  }
  if (problems.length) console.log(`ошибки страниц:\n${problems.join('\n')}`)
}

await main()
