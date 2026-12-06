<script lang="ts">
  import type { Snippet } from 'svelte'

  // Опасная зона: отдельный блок внизу экрана для необратимых действий, кнопки внутри с классом danger.
  let { title, note = '', children }: { title: string; note?: string; children: Snippet } = $props()
</script>

<section class="danger-zone">
  <div>
    <h2>{title}</h2>
    {#if note}<p class="muted">{note}</p>{/if}
  </div>
  <div class="danger-actions">{@render children()}</div>
</section>
