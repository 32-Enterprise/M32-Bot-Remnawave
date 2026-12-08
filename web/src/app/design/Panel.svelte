<script lang="ts">
  // Лист Worker снизу поверх своего дизайна: подтверждение денег, alert и confirm в браузере. Фон под листом
  // затемнён, нажатие на фон и Escape закрывают лист, как кнопка отмены.
  import type { Snippet } from 'svelte'
  import { useT } from '../../lib/context'

  interface Props {
    label: string
    onclose: () => void
    children: Snippet
  }
  let { label, onclose, children }: Props = $props()
  const t = useT()
</script>

<svelte:window onkeydown={(e) => e.key === 'Escape' && onclose()} />

<button class="wd-shade" type="button" tabindex="-1" aria-label={$t('app.wd_cancel')} onclick={onclose}></button>
<div class="wd-panel" role="dialog" aria-modal="true" aria-label={label}>
  {@render children()}
</div>

<style>
  .wd-shade {
    position: fixed;
    inset: 0;
    padding: 0;
    border: 0;
    cursor: default;
    z-index: 20;
    background: rgb(0 0 0 / 0.4);
  }
  .wd-panel {
    position: fixed;
    left: 50%;
    bottom: 0;
    z-index: 21;
    width: min(100%, var(--app-width));
    transform: translateX(-50%);
    display: flex;
    flex-direction: column;
    gap: 12px;
    padding: 20px 16px calc(16px + var(--safe-bottom, env(safe-area-inset-bottom, 0px)));
    background: var(--surface);
    color: var(--text);
    border-radius: var(--radius) var(--radius) 0 0;
    box-shadow: 0 -8px 24px rgb(0 0 0 / 0.12);
  }
</style>
