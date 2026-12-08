<script lang="ts">
  import type { Snippet } from 'svelte'

  // Выезжающая панель справа поверх экрана: карточка объекта, длинная форма. Затемнение под ней и Esc закрывают
  // (onclose), фокус переходит в панель и возвращается, откуда пришёл. На телефоне панель во весь экран.
  // Esc не закрывает, пока курсор в поле: там Esc чистит ввод. modal false: без затемнения, страница слева
  // остаётся живой (список под карточкой), панель отделена линией и тенью.
  let {
    label,
    wide = false,
    modal = true,
    onclose,
    children,
  }: { label: string; wide?: boolean; modal?: boolean; onclose: () => void; children: Snippet } = $props()

  let panel: HTMLElement

  $effect(() => {
    const back = document.activeElement instanceof HTMLElement ? document.activeElement : null
    panel.focus()
    return () => back?.focus?.()
  })

  function keys(e: KeyboardEvent) {
    if (e.key !== 'Escape') return
    if (e.target instanceof Element && e.target.closest('input, textarea, select')) return
    e.stopPropagation()
    onclose()
  }
</script>

{#if modal}<button type="button" class="scrim" tabindex="-1" aria-label="Закрыть" onclick={onclose}></button>{/if}
<div
  class="panel pop"
  class:wide
  class:side={!modal}
  role="dialog"
  aria-modal={modal ? 'true' : undefined}
  aria-label={label}
  tabindex="-1"
  bind:this={panel}
  onkeydown={keys}
>
  {@render children()}
</div>

<style>
  .scrim {
    position: fixed;
    inset: 0;
    z-index: 40;
    min-height: 0;
    padding: 0;
    border: 0;
    border-radius: 0;
    background: var(--scrim);
    cursor: default;
  }
  .scrim:hover:not(:disabled) {
    background: var(--scrim);
  }
  .panel {
    position: fixed;
    top: 0;
    right: 0;
    bottom: 0;
    z-index: 41;
    display: flex;
    flex-direction: column;
    width: min(560px, 100%);
    border-radius: 0;
    overflow-y: auto;
    overscroll-behavior: contain;
  }
  .panel.wide {
    width: min(720px, 100%);
  }
  .panel.side {
    border-left: 1px solid var(--rule-2);
  }
  .panel:focus {
    outline: none;
  }
</style>
