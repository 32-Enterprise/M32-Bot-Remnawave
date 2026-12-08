<script lang="ts" module>
  export type BadgeTone = 'ok' | 'warn' | 'danger' | 'info' | 'muted'
</script>

<script lang="ts">
  import type { Snippet } from 'svelte'

  // Метка статуса: точка и слово. Зелёный ok (оплачен, активна), жёлтый warn (ждёт, скоро кончится), красный
  // danger (не прошёл, бан), серый muted (истёк, выключен), info серый с тёмной точкой (пробная и прочие сведения).
  // Слово есть всегда: цвет не единственный признак.
  let { tone = 'muted', children }: { tone?: BadgeTone; children: Snippet } = $props()
</script>

<span class="pill {tone}">{@render children()}</span>
