<script module lang="ts">
  type Kab = typeof import('../app/previewMount')
  let loading: Promise<Kab> | null = null

  /** Кусок кабинета для макета: один на страницу, его стили запоминает kabSheets. Не загрузился: в другой раз снова. */
  function loadKab(): Promise<Kab> {
    loading ??= withSheets(document, () => import('../app/previewMount')).catch((e: unknown) => {
      loading = null
      throw e
    })
    return loading
  }
</script>

<script lang="ts">
  import type { Readable } from 'svelte/store'
  import type { Shown } from '../app/previewMount'
  import type { StyleName } from '../app/styles/names'
  import { createTexts, type Translate } from '../lib/texts'
  import type { AdminTextList } from '../lib/types.gen'
  import { api, errText } from './api'
  import { frameSheets, withSheets } from './kabSheets'
  import { styleTitle } from './miniappView'
  import { applyPalette } from './paletteView'
  import { session } from './session.svelte'

  // Главная вида кабинета в рамке телефона: тот же код, что у абонента, на примере (app/preview.ts), без iframe
  // и без запросов к API кабинета. Кабинет живёт в тени (shadow DOM) с корнем .kab: на нём вид, тема админки
  // и палитра бренда. Новый вид встаёт, когда его кусок загрузился, до того виден прежний.
  let { style, name }: { style: StyleName; name: string } = $props()

  let host: HTMLDivElement
  let frame = $state<HTMLDivElement | null>(null)
  let target: HTMLDivElement | null = null
  let side = $state(themeSide())
  let t = $state.raw<Readable<Translate> | null>(null)
  let shown = $state.raw<Shown | null>(null)
  let error = $state('')
  let seq = 0

  function themeSide(): 'light' | 'dark' {
    return document.documentElement.dataset.theme === 'light' ? 'light' : 'dark'
  }

  // Тексты кабинета те же, что увидит абонент: со своими правками владельца.
  async function loadTexts() {
    try {
      const list = await api<AdminTextList>('GET', '/texts')
      const texts = createTexts()
      texts.set({ lang: 'ru', texts: Object.fromEntries(list.items.map((x) => [x.key, x.ru || x.default_ru])) })
      t = texts.t
    } catch (e) {
      error = errText(e)
    }
  }

  async function swap(s: StyleName, tr: Readable<Translate>, my: number) {
    try {
      const kab = await loadKab()
      const view = await withSheets(document, () => kab.loadStyle(s))
      const palette = session.me?.palette
      if (my !== seq || !frame || !target || !palette) return
      ;(frame.getRootNode() as ShadowRoot).adoptedStyleSheets = frameSheets(document, kab.FRAME_CSS)
      shown?.stop()
      frame.dataset.style = s
      target.scrollTop = 0
      shown = kab.showHome(target, view, { style: s, t: tr, palette, appName: name.trim(), state: 'active' })
      error = ''
    } catch (e) {
      if (my === seq) error = `Макет не загрузился: ${errText(e)}. Обновите страницу`
    }
  }

  $effect(() => {
    const root = host.attachShadow({ mode: 'open' })
    const f = document.createElement('div')
    f.className = 'kab'
    const scroll = document.createElement('div')
    scroll.className = 'scroll'
    f.append(scroll)
    root.append(f)
    target = scroll
    frame = f
    const watch = new MutationObserver(() => (side = themeSide()))
    watch.observe(document.documentElement, { attributes: true, attributeFilter: ['data-theme'] })
    void loadTexts()
    return () => {
      watch.disconnect()
      seq++
      shown?.stop()
      shown = null
    }
  })

  $effect(() => {
    if (!t || !frame) return
    void swap(style, t, ++seq)
  })

  $effect(() => {
    const p = session.me?.palette
    if (!frame) return
    frame.dataset.theme = side
    if (p) applyPalette(frame, p[side])
  })

  $effect(() => {
    shown?.rename(name.trim())
  })
</script>

<div class="kab-host" bind:this={host} role="img" aria-label="Главная кабинета в виде «{styleTitle(style)}» на примере"></div>
{#if error}<p class="err" role="alert">{error}</p>{/if}

<style>
  /* Кабинет шириной 375 точек, как телефон абонента, уменьшен до ширины экрана рамки (302 точки). */
  .kab-host {
    width: 375px;
    height: 698px;
    transform: scale(0.8053);
    transform-origin: 0 0;
  }
  .err {
    position: absolute;
    inset: auto 12px 12px;
    margin: 0;
    font-size: 12px;
  }
</style>
