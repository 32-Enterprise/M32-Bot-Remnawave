import { mount } from 'svelte'
import '../lib/theme.css'
import '../lib/base.css'
import { createApi } from '../lib/api'
import { TEXTS } from '../lib/context'
import { createRouter } from '../lib/router'
import { bindBackButton, bindSwipes, loadTelegram, watchSafeArea, watchTheme } from '../lib/telegram'
import { createTexts } from '../lib/texts'
import { followSystemTheme } from '../lib/theme'
import App from './App.svelte'
import { APP, type AppCtx } from './context'
import { endpoints } from './endpoints'
import { createSession } from './session'
import { applyStyle, loadDesign, loadStyle, pageDesign, pageStyle } from './styles'

async function start() {
  const root = document.documentElement
  // Вид ставится на корень раньше всего остального, его кусок сборки грузится вместе с Telegram, и кабинет
  // монтируется, когда вид уже здесь: первая отрисовка сразу в своём виде. Кусок не загрузился: null.
  const style = pageStyle(document)
  applyStyle(root, style)
  const viewLoad = loadStyle(style).catch(() => null)
  // Свой дизайн: оболочка моста своим куском. Встроенный вид грузится и при нём: экраны оплаты и подарка поверх
  // дизайна и откат, если дизайн не ответил. Оболочка не загрузилась: сразу встроенный вид.
  const design = pageDesign(document)
  const shellLoad = design ? loadDesign().catch(() => null) : Promise.resolve(null)
  const tg = await loadTelegram(window)
  if (tg) {
    watchTheme(tg, root)
    watchSafeArea(tg, root)
  } else followSystemTheme(window, root)

  const texts = createTexts()
  texts.lang.subscribe((l) => (root.lang = l))
  const router = createRouter(window)
  // Кнопку «Назад» и свайп при своём дизайне ведёт оболочка моста, после отката снова роутер.
  const nav = () => {
    if (!tg) return
    bindBackButton(tg, router)
    bindSwipes(tg, router)
  }

  let storage: Storage | null = null
  try {
    storage = window.sessionStorage
  } catch {
    storage = null // закрыт в приватном режиме: токен живёт только в памяти страницы
  }
  const session = createSession({ initData: tg?.initData || null, storage, texts })
  const api = createApi({ base: '/api/app', token: () => session.token(), onUnauthorized: () => session.expired() })
  const ep = endpoints(api)
  session.attach(ep)

  const ctx: AppCtx = {
    ep,
    router,
    tg,
    win: window,
    session,
    style,
    get me() {
      return session.me!
    },
  }
  // Вход и данные главной идут, пока догружается вид.
  const booted = session.boot()
  const view = await viewLoad
  const shell = await shellLoad
  if (!design || !shell) nav()
  mount(App, {
    target: document.getElementById('root')!,
    props: { view, design: design && shell ? { Shell: shell, page: design, texts, onFallback: nav } : null },
    context: new Map<unknown, unknown>([
      [TEXTS, texts.t],
      [APP, ctx],
    ]),
  })
  await booted
}

void start()
