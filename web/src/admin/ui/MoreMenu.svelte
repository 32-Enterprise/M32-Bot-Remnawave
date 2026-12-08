<script lang="ts" module>
  export interface MoreItem {
    title: string
    danger?: boolean
    href?: string
    run?: () => void
  }
</script>

<script lang="ts">
  import Icon from './Icon.svelte'

  // Кнопка «Ещё» с всплывающим списком редких действий. Закрывается выбором, щелчком мимо и Esc.
  // text: кнопка с подписью и стрелкой вместо трёх точек, до 640 точек только значком (имя кнопки остаётся
  // в aria-label). Пункт с href ведёт ссылкой.
  let { items, label = 'Ещё', text = '' }: { items: MoreItem[]; label?: string; text?: string } = $props()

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
    it.run?.()
  }
</script>

<svelte:window onclick={outside} onkeydown={esc} />

{#if items.length}
  <span class="more" bind:this={box}>
    {#if text}
      <button type="button" class="btn named" aria-label={text} aria-haspopup="menu" aria-expanded={open} onclick={() => (open = !open)}
        ><span class="txt">{text}</span><Icon name="chevd" cls="chev" /><Icon name="more" cls="dots" /></button
      >
    {:else}
      <button type="button" class="btn icon" title={label} aria-label={label} aria-expanded={open} onclick={() => (open = !open)}
        ><Icon name="more" /></button
      >
    {/if}
    {#if open}
      <span class="menu pop" role="menu">
        {#each items as it (it.title)}
          {#if it.href}
            <a role="menuitem" class="btn quiet" href={it.href} onclick={() => pick(it)}>{it.title}</a>
          {:else}
            <button type="button" role="menuitem" class="quiet" class:danger={it.danger} onclick={() => pick(it)}>{it.title}</button>
          {/if}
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
  .menu button,
  .menu a {
    justify-content: flex-start;
    width: 100%;
    color: var(--ink);
    font-weight: 400;
  }
  .menu button.danger {
    color: var(--danger-fg);
  }
  .named :global(svg.dots) {
    display: none;
  }
  @media (max-width: 640px) {
    .txt,
    .named :global(svg.chev) {
      display: none;
    }
    .named {
      width: 32px;
      padding: 0;
    }
    .named :global(svg.dots) {
      display: block;
    }
  }
</style>
