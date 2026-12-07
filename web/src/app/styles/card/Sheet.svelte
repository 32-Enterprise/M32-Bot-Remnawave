<script lang="ts">
  // Шторка снизу поверх затемнения: подтверждение и короткие формы. Закрывается затемнением и Escape.
  import type { Snippet } from 'svelte'
  import { useT } from '../../../lib/context'

  interface Props {
    label: string
    onclose: () => void
    children: Snippet
  }
  let { label, onclose, children }: Props = $props()
  const t = useT()

  function key(e: KeyboardEvent) {
    if (e.key === 'Escape') onclose()
  }
</script>

<svelte:window onkeydown={key} />
<button class="scrim" type="button" tabindex="-1" aria-label={$t('app.card_close')} onclick={onclose}></button>
<div class="sheet c-sheet" role="dialog" aria-modal="true" aria-label={label}>
  <div class="grab" aria-hidden="true"></div>
  {@render children()}
</div>

<style>
  .scrim {
    position: fixed;
    inset: 0;
    padding: 0;
    border: 0;
    cursor: default;
    z-index: 60;
    background: rgb(0 0 0 / 0.5);
    animation: fade 0.25s var(--ease) both;
  }
  .sheet {
    position: fixed;
    left: 8px;
    right: 8px;
    bottom: max(8px, calc(var(--safe-bottom) - 26px));
    z-index: 70;
    max-width: 464px;
    max-height: calc(100dvh - var(--top) - 16px);
    margin: 0 auto;
    padding: 10px 20px max(24px, calc(var(--safe-bottom) + 4px));
    overflow-y: auto;
    border-radius: 32px;
    background: var(--surface);
    box-shadow: var(--float), inset 0 0 0 1px var(--hair);
    animation: up 0.42s var(--spring) both;
  }
  .grab {
    width: 36px;
    height: 5px;
    margin: 0 auto 18px;
    border-radius: 3px;
    background: var(--line);
  }
  @keyframes fade {
    from {
      opacity: 0;
    }
  }
  @keyframes up {
    from {
      transform: translateY(40px);
      opacity: 0;
    }
  }
</style>
