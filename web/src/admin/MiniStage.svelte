<script lang="ts">
  import type { LogMore } from '../app/design/host'
  import type { PreviewLogKind } from '../app/design/preview'
  import type { HomeKind } from '../app/model/home'
  import { DEFAULT_STYLE } from '../app/styles/names'
  import type { PaletteView } from '../lib/types.gen'
  import BridgeLog from './BridgeLog.svelte'
  import ChatMock from './ChatMock.svelte'
  import { FAIL_TEXT, LOG_LIMIT, logEntry, type LogEntry, type LogKind, type PreviewFail, type PreviewTarget } from './customView'
  import DesignFrame from './DesignFrame.svelte'
  import KabPhone from './KabPhone.svelte'
  import { shownName, type AdminStyle } from './miniappView'
  import PreviewTools from './PreviewTools.svelte'
  import { session } from './session.svelte'

  // Колонка с телефоном на «Бренде»: что видит абонент. Чат с ботом (как отвечает бот в нынешнем режиме)
  // или кабинет: главная выбранного вида настоящим кодом вида на примере, в палитре бренда и теме админки.
  // Всё по несохранённым правкам слева: название, вид, режим и черновик цвета (palette, без него сохранённая
  // палитра); черновик красит только телефон. Вид «Свой»: дизайн владельца через мост на примере, над телефоном
  // состояние, тема и ширина, под ним журнал моста. Дизайн не ответил: на телефоне «Карта», как у абонента.
  let {
    on,
    menu,
    name,
    style,
    design = null,
    icon = 0,
    photo = 0,
    palette = null,
  }: {
    on: boolean
    menu: boolean
    name: string
    style: AdminStyle
    design?: PreviewTarget | null
    icon?: number
    photo?: number
    palette?: PaletteView | null
  } = $props()

  let chat = $state(false)
  let kind = $state<HomeKind>('active')
  let page = $state(themeSide()) // тема админки
  let scheme = $state<'light' | 'dark'>(themeSide())
  let width = $state(375)
  let log = $state<LogEntry[]>([])
  let fail = $state<PreviewFail | null>(null)
  let run = $state(0)
  let seq = 0
  const title = $derived(shownName(name, session.me?.name_fallback ?? ''))
  const custom = $derived(style === 'custom' && !chat)
  const pal = $derived(palette ?? session.me?.palette ?? null)
  const side = $derived(pal?.[custom ? scheme : page])
  // Другой цвет перезапускает свой дизайн: палитру он получает при подключении.
  const tone = $derived(pal ? `${pal.name} ${pal.light.accent} ${pal.dark.accent}` : '')

  function themeSide(): 'light' | 'dark' {
    return document.documentElement.dataset.theme === 'light' ? 'light' : 'dark'
  }

  function add(kind: LogKind, detail: string, more?: LogMore) {
    log = [...log.slice(1 - LOG_LIMIT), logEntry(++seq, new Date(), kind, detail, more)]
  }

  function failed(reason: PreviewFail) {
    if (fail) return
    fail = reason
    add('fail', reason)
  }

  function restart() {
    log = []
    fail = null
    run++
  }

  // Другой архив или адрес: журнал и откат с чистого листа. Сам объект design новый и при том же адресе.
  const url = $derived(design?.url)
  $effect(() => {
    void url
    log = []
    fail = null
  })

  $effect(() => {
    const watch = new MutationObserver(() => (page = themeSide()))
    watch.observe(document.documentElement, { attributes: true, attributeFilter: ['data-theme'] })
    return () => watch.disconnect()
  })
</script>

