<script module lang="ts">
  type Mod = typeof import('../app/design/preview')
  let loading: Promise<Mod> | null = null

  /** Хост превью отдельным куском: в админку он приходит, только когда владелец смотрит свой дизайн. */
  function loadPreview(): Promise<Mod> {
    loading ??= import('../app/design/preview').catch((e: unknown) => {
      loading = null
      throw e
    })
    return loading
  }
</script>

<script lang="ts">
  import { get } from 'svelte/store'
  import type { DesignPreview, PreviewLogKind } from '../app/design/preview'
  import type { LogMore } from '../app/design/host'
  import type { HomeKind } from '../app/model/home'
  import type { PaletteView } from '../lib/types.gen'
  import { errText } from './api'
  import { cabinetTexts, frameBox, type PreviewFail, type PreviewTarget } from './customView'

  // Свой дизайн в экране рамки телефона: фрейм-песочница и хост моста на абоненте-примере (app/design/preview.ts).
  // Адрес фрейму ставится, когда хост уже слушает: hello не теряется. До ready фрейм скрыт, как у абонента.
  // Страница не загрузилась: браузер события ошибки у фрейма не даёт, откат приходит от хоста по таймеру.
  // Состояние, тема и ширина меняются без перезагрузки фрейма: дизайн получает события. Новый адрес хостинга,
  // сохранённый после загрузки страницы, политика страницы не пускает: это тоже откат с причиной csp. Палитру
  // дизайн получает при подключении: другой цвет показывает новый фрейм (его ставит телефон).
  let {
    target,
    kind,
    scheme,
    width,
    name,
    palette,
    onlog,
    onfail,
  }: {
    target: PreviewTarget
    kind: HomeKind
    scheme: 'light' | 'dark'
    width: number
    name: string
    palette: PaletteView | null
    onlog: (kind: PreviewLogKind, detail: string, more?: LogMore) => void
    onfail: (reason: PreviewFail) => void
  } = $props()

  let frame: HTMLIFrameElement
  let src = $state('')
  let shown = $state(false)
  let error = $state('')
  let preview: DesignPreview | null = null
  const box = $derived(frameBox(width))
  // Значениями, а не объектом target: он новый после каждого чтения списка архивов, а страница во фрейме та же.
  // Хост без новой загрузки страницы не дождался бы второго hello.
  const { source, url, origin } = $derived(target)

  $effect(() => {
    let stopped = false
    const page = { source, url, origin }
    const blocked = (e: SecurityPolicyViolationEvent) => {
      if (page.source === 'url' && e.violatedDirective.startsWith('frame-src') && e.blockedURI.startsWith(page.origin)) onfail('csp')
    }
    document.addEventListener('securitypolicyviolation', blocked)
    Promise.all([loadPreview(), cabinetTexts()]).then(
      ([m, texts]) => {
        // Палитра из состояния админки это прокси Svelte: в порт уходит её простая копия.
        const colors = palette ? $state.snapshot(palette) : null
        if (stopped || !colors) return
        const first = frameBox(width)
        preview = m.previewDesign({
          frame,
          origin: page.origin,
          win: window,
          palette: colors,
          t: texts.t,
          texts: get(texts.dict),
          appName: name.trim(),
          state: kind,
          scheme,
          viewport: { width: first.width, height: first.height },
          onLog: (kind, detail, more) => {
            if (kind === 'ready') shown = true
            onlog(kind, detail, more)
          },
          onFallback: (reason) => onfail(reason),
        })
        src = page.url
      },
      (e: unknown) => {
        if (!stopped) error = `Превью не загрузилось: ${errText(e)}. Обновите страницу`
      },
    )
    return () => {
      stopped = true
      document.removeEventListener('securitypolicyviolation', blocked)
      preview?.stop()
      preview = null
    }
  })

  // Значения читаются до вызова: при preview === null вызов с ?. не прочёл бы их, и эффект не следил бы за ними.
  $effect(() => {
    const look = { state: kind, scheme, viewport: { width: box.width, height: box.height } }
    preview?.set(look)
  })
</script>

<div class="dz">
  <iframe
    bind:this={frame}
    class:shown
    title="Свой дизайн на примере"
    src={src || undefined}
    sandbox={source === 'url' ? 'allow-scripts allow-forms allow-same-origin' : 'allow-scripts allow-forms'}
    referrerpolicy="no-referrer"
    style:width="{box.width}px"
    style:height="{box.height}px"
    style:transform="scale({box.scale})"
  ></iframe>
  {#if !shown}<p class="wait" role="status">{error || 'Ждём дизайн'}</p>{/if}
</div>

<style>
  .dz {
    position: absolute;
    inset: 0;
    overflow: hidden;
    background: var(--bg);
  }
  iframe {
    position: absolute;
    top: 0;
    left: 0;
    border: 0;
    background: var(--bg);
    transform-origin: 0 0;
    visibility: hidden;
  }
  iframe.shown {
    visibility: visible;
  }
  .wait {
    position: absolute;
    inset: 0;
    display: grid;
    place-items: center;
    margin: 0;
    padding: 24px;
    color: var(--ink-3);
    font-size: 12px;
    text-align: center;
  }
</style>
