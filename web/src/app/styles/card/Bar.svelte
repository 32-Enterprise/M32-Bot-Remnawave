<script lang="ts">
  // Нижняя кнопка потока: прибита к низу на сплошном фоне с линией сверху. Панели вкладок на таком экране нет.
  import type { Snippet } from 'svelte'

  interface Props {
    children: Snippet
  }
  let { children }: Props = $props()
</script>

<div class="c-bar">
  <div class="bar-in">{@render children()}</div>
</div>

<style>
  .c-bar {
    position: fixed;
    left: 0;
    right: 0;
    bottom: 0;
    z-index: 40;
    padding: 12px max(var(--m), var(--safe-right)) calc(max(16px, var(--safe-bottom)) + 2px) max(var(--m), var(--safe-left));
    background: var(--bg);
    box-shadow: 0 -1px 0 var(--hair);
  }
  .bar-in {
    display: grid;
    gap: 8px;
    max-width: 448px;
    margin: 0 auto;
  }
</style>