<div class="stage-in" class:custom>
  <div class="seg" role="group" aria-label="Что показать на телефоне">
    <button type="button" aria-pressed={chat} onclick={() => (chat = true)}>{on ? 'Чат с ботом' : 'Сейчас: чат'}</button>
    <button type="button" aria-pressed={!chat} onclick={() => (chat = false)}>{on ? 'Mini App' : 'После включения'}</button>
  </div>
  {#if custom}<PreviewTools bind:kind bind:scheme bind:width />{/if}
  <!-- Кнопки чата цветом бренда из черновика. Свой дизайн в выбранной теме: шапка Telegram цветами стороны палитры,
       как у абонента. -->
  <div
    class="phone"
    style:--accent={side?.accent}
    style:--accent-text={side?.accent_text}
    style:--bg={custom ? side?.bg : undefined}
    style:--surface={custom ? side?.surface : undefined}
    style:--text={custom ? side?.text : undefined}
    style:--fill-2={custom ? side?.surface2 : undefined}
    style:--ink-3={custom ? side?.hint : undefined}
  >
    <div class="scr">
      <span class="isl" aria-hidden="true"></span>
      <div class="sbar" aria-hidden="true"><span>9:41</span><span>5G</span></div>
      {#if chat}
        <ChatMock {title} {on} {menu} {icon} {photo} />
      {:else}
        <div class="tgbar" data-mock="app">
          <span class="tgb">Закрыть</span>
          <span class="nm"><img src={`/app/icon.png?v=${icon}`} alt="" width="18" height="18" /><span class="mock-title">{title}</span></span>
          <span class="tgb" aria-hidden="true">···</span>
        </div>
        <div class="slot">
          {#if !custom}
            <KabPhone style={style === 'custom' ? DEFAULT_STYLE : style} name={title} palette={pal} />
          {:else if fail && fail !== 'csp'}
            <KabPhone style={DEFAULT_STYLE} name={title} palette={pal} />
          {:else if fail === 'csp'}
            <div class="msg-in">
              <p>{FAIL_TEXT.csp}</p>
              <button type="button" onclick={() => location.reload()}>Обновить страницу</button>
            </div>
          {:else if design}
            {#key `${design.url} ${run} ${tone}`}
              <DesignFrame target={design} {kind} {scheme} {width} name={title} palette={pal} onlog={(k: PreviewLogKind, d: string, m?: LogMore) => add(k, d, m)} onfail={failed} />
            {/key}
          {:else}
            <div class="msg-in"><p>Загрузите архив или сохраните адрес своего хостинга: дизайн появится здесь</p></div>
          {/if}
        </div>
      {/if}
    </div>
  </div>
  {#if custom}
    <p class="cap">
      {#if fail}{FAIL_TEXT[fail]}.{:else}Свой дизайн на абоненте-примере: данных абонентов и покупок здесь нет.{/if}
    </p>
    <BridgeLog entries={log} onrestart={restart} />
  {:else}
    <p class="cap">
      {#if chat}
        {on ? 'Так бот отвечает абоненту сейчас.' : 'Так бот отвечает сейчас, без Mini App.'} Название и фото берутся из настроек слева.
      {:else}
        {on ? 'Так абонент видит кабинет.' : 'Так абонент увидит кабинет после включения.'} Название, иконка, вид и цвет берутся из настроек
        слева.
      {/if}
    </p>
  {/if}
</div>

<style>
  .stage-in {
    position: sticky;
    top: 80px;
    display: flex;
    flex-direction: column;
    align-items: center;
  }
  .seg {
    margin-bottom: 22px;
  }
  .phone {
    width: 320px;
    height: 664px;
    padding: 9px;
    border-radius: 48px;
    background: color-mix(in oklab, black 86%, var(--text));
    box-shadow:
      0 0 0 1px color-mix(in srgb, var(--line) 70%, transparent),
      0 1px 2px color-mix(in srgb, black 14%, transparent);
  }
  .scr {
    position: relative;
    display: flex;
    flex-direction: column;
    width: 100%;
    height: 100%;
    overflow: hidden;
    border-radius: 40px;
    background: var(--bg);
    color: var(--text);
  }
  .isl {
    position: absolute;
    z-index: 3;
    top: 10px;
    left: 50%;
    width: 92px;
    height: 26px;
    border-radius: 14px;
    background: black;
    transform: translateX(-50%);
  }
  .sbar {
    display: flex;
    flex: none;
    align-items: flex-end;
    justify-content: space-between;
    height: 44px;
    padding: 0 26px 4px;
    background: var(--surface);
    font-size: 13px;
    font-weight: 600;
  }
  .tgbar {
    display: flex;
    flex: none;
    align-items: center;
    justify-content: space-between;
    gap: 8px;
    height: 40px;
    padding: 0 14px;
    background: var(--surface);
    font-size: 13px;
  }
  .tgb {
    display: flex;
    align-items: center;
    height: 28px;
    padding: 0 12px;
    border-radius: 14px;
    background: var(--fill-2);
    font-weight: 500;
  }
  .nm {
    display: flex;
    align-items: center;
    gap: 6px;
    min-width: 0;
    font-weight: 600;
  }
  .nm img {
    flex: none;
    border-radius: 5px;
  }
  .mock-title {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .slot {
    position: relative;
    flex: 1;
    min-height: 0;
    overflow: hidden;
  }
  .msg-in {
    display: grid;
    align-content: center;
    justify-items: center;
    gap: 12px;
    height: 100%;
    padding: 24px;
    color: var(--ink-3);
    font-size: 12px;
    line-height: 1.5;
    text-align: center;
  }
  .msg-in p {
    margin: 0;
  }
  /* Свой дизайн выше окна: переключатели, телефон и журнал листаются вместе со страницей. */
  .stage-in.custom {
    position: static;
  }
  .cap {
    max-width: 340px;
    margin: 18px 0 0;
    color: var(--ink-3);
    font-size: 12px;
    line-height: 1.5;
    text-align: center;
  }
  @media (max-width: 760px) {
    .stage-in {
      position: static;
    }
  }
</style>
