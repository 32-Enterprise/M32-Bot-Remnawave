<script lang="ts">
  // Свой дизайн владельца: фрейм-песочница во всё окно и хост моста. Вход, блокировку, техработы, оферту, оплату,
  // получение подарка, лист денег, лист заявки на вывод и окна alert и confirm рисует Worker поверх фрейма, дизайн
  // получает visible. Деньги идут через лист Worker с ценой от сервера (money.svelte.ts), итог дизайн получает
  // событием pay; заявку на вывод абонент подтверждает в листе Worker (withdraw.svelte.ts). Дизайн не прислал hello или ready за 15 секунд
  // или фрейм не загрузился: откат на встроенный вид, сервер пишет сбой в журнал. Ошибку JS дизайна сервер пишет
  // в журнал одной записью за сессию. В браузере справа сверху над дизайном небольшая кнопка Worker «Выйти»:
  // место под неё дизайн получает отступом сверху. В Telegram выхода нет, отступы там от Telegram.
  import { onDestroy, onMount } from 'svelte'
  import { get } from 'svelte/store'
  import { useT } from '../../lib/context'
  import { match } from '../../lib/router'
  import Skeleton from '../../lib/Skeleton.svelte'
  import { safeInsets } from '../../lib/telegram'
  import type { MeResponse } from '../../lib/types.gen'
  import { useApp } from '../context'
  import Gate from '../Gate.svelte'
  import Legal from '../Legal.svelte'
  import Notice from '../Notice.svelte'
  import { bridgeError, bridgeFail, designErrors, designFailed, sessionMe } from '../model/bridge'
  import type { DesignShellProps } from '../styles'
  import Dialog from './Dialog.svelte'
  import { createHost, type Host } from './host'
  import { bridgeMethods, capsFor } from './methods'
  import PaySheet from './PaySheet.svelte'
  import { MoneySheet, type MoneyAsk } from './money.svelte'
  import WithdrawPanel from './WithdrawPanel.svelte'
  import { WithdrawSheet } from './withdraw.svelte'
  import { METHODS, type Insets, type MethodName, type Scheme } from './protocol'
  import { designStorage } from './storage'
  import { telegramUi } from './tgui'

  let { view, page, texts, onFallback }: DesignShellProps = $props()
  const t = useT()
  const app = useApp()
  const { session, router, tg, win } = app
  const phase = session.state
  const path = router.path
  const me = sessionMe(session)
  const deps = { ...app, me, t }
  const root = win.document.documentElement
  const ALL = Object.keys(METHODS) as MethodName[]
  /** Экраны Worker по маршруту поверх дизайна: возврат с оплаты и получение подарка. */
  const OVERLAYS = ['/pay/:id', '/gift/claim'] as const
  /** Высота места под кнопку «Выйти» в браузере, px: отступ сверху для дизайна. */
  const OUT_SPACE = 48

  const overlay = $derived.by(() => {
    for (const p of OVERLAYS) {
      const params = match(p, $path)
      if (params) return { screen: view.screens[p], params }
    }
    return null
  })
  const maintenance = $derived($me.status === 'ready' && $me.data.maintenance)
  const needLegal = $derived($me.status === 'ready' && !!$me.data.legal && !$me.data.legal.accepted)
  const covered = $derived($phase !== 'ready' || maintenance || needLegal || overlay !== null)
  let shown = $state(false)
  let dialog = $state<{ kind: 'alert' | 'confirm'; text: string; done: (ok: boolean) => void } | null>(null)
  let frame: HTMLIFrameElement | undefined = $state()
  let host: Host | null = null

  const tgUi = telegramUi(tg, (ev) => host?.emit(ev, null))
  const sheet = new MoneySheet(deps, (r) => host?.emit('pay', r))
  const wsheet = new WithdrawSheet(deps)
  const lang = $derived($me.status === 'ready' ? $me.data.lang : 'ru')
  /** Дизайн закрыт экраном Worker: заставкой входа и другими по маршруту, листом денег или вывода, окном alert, confirm. */
  const hidden = $derived(covered || !!sheet.ask || !!wsheet.ask || !!dialog)
  const storage = designStorage(localStore(), storeName())

  /** Ключ хранилища: свой у каждого архива и хостинга. */
  function storeName(): string {
    return 'wd:' + page.url
  }

  function localStore(): Storage | null {
    try {
      return win.localStorage
    } catch {
      return null
    }
  }

  function ask(kind: 'alert' | 'confirm', text: string): Promise<boolean> {
    const tgOk = tg?.showAlert && tg.showConfirm && tg.isVersionAtLeast?.('6.2')
    if (tg && tgOk) return new Promise((res) => (kind === 'alert' ? tg.showAlert!(text, () => res(true)) : tg.showConfirm!(text, (ok: boolean) => res(!!ok))))
    if (dialog) return Promise.resolve(false)
    return new Promise((res) => {
      dialog = { kind, text, done: (ok) => ((dialog = null), res(ok)) }
    })
  }

  const scheme = (): Scheme => (root.dataset.theme === 'dark' ? 'dark' : 'light')
  const insets = (): Insets => (tg ? safeInsets(tg) : { top: OUT_SPACE, right: 0, bottom: 0, left: 0 })
  const viewport = () => ({ width: win.innerWidth, height: win.innerHeight })

  /** Главная, когда кабинет открыт: до входа init не уходит. */
  function opened(): Promise<MeResponse> {
    return new Promise((resolve) => {
      const off = me.subscribe((v) => {
        if (v.status !== 'ready' || get(phase) !== 'ready') return
        resolve(v.data)
        queueMicrotask(() => off())
      })
    })
  }

  const money = (action: MoneyAsk['action'], p: Record<string, unknown>) => sheet.open({ ...p, action } as MoneyAsk)
  const logError = designErrors(deps)
  const methods = bridgeMethods({ app: deps, mode: 'live', now: () => Date.now(), ready: () => (shown = true), ui: (p) => tgUi.set(p), ask, money, withdraw: (p) => wsheet.open(p), storage, report: (e) => logError(e.message) })
  const offs: (() => void)[] = []

  onMount(() => {
    host = createHost({
      frame: frame!,
      origin: page.origin,
      win,
      methods,
      caps: () => {
        const v = get(me)
        return v.status === 'ready' ? capsFor(ALL, v.data, !!tg, true) : []
      },
      init: async () => {
        const m = await opened()
        return { mode: 'live', platform: tg?.platform ?? 'web', tg: { in: !!tg, version: tg?.version ?? '' }, lang: get(texts.lang), scheme: scheme(), palette: m.palette, texts: get(texts.dict), insets: insets(), viewport: viewport(), me: m }
      },
      fail: (code) => bridgeFail(code, get(t)).e,
      error: (e) => bridgeError(e, get(t)),
      onInit: () => hidden && host?.emit('visible', { visible: false }),
      onFallback: (reason) => {
        designFailed(deps, reason)
        onFallback()
      },
    })
    offs.push(
      me.subscribe((v) => v.status === 'ready' && host?.emit('me', v.data)),
      texts.dict.subscribe((d) => host?.emit('texts', { lang: get(texts.lang), texts: d })),
    )
    const theme = new MutationObserver(() => {
      const v = get(me)
      if (v.status === 'ready') host?.emit('theme', { scheme: scheme(), palette: v.data.palette })
    })
    theme.observe(root, { attributes: true, attributeFilter: ['data-theme'] })
    const resize = () => host?.emit('viewport', viewport())
    win.addEventListener('resize', resize)
    const inset = () => host?.emit('insets', insets())
    const insetEvents = ['safeAreaChanged', 'contentSafeAreaChanged', 'fullscreenChanged']
    for (const ev of insetEvents) tg?.onEvent(ev, inset)
    offs.push(
      () => theme.disconnect(),
      () => win.removeEventListener('resize', resize),
      () => insetEvents.forEach((ev) => tg?.offEvent(ev, inset)),
    )
  })

  $effect(() => {
    host?.emit('visible', { visible: !hidden })
  })
  // Лист Worker тоже закрывает кнопки дизайна: «Назад» закрывает лист.
  $effect(() => {
    const back = overlay ? () => router.back() : sheet.ask ? () => sheet.close() : wsheet.ask ? () => wsheet.close() : dialog ? () => dialog?.done(false) : null
    tgUi.cover(hidden, back)
  })

  onDestroy(() => {
    sheet.stop()
    wsheet.stop()
    host?.stop()
    tgUi.stop()
    for (const off of offs) off()
  })
