<script lang="ts">
  // Рамка экрана: крупная шапка (ScreenHead) и содержимое. Низ экрана над панелью вкладок и нижним отступом.
  import type { Snippet } from 'svelte'
  import ScreenHead from './ui/ScreenHead.svelte'

  interface Props {
    title: string
    hint?: string
    aside?: Snippet
    children: Snippet
  }
  let { title, hint = '', aside, children }: Props = $props()
</script>

<main class="screen">
  <ScreenHead {title} {hint} {aside} />
  <div class="body stack">
    {@render children()}
  </div>
</main>

<style>
  .screen {
    display: flex;
    flex-direction: column;
    min-height: 100dvh;
    max-width: var(--app-width);
    margin: 0 auto;
    padding: max(16px, var(--safe-top)) max(16px, var(--safe-right)) calc(var(--tabbar-h) + var(--safe-bottom) + 28px)
      max(16px, var(--safe-left));
  }
  .body {
    flex: 1;
  }
</style>
