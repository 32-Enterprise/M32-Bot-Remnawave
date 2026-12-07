<script lang="ts" module>
  export type Tone = 'ok' | 'warn' | 'danger' | 'info' | 'muted'
</script>

<script lang="ts">
  import type { Snippet } from 'svelte'

  // Метка состояния в таблице и рядом с названием: короткое слово цветом смысла. Цвет только из токенов палитры.
  let { tone = 'muted', children }: { tone?: Tone; children: Snippet } = $props()
</script>

<span class="pill {tone}">{@render children()}</span>
