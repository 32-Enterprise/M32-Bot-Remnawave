<script lang="ts" module>
  import type { BadgeTone } from './Badge.svelte'

  export type Tone = BadgeTone
</script>

<script lang="ts">
  import type { Snippet } from 'svelte'
  import Badge from './Badge.svelte'

  // Прежнее имя метки статуса: модели экранов берут отсюда тип Tone, разметка рисует Badge.
  let { tone = 'muted', children }: { tone?: Tone; children: Snippet } = $props()
</script>

<Badge {tone}>{@render children()}</Badge>
