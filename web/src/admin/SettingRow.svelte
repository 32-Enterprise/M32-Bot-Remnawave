<script lang="ts">
  import type { AdminSettingResult } from '../lib/types.gen'
  import { api, errText } from './api'
  import { settingNote } from './configView'
  import SettingEdit from './SettingEdit.svelte'
  import type { Row } from './settingsView'
  import { trackPending } from './ui/confirms.svelte'
  import Icon from './ui/Icon.svelte'
  import Toggle from './ui/Toggle.svelte'

  // Строка «Настроек»: подпись и ключ, пояснение, справа значение с отметками («Да» владельца замком, перезапуск,
  // изменено точкой). Флаг переключается в строке, остальное правится под строкой (SettingEdit).
  // Ключ своего экрана ведёт на экран. Запись идёт теми же /settings/set и /settings/reset, что и раньше.
  let { row, open, onopen, onclose, onsaved }: { row: Row; open: boolean; onopen: () => void; onclose: () => void; onsaved: () => void } =
    $props()

  const s = $derived(row.s)
  let on = $state(false)
  let note = $state('')
  let error = $state('')
  let busy = $state(false)

  $effect(() => {
    on = s.input === 'true'
  })

  async function send(path: 'set' | 'reset', v?: string) {
    error = ''
    note = ''
    busy = true
    try {
      const res = await api<AdminSettingResult>('POST', `/settings/${path}`, path === 'set' ? { key: s.key, value: v } : { key: s.key })
      note = settingNote(res, s.restart)
      if (trackPending(res)) on = s.input === 'true' // до «Да» действует старое значение
      else onsaved()
      onclose()
    } catch (e) {
      error = errText(e)
      on = s.input === 'true'
    } finally {
      busy = false
    }
  }
</script>

{#snippet head()}
  <span class="txt">
    <span class="tt"><b>{s.label}</b><code>{s.key}</code></span>
    {#if s.hint}<span class="ds">{s.hint}</span>{/if}
  </span>
{/snippet}

{#snippet flags()}
  {#if s.needsYes}<span class="flag" title="Меняется после «Да» владельца в боте"><Icon name="lock" size={12} /></span>{/if}
  {#if s.restart}<span class="flag"><Icon name="refresh" size={12} />перезапуск</span>{/if}
  {#if s.changed}<span class="chg" title="Изменено, по умолчанию {s.def || 'пусто'}"></span>{/if}
{/snippet}

<div class="sr" class:edit={open} id={'row-' + s.key}>
  {#if row.go}
    <a class="main" href={row.go.href}
      >{@render head()}<span class="val">{@render flags()}<span>{row.value.text}</span><span class="where">{row.go.title}</span><Icon
          name="chev"
          size={14}
          cls="ch"
        /></span
      ></a
    >
  {:else if s.isBool}
    <div class="main">
      {@render head()}
      <span class="val">{@render flags()}<Toggle bare bind:checked={on} label={s.label} disabled={busy} onchange={(v) => send('set', String(v))} /></span>
    </div>
  {:else}
    <button type="button" class="main" aria-expanded={open} onclick={() => (open ? onclose() : onopen())}
      >{@render head()}<span class="val"
        >{#if open}<span class="chg"></span>изменяется{:else}{@render flags()}<span class:muted={row.value.empty}>{row.value.text}</span><Icon
            name="chev"
            size={14}
            cls="ch"
          />{/if}</span
      ></button
    >
  {/if}

  {#if open}<SettingEdit {s} {busy} onsave={(v) => send('set', v)} onreset={() => send('reset')} {onclose} />{/if}
  {#if error}<p class="msg err" role="alert">{error}</p>{/if}
  {#if note}<p class="msg ok" role="status">{note}</p>{/if}
</div>

<style>
  .sr {
    border-top: 1px solid var(--rule-2);
  }
  .sr:first-child {
    border-top: 0;
  }
  .main {
    display: grid;
    grid-template-columns: minmax(0, 1fr) auto;
    align-items: center;
    gap: 0 24px;
    width: 100%;
    min-height: 56px;
    padding: 9px 16px;
    border: 0;
    border-radius: 0;
    background: none;
    color: inherit;
    font-weight: 400;
    text-align: left;
    text-decoration: none;
    white-space: normal;
  }
  a.main:hover,
  button.main:hover:not(:disabled) {
    background: var(--fill-1);
  }
  .txt {
    display: grid;
    min-width: 0;
  }
  .tt {
    display: flex;
    align-items: baseline;
    gap: 10px;
    min-width: 0;
  }
  .tt b {
    overflow: hidden;
    font-size: 14px;
    font-weight: 500;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .tt code {
    color: var(--ink-3);
    font: 400 12px var(--code);
    white-space: nowrap;
  }
  .ds {
    margin-top: 1px;
    overflow: hidden;
    color: var(--ink-3);
    font-size: 12px;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .val {
    display: flex;
    align-items: center;
    gap: 8px;
    max-width: 280px;
    min-width: 0;
    color: var(--ink-2);
    font-size: 13px;
    font-variant-numeric: tabular-nums;
    white-space: nowrap;
  }
  .val > span:not(.flag, .chg, .where) {
    overflow: hidden;
    text-overflow: ellipsis;
  }
  .val :global(svg.ch) {
    color: var(--ink-3);
  }
  .where {
    padding: 0 6px;
    border-radius: var(--r-xs);
    background: var(--fill-2);
    color: var(--ink-3-fill);
    font-size: 12px;
  }
  .flag {
    display: inline-flex;
    align-items: center;
    gap: 4px;
    color: var(--ink-3);
    font-size: 12px;
  }
  .chg {
    flex: none;
    width: 6px;
    height: 6px;
    border-radius: 50%;
    background: var(--link);
  }
  .sr.edit {
    background: color-mix(in srgb, var(--link) 4%, transparent);
    box-shadow: inset 2px 0 0 var(--link);
  }
  .msg {
    margin: 0;
    padding: 0 16px 10px;
    font-size: 12px;
  }
  @media (max-width: 640px) {
    .main {
      grid-template-columns: minmax(0, 1fr);
      gap: 6px;
      padding-inline: 14px;
    }
    .tt {
      flex-wrap: wrap;
      gap: 2px 8px;
    }
    .tt b {
      white-space: normal;
    }
    .ds {
      white-space: normal;
    }
    .val {
      max-width: none;
    }
  }
</style>
