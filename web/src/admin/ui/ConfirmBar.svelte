<script lang="ts">
  import { waitText, type ConfirmState } from './confirms'

  // Плашка ожидания «Да» в шапке. Состояние ведёт confirms.svelte.ts, здесь только вид.
  let { state }: { state: ConfirmState } = $props()
  const text = $derived(waitText(state.wait))
</script>

<div class="confirm-bar" class:idle={!text && !state.note} role="status" aria-live="polite">
  {#if text}
    <span class="confirm-wait"><span class="dot" aria-hidden="true"></span>{text}</span>
  {:else if state.note}
    <span class="confirm-note">{state.note}</span>
  {/if}
</div>

<style>
  .confirm-bar {
    display: flex;
    align-items: center;
    min-height: 32px;
    font-size: 13px;
  }
  /* Пустая плашка остаётся живой областью для чтения с экрана, но не занимает места среди действий шапки. */
  .confirm-bar.idle {
    position: absolute;
    width: 1px;
    height: 1px;
    min-height: 0;
    overflow: hidden;
  }
  .confirm-wait,
  .confirm-note {
    display: inline-flex;
    align-items: center;
    gap: 8px;
    padding: 6px 12px;
    border: 1px solid var(--line);
    border-radius: 999px;
    background: var(--surface);
  }
  .confirm-note {
    color: var(--hint);
  }
  .dot {
    width: 8px;
    height: 8px;
    border-radius: 50%;
    background: var(--warn);
    animation: pulse 1.6s ease-in-out infinite;
  }
  @keyframes pulse {
    50% {
      opacity: 0.35;
    }
  }
</style>
