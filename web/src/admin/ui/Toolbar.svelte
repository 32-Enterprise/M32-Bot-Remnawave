<script lang="ts">
  import type { Snippet } from 'svelte'
  import Icon from './Icon.svelte'

  // Строка над таблицей: поле поиска слева, фильтры метками справа от него, действия списка в конце (end).
  // Поиск срабатывает по Enter, фильтры зовут onsearch сами. Клавиша «/» ставит курсор в поле, если он не в другом поле.
  let {
    q = $bindable(''),
    placeholder = 'Поиск',
    onsearch,
    children,
    end,
  }: { q?: string; placeholder?: string; onsearch: () => void; children?: Snippet; end?: Snippet } = $props()

  let input = $state<HTMLInputElement>()

  function slash(e: KeyboardEvent) {
    if (e.key !== '/' || e.metaKey || e.ctrlKey || e.altKey) return
    const t = e.target
    if (t instanceof HTMLElement && (t.closest('input, textarea, select') || t.isContentEditable)) return
    e.preventDefault()
    input?.focus()
  }
</script>

<svelte:window onkeydown={slash} />

<form
  class="toolbar"
  role="search"
  onsubmit={(e) => {
    e.preventDefault()
    onsearch()
  }}
>
  <label class="search">
    <Icon name="search" size={14} />
    <input bind:this={input} type="search" {placeholder} aria-label={placeholder} bind:value={q} />
    <span class="kbd" aria-hidden="true">/</span>
  </label>
  {#if children}<div class="filters">{@render children()}</div>{/if}
  {#if end}<span class="sp"></span><div class="filters">{@render end()}</div>{/if}
</form>

<style>
  .toolbar {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
    align-items: center;
    margin-bottom: 12px;
  }
  .search {
    display: flex;
    flex: 0 1 300px;
    align-items: center;
    gap: 8px;
    min-width: 0;
    height: 32px;
    padding: 0 6px 0 10px;
    border: 1px solid var(--rule);
    border-radius: var(--r-s);
    background: var(--fill-1);
    color: var(--ink-3-fill);
  }
  .search:focus-within {
    border-color: color-mix(in oklab, var(--link) 60%, var(--rule));
    background: var(--sheet);
    box-shadow: var(--ring);
  }
  .search input {
    flex: 1;
    min-width: 0;
    height: 30px;
    padding: 0;
    border: 0;
    background: none;
    box-shadow: none;
  }
  .search input::-webkit-search-cancel-button {
    display: none;
  }
  .filters {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 8px;
  }
  .sp {
    flex: 1;
  }
  :global(.flush) .toolbar {
    margin: 0;
    padding: 12px 24px;
  }
  @media (max-width: 760px) {
    .search {
      flex: 1 1 100%;
    }
    .kbd {
      display: none;
    }
    :global(.flush) .toolbar {
      padding: 12px 16px;
    }
  }
</style>
