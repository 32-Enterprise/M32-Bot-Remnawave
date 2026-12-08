<script lang="ts">
  import type { Snippet } from 'svelte'

  // Окно подтверждения по центру: заголовок, пояснение, тело и кнопки внизу справа. Esc и затемнение закрывают.
  let {
    title,
    description = '',
    onclose,
    children,
    actions,
  }: { title: string; description?: string; onclose: () => void; children?: Snippet; actions: Snippet } = $props()

  let box: HTMLElement

  $effect(() => {
    const back = document.activeElement instanceof HTMLElement ? document.activeElement : null
    box.focus()
    return () => back?.focus?.()
  })

  function keys(e: KeyboardEvent) {
    if (e.key !== 'Escape') return
    e.stopPropagation()
    onclose()
  }
</script>

<button type="button" class="scrim" tabindex="-1" aria-label="Закрыть" onclick={onclose}></button>
<div class="dialog pop" role="alertdialog" aria-modal="true" aria-labelledby="dialog-t" tabindex="-1" bind:this={box} onkeydown={keys}>
  <h2 id="dialog-t">{title}</h2>
  {#if description}<p class="desc">{description}</p>{/if}
  {#if children}<div class="body">{@render children()}</div>{/if}
  <div class="acts">{@render actions()}</div>
</div>

<style>
  .scrim {
    position: fixed;
    inset: 0;
    z-index: 50;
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
  .dialog {
    position: fixed;
    top: 50%;
    left: 50%;
    z-index: 51;
    width: min(440px, calc(100% - 32px));
    padding: 24px;
    transform: translate(-50%, -50%);
  }
  .dialog:focus {
    outline: none;
  }
  h2 {
    margin: 0;
    font-size: 15px;
  }
  .desc {
    margin: 6px 0 0;
    color: var(--ink-3);
  }
  .body {
    margin-top: 16px;
  }
  .acts {
    display: flex;
    flex-wrap: wrap;
    justify-content: flex-end;
    gap: 8px;
    margin-top: 20px;
  }
</style>
