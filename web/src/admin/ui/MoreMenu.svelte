<script lang="ts" module>
  export interface MoreItem {
    title: string
    danger?: boolean
    run: () => void
  }
</script>

<script lang="ts">
  import Icon from './Icon.svelte'

  // Кнопка «Ещё» с всплывающим списком редких действий. Закрывается выбором, щелчком мимо и Esc.
  let { items, label = 'Ещё' }: { items: MoreItem[]; label?: string } = $props()

  let open = $state(false)
  let box = $state<HTMLElement>()

  function outside(e: MouseEvent) {
    if (open && box && !box.contains(e.target as Node)) open = false
  }

  function esc(e: KeyboardEvent) {
    if (open && e.key === 'Escape') {
      e.stopPropagation()
      open = false
    }
  }

  function pick(it: MoreItem) {
    open = false
    it.run()
  }
</script>

<svelte:window onclick={outside} onkeydown={esc} />

{#if items.length}
  <span class="more" bind:this={box}>
    <button type="button" class="btn icon" title={label} aria-label={label} aria-expanded={open} onclick={() => (open = !open)}
      ><Icon name="more" /></button
    >
    {#if open}
      <span class="menu pop" role="menu">
        {#each items as it (it.title)}
          <button type="button" role="menuitem" class="quiet" class:danger={it.danger} onclick={() => pick(it)}>{it.title}</button>
        {/each}
      </span>
    {/if}
  </span>
{/if}

<style>
  .more {
    position: relative;
    display: inline-flex;
  }
  .menu {
    position: absolute;
    top: calc(100% + 4px);
    right: 0;
    z-index: 20;
    display: flex;
    flex-direction: column;
    min-width: 200px;
    padding: 4px;
  }
  .menu button {
    justify-content: flex-start;
    width: 100%;
    color: var(--ink);
  }
  .menu button.danger {
    color: var(--danger-fg);
  }
</style>
