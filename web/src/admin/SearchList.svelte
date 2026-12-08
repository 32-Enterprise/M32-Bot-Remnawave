<script lang="ts">
  import { marks, type Group, type Hit } from './searchView'
  import Icon from './ui/Icon.svelte'

  // Найденное группами: строка с буквой или значком, совпадение подчёркнуто, справа путь или состояние.
  // Выбор стрелками и мышью держит окно поиска, список только показывает и сообщает о наведении и щелчке.
  let {
    groups,
    current,
    q,
    error,
    empty,
    onhover,
    onpick,
  }: {
    groups: Group[]
    current: Hit | undefined
    q: string
    error: string
    empty: boolean
    onhover: (h: Hit) => void
    onpick: (h: Hit) => void
  } = $props()
</script>

{#snippet text(s: string)}{#each marks(s, q) as p, i (i)}{#if p.m}<mark>{p.t}</mark>{:else}{p.t}{/if}{/each}{/snippet}

<div class="res" id="cmdk-list" role="listbox" aria-label="Найдено">
  {#each groups as g (g.kind)}
    <div class="sh" role="presentation">{g.title}</div>
    {#each g.hits as h (h.key)}
      <button
        type="button"
        tabindex="-1"
        role="option"
        id={'cmdk-' + h.key}
        aria-selected={current === h}
        class="it"
        class:on={current === h}
        onmousemove={() => onhover(h)}
        onclick={() => onpick(h)}
      >
        {#if h.av}<span class="av v{h.av.hue}">{h.av.letter}</span>{:else if h.icon}<span class="ic {h.tone ?? ''}"><Icon name={h.icon} size={14} /></span>{/if}
        <span class="main"><b class:mono={h.mono}>{@render text(h.title)}</b><span class="hint">{@render text(h.hint)}</span></span>
        {#if h.side}<span class="side" class:danger={h.tone === 'danger'}>{h.side}</span>{/if}
      </button>
    {/each}
  {/each}
  {#if error}
    <p class="note-line err">{error}</p>
  {:else if empty}
    <p class="note-line">Ничего не нашлось. Ник начните с @, номер платежа с #.</p>
  {/if}
</div>

<style>
  .res {
    min-height: 120px;
    padding: 6px 8px 10px;
    overflow-y: auto;
  }
  .sh {
    padding: 10px 12px 4px;
    color: var(--ink-3);
    font-size: 12px;
    font-weight: 500;
  }
  .it {
    justify-content: flex-start;
    gap: 12px;
    width: 100%;
    height: 42px;
    padding: 0 12px;
    border: 0;
    background: none;
    font-size: 14px;
    font-weight: 400;
    text-align: left;
  }
  .it:hover:not(:disabled) {
    background: none;
  }
  .it.on,
  .it.on:hover:not(:disabled) {
    background: var(--fill-2);
  }
  .ic {
    display: grid;
    flex: none;
    place-items: center;
    width: 24px;
    height: 24px;
    border-radius: var(--r-s);
    background: var(--fill-2);
    color: var(--ink-2);
  }
  .ic.warn {
    background: var(--soft-warn);
    color: var(--warn-fg);
  }
  .ic.danger {
    background: var(--soft-danger);
    color: var(--danger-fg);
  }
  .main {
    display: flex;
    flex: 1;
    align-items: baseline;
    gap: 8px;
    min-width: 0;
    overflow: hidden;
    white-space: nowrap;
  }
  .main b {
    min-width: 0;
    overflow: hidden;
    font-weight: 500;
    text-overflow: ellipsis;
  }
  .main .hint {
    flex: none;
    max-width: 50%;
    overflow: hidden;
    color: var(--ink-3);
    font-size: 13px;
    text-overflow: ellipsis;
  }
  .side {
    color: var(--ink-3);
    font-size: 12px;
    white-space: nowrap;
  }
  .side.danger {
    color: var(--danger-fg);
  }
  mark {
    background: none;
    color: var(--ink);
    font-weight: 600;
    text-decoration: underline;
    text-decoration-color: color-mix(in srgb, var(--ink-3) 70%, transparent);
    text-decoration-thickness: 1px;
    text-underline-offset: 3px;
  }
  .note-line {
    margin: 0;
    padding: 12px;
    color: var(--ink-3);
  }
  @media (max-width: 760px) {
    .it .side {
      display: none;
    }
  }
</style>
