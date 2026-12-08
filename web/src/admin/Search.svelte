<script lang="ts">
  import type { AdminSearch, AdminSetting, AdminSettingList } from '../lib/types.gen'
  import { api, errText } from './api'
  import { can } from './menu'
  import SearchList from './SearchList.svelte'
  import { scopesOf, searchGroups, step, type Hit, type Kind } from './searchView'
  import { session } from './session.svelte'
  import Icon from './ui/Icon.svelte'
  import { shell } from './ui/shell.svelte'

  // Поиск по всей админке (⌘K, Ctrl+K, поле в меню): ввод, разделы по Tab, строки по стрелкам, Enter открывает.
  // Абонентов, платежи, промокоды и кампании ищет сервер по правам, настройки и действия ищутся здесь.
  const WAIT = 150 // пауза в наборе перед запросом, мс

  let q = $state('')
  let scope = $state<Kind | 'all'>('all')
  let sel = $state(0)
  let server = $state<AdminSearch | null>(null)
  let error = $state('')
  let settings = $state<AdminSetting[]>([])
  let input = $state<HTMLInputElement>()
  let asked = 0 // номер последнего запроса: ответ на прежний запрос не затирает новый

  const me = $derived(session.me)
  const groups = $derived(me ? searchGroups(me, q, server, settings) : [])
  const scopes = $derived(scopesOf(groups))
  const shown = $derived(scope === 'all' ? groups : groups.filter((g) => g.kind === scope))
  const flat = $derived(shown.flatMap((g) => g.hits))
  const current = $derived<Hit | undefined>(flat[sel])

  // Открылось окно: чистый ввод, фокус в поле, реестр настроек один раз (только владельцу).
  $effect(() => {
    if (!shell.search) return
    q = ''
    scope = 'all'
    sel = 0
    server = null
    error = ''
    queueMicrotask(() => input?.focus())
    if (me && can(me, 'owner') && settings.length === 0) {
      api<AdminSettingList>('GET', '/settings')
        .then((r) => (settings = r.items))
        .catch((e: unknown) => (error = errText(e)))
    }
  })

  $effect(() => {
    const query = q.trim()
    const n = ++asked
    sel = 0
    if (!query) {
      server = null
      error = ''
      return
    }
    const t = setTimeout(() => {
      api<AdminSearch>('GET', '/search?q=' + encodeURIComponent(query))
        .then((r) => n === asked && ((server = r), (error = '')))
        .catch((e: unknown) => n === asked && ((server = null), (error = errText(e))))
    }, WAIT)
    return () => clearTimeout(t)
  })

  function close() {
    shell.search = false
  }

  function open(h: Hit | undefined) {
    if (!h) return
    close()
    location.hash = h.href
  }

  function keys(e: KeyboardEvent) {
    if (e.key === 'ArrowDown' || e.key === 'ArrowUp') {
      e.preventDefault()
      sel = step(sel, e.key === 'ArrowDown' ? 1 : -1, flat.length)
    } else if (e.key === 'Enter') {
      e.preventDefault()
      open(current)
    } else if (e.key === 'Escape') {
      e.preventDefault()
      close()
    } else if (e.key === 'Tab') {
      e.preventDefault()
      const i = scopes.findIndex((s) => s.kind === scope)
      scope = scopes[step(i, e.shiftKey ? -1 : 1, scopes.length)]!.kind
      sel = 0
    }
  }

  const rowIndex = (h: Hit) => flat.indexOf(h)
</script>

