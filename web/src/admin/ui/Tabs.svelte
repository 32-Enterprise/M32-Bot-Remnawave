<script lang="ts">
  // Вкладки: выбранная подчёркнута цветом бренда, число справа от названия. Стрелки влево и вправо
  // переходят по вкладкам (роль tablist). panel: id панели, которую вкладки подписывают.
  let {
    items,
    value = $bindable(''),
    label,
    panel,
    onchange,
  }: { items: { id: string; title: string; count?: string }[]; value?: string; label: string; panel?: string; onchange?: (id: string) => void } =
    $props()

  let list: HTMLDivElement

  function pick(id: string) {
    value = id
    onchange?.(id)
  }

  function keys(e: KeyboardEvent) {
    const step = e.key === 'ArrowRight' ? 1 : e.key === 'ArrowLeft' ? -1 : 0
    if (!step) return
    e.preventDefault()
    const at = items.findIndex((t) => t.id === value)
    const next = items[(at + step + items.length) % items.length]!
    pick(next.id)
    list.querySelector<HTMLButtonElement>(`[data-id="${next.id}"]`)?.focus()
  }
</script>

<div class="tabs" role="tablist" aria-label={label} tabindex="-1" bind:this={list} onkeydown={keys}>
  {#each items as t (t.id)}
    <button
      type="button"
      role="tab"
      class="tab"
      data-id={t.id}
      aria-selected={value === t.id}
      aria-controls={panel}
      tabindex={value === t.id ? 0 : -1}
      onclick={() => pick(t.id)}>{t.title}{#if t.count}<span class="count">{t.count}</span>{/if}</button
    >
  {/each}
</div>

<style>
  .tabs {
    display: flex;
    gap: 4px;
    border-bottom: 1px solid var(--rule-2);
    overflow-x: auto;
    scrollbar-width: none;
  }
  .tab {
    position: relative;
    flex: none;
    gap: 6px;
    height: 40px;
    padding: 0 10px;
    border: 0;
    border-radius: 0;
    background: none;
    color: var(--ink-3);
    font-weight: 500;
  }
  .tab:hover:not(:disabled) {
    background: none;
    color: var(--ink);
  }
  .tab[aria-selected='true'] {
    color: var(--ink);
  }
  .tab[aria-selected='true']::after {
    content: '';
    position: absolute;
    right: 8px;
    bottom: -1px;
    left: 8px;
    height: 2px;
    border-radius: 2px;
    background: var(--link);
  }
  .count {
    min-width: 20px;
    padding: 0 6px;
    border-radius: var(--r-xs);
    background: var(--n4);
    color: var(--ink-2);
    font-size: 12px;
    line-height: 20px;
    font-variant-numeric: tabular-nums;
  }
  .tab:focus-visible {
    outline-offset: -2px;
  }
</style>
