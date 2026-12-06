<script lang="ts">
  import type { Snippet } from 'svelte'

  // Тонкая заметка: пояснение без рамки карточки. tone warn и danger для предупреждений.
  let { tone = 'info', children }: { tone?: 'info' | 'warn' | 'danger'; children: Snippet } = $props()
</script>

<p class="note {tone}" role={tone === 'info' ? undefined : 'alert'}>{@render children()}</p>