{#if shell.search && me}
  <button class="scrim" tabindex="-1" aria-label="Закрыть поиск" onclick={close}></button>
  <div class="cmdk pop" role="dialog" aria-modal="true" aria-label="Найти или сделать">
    <div class="q">
      <Icon name="search" size={18} />
      <input
        bind:this={input}
        bind:value={q}
        onkeydown={keys}
        placeholder="Абонент, платёж, промокод, настройка или действие"
        aria-label="Найти или сделать"
        role="combobox"
        aria-expanded={flat.length > 0}
        aria-controls="cmdk-list"
        aria-activedescendant={current ? 'cmdk-' + current.key : undefined}
        autocomplete="off"
        spellcheck="false"
      />
      <span class="kbd">Esc</span>
    </div>
    {#if q.trim() && scopes.length > 2}
      <div class="scopes" role="tablist" aria-label="Разделы поиска">
        {#each scopes as s (s.kind)}
          <button type="button" role="tab" tabindex="-1" aria-selected={scope === s.kind} class:on={scope === s.kind} onclick={() => ((scope = s.kind), (sel = 0))}
            >{s.title} <b>{s.count}</b></button
          >
        {/each}
        <span class="tabh"><span class="kbd">Tab</span>раздел</span>
      </div>
    {/if}
    <div class="panes">
      <SearchList groups={shown} {current} {q} {error} empty={!!q.trim() && flat.length === 0 && !!server} onhover={(h) => (sel = rowIndex(h))} onpick={open} />
      <aside class="pv" aria-live="polite">
        {#if current}
          {#if current.av}<span class="av v{current.av.hue}" aria-hidden="true">{current.av.letter}</span>{/if}
          <h3 class:mono={current.mono}>{current.title}</h3>
          <span class="sub">{current.hint}</span>
          {#if current.details.length}
            <dl>
              {#each current.details as [k, v] (k)}<dt>{k}</dt><dd>{v}</dd>{/each}
            </dl>
          {/if}
          {#if current.side}<p class="path">{current.side}</p>{/if}
        {/if}
      </aside>
    </div>
    <div class="foot">
      <span class="hk"><span class="kbd">↑</span><span class="kbd">↓</span>выбрать</span>
      <span class="hk"><span class="kbd">@</span>только ники</span>
      <span class="hk"><span class="kbd">#</span>номер платежа</span>
      {#if current}<span class="cap">Открыть<span class="kbd">↵</span></span>{/if}
    </div>
  </div>
{/if}

<style>
  .scrim {
    z-index: 50;
    min-height: 0;
    padding: 0;
    border-radius: 0;
    cursor: default;
  }
  .cmdk {
    position: fixed;
    top: 104px;
    left: 50%;
    z-index: 51;
    display: flex;
    flex-direction: column;
    width: min(800px, calc(100vw - 32px));
    max-height: calc(100vh - 140px);
    border-radius: var(--r-xl);
    transform: translateX(-50%);
    overflow: hidden;
  }
  .q {
    display: flex;
    align-items: center;
    gap: 12px;
    height: 58px;
    padding: 0 16px 0 20px;
    border-bottom: 1px solid var(--rule-2);
    color: var(--ink-3);
  }
  .q input {
    flex: 1;
    min-width: 0;
    height: auto;
    padding: 0;
    border: 0;
    background: none;
    box-shadow: none;
    color: var(--ink);
    font-size: 18px;
    font-weight: 450;
    letter-spacing: -0.01em;
  }
  .scopes {
    display: flex;
    flex-wrap: wrap;
    gap: 4px;
    padding: 10px 14px;
    border-bottom: 1px solid var(--rule-2);
  }
  .scopes button {
    min-height: 26px;
    padding: 0 10px;
    border: 0;
    background: none;
    color: var(--ink-3);
  }
  .scopes button b {
    font-weight: 500;
    font-variant-numeric: tabular-nums;
    opacity: 0.8;
  }
  .scopes button.on,
  .scopes button:hover:not(:disabled) {
    background: var(--fill-2);
    color: var(--ink);
  }
  .tabh {
    display: flex;
    align-items: center;
    gap: 6px;
    margin-left: auto;
    color: var(--ink-3);
    font-size: 12px;
  }
  /* Своё имя сетки: общий .split складывает колонки на узком экране. */
  .panes {
    display: grid;
    grid-template-columns: minmax(0, 1fr) 280px;
    min-height: 0;
    flex: 1;
  }
  .pv {
    display: flex;
    flex-direction: column;
    padding: 20px;
    border-left: 1px solid var(--rule-2);
    overflow-y: auto;
  }
  .pv .av {
    width: 40px;
    height: 40px;
    margin-bottom: 12px;
    font-size: 14px;
  }
  .pv h3 {
    margin: 0;
    font-size: 14px;
    font-weight: 600;
    overflow-wrap: anywhere;
  }
  .pv .sub {
    color: var(--ink-3);
    font-size: 13px;
  }
  .pv dl {
    display: grid;
    grid-template-columns: auto 1fr;
    gap: 8px 12px;
    margin: 16px 0 0;
    font-size: 13px;
  }
  .pv dt {
    color: var(--ink-3);
  }
  .pv dd {
    margin: 0;
    text-align: right;
    font-variant-numeric: tabular-nums;
  }
  .pv .path {
    margin: auto 0 0;
    padding-top: 16px;
    color: var(--ink-3);
    font-size: 12px;
  }
  .foot {
    display: flex;
    align-items: center;
    gap: 14px;
    min-height: 46px;
    padding: 0 10px 0 16px;
    border-top: 1px solid var(--rule-2);
    color: var(--ink-3);
    font-size: 12px;
  }
  .hk {
    display: flex;
    align-items: center;
    gap: 6px;
  }
  .cap {
    display: flex;
    align-items: center;
    gap: 10px;
    height: 32px;
    margin-left: auto;
    padding: 0 6px 0 12px;
    border-radius: var(--r-s);
    background: var(--fill-2);
    color: var(--ink);
    font-size: 13px;
    font-weight: 500;
  }
  @media (max-width: 760px) {
    .cmdk {
      top: 8px;
      width: calc(100vw - 16px);
      max-height: calc(100vh - 16px);
    }
    .panes {
      grid-template-columns: minmax(0, 1fr);
    }
    .pv,
    .tabh,
    .foot .hk:nth-child(n + 2) {
      display: none;
    }
  }
</style>
