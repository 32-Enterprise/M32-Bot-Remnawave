<script lang="ts">
  import type { Snippet } from 'svelte'
  import Icon from './Icon.svelte'
  import { slashTo } from './slash'

  // Строка над таблицей списка: поиск, фильтры и действия справа. Enter в поиске зовёт onsearch, клавиша «/» ставит
  // в него курсор. Поле поиска 360 точек, чтобы подсказка читалась целиком; на телефоне во всю ширину, фильтры ниже.
  let {
    q = $bindable(''),
    search = '',
    onsearch,
    filters,
    actions,
  }: { q?: string; search?: string; onsearch?: (q: string) => void; filters?: Snippet; actions?: Snippet } = $props()

  let input = $state<HTMLInputElement>()

  function submit(e: Event) {
    e.preventDefault()
    onsearch?.(q)
  }
</script>

<svelte:window onkeydown={(e) => slashTo(input, e)} />

<div class="dt-bar">
  {#if search}
    <form class="dt-search" role="search" onsubmit={submit}>
      <Icon name="search" size={14} />
      <input bind:this={input} type="search" placeholder={search} aria-label={search} bind:value={q} />
      <span class="kbd" aria-hidden="true">/</span>
    </form>
  {/if}
  {#if filters}<div class="dt-filters">{@render filters()}</div>{/if}
  {#if actions}<div class="dt-acts">{@render actions()}</div>{/if}
</div>

<style>
  .dt-bar {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 8px;
    margin-bottom: 12px;
  }
  .dt-search {
    position: relative;
    display: flex;
    align-items: center;
    flex: 0 1 360px;
    min-width: 0;
    color: var(--ink-3);
  }
  .dt-search :global(svg) {
    position: absolute;
    left: 10px;
    pointer-events: none;
  }
  .dt-search input {
    width: 100%;
    padding-left: 32px;
    padding-right: 30px;
  }
  .dt-search .kbd {
    position: absolute;
    right: 6px;
    pointer-events: none;
  }
  .dt-search input::-webkit-search-cancel-button {
    display: none;
  }
  .dt-filters {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
  }
  .dt-acts {
    display: flex;
    gap: 8px;
    margin-left: auto;
  }
  @media (max-width: 900px) {
    .dt-search {
      flex: 1 1 100%;
    }
    .dt-search .kbd {
      display: none;
    }
  }
</style>
