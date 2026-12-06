<script lang="ts">
  import type { Snippet } from 'svelte'

  // Шапка экрана: заголовок, одна строка пояснения и главное действие справа.
  let { title, note = '', action }: { title: string; note?: string; action?: Snippet } = $props()
</script>

<header class="screen-head">
  <div class="screen-title">
    <h1>{title}</h1>
    {#if note}<p class="screen-note">{note}</p>{/if}
  </div>
  {#if action}<div class="screen-action">{@render action()}</div>{/if}
</header>
