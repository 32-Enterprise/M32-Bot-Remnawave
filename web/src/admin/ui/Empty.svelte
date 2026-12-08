<script lang="ts">
  import type { Snippet } from 'svelte'

  // Пустое состояние одной строкой: что здесь будет и, если есть, кнопка первого действия. Без картинок.
  let { text, action }: { text: string; action?: Snippet } = $props()
</script>

<div class="empty-state">
  <p>{text}</p>
  {#if action}{@render action()}{/if}
</div>

<style>
  .empty-state {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    justify-content: center;
    gap: 12px;
    padding: 32px 16px;
    text-align: center;
  }
  p {
    margin: 0;
    color: var(--ink-3);
  }
</style>
