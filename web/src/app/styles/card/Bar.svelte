<script lang="ts">
  // Нижняя кнопка потока: висит над нижним отступом, под ней тает содержимое. Панели вкладок на таком экране нет.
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
    background: color-mix(in srgb, var(--bg) 86%, transparent);
    -webkit-backdrop-filter: blur(20px) saturate(1.4);
    backdrop-filter: blur(20px) saturate(1.4);
    box-shadow: 0 -1px 0 var(--hair);
  }
  .bar-in {
    display: grid;
    gap: 8px;
    max-width: 448px;
    margin: 0 auto;
  }
</style>
