// Превью своего дизайна в админке: тот же хост моста, что у абонента (host.ts), на абоненте-примере (app/preview.ts).
// Данных абонентов здесь нет и запросов к серверу тоже: чтение отдаёт пример, действия отвечают отказом E7007, лист
// денег не открывается. Владелец переключает состояние подписки, тему и ширину экрана, дизайн получает события me,
// theme и viewport, как у абонента. Журнал превью: hello, ready, запросы, отказы и ошибки JS дизайна.
import { get, type Readable } from 'svelte/store'
import type { Translate } from '../../lib/texts'
import type { MeResponse, PaletteView } from '../../lib/types.gen'
import { bridgeError, bridgeFail } from '../model/bridge'
import type { HomeKind } from '../model/home'
import { previewApp } from '../preview'
import { CUSTOM_STYLE } from '../styles/names'
import { createHost, type FallbackReason, type LogKind, type LogMore, type Methods } from './host'
import { bridgeMethods, capsFor } from './methods'
import { METHODS, type MethodName, type Scheme, type Viewport } from './protocol'
import { designStorage } from './storage'

/** Что владелец переключает в превью. */
export interface PreviewLook {
  state: HomeKind
  scheme: Scheme
  viewport: Viewport
}

/** Запись журнала превью: записи хоста и ошибка JS дизайна (js). */
export type PreviewLogKind = LogKind | 'js'

export interface DesignPreviewOptions extends PreviewLook {
  frame: { readonly contentWindow: unknown }
  /** 'null' у архива в песочнице, https://<хост> у своего хостинга. */
  origin: string
  win: Pick<Window, 'addEventListener' | 'removeEventListener'>
  palette: PaletteView
  t: Readable<Translate>
  /** Тексты кабинета для init: те же, что увидит абонент, со своими правками владельца. */
  texts: Record<string, string>
  appName: string
  onLog(kind: PreviewLogKind, detail: string, more?: LogMore): void
  onFallback(reason: FallbackReason): void
  timeoutMs?: number
}

export interface DesignPreview {
  /** Новое состояние подписки, тема или ширина: дизайн получает me, theme или viewport. */
  set(p: Partial<PreviewLook>): void
  stop(): void
}

const ALL = Object.keys(METHODS) as MethodName[]
const NO_INSETS = { top: 0, right: 0, bottom: 0, left: 0 }

export function previewDesign(o: DesignPreviewOptions): DesignPreview {
  let look: PreviewLook = { state: o.state, scheme: o.scheme, viewport: o.viewport }
  const storage = designStorage(null, '')
  // Хост берёт метод по имени при каждом запросе: смена состояния подменяет методы на месте.
  const methods: Methods = {}
  let me: MeResponse

  /** Абонент-пример в нынешнем состоянии и методы моста на нём. */
  function sample() {
    const p = previewApp({ style: CUSTOM_STYLE, palette: o.palette, appName: o.appName, state: look.state, t: o.t })
    // Главная примера готова сразу (sampleMe в app/preview.ts).
    me = (get(p.ctx.me) as { data: MeResponse }).data
    const report = (e: { message: string }) => o.onLog('js', e.message)
    Object.assign(methods, bridgeMethods({ app: { ...p.ctx, t: o.t }, mode: 'preview', now: () => Date.now(), ready() {}, ui() {}, ask: async () => true, storage, report }))
  }
  sample()

  const host = createHost({
    frame: o.frame,
    origin: o.origin,
    win: o.win,
    methods,
    caps: () => capsFor(ALL, me, false, true),
    init: async () => ({
      mode: 'preview',
      platform: 'web',
      tg: { in: false, version: '' },
      lang: 'ru',
      scheme: look.scheme,
      palette: o.palette,
      texts: o.texts,
      insets: NO_INSETS,
      viewport: look.viewport,
      me,
    }),
    fail: (code) => bridgeFail(code, get(o.t)).e,
    error: (e) => bridgeError(e, get(o.t)),
    onFallback: o.onFallback,
    onLog: o.onLog,
    timeoutMs: o.timeoutMs,
  })

  return {
    set(p) {
      const was = look
      look = { ...look, ...p }
      if (look.state !== was.state) {
        sample()
        host.emit('me', me)
      }
      if (look.scheme !== was.scheme) host.emit('theme', { scheme: look.scheme, palette: o.palette })
      if (look.viewport.width !== was.viewport.width || look.viewport.height !== was.viewport.height) host.emit('viewport', look.viewport)
    },
    stop: () => host.stop(),
  }
}