</script>

<iframe
  bind:this={frame}
  class="wd-frame"
  class:shown={shown && !covered}
  title={$me.status === 'ready' ? $me.data.app_name : ''}
  src={page.url}
  sandbox={page.source === 'url' ? 'allow-scripts allow-forms allow-same-origin' : 'allow-scripts allow-forms'}
  referrerpolicy="no-referrer"
  onerror={() => host?.failed()}
></iframe>

{#if !tg && shown && !hidden}
  <button class="wd-out" type="button" onclick={() => session.logout(false)}>{$t('app.logout')}</button>
{/if}

{#if covered || !shown}
  <div class="wd-cover">
    <Gate>
      {#if maintenance}
        <Notice title={$t('err.maintenance')} />
      {:else if needLegal}
        <Legal />
      {:else if overlay}
        {@const Screen = overlay.screen}
        <Screen params={overlay.params} />
      {:else}
        <Skeleton kind="home" />
      {/if}
    </Gate>
  </div>
{/if}

{#if dialog}<Dialog kind={dialog.kind} text={dialog.text} done={dialog.done} />{/if}
<PaySheet {sheet} {lang} />
<WithdrawPanel sheet={wsheet} {lang} />

<style>
  .wd-frame {
    position: fixed;
    inset: 0;
    width: 100%;
    height: 100%;
    border: 0;
    background: var(--bg);
    visibility: hidden;
  }
  .wd-frame.shown {
    visibility: visible;
  }
  .wd-out {
    position: fixed;
    top: 8px;
    right: 12px;
    min-height: 32px;
    padding: 0 14px;
    border: 1px solid var(--line);
    border-radius: 16px;
    background: var(--surface);
    color: var(--text);
    font: 500 14px/1 var(--font);
    cursor: pointer;
  }
  .wd-cover {
    position: fixed;
    inset: 0;
    z-index: 1;
    overflow-y: auto;
    background: var(--bg);
  }
</style>
