<script lang="ts">
  // Кнопка действия внизу экрана: прилипает над панелью вкладок и нижним отступом, пока экран прокручивается.
  // tone задаёт фон под кнопкой: bg на экране, surface внутри листа.
  import type { Snippet } from 'svelte'

  interface Props {
    tone?: 'bg' | 'surface'
    children: Snippet
  }
  let { tone = 'bg', children }: Props = $props()
</script>

<div class="actionbar {tone}">
  {@render children()}
</div>

<style>
  .actionbar {
    position: sticky;
    z-index: 5;
    bottom: calc(var(--tabbar-h) + var(--safe-bottom));
    display: flex;
    flex-direction: column;
    gap: 8px;
    margin: auto -16px 0;
    padding: 12px 16px;
  }
  .bg {
    background: var(--bg);
  }
  .surface {
    background: var(--surface);
  }
</style>
