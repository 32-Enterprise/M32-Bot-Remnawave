<script lang="ts">
  import type { Snippet } from 'svelte'

  // Строка над таблицей: поиск слева, фильтры справа. Поиск срабатывает по Enter, фильтры зовут onsearch сами.
  let {
    q = $bindable(''),
    placeholder = 'Поиск',
    onsearch,
    children,
  }: { q?: string; placeholder?: string; onsearch: () => void; children?: Snippet } = $props()
</script>

<form
  class="toolbar"
  role="search"
  onsubmit={(e) => {
    e.preventDefault()
    onsearch()
  }}
>
  <label class="search">
    <svg viewBox="0 0 16 16" width="16" height="16" aria-hidden="true"><circle cx="7" cy="7" r="4.5" /><path d="m10.5 10.5 3 3" /></svg>
    <input type="search" {placeholder} aria-label={placeholder} bind:value={q} />
  </label>
  {#if children}<div class="filters">{@render children()}</div>{/if}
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
    position: relative;
    flex: 1 1 240px;
    display: flex;
  }
  .search svg {
    position: absolute;
    left: 10px;
    top: 50%;
    transform: translateY(-50%);
    fill: none;
    stroke: var(--hint);
    stroke-width: 1.5;
    stroke-linecap: round;
  }
  .search input {
    width: 100%;
    padding-left: 32px;
  }
  .filters {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
  }
</style>
